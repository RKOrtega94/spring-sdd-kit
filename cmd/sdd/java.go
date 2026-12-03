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
	// Tool boilerplate that never helps diagnose anything.
	noise = regexp.MustCompile(`\[Help \d\]|full stack trace|re-run Maven|Re-run Maven|Run with --|Get more help|For more information|https?://|^\s*\[ERROR\]\s*$|^\s*$`)
)

// buildErrors keeps compiler diagnostics (deduplicated, project-relative); if none are recognised
// it falls back to the tail of the output without boilerplate.
func buildErrors(out, root string) []string {
	out = relPaths(out, root)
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
			case ".git", "node_modules", ".gradle", ".idea", "src":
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
var frameworkFrame = regexp.MustCompile(`^at (java|javax|jdk|sun|com\.sun|jakarta|kotlin|kotlinx|junit|org\.junit|org\.opentest4j|org\.assertj|org\.hamcrest|org\.mockito|net\.bytebuddy|org\.springframework|org\.apache\.maven|org\.gradle|worker\.org\.gradle|reactor|io\.netty)\.`)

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

func test(args []string) int {
	kind, bin, err := detect()
	if err != nil {
		fmt.Println("FAIL", err)
		return 2
	}
	filter := ""
	if len(args) > 0 {
		filter = args[0]
	}
	// cleanTest: an up-to-date test task writes no fresh reports, so it would read as "no tests".
	cmd := []string{"-q", "--console=plain", "cleanTest", "test"}
	if kind == "maven" {
		cmd = []string{"-B", "-q", "test"}
		if filter != "" {
			cmd = append(cmd, "-Dtest="+filter, "-Dsurefire.failIfNoSpecifiedTests=false")
		}
	} else if filter != "" {
		for _, f := range strings.Split(filter, ",") { // Maven takes the comma list as is
			cmd = append(cmd, "--tests", strings.ReplaceAll(strings.TrimSpace(f), "#", "."))
		}
	}
	start := time.Now()
	out, code := run(bin, cmd...)
	cases := reports(root(), start)

	var failed []string
	skipped := 0
	for _, c := range cases {
		switch {
		case c.Failure != nil:
			failed = append(failed, describe(c, c.Failure)...)
		case c.Error != nil:
			failed = append(failed, describe(c, c.Error)...)
		case c.Skipped != nil:
			skipped++
		}
	}
	nFailed := 0
	for _, c := range cases {
		if c.Failure != nil || c.Error != nil {
			nFailed++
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
