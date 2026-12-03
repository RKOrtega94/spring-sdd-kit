package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Paths a reviewer never needs: build output, tool caches, generated code, lockfiles, minified assets.
var excludes = []string{
	":(exclude,glob)**/target/**", ":(exclude,glob)**/.gradle/**", ":(exclude,glob)**/.idea/**", ":(exclude,glob)**/build/**", ":(exclude,glob)**/generated/**",
	":(exclude,glob)**/*.lock", ":(exclude,glob)**/*.lockfile", ":(exclude,glob)**/package-lock.json",
	":(exclude,glob)**/pnpm-lock.yaml", ":(exclude,glob)**/*.min.js", ":(exclude,glob)**/*.min.css",
}

func diff(args []string) int {
	spec := append([]string{}, args...)
	hasSep := false
	for _, a := range args {
		if a == "--" {
			hasSep = true
		}
	}
	if !hasSep {
		spec = append(spec, "--", ".")
	}
	spec = append(spec, excludes...)

	stat, code := git(append([]string{"diff", "--numstat"}, spec...)...)
	if code != 0 {
		fmt.Print(stat)
		return code
	}
	body, code := git(append([]string{"diff", "-U1", "--no-color", "--no-ext-diff"}, spec...)...)
	if code != 0 {
		fmt.Print(body)
		return code
	}
	header, files := summarize(stat)
	var untracked []string
	if len(args) == 0 { // working tree: new files are invisible to git diff
		out, _ := git(append([]string{"ls-files", "--others", "--exclude-standard", "--", "."}, excludes...)...)
		untracked = strings.Fields(out)
	}
	if len(files) == 0 && len(untracked) == 0 {
		fmt.Println("no changes")
		return 0
	}
	fmt.Println(header)
	printLines(files)
	if len(untracked) > 0 {
		fmt.Println("untracked (not in the diff; read them directly):")
		for _, u := range untracked {
			fmt.Println("?? " + u)
		}
	}
	fmt.Print(compactDiff(body))
	return 0
}

// git returns stdout only, so warnings such as CRLF notices stay out of the result.
func git(args ...string) (string, int) {
	cmd := exec.Command("git", args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return stderr.String(), ee.ExitCode()
		}
		return err.Error(), 127
	}
	return string(out), 0
}

// summarize turns --numstat into "N files +A -D" plus one "+a -d path" line per file.
func summarize(numstat string) (string, []string) {
	var files []string
	add, del := 0, 0
	for _, l := range strings.Split(strings.TrimSpace(numstat), "\n") {
		f := strings.SplitN(l, "\t", 3)
		if len(f) != 3 {
			continue
		}
		var a, d int
		fmt.Sscan(f[0], &a)
		fmt.Sscan(f[1], &d)
		add, del = add+a, del+d
		if f[0] == "-" {
			files = append(files, "bin "+f[2])
		} else {
			files = append(files, fmt.Sprintf("+%s -%s %s", f[0], f[1], f[2]))
		}
	}
	return fmt.Sprintf("%d files +%d -%d", len(files), add, del), files
}

// compactDiff keeps hunks but drops git headers and the bodies of deleted files.
func compactDiff(body string) string {
	var b strings.Builder
	oldPath, deleted, header := "", false, false
	for _, l := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			deleted, header = false, true
		case header && strings.HasPrefix(l, "--- "):
			oldPath = strings.TrimPrefix(l[4:], "a/")
		case header && strings.HasPrefix(l, "+++ "):
			if l[4:] == "/dev/null" {
				deleted = true
				fmt.Fprintf(&b, "## %s (deleted)\n", oldPath)
			} else {
				fmt.Fprintf(&b, "## %s\n", strings.TrimPrefix(l[4:], "b/"))
			}
		case deleted, header && !strings.HasPrefix(l, "@@ "), strings.HasPrefix(l, `\ No newline`):
			// git metadata (index, modes, renames, "Binary files") or a deleted file's body
		case strings.HasPrefix(l, "@@ "):
			header = false
			// "@@ -12,7 +12,9 @@ void foo()" -> "@@ +12 void foo()": new-side line is what the reviewer cites.
			p := strings.Fields(l)
			ctx := ""
			if i := strings.Index(l[2:], "@@"); i >= 0 {
				ctx = strings.TrimSpace(l[2+i+2:])
			}
			start := strings.SplitN(strings.TrimPrefix(p[2], "+"), ",", 2)[0]
			fmt.Fprintln(&b, strings.TrimSpace("@@ +"+start+" "+ctx))
		case l == "":
		default:
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}
