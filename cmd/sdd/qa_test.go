package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseZeroDiffAndRanges(t *testing.T) {
	body := "diff --git a/src/main/java/a/X.java b/src/main/java/a/X.java\n--- a/src/main/java/a/X.java\n+++ b/src/main/java/a/X.java\n@@ -3 +3,2 @@\n-x\n+y\n+z\n@@ -10,2 +11,0 @@\n-gone\n-gone\n@@ -20 +20 @@ void m()\n-a\n+b\n--- a/Old.java\n+++ /dev/null\n"
	ch := parseZeroDiff(body)
	c := ch["src/main/java/a/X.java"]
	if c == nil || !c.has(3) || !c.has(4) || !c.has(20) || !c.has(11) || !c.has(12) || c.has(13) || len(ch) != 1 {
		t.Fatalf("got %+v", ch)
	}
	if got := ranges([]int{9, 3, 4, 5, 12, 13}); got != "3-5, 9, 12-13" {
		t.Fatalf("ranges %q", got)
	}
}

func TestCoverageSummary(t *testing.T) {
	report := `<?xml version="1.0"?><!DOCTYPE report PUBLIC "-//JACOCO//DTD Report 1.1//EN" "report.dtd">
<report name="x"><package name="a"><class name="a/X"/><sourcefile name="X.java">
<line nr="3" mi="0" ci="2" mb="1" cb="1"/><line nr="4" mi="3" ci="0" mb="0" cb="0"/><line nr="5" mi="2" ci="0" mb="0" cb="0"/>
<line nr="8" mi="1" ci="0" mb="0" cb="0"/></sourcefile></package></report>`
	cov := map[string]map[int]lineCov{}
	if err := parseJacoco(strings.NewReader(report), cov); err != nil {
		t.Fatal(err)
	}
	ch := map[string]*fileChange{"mod/src/main/java/a/X.java": {lines: map[int]bool{3: true, 4: true, 5: true, 6: true}}}
	covered, total, d := coverageSummary(ch, cov)
	if covered != 1 || total != 3 || len(d) != 1 || d[0] != "mod/src/main/java/a/X.java: uncovered 4-5; missed branches 3" {
		t.Fatalf("%d/%d %q", covered, total, d)
	}
}

func TestMutantSummary(t *testing.T) {
	ms := []mutation{
		{Status: "SURVIVED", SourceFile: "X.java", Class: "a.X", Method: "add", Line: 7, Description: "Replaced integer addition with subtraction"},
		{Detected: true, Status: "KILLED", SourceFile: "X.java", Class: "a.X$Inner", Method: "m", Line: 8},
		{Status: "NO_COVERAGE", SourceFile: "X.java", Class: "a.X", Method: "old", Line: 30},
		{Status: "SURVIVED", SourceFile: "Y.java", Class: "b.Y", Method: "y", Line: 7},
	}
	ch := map[string]*fileChange{"src/main/java/a/X.java": {lines: map[int]bool{7: true, 8: true}}}
	killed, open := mutantSummary(ms, ch)
	if killed != 1 || len(open) != 1 || open[0] != "src/main/java/a/X.java:7 add: Replaced integer addition with subtraction (SURVIVED)" {
		t.Fatalf("%d %q", killed, open)
	}
}

func TestKindOf(t *testing.T) {
	cases := map[string]string{
		"@RestController class A {}":                                          "controller",
		"interface R extends JpaRepository<A, Long> {}":                       "repository",
		"@Entity class E {}":                                                  "entity",
		"@Configuration class S { SecurityFilterChain f() { return null; } }": "security",
		"@Service class S {}":                                                 "service",
		"record OrderRequest(String id) {}":                                   "dto",
		"class Util {}":                                                       "other",
	}
	for src, want := range cases {
		if got := kindOf(src); got != want {
			t.Errorf("%q: got %s want %s", src, got, want)
		}
	}
}

// TestImpactOnRepo runs impact against a throwaway git repo.
func TestImpactOnRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	write := func(p, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte(s), 0o644)
	}
	write("src/main/java/a/Calc.java", "package a;\n@Service class Calc { int add(int x, int y) { return x + y; } }\n")
	write("src/main/java/a/CalcController.java", "package a;\n@RestController class CalcController { Calc calc; }\n")
	write("src/test/java/a/CalcControllerTest.java", "package a;\nclass CalcControllerTest { CalcController c; }\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "i"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	write("src/main/java/a/Calc.java", "package a;\n@Service class Calc { int add(int x, int y) { return x - y; } }\n")
	write("src/main/resources/db/migration/V2__x.sql", "alter table t add c int;\n")
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(dir)

	r, w, _ := os.Pipe()
	stdout := os.Stdout
	os.Stdout = w
	code := impact(nil)
	w.Close()
	os.Stdout = stdout
	buf := make([]byte, 4096)
	n, _ := r.Read(buf)
	got := string(buf[:n])
	for _, want := range []string{
		"changed: 1 classes, 1 without tests",
		"Calc [service] tests: - | used by: CalcController",
		"src/main/resources/db/migration/V2__x.sql [migration]",
		"regression: sdd test CalcControllerTest",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if code != 0 {
		t.Errorf("exit %d", code)
	}
}
