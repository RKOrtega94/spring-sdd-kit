package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// fileChange is the set of new-side lines a diff touches; all marks untracked files, deleted the paths
// that no longer exist (removed or renamed away).
type fileChange struct {
	all, deleted bool
	lines        map[int]bool
}

func (c *fileChange) has(n int) bool { return c.all || c.lines[n] }

var hunkHeader = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// parseZeroDiff reads `git diff -U0` output into changed new-side lines per path.
func parseZeroDiff(body string) map[string]*fileChange {
	out := map[string]*fileChange{}
	var cur *fileChange
	oldPath, header := "", true // header: "--- " and "+++ " are paths, not changed lines
	for _, l := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			cur, header = nil, true
		case header && strings.HasPrefix(l, "rename from "):
			out[strings.TrimPrefix(l, "rename from ")] = &fileChange{deleted: true}
		case header && strings.HasPrefix(l, "rename to "):
			out[strings.TrimPrefix(l, "rename to ")] = &fileChange{lines: map[int]bool{}}
		case header && strings.HasPrefix(l, "--- "):
			oldPath = headerPath(l, "a/")
		case header && strings.HasPrefix(l, "+++ "):
			if l[4:] == "/dev/null" {
				out[oldPath] = &fileChange{deleted: true}
				continue
			}
			cur = &fileChange{lines: map[int]bool{}}
			out[headerPath(l, "b/")] = cur
		case cur != nil && strings.HasPrefix(l, "@@ "):
			header = false
			m := hunkHeader.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			start, _ := strconv.Atoi(m[1])
			count := 1
			if m[2] != "" {
				count, _ = strconv.Atoi(m[2])
			}
			for i := start; i < start+count; i++ {
				cur.lines[i] = true
			}
			if count == 0 { // pure deletion after line start: the lines around the gap carry the change
				cur.lines[start] = start > 0
				cur.lines[start+1] = true
			}
		}
	}
	return out
}

// changes returns the changed lines for the given git diff args; with no args, the working tree
// against HEAD. Untracked files count as fully changed whenever the working tree is compared.
func changes(args []string) (map[string]*fileChange, error) {
	opts, paths, worktree := diffArgs(args)
	cmd := append([]string{"diff", "--relative", "-U0", "--no-color", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/"}, opts...)
	body, code := git(append(append(cmd, "--"), paths...)...)
	if code != 0 {
		return nil, fmt.Errorf("git diff failed: %s", strings.TrimSpace(body))
	}
	out := parseZeroDiff(body)
	if worktree {
		for _, f := range untrackedFiles(paths) {
			out[f] = &fileChange{all: true}
		}
	}
	return out, nil
}

// reportKey maps src/main/java/a/b/X.java to "a/b/X.java", the package/sourcefile key JaCoCo and PIT use.
func reportKey(path string) string {
	for _, root := range []string{"src/main/java/", "src/main/kotlin/"} {
		if i := strings.Index(path, root); i >= 0 {
			return path[i+len(root):]
		}
	}
	return ""
}

// className turns a/b/X.java into a.b.X.
func className(key string) string {
	return strings.ReplaceAll(strings.TrimSuffix(strings.TrimSuffix(key, ".java"), ".kt"), "/", ".")
}

type srcFile struct{ path, text string }

// sources reads every Java/Kotlin file under src/main and src/test in all modules.
// ponytail: reads the whole tree into memory; fine up to a few thousand files.
func sources(root string) (main, tests []srcFile) {
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "target", "build", "node_modules", ".gradle", ".idea", "out", ".claude":
				return filepath.SkipDir
			}
			return nil
		}
		if ext := filepath.Ext(p); ext != ".java" && ext != ".kt" {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		switch {
		case strings.Contains(rel, "src/main/"):
			main = append(main, srcFile{rel, string(data)})
		case strings.Contains(rel, "src/test/"):
			tests = append(tests, srcFile{rel, string(data)})
		}
		return nil
	})
	return main, tests
}

func simpleName(path string) string {
	b := filepath.Base(path)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

// kinds in priority order; the first match tags the class.
var kinds = []struct {
	name string
	re   *regexp.Regexp
}{
	{"security", regexp.MustCompile(`SecurityFilterChain|@EnableWebSecurity|@EnableMethodSecurity`)},
	{"controller", regexp.MustCompile(`@(Rest)?Controller\b|@RequestMapping|@GrpcService`)},
	{"entity", regexp.MustCompile(`@(Entity|Embeddable|MappedSuperclass)\b`)},
	{"repository", regexp.MustCompile(`@Repository\b|extends\s+(Jpa|Crud|PagingAndSorting|ListCrud)Repository|JpaSpecificationExecutor`)},
	{"listener", regexp.MustCompile(`@(KafkaListener|RabbitListener|JmsListener|EventListener|TransactionalEventListener|Scheduled)\b`)},
	{"config", regexp.MustCompile(`@(Configuration|ConfigurationProperties)\b`)},
	{"service", regexp.MustCompile(`@(Service|Component)\b`)},
	{"dto", regexp.MustCompile(`\brecord\s+\w+(Request|Response|Dto|DTO)\b|class\s+\w+(Request|Response|Dto|DTO)\b`)},
}

func kindOf(text string) string {
	for _, k := range kinds {
		if k.re.MatchString(text) {
			return k.name
		}
	}
	return "other"
}

func otherCategory(path string) string {
	switch {
	case strings.Contains(path, "db/migration") || strings.Contains(path, "db/changelog"):
		return "migration"
	case strings.HasSuffix(path, ".proto"):
		return "proto"
	case strings.Contains(filepath.Base(path), "application") && (strings.HasSuffix(path, ".yml") || strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".properties")):
		return "config"
	case strings.HasSuffix(path, "pom.xml") || strings.Contains(path, ".gradle"):
		return "build"
	case strings.HasSuffix(path, ".sql"):
		return "sql"
	}
	return ""
}

func identifiers(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// references maps each of names to the files that mention it. It reads every file once: one regexp
// per name over the whole tree takes minutes on a large change.
func references(files []srcFile, names map[string]bool) map[string][]srcFile {
	out := map[string][]srcFile{}
	for _, f := range files {
		seen := map[string]bool{}
		for _, w := range identifiers(f.text) {
			if names[w] && !seen[w] {
				seen[w] = true
				out[w] = append(out[w], f)
			}
		}
	}
	return out
}

// referencing lists the classes that mention name, once each, without the file itself.
func referencing(refs map[string][]srcFile, name, except string) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range refs[name] {
		if n := simpleName(f.path); f.path != except && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func short(names []string, n int) string {
	if len(names) == 0 {
		return "-"
	}
	if len(names) > n {
		return strings.Join(names[:n], ", ") + fmt.Sprintf(" +%d", len(names)-n)
	}
	return strings.Join(names, ", ")
}

func impact(args []string) int {
	ch, err := changes(args)
	if err != nil {
		fmt.Println("FAIL", err)
		return 2
	}
	main, tests := sources(root())
	byPath := map[string]srcFile{}
	for _, f := range append(append([]srcFile{}, main...), tests...) {
		byPath[f.path] = f
	}
	paths := make([]string, 0, len(ch))
	for p := range ch {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	inMain, inTests := changeRefs(ch, main, tests)

	regression := map[string]bool{}
	for _, t := range regressionTests(ch, tests, inMain, inTests) {
		regression[simpleName(t.path)] = true
	}
	var lines, other, untested []string
	changedMain := 0
	for _, p := range paths {
		f, ok := byPath[p]
		gone := ch[p].deleted && (strings.HasSuffix(p, ".java") || strings.HasSuffix(p, ".kt"))
		switch {
		case ok && strings.Contains(p, "src/main/"), gone && strings.Contains(p, "src/main/"):
			changedMain++
			name := simpleName(p)
			ts := referencing(inTests, name, "")
			users := referencing(inMain, name, p)
			kind := "deleted"
			if !gone {
				kind = kindOf(f.text)
			}
			if len(ts) == 0 && !gone {
				untested = append(untested, name)
			}
			lines = append(lines, fmt.Sprintf("  %s [%s] tests: %s | used by: %s", name, kind, short(ts, 6), short(users, 6)))
		case ok && strings.Contains(p, "src/test/"): // already in the regression
		case gone && strings.Contains(p, "src/test/"):
			other = append(other, fmt.Sprintf("  %s [deleted test]", p))
		default:
			if c := otherCategory(p); c != "" {
				other = append(other, fmt.Sprintf("  %s [%s]", p, c))
			}
		}
	}
	if changedMain == 0 && len(other) == 0 && len(regression) == 0 {
		fmt.Println("no changes in sources")
		return 0
	}
	fmt.Printf("changed: %d classes, %d without tests\n", changedMain, len(untested))
	printLines(lines)
	if len(other) > 0 {
		fmt.Println("other changes:")
		printLines(other)
	}
	if len(untested) > 0 {
		fmt.Println("untested: " + strings.Join(untested, ", "))
	}
	reg := make([]string, 0, len(regression))
	for t := range regression {
		reg = append(reg, t)
	}
	sort.Strings(reg)
	switch {
	case len(reg) == 0:
		fmt.Println("regression: no existing tests reference the change")
	case len(reg) > 30:
		fmt.Printf("regression: %d test classes; consider the full suite (sdd test)\n", len(reg))
	default:
		fmt.Printf("regression: sdd test %s\n", strings.Join(reg, ","))
	}
	return 0
}
