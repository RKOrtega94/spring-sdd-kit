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
	opts, paths, worktree := diffArgs(args)
	paths = append(paths, excludes...)
	spec := append(append(opts, "--"), paths...)

	stat, code := git(append([]string{"diff", "--numstat"}, spec...)...)
	if code != 0 {
		fmt.Print(stat)
		return code
	}
	body, code := git(append([]string{"diff", "-U1", "--no-color", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/"}, spec...)...)
	if code != 0 {
		fmt.Print(body)
		return code
	}
	header, files := summarize(stat)
	var untracked []string
	if worktree { // new files are invisible to git diff
		untracked = untrackedFiles(paths)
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

// emptyTree is the base for a repository without commits.
const emptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// diffArgs splits git diff arguments into options (with the revisions) and paths. Without a revision
// it compares with HEAD, so staged changes count too. worktree says whether the working tree is one
// side of the diff, so untracked files belong to the change.
func diffArgs(args []string) (opts, paths []string, worktree bool) {
	revs, cached, ranged := 0, false, false
	for i, a := range args {
		if a == "--" {
			paths = append(paths, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") {
			cached = cached || a == "--cached" || a == "--staged"
		} else if _, code := git("rev-parse", "-q", "--verify", a+"^{commit}"); code == 0 {
			revs++
		} else if exists(a) {
			paths = append(paths, a)
			continue
		} else if strings.Contains(a, "..") || strings.Contains(a, "^!") {
			ranged = true
		}
		opts = append(opts, a) // anything unknown goes to git, which reports the error
	}
	if revs == 0 && !cached && !ranged {
		base := "HEAD"
		if _, code := git("rev-parse", "-q", "--verify", "HEAD"); code != 0 {
			base = emptyTree
		}
		opts = append(opts, base)
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	return opts, paths, revs < 2 && !cached && !ranged
}

func untrackedFiles(paths []string) []string {
	out, code := git(append([]string{"ls-files", "-z", "--others", "--exclude-standard", "--"}, paths...)...)
	if code != 0 {
		return nil
	}
	return strings.FieldsFunc(out, func(r rune) bool { return r == 0 })
}

// git returns stdout only, so warnings such as CRLF notices stay out of the result.
func git(args ...string) (string, int) {
	cmd := exec.Command("git", append([]string{"-c", "core.quotePath=false"}, args...)...)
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

// headerPath reads the path of a "--- a/x" or "+++ b/x" line; git ends it with a tab if it has spaces.
func headerPath(l, prefix string) string {
	return strings.TrimPrefix(strings.TrimSuffix(l[4:], "\t"), prefix)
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
			oldPath = headerPath(l, "a/")
		case header && strings.HasPrefix(l, "+++ "):
			if l[4:] == "/dev/null" {
				deleted = true
				fmt.Fprintf(&b, "## %s (deleted)\n", oldPath)
			} else {
				fmt.Fprintf(&b, "## %s\n", headerPath(l, "b/"))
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
