package main

import (
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const maxLines = 40

var (
	// A compiler diagnostic with a source location: Maven "File.java:[12,5]", javac/Gradle "File.java:12:", Kotlin "File.kt:12:5".
	srcLoc = regexp.MustCompile(`\.(java|kt|kts|groovy|scala):(\[\d+,\d+\]|\d+)`)
	// Detail lines javac prints under an error; source excerpts and carets are dropped.
	detail = regexp.MustCompile(`^\s+(symbol|location|required|found|reason)\s*:`)
	// Stack frames of the build tool itself; "(ForkStarter.java:643)" would pass for a source location.
	stackFrame = regexp.MustCompile(`(?m)^(\[ERROR\])?[ \t]*at \S+\(.*\)[ \t]*\r?\n?`)
	// Tool boilerplate that never helps diagnose anything.
	noise = regexp.MustCompile(`\[Help \d\]|Command was |full stack trace|re-run Maven|Re-run Maven|Run with --|Get more help|For more information|https?://|^\s*\[ERROR\]\s*$|^\s*$`)
)

// buildErrors keeps compiler diagnostics (deduplicated, project-relative); if none are recognised
// it falls back to the tail of the output without boilerplate.
func buildErrors(out, root string) []string {
	out = stackFrame.ReplaceAllString(relPaths(out, root), "")
	var keep []string
	seen := map[string]bool{}
	inError, excerpt := false, 0
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		l := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "[ERROR]"))
		l = strings.TrimPrefix(l, "e: ")
		switch {
		case srcLoc.MatchString(l):
			inError, excerpt = true, 2 // javac follows with a source line and a caret
		case inError && detail.MatchString(" "+l):
			l = "  " + l
		case inError && excerpt > 0:
			excerpt--
			continue
		default:
			inError = false
			continue
		}
		if !seen[l] {
			seen[l] = true
			keep = append(keep, strings.TrimRight(l, " "))
		}
	}
	if len(keep) == 0 {
		for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
			if !noise.MatchString(l) {
				keep = append(keep, strings.TrimRight(l, " "))
			}
		}
		if len(keep) > 20 {
			keep = keep[len(keep)-20:]
		}
	}
	return capLines(keep, maxLines)
}

func capLines(l []string, n int) []string {
	if len(l) <= n {
		return l
	}
	return append(l[:n:n], fmt.Sprintf("... %d more lines", len(l)-n))
}

type failure struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Body    string `xml:",chardata"`
}

type testCase struct {
	Name    string    `xml:"name,attr"`
	Class   string    `xml:"classname,attr"`
	Failure *failure  `xml:"failure"`
	Error   *failure  `xml:"error"`
	Skipped *struct{} `xml:"skipped"`
}

type suite struct {
	Cases []testCase `xml:"testcase"`
}

// reports reads JUnit XML written since start, from Surefire (target/surefire-reports)
// and Gradle (build/test-results/<task>), in any module.
func reports(root string, start time.Time) []testCase {
	var cases []testCase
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
		name := d.Name()
		if !strings.HasPrefix(name, "TEST-") || !strings.HasSuffix(name, ".xml") {
			return nil
		}
		dir := filepath.ToSlash(filepath.Dir(p))
		if !strings.Contains(dir, "surefire-reports") && !strings.Contains(dir, "test-results") {
			return nil
		}
		// ponytail: mtime filter skips stale reports; coarse-mtime filesystems (FAT) could hide fresh ones.
		if info, err := d.Info(); err != nil || info.ModTime().Before(start) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		var s suite
		if xml.Unmarshal(data, &s) == nil {
			cases = append(cases, s.Cases...)
		}
		return nil
	})
	return cases
}

// Stack frames from these packages are dropped; what is left points at project code.
var frameworkFrame = regexp.MustCompile(`^at (java|javax|jdk|sun|com\.sun|jakarta|kotlin|kotlinx|junit|org\.junit|org\.opentest4j|org\.assertj|org\.hamcrest|org\.mockito|net\.bytebuddy|org\.springframework|org\.apache\.maven|org\.gradle|worker\.org\.gradle|reactor|io\.netty|org\.testcontainers|com\.github\.dockerjava|org\.hibernate|com\.zaxxer|org\.flywaydb|io\.grpc)\.`)

// describe renders one failure: header line, up to 3 message lines, the root cause and 3 project frames.
func describe(c testCase, f *failure) []string {
	class := c.Class[strings.LastIndex(c.Class, ".")+1:]
	msg := strings.TrimPrefix(strings.TrimSpace(f.Message), f.Type+": ") // Gradle repeats the type
	typ := f.Type[strings.LastIndex(f.Type, ".")+1:]
	lines := strings.Split(msg, "\n")
	head := fmt.Sprintf("%s#%s: %s", class, strings.TrimSuffix(c.Name, "()"), typ)
	if msg != "" {
		head += ": " + strings.TrimSpace(lines[0])
	}
	out := []string{head}
	for i := 1; i < len(lines) && i < 3; i++ {
		if t := strings.TrimSpace(lines[i]); t != "" {
			out = append(out, "  "+t)
		}
	}
	var frames []string
	cause := ""
	for _, l := range strings.Split(f.Body, "\n") {
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "Caused by:"):
			cause = t
		case strings.HasPrefix(t, "at ") && !frameworkFrame.MatchString(t) && len(frames) < 3:
			frames = append(frames, "  "+t)
		}
	}
	if cause != "" {
		out = append(out, "  "+cause)
	}
	return append(out, frames...)
}

// groupFailures describes each distinct failure once (same type and first message line) and lists the
// other tests that hit it, so one root cause such as "no Docker" does not repeat per test.
func groupFailures(cases []testCase) ([]string, int) {
	type group struct {
		first  []string
		others []string
	}
	var order []string
	groups := map[string]*group{}
	n := 0
	for _, c := range cases {
		f := c.Failure
		if f == nil {
			f = c.Error
		}
		if f == nil {
			continue
		}
		n++
		key := f.Type + "|" + strings.SplitN(strings.TrimSpace(f.Message), "\n", 2)[0]
		if g, ok := groups[key]; ok {
			g.others = append(g.others, c.Class[strings.LastIndex(c.Class, ".")+1:]+"#"+strings.TrimSuffix(c.Name, "()"))
			continue
		}
		groups[key] = &group{first: describe(c, f)}
		order = append(order, key)
	}
	var out []string
	for _, k := range order {
		g := groups[k]
		out = append(out, g.first...)
		if len(g.others) > 0 {
			out = append(out, fmt.Sprintf("  same failure in %d more: %s", len(g.others), short(g.others, 6)))
		}
	}
	return out, n
}

func test(args []string) int {
	kind, bin, err := detect()
	if err != nil {
		fmt.Println("FAIL", err)
		return 2
	}
	filter, withCoverage := "", len(args) > 0 && args[0] == "--coverage"
	if withCoverage {
		args = args[1:]
	}
	if len(args) > 0 {
		filter = args[0]
	}
	// cleanTest: an up-to-date test task writes no fresh reports, so it would read as "no tests".
	// --continue: report the failures of every module, not only the first.
	cmd := []string{"-q", "--console=plain", "--continue", "cleanTest", "test"}
	if kind == "maven" {
		// Not --fail-at-end: it skips the modules that depend on the one that failed.
		cmd = []string{"-B", "-q", "test", "-Dmaven.test.failure.ignore=true"}
		if filter != "" {
			cmd = append(cmd, "-Dtest="+filter, "-Dsurefire.failIfNoSpecifiedTests=false")
		}
		// A project with the plugin already attaches the agent; twice would break the test JVM.
		if withCoverage && !pomMentions(root(), "jacoco-maven-plugin") {
			cmd = append([]string{jacocoGoal("prepare-agent")}, cmd...)
		}
	}
	init := ""
	if kind == "gradle" && filter != "" {
		for _, f := range strings.Split(filter, ",") { // Maven takes the comma list as is
			cmd = append(cmd, "--tests", strings.ReplaceAll(strings.TrimSpace(f), "#", "."))
		}
		// Multi-module builds: modules without a matching test would fail the build.
		init = "allprojects { tasks.withType(Test).configureEach { filter.failOnNoMatchingTests = false } }\n"
	}
	if kind == "gradle" && withCoverage {
		init += jacocoInit
	}
	if init != "" {
		extra, remove, err := initScript(init)
		defer remove()
		if err != nil {
			fmt.Println("FAIL", err)
			return 2
		}
		cmd = append(cmd, extra...)
	}
	start := time.Now()
	out, code := run(bin, cmd...)
	// failure.ignore also hides a crashed test JVM with Surefire 2.x: no report, exit 0, only this line.
	if kind == "maven" && code == 0 && strings.Contains(out, "for the individual test results") {
		code = 1
	}
	cases := reports(root(), start)

	failed, nFailed := groupFailures(cases)
	skipped := 0
	for _, c := range cases {
		if c.Skipped != nil {
			skipped++
		}
	}
	skip := ""
	if skipped > 0 {
		skip = fmt.Sprintf(", %d skipped", skipped)
	}
	switch {
	case len(cases) == 0 && code == 0:
		fmt.Printf("NO TESTS ran (%s) %s\n", kind, secs(start))
		return 1
	case len(cases) == 0:
		fmt.Printf("FAIL test (%s) %s, no test reports\n", kind, secs(start))
		printLines(buildErrors(out, root()))
	case nFailed == 0 && code == 0:
		fmt.Printf("PASS %d tests%s (%s) %s\n", len(cases), skip, kind, secs(start))
		return 0
	case nFailed == 0:
		fmt.Printf("FAIL test (%s) %s, %d tests passed but the build failed\n", kind, secs(start), len(cases))
		printLines(buildErrors(out, root()))
	default:
		fmt.Printf("FAIL %d/%d tests%s (%s) %s\n", nFailed, len(cases), skip, kind, secs(start))
		printLines(capLines(failed, maxLines))
	}
	if code == 0 {
		return 1
	}
	return code
}
