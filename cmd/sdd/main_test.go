package main

import (
	"runtime"
	"strings"
	"testing"
)

func TestBuildErrorsMaven(t *testing.T) {
	out := `[ERROR] COMPILATION ERROR :
[ERROR] /C:/proj/src/main/java/a/Foo.java:[12,5] cannot find symbol
[ERROR]   symbol:   class Bar
[ERROR]   location: class a.Foo
[ERROR] Failed to execute goal ... Compilation failure
[ERROR] /C:/proj/src/main/java/a/Foo.java:[12,5] cannot find symbol
[ERROR]   symbol:   class Bar
[ERROR] -> [Help 1]`
	root := "/proj" // Linux/macOS: Maven prints the plain absolute path
	if runtime.GOOS == "windows" {
		root = `C:\proj` // Windows: Maven prints /C:/proj/...
	} else {
		out = strings.ReplaceAll(out, "/C:/proj/", "/proj/")
	}
	got := strings.Join(buildErrors(out, root), "\n")
	want := "src/main/java/a/Foo.java:[12,5] cannot find symbol\n  symbol:   class Bar\n  location: class a.Foo"
	if got != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestBuildErrorsGradleAndFallback(t *testing.T) {
	out := "/home/p/src/main/java/a/Foo.java:3: error: ';' expected\n    int x = 1\n             ^\n1 error\n\nFAILURE: Build failed"
	if got := buildErrors(out, "/home/p"); len(got) != 1 || got[0] != "src/main/java/a/Foo.java:3: error: ';' expected" {
		t.Fatalf("got %q", got)
	}
	if got := buildErrors("boom\n[ERROR] -> [Help 1]\n", "/x"); len(got) != 1 || got[0] != "boom" {
		t.Fatalf("fallback got %q", got)
	}
}

func TestDescribeTrimsFrameworkFrames(t *testing.T) {
	c := testCase{Name: "adds()", Class: "a.CalcTest"}
	f := &failure{Type: "org.opentest4j.AssertionFailedError", Message: "expected: <3> but was: <4>",
		Body: "org.opentest4j.AssertionFailedError: x\n\tat org.junit.jupiter.api.AssertionUtils.fail(AssertionUtils.java:1)\n\tat a.CalcTest.adds(CalcTest.java:9)\n\tat java.base/jdk.internal.X.y(X.java:1)"}
	got := strings.Join(describe(c, f), "\n")
	want := "CalcTest#adds: AssertionFailedError: expected: <3> but was: <4>\n  at a.CalcTest.adds(CalcTest.java:9)"
	if got != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestCompactDiff(t *testing.T) {
	body := `diff --git a/V1.sql b/V1.sql
index 1..2 100644
--- a/V1.sql
+++ b/V1.sql
@@ -1,3 +1,3 @@ header
 keep
--- old comment
+-- new comment
diff --git a/Gone.java b/Gone.java
deleted file mode 100644
--- a/Gone.java
+++ /dev/null
@@ -1,2 +0,0 @@
-class Gone {}
-
`
	want := "## V1.sql\n@@ +1 header\n keep\n--- old comment\n+-- new comment\n## Gone.java (deleted)\n"
	if got := compactDiff(body); got != want {
		t.Fatalf("got:\n%q", got)
	}
}

func TestBuildErrorsJavacExcerpt(t *testing.T) {
	out := "/p/src/A.java:2: error: cannot find symbol\nint y = z;\n        ^\n  symbol:   variable z\n  location: class A\r\n1 error\r\n\r\n* What went wrong:\r\n  /p/src/A.java:2: error: cannot find symbol\r\n  int y = z;\n          ^\n    symbol:   variable z\n"
	got := strings.Join(buildErrors(out, "/p"), "\n")
	want := "src/A.java:2: error: cannot find symbol\n  symbol:   variable z\n  location: class A"
	if got != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestCheckScan(t *testing.T) {
	java := "import org.springframework.boot.test.mock.mockito.MockBean;\nclass T {\n  @MockBean Foo foo;\n  @Autowired\n  private Bar bar;\n  @Autowired\n  public T(Baz b) {}\n}\n"
	ids := func(fs []finding) string {
		var s []string
		for _, f := range fs {
			s = append(s, f.id)
		}
		return strings.Join(s, ",")
	}
	if got := ids(scan("T.java", java, 4)); got != "mockbean,mockbean,field-injection" {
		t.Fatalf("boot4 got %s", got)
	}
	if got := ids(scan("T.java", java, 3)); got != "field-injection" {
		t.Fatalf("boot3 must skip Boot-4 rules, got %s", got)
	}
	if got := ids(scan("app.ts", "spring-boot-starter-web'", 4)); got != "" {
		t.Fatalf(".ts must not match .kts rules, got %s", got)
	}
	if got := ids(scan("pom.xml", "<artifactId>spring-boot-starter-web</artifactId>\n<artifactId>spring-boot-starter-webmvc</artifactId>", 4)); got != "starter-web" {
		t.Fatalf("pom got %s", got)
	}
}

func TestGroupFailures(t *testing.T) {
	docker := &failure{Type: "java.lang.IllegalStateException", Message: "no Docker", Body: "x\n\tat org.testcontainers.X.y(X.java:1)"}
	cases := []testCase{
		{Name: "a", Class: "p.AIT", Error: docker},
		{Name: "b", Class: "p.BIT", Error: docker},
		{Name: "ok", Class: "p.C"},
		{Name: "c", Class: "p.D", Failure: &failure{Type: "AssertionError", Message: "expected 1"}},
	}
	lines, n := groupFailures(cases)
	got := strings.Join(lines, "\n")
	want := "AIT#a: IllegalStateException: no Docker\n  same failure in 1 more: BIT#b\nD#c: AssertionError: expected 1"
	if n != 3 || got != want {
		t.Fatalf("n=%d\n%s", n, got)
	}
}
