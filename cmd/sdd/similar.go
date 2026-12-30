package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"unicode"
)

var (
	// A method declaration: Java "Type name(...) {" or ";" at member level, or Kotlin "fun name(".
	javaMethod   = regexp.MustCompile(`(?m)^[ \t]*(?:@\w+(?:\([^)\n]*\))?[ \t]+)*(?:(?:public|protected|private|static|final|abstract|default|synchronized)[ \t]+)*(?:<[^>\n]+>[ \t]+)?([\w.]+(?:<[^;={}()\n]*>)?(?:\[\])*)[ \t]+([a-z]\w*)[ \t]*\([^;{}=]*\)[^;{}=()]*[;{]`)
	kotlinMethod = regexp.MustCompile(`\bfun\s+(?:<[^>]+>\s+)?(?:[\w.]+\.)?([a-z]\w*)\s*\(`)
	// "@Override" on its own line, or the Kotlin modifier, right before the declaration.
	overrideBefore = regexp.MustCompile(`(@Override(\s+@\w+(\([^)]*\))?)*|\boverride(\s+\w+)*)\s*$`)
	accessor       = regexp.MustCompile(`^(get|set|is|has|with)[A-Z]`)
	// Names shared by unrelated classes by convention.
	commonMethod = map[string]bool{"findById": true, "findAll": true, "deleteById": true, "saveAll": true, "existsById": true, "toString": true, "hashCode": true, "toDomain": true, "toEntity": true, "toDto": true, "toResponse": true, "fromDomain": true, "setUp": true, "tearDown": true}
	// Words that say where a class sits, not what it does. Two classes are only comparable in the same place.
	layerWord = map[string]bool{"controller": true, "resource": true, "repository": true, "adapter": true, "port": true, "entity": true, "dto": true, "request": true, "response": true, "mapper": true, "config": true, "configuration": true, "properties": true, "exception": true, "handler": true, "listener": true}
	emptyWord = map[string]bool{"service": true, "impl": true, "jpa": true, "default": true, "abstract": true, "base": true}
	synonyms  = map[string]string{"utils": "util", "helper": "util", "helpers": "util", "calculate": "compute", "calc": "compute", "calculator": "compute", "fetch": "find", "load": "find", "remove": "delete", "check": "validate", "validator": "validate"}
)

// words splits a camel-case name into normalized lower-case words.
func words(name string) map[string]bool {
	out := map[string]bool{}
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			w := strings.ToLower(string(cur))
			if s, ok := synonyms[w]; ok {
				w = s
			}
			out[w] = true
			cur = nil
		}
	}
	rs := []rune(name)
	for i, r := range rs {
		if r == '_' || unicode.IsUpper(r) && (i == 0 || !unicode.IsUpper(rs[i-1]) || i+1 < len(rs) && unicode.IsLower(rs[i+1])) {
			flush()
		}
		if r != '_' {
			cur = append(cur, r)
		}
	}
	flush()
	return out
}

// alike compares two class names by what they do, within the same layer; 0 means not similar.
// Order and OrderController, or every *Controller, share too little to be worth reading.
func alike(a, b string) float64 {
	if a == b {
		return 1
	}
	split := func(name string) (topic, layer map[string]bool) {
		topic, layer = map[string]bool{}, map[string]bool{}
		for w := range words(name) {
			if layerWord[w] {
				layer[w] = true
			} else if !emptyWord[w] {
				topic[w] = true
			}
		}
		return topic, layer
	}
	at, al := split(a)
	bt, bl := split(b)
	if len(at) < 2 || len(bt) < 2 || len(al)+len(bl) > 0 && overlap(al, bl) < 1 {
		return 0
	}
	if o := overlap(at, bt); o >= 0.5 {
		return o
	}
	return 0
}

// overlap is the share of words two names have in common (Jaccard).
func overlap(a, b map[string]bool) float64 {
	n := 0
	for w := range a {
		if b[w] {
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return float64(n) / float64(len(a)+len(b)-n)
}

type method struct {
	name string
	line int
}

// methods lists the declared methods whose names say something: no accessors, single words or common names.
func methods(path, text string) []method {
	re, group := javaMethod, 2
	if strings.HasSuffix(path, ".kt") {
		re, group = kotlinMethod, 1
	}
	text = stripComments(filepath.Ext(path), text)
	var out []method
	for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
		if group == 2 {
			if t := text[m[2]:m[3]]; t == "return" || t == "new" || t == "throw" || t == "else" {
				continue
			}
		}
		// An override repeats a name on purpose: the contract is already shared.
		if strings.Contains(text[m[0]:m[2*group]], "@Override") || overrideBefore.MatchString(text[:m[0]]) {
			continue
		}
		name := text[m[2*group]:m[2*group+1]]
		if accessor.MatchString(name) || commonMethod[name] || len(words(name)) < 2 {
			continue
		}
		out = append(out, method{name, 1 + strings.Count(text[:m[2*group]], "\n")})
	}
	return out
}

type match struct {
	score float64
	text  string
}

// similarTo finds classes of the project that look like class or declare methods like wanted. It
// compares names only. Files in text (the new source, if known) are skipped: its author knows them.
// shortcut: a copy under unrelated names is not found; add body comparison if that shows up in reviews.
func similarTo(files []srcFile, class string, wanted []string, self, text string) []string {
	known := map[string]bool{}
	for _, w := range identifiers(text) {
		known[w] = true
	}
	ww := make([]map[string]bool, len(wanted))
	for i, w := range wanted {
		ww[i] = words(w)
	}
	compare := func(f srcFile) *match {
		name := simpleName(f.path)
		if f.path == self || known[name] && name != class {
			return nil
		}
		score := 0.0
		if class != "" {
			score = alike(class, name)
		}
		var same []string
		var declared []method
		if len(ww) > 0 {
			declared = methods(f.path, f.text)
		}
		for _, m := range declared {
			mw := words(m.name)
			for _, w := range ww {
				if o := overlap(w, mw); o >= 0.66 {
					same = append(same, fmt.Sprintf("%s:%d", m.name, m.line))
					score += o
					break
				}
			}
		}
		if score == 0 {
			return nil
		}
		t := fmt.Sprintf("%s [%s] %s", name, kindOf(f.text), f.path)
		if len(same) > 0 {
			t += " methods: " + short(same, 4)
		}
		return &match{score, t}
	}
	results := make([]*match, len(files))
	var wg sync.WaitGroup
	cpus := runtime.NumCPU()
	for c := 0; c < cpus; c++ {
		wg.Add(1)
		go func(c int) {
			defer wg.Done()
			for i := c; i < len(files); i += cpus {
				results[i] = compare(files[i])
			}
		}(c)
	}
	wg.Wait()
	var found []match
	for _, m := range results {
		if m != nil {
			found = append(found, *m)
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].score != found[j].score {
			return found[i].score > found[j].score
		}
		return found[i].text < found[j].text
	})
	var out []string
	for _, m := range found {
		out = append(out, m.text)
	}
	return capLines(out, 8)
}

func similar(args []string) int {
	if len(args) == 1 && args[0] == "--hook" {
		return similarHook(os.Stdin, os.Stdout)
	}
	if len(args) == 0 {
		fmt.Println("usage: sdd similar <ClassName | methodName | file>...")
		return 2
	}
	main, _ := sources(root())
	class, self, text := "", "", ""
	var wanted []string
	for _, a := range args {
		if ext := filepath.Ext(a); ext == ".java" || ext == ".kt" {
			data, err := os.ReadFile(a)
			if err != nil {
				fmt.Println("FAIL", err)
				return 2
			}
			class, self, text = simpleName(a), filepath.ToSlash(filepath.Clean(a)), string(data)
			for _, m := range methods(a, text) {
				wanted = append(wanted, m.name)
			}
		} else if unicode.IsUpper([]rune(a + " ")[0]) {
			class = a
		} else {
			wanted = append(wanted, a)
		}
	}
	out := similarTo(main, class, wanted, self, text)
	if len(out) == 0 {
		fmt.Printf("nothing similar by name in %d classes\n", len(main))
		return 0
	}
	fmt.Println("similar by name (read before writing: reuse, extend or say why not):")
	printLines(out)
	return 0
}

// similarHook is a Claude Code PreToolUse hook for Write: when a new production class is created it
// adds similar existing classes to the context. It never blocks and stays silent on any problem.
func similarHook(in io.Reader, out io.Writer) int {
	var ev struct {
		Cwd   string `json:"cwd"`
		Input struct {
			Path    string `json:"file_path"`
			Content string `json:"content"`
		} `json:"tool_input"`
	}
	if json.NewDecoder(in).Decode(&ev) != nil {
		return 0
	}
	p := filepath.ToSlash(ev.Input.Path)
	if ext := filepath.Ext(p); ext != ".java" && ext != ".kt" || !strings.Contains(p, "src/main/") || exists(ev.Input.Path) {
		return 0
	}
	dir := os.Getenv("CLAUDE_PROJECT_DIR")
	if dir == "" {
		dir = ev.Cwd
	}
	main, _ := sources(dir)
	var wanted []string
	for _, m := range methods(p, ev.Input.Content) {
		wanted = append(wanted, m.name)
	}
	found := similarTo(main, simpleName(p), wanted, "", ev.Input.Content)
	if len(found) == 0 {
		return 0
	}
	json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName": "PreToolUse",
		"additionalContext": "sdd similar: existing classes have names like the new " + simpleName(p) + ". Read them now. If one already does this, reuse or extend it and remove the new file; if not, say why in your report.\n" +
			strings.Join(found, "\n"),
	}})
	return 0
}
