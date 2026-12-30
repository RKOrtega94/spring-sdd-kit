package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// findFiles returns files with one of the given names under root, skipping sources and VCS dirs.
func findFiles(root string, names ...string) []string {
	var out []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", ".gradle", ".idea", ".claude", "src":
				return filepath.SkipDir
			}
			return nil
		}
		for _, n := range names {
			if d.Name() == n {
				out = append(out, p)
			}
		}
		return nil
	})
	return out
}

// ranges compresses sorted line numbers: 3,4,5,9 -> "3-5, 9".
func ranges(nums []int) string {
	sort.Ints(nums)
	var parts []string
	for i := 0; i < len(nums); {
		j := i
		for j+1 < len(nums) && nums[j+1] == nums[j]+1 {
			j++
		}
		if i == j {
			parts = append(parts, strconv.Itoa(nums[i]))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", nums[i], nums[j]))
		}
		i = j + 1
	}
	return strings.Join(parts, ", ")
}

type lineCov struct{ mi, ci, mb, cb int }

// parseJacoco reads a JaCoCo XML report into package/sourcefile -> line -> counters.
func parseJacoco(r io.Reader, into map[string]map[int]lineCov) error {
	dec := xml.NewDecoder(r)
	dec.Strict = false // the report declares an external DTD
	pkg, file := "", ""
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		attr := func(n string) string {
			for _, a := range se.Attr {
				if a.Name.Local == n {
					return a.Value
				}
			}
			return ""
		}
		num := func(n string) int { v, _ := strconv.Atoi(attr(n)); return v }
		switch se.Name.Local {
		case "package":
			pkg = attr("name")
		case "sourcefile":
			file = pkg + "/" + attr("name")
			if pkg == "" {
				file = attr("name")
			}
			if into[file] == nil {
				into[file] = map[int]lineCov{}
			}
		case "line":
			if file != "" {
				into[file][num("nr")] = lineCov{num("mi"), num("ci"), num("mb"), num("cb")}
			}
		}
	}
}

// coverageSummary intersects changed lines with the report; files are reportKey paths.
func coverageSummary(ch map[string]*fileChange, cov map[string]map[int]lineCov) (covered, total int, details []string) {
	paths := make([]string, 0, len(ch))
	for p := range ch {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		lines := cov[reportKey(p)]
		if lines == nil {
			continue
		}
		var missed, partial []int
		for n, c := range lines {
			if !ch[p].has(n) || c.mi+c.ci == 0 {
				continue
			}
			total++
			if c.ci == 0 {
				missed = append(missed, n)
				continue
			}
			covered++
			if c.mb > 0 {
				partial = append(partial, n)
			}
		}
		if len(missed)+len(partial) == 0 {
			continue
		}
		d := p + ":"
		if len(missed) > 0 {
			d += " uncovered " + ranges(missed) + ";"
		}
		if len(partial) > 0 {
			d += " missed branches " + ranges(partial) + ";"
		}
		details = append(details, strings.TrimSuffix(d, ";"))
	}
	return covered, total, details
}

func coverage(args []string) int {
	kind, bin, err := detect()
	if err != nil {
		fmt.Println("FAIL", err)
		return 2
	}
	ch, err := changes(args)
	if err != nil {
		fmt.Println("FAIL", err)
		return 2
	}
	cmd := []string{"-q", "--console=plain", "jacocoTestReport"}
	if kind == "maven" {
		cmd = []string{"-B", "-q", jacocoGoal("report")}
	} else {
		extra, remove, err := initScript(jacocoInit)
		defer remove()
		if err != nil {
			fmt.Println("FAIL", err)
			return 2
		}
		cmd = append(cmd, extra...)
	}
	start := time.Now()
	out, code := run(bin, cmd...)
	if code != 0 {
		fmt.Printf("FAIL coverage (%s) %s: JaCoCo report did not run\n", kind, secs(start))
		printLines(buildErrors(out, root()))
		return code
	}
	cov := map[string]map[int]lineCov{}
	for _, f := range findFiles(root(), "jacoco.xml", "jacocoTestReport.xml") {
		if fh, err := os.Open(f); err == nil {
			parseJacoco(fh, cov)
			fh.Close()
		}
	}
	if len(cov) == 0 {
		fmt.Printf("FAIL coverage (%s): no coverage data; run sdd test --coverage <tests> first\n", kind)
		return 1
	}
	if kind == "gradle" {
		fmt.Println("note: Gradle keeps coverage of the last test run only; run all relevant tests in one sdd test")
	}
	covered, total, details := coverageSummary(ch, cov)
	if total == 0 {
		fmt.Println("coverage: no executable changed lines in the report")
		return 0
	}
	fmt.Printf("coverage of changed lines: %d/%d (%d%%) (%s) %s\n", covered, total, covered*100/total, kind, secs(start))
	printLines(capLines(details, maxLines))
	return 0
}

type mutation struct {
	Detected    bool   `xml:"detected,attr"`
	Status      string `xml:"status,attr"`
	SourceFile  string `xml:"sourceFile"`
	Class       string `xml:"mutatedClass"`
	Method      string `xml:"mutatedMethod"`
	Line        int    `xml:"lineNumber"`
	Description string `xml:"description"`
}

// mutantKey maps a.b.X$Inner + X.java to "a/b/X.java".
func mutantKey(m mutation) string {
	pkg := m.Class
	if i := strings.LastIndex(pkg, "."); i >= 0 {
		pkg = pkg[:i]
	} else {
		pkg = ""
	}
	if pkg == "" {
		return m.SourceFile
	}
	return strings.ReplaceAll(pkg, ".", "/") + "/" + m.SourceFile
}

// mutantSummary keeps mutants on changed lines; keyToPath maps report keys back to repo paths.
func mutantSummary(ms []mutation, ch map[string]*fileChange) (killed int, open []string) {
	keyToPath := map[string]string{}
	for p, c := range ch {
		if k := reportKey(p); k != "" && !c.deleted {
			keyToPath[k] = p
		}
	}
	for _, m := range ms {
		p, ok := keyToPath[mutantKey(m)]
		if !ok || !ch[p].has(m.Line) {
			continue
		}
		if m.Detected || m.Status == "KILLED" || m.Status == "TIMED_OUT" || m.Status == "MEMORY_ERROR" {
			killed++
			continue
		}
		open = append(open, fmt.Sprintf("%s:%d %s: %s (%s)", p, m.Line, m.Method, m.Description, m.Status))
	}
	sort.Strings(open)
	return killed, open
}

func mutants(args []string) int {
	kind, bin, err := detect()
	if err != nil {
		fmt.Println("FAIL", err)
		return 2
	}
	ch, err := changes(args)
	if err != nil {
		fmt.Println("FAIL", err)
		return 2
	}
	var classes, modules []string
	seen := map[string]bool{}
	for p, c := range ch {
		if k := reportKey(p); k != "" && !c.deleted {
			classes = append(classes, className(k)+"*")
			if m := filepath.Join(root(), p[:strings.Index(p, "src/main/")]); !seen[m] {
				seen[m] = true
				modules = append(modules, m)
			}
		}
	}
	if len(classes) == 0 {
		fmt.Println("mutants: no changed main classes")
		return 0
	}
	sort.Strings(classes)
	sort.Strings(modules)
	main, testSrc := sources(root())
	inMain, inTests := changeRefs(ch, main, testSrc)
	// Only the related tests: running all of them would be slow and could reach shared databases.
	tests := testClasses(regressionTests(ch, testSrc, inMain, inTests))
	if len(tests) == 0 {
		fmt.Println("mutants: no unit test mentions the changed classes or their users; write tests first")
		return 0
	}
	cmd := []string{"-q", "--console=plain", "pitest"}
	hint := "all related tests must pass first"
	if kind == "maven" {
		// test-compile puts sibling modules in the reactor, so they resolve without being installed.
		cmd = []string{"-B", "-q", "test-compile", "org.pitest:pitest-maven:mutationCoverage", "-DtargetClasses=" + strings.Join(classes, ","), "-DtargetTests=" + strings.Join(tests, ","),
			"-DoutputFormats=XML", "-DtimestampedReports=false", "-DfailWhenNoMutations=false"}
		if !pomMentions(root(), "pitest-junit5-plugin") {
			fmt.Println("FAIL mutants (maven): PIT needs its JUnit 5 plugin in the pom, and Maven cannot add it from the command line. In build/plugins:")
			fmt.Printf("<plugin><groupId>org.pitest</groupId><artifactId>pitest-maven</artifactId><version>%s</version><dependencies><dependency><groupId>org.pitest</groupId><artifactId>pitest-junit5-plugin</artifactId><version>%s</version></dependency></dependencies></plugin>\n", pitestVersion, pitestJUnit5Version)
			return 2
		}
	} else {
		extra, remove, err := initScript(pitInit(classes, tests, modules))
		defer remove()
		if err != nil {
			fmt.Println("FAIL", err)
			return 2
		}
		cmd = append(cmd, extra...)
	}
	start := time.Now()
	out, code := run(bin, cmd...)
	if code != 0 {
		fmt.Printf("FAIL mutants (%s) %s: PIT did not run; %s\n", kind, secs(start), hint)
		printLines(buildErrors(out, root()))
		return code
	}
	var ms []mutation
	for _, f := range findFiles(root(), "mutations.xml") {
		if info, err := os.Stat(f); err != nil || info.ModTime().Before(start) {
			continue // stale report from an earlier run
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var doc struct {
			Mutations []mutation `xml:"mutation"`
		}
		if xml.Unmarshal(data, &doc) == nil {
			ms = append(ms, doc.Mutations...)
		}
	}
	if len(ms) == 0 {
		fmt.Printf("FAIL mutants (%s): no mutations.xml found; enable XML output\n", kind)
		return 1
	}
	killed, open := mutantSummary(ms, ch)
	if killed+len(open) == 0 {
		fmt.Println("mutants: none on changed lines")
		return 0
	}
	fmt.Printf("mutants on changed lines: %d killed, %d not killed, with %d related test classes (%s) %s\n", killed, len(open), len(tests), kind, secs(start))
	printLines(capLines(open, maxLines))
	return 0
}

func proto(args []string) int {
	if _, err := exec.LookPath("buf"); err != nil {
		fmt.Println("SKIP proto: buf is not installed (https://buf.build/docs/installation)")
		return 2
	}
	if len(protoFiles(root())) == 0 {
		fmt.Println("proto: no .proto files")
		return 0
	}
	against, base := "", ""
	if len(args) > 0 {
		against = args[0]
	} else {
		base = "main"
		if head, code := git("symbolic-ref", "--short", "refs/remotes/origin/HEAD"); code == 0 && strings.TrimSpace(head) != "" {
			base = strings.TrimPrefix(strings.TrimSpace(head), "origin/")
		}
		against = ".git#branch=" + base
	}
	// Breaking changes are what matter, so they come first. Lint only runs where the project adopted buf
	// (a buf.yaml), and only on the changed files: style findings on untouched files are not this change's.
	steps := [][]string{{"breaking", "--against", against}}
	if _, err := os.Stat(filepath.Join(root(), "buf.yaml")); err == nil {
		var diffArgs []string
		if base != "" {
			diffArgs = []string{base}
		}
		ch, _ := changes(diffArgs)
		lint := []string{"lint"}
		for p, c := range ch {
			if strings.HasSuffix(p, ".proto") && !c.deleted {
				lint = append(lint, "--path", p)
			}
		}
		if len(lint) > 1 {
			steps = append(steps, lint)
		}
	} else {
		fmt.Println("lint: skipped (no buf.yaml)")
	}
	failed := false
	for _, step := range steps {
		out, code := run("buf", step...)
		var issues []string
		for _, l := range strings.Split(strings.TrimSpace(relPaths(out, root())), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				if i := strings.Index(l, ".proto:"); i > 0 {
					l = filepath.ToSlash(l[:i]) + l[i:]
				}
				issues = append(issues, l)
			}
		}
		switch {
		case code == 0:
			fmt.Printf("%s: OK\n", step[0])
		default:
			failed = true
			fmt.Printf("%s: %d issues\n", step[0], len(issues))
			printLines(capLines(issues, maxLines))
		}
	}
	if failed {
		return 1
	}
	return 0
}

func protoFiles(root string) []string {
	var out []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && (d.Name() == ".git" || d.Name() == ".claude" || d.Name() == "node_modules" || d.Name() == "build" || d.Name() == "target") {
			return filepath.SkipDir
		}
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".proto") {
			out = append(out, p)
		}
		return nil
	})
	return out
}
