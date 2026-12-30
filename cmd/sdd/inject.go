package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Versions used only when the project does not configure the tool itself.
const (
	jacocoVersion       = "0.8.16"
	jacocoMaven         = "org.jacoco:jacoco-maven-plugin"
	pitestVersion       = "1.31.1"
	pitestJUnit5Version = "1.2.3"
	pitestGradleVersion = "1.19.0"
)

// jacocoInit adds JaCoCo to every Java module that lacks it. A project that applies the plugin later
// keeps its own settings, except that the XML report is always on.
const jacocoInit = `allprojects {
  plugins.withId('java') {
    if (!plugins.hasPlugin('jacoco')) {
      pluginManager.apply('jacoco')
      extensions.getByName('jacoco').toolVersion = '` + jacocoVersion + `'
    }
  }
  tasks.withType(JacocoReport).configureEach { reports.xml.required = true }
}
`

// pitInit limits PIT to the changed classes, their modules and their tests, and adds the plugin to
// those modules if missing. Without targetTests the plugin looks only for tests named like the classes.
func pitInit(classes, tests, modules []string) string {
	return `initscript {
  repositories { gradlePluginPortal(); mavenCentral() }
  dependencies { classpath 'info.solidsoft.gradle.pitest:gradle-pitest-plugin:` + pitestGradleVersion + `' }
}
def sddModules = [` + quoted(modules) + `].collect { new File(it).canonicalFile }
allprojects {
  afterEvaluate {
    def changed = sddModules.contains(projectDir.canonicalFile)
    if (changed && plugins.hasPlugin('java') && !plugins.hasPlugin('info.solidsoft.pitest')) {
      apply plugin: info.solidsoft.gradle.pitest.PitestPlugin
      extensions.getByName('pitest').pitestVersion.set('` + pitestVersion + `')
      extensions.getByName('pitest').junit5PluginVersion.set('` + pitestJUnit5Version + `')
    }
    if (plugins.hasPlugin('info.solidsoft.pitest')) {
      def p = extensions.getByName('pitest')
      p.targetClasses.set([` + quoted(classes) + `])
      p.targetTests.set([` + quoted(tests) + `])
      p.failWhenNoMutations.set(false); p.outputFormats.set(['XML']); p.timestampedReports.set(false)
      tasks.matching { it.name == 'pitest' }.configureEach { enabled = changed; outputs.upToDateWhen { false } }
    }
  }
}
`
}

// quoted renders a Groovy list body of single-quoted strings.
func quoted(items []string) string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
	}
	return strings.Join(out, ", ")
}

// initScript writes a temporary Gradle init script; the project's own files stay untouched.
func initScript(body string) (args []string, remove func(), err error) {
	f, err := os.CreateTemp("", "sdd-*.gradle")
	if err != nil {
		return nil, func() {}, err
	}
	_, err = f.WriteString(body)
	f.Close()
	return []string{"-I", f.Name()}, func() { os.Remove(f.Name()) }, err
}

// jacocoGoal is the JaCoCo Maven goal, with a version when the project does not set one.
func jacocoGoal(goal string) string {
	if pomMentions(root(), "jacoco-maven-plugin") {
		return jacocoMaven + ":" + goal
	}
	return jacocoMaven + ":" + jacocoVersion + ":" + goal
}

// pomMentions looks in the poms of the project.
// shortcut: a plugin set only by a parent pom outside the project is not seen; read the effective pom if that matters.
func pomMentions(dir, text string) bool {
	found := false
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "target", "src", ".claude":
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "pom.xml" {
			data, _ := os.ReadFile(p)
			found = bytes.Contains(data, []byte(text))
		}
		return nil
	})
	return found
}

// regressionTests returns the test files that mention a changed class or a class that uses it, plus
// the changed tests, by path. refs come from references() over main and test sources.
func regressionTests(ch map[string]*fileChange, tests []srcFile, inMain, inTests map[string][]srcFile) map[string]srcFile {
	out := map[string]srcFile{}
	add := func(name string) {
		for _, t := range inTests[name] {
			out[t.path] = t
		}
	}
	for p := range ch {
		if ext := filepath.Ext(p); !strings.Contains(p, "src/main/") || ext != ".java" && ext != ".kt" {
			continue
		}
		add(simpleName(p))
		for _, u := range inMain[simpleName(p)] {
			if u.path != p {
				add(simpleName(u.path))
			}
		}
	}
	for _, t := range tests {
		if c := ch[t.path]; c != nil && !c.deleted {
			out[t.path] = t
		}
	}
	return out
}

// changeRefs indexes who mentions the changed classes, and which tests mention any class.
func changeRefs(ch map[string]*fileChange, main, tests []srcFile) (inMain, inTests map[string][]srcFile) {
	changed, all := map[string]bool{}, map[string]bool{}
	for p := range ch {
		changed[simpleName(p)], all[simpleName(p)] = true, true
	}
	for _, f := range main {
		all[simpleName(f.path)] = true
	}
	return references(main, changed), references(tests, all)
}

var (
	packageLine = regexp.MustCompile(`(?m)^\s*package\s+([\w.]+)`)
	testMethod  = regexp.MustCompile(`@(\w*Test|TestFactory|TestTemplate|Property)\b`)
)

// testClasses returns the qualified names of the files that declare tests. Helpers are left out, and so are
// integration tests (*IT): PIT would run them many times, often against a real database.
func testClasses(files map[string]srcFile) []string {
	set := map[string]bool{}
	for _, f := range files {
		name := simpleName(f.path)
		if !testMethod.MatchString(f.text) || strings.HasSuffix(name, "IT") || strings.HasSuffix(name, "ITCase") {
			continue
		}
		if m := packageLine.FindStringSubmatch(f.text); m != nil {
			name = m[1] + "." + name
		}
		set[name] = true
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
