// Command sdd runs noisy build tools and prints only what an agent needs,
// to keep token use low. Stdlib only.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const usage = `usage: sdd <command> [args]
  build                   compile main and test sources (Maven or Gradle)
  test [--coverage] [A[#m],B,...]  run tests (comma-separated filters); print a pass count or only the
                          failures; --coverage records JaCoCo data for sdd coverage
  diff [git diff args]    compact diff without lockfiles or build output
  stack                   Spring Boot version, technologies in the build files and the rules to read
  similar <Name|file>...  existing classes and methods with similar names, to reuse before writing
  check                   flag removed or discouraged Spring/Java APIs for the detected Boot version
  impact [git diff args]  changed classes, their tests and users, regression test command
  coverage [git diff args]  changed lines not covered by the last sdd test --coverage
  mutants [git diff args] PIT mutants on the changed lines that tests do not kill
  proto [buf input]       buf lint and breaking changes against the default branch`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var code int
	switch os.Args[1] {
	case "help", "-h", "--help":
		fmt.Println(usage)
	case "build":
		code = build()
	case "test":
		code = test(os.Args[2:])
	case "diff":
		code = diff(os.Args[2:])
	case "stack":
		code = stack()
	case "similar":
		code = similar(os.Args[2:])
	case "check":
		code = check()
	case "impact":
		code = impact(os.Args[2:])
	case "coverage":
		code = coverage(os.Args[2:])
	case "mutants":
		code = mutants(os.Args[2:])
	case "proto":
		code = proto(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, usage)
		code = 2
	}
	os.Exit(code)
}

// detect picks the build tool from the current directory, preferring the wrapper.
func detect() (kind, bin string, err error) {
	pick := func(unix, win, global string) string {
		w := unix
		if runtime.GOOS == "windows" {
			w = win
		}
		if exists(w) {
			abs, _ := filepath.Abs(w)
			return abs
		}
		return global
	}
	switch {
	case exists("pom.xml"):
		return "maven", pick("mvnw", "mvnw.cmd", "mvn"), nil
	case exists("build.gradle"), exists("build.gradle.kts"), exists("settings.gradle"), exists("settings.gradle.kts"):
		return "gradle", pick("gradlew", "gradlew.bat", "gradle"), nil
	}
	return "", "", errors.New("no pom.xml or build.gradle in the current directory")
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// run executes bin and returns combined output and exit code (127 if it could not start).
func run(bin string, args ...string) (string, int) {
	out, err := exec.Command(bin, args...).CombinedOutput()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return string(out), ee.ExitCode()
		}
		return err.Error(), 127
	}
	return string(out), 0
}

func secs(start time.Time) string { return fmt.Sprintf("%.1fs", time.Since(start).Seconds()) }

func root() string { wd, _ := os.Getwd(); return wd }

// relPaths strips the project root from tool output in the forms Maven, Gradle and Kotlin print it.
func relPaths(s, root string) string {
	slash := filepath.ToSlash(root)
	for _, p := range []string{"file:///" + slash, "/" + slash, slash, root} {
		s = strings.ReplaceAll(s, p+"/", "")
		s = strings.ReplaceAll(s, p+`\`, "")
	}
	return s
}

func build() int {
	kind, bin, err := detect()
	if err != nil {
		fmt.Println("FAIL", err)
		return 2
	}
	args := []string{"-q", "--console=plain", "classes", "testClasses"}
	if kind == "maven" {
		args = []string{"-B", "-q", "test-compile"}
	}
	start := time.Now()
	out, code := run(bin, args...)
	if code == 0 {
		fmt.Printf("OK build (%s) %s\n", kind, secs(start))
		return 0
	}
	fmt.Printf("FAIL build (%s) %s\n", kind, secs(start))
	printLines(buildErrors(out, root()))
	return code
}

func printLines(lines []string) {
	for _, l := range lines {
		fmt.Println(l)
	}
}
