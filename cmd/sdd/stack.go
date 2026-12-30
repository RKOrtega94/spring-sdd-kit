package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// techs maps build-file artifacts (whole names, without a "-test" suffix) to a technology and the file
// of the spring-boot-4 skill with its rules; ref "" needs no rules. A ref whose file is not installed
// is reported as missing, so the skill can grow without a new sdd.
var techs = []struct {
	name, ref string
	re        *regexp.Regexp
}{
	{"webmvc", "config-web", regexp.MustCompile(`^spring-boot-starter-web(mvc)?$`)},
	{"webflux", "webflux", regexp.MustCompile(`^spring-boot-starter-webflux$`)},
	{"http-client", "http-clients", regexp.MustCompile(`^spring-boot-starter-(restclient|webclient)$|^spring-cloud-starter-openfeign$`)},
	{"graphql", "graphql", regexp.MustCompile(`^spring-boot-starter-graphql$`)},
	{"grpc", "grpc", regexp.MustCompile(`^spring-boot-starter-grpc-(client|server)$|^spring-grpc-.*starter$`)},
	{"websocket", "websocket", regexp.MustCompile(`^spring-boot-starter-websocket$`)},
	{"jpa", "data-jpa", regexp.MustCompile(`^spring-boot-starter-data-jpa$`)},
	{"jdbc", "data-jpa", regexp.MustCompile(`^spring-boot-starter-(data-)?jdbc$`)},
	{"r2dbc", "r2dbc", regexp.MustCompile(`^spring-boot-starter-(data-)?r2dbc$`)},
	{"mongodb", "mongodb", regexp.MustCompile(`^spring-boot-starter-(data-)?mongodb(-reactive)?$`)},
	{"redis", "redis", regexp.MustCompile(`^spring-boot-starter-(data-redis(-reactive)?|session-data-redis)$`)},
	{"cache", "cache", regexp.MustCompile(`^spring-boot-starter-cache$`)},
	{"flyway", "data-jpa", regexp.MustCompile(`^spring-boot-starter-flyway$|^flyway-core$`)},
	{"liquibase", "data-jpa", regexp.MustCompile(`^spring-boot-starter-liquibase$|^liquibase-core$`)},
	{"security", "security", regexp.MustCompile(`^spring-boot-starter-(security|oauth2)(-.+)?$`)},
	{"kafka", "kafka", regexp.MustCompile(`^spring-boot-starter-kafka$|^spring-kafka$|^spring-cloud-(starter-stream|stream-binder)-kafka(-streams)?$`)},
	{"rabbitmq", "rabbitmq", regexp.MustCompile(`^spring-boot-starter-(amqp|rabbitmq|amqp-rabbitmq)$|^spring-rabbit(-stream)?$|^spring-cloud-(starter-stream|stream-binder)-rabbit$`)},
	{"batch", "batch", regexp.MustCompile(`^spring-boot-starter-batch(-.+)?$`)},
	{"modulith", "modulith", regexp.MustCompile(`^spring-modulith-.+$`)},
	{"cloud", "cloud", regexp.MustCompile(`^spring-cloud-.+$`)},
	{"ai", "ai", regexp.MustCompile(`^spring-ai-.+$`)},
	{"actuator", "security", regexp.MustCompile(`^spring-boot-starter-actuator$`)},
	{"observability", "observability", regexp.MustCompile(`^spring-boot-starter-(opentelemetry|micrometer-metrics|zipkin)$|^micrometer-(registry|tracing)-.+$`)},
	{"native", "native", regexp.MustCompile(`^org\.graalvm\.buildtools\.native$|^native-maven-plugin$`)},
	{"testcontainers", "testing", regexp.MustCompile(`^spring-boot-testcontainers$|^testcontainers(-.+)?$`)},
	{"archunit", "", regexp.MustCompile(`^archunit(-.+)?$`)},
}

var (
	artifact = regexp.MustCompile(`[\w.\-]+`)
	verified = regexp.MustCompile(`(?m)^Verified against: Spring Boot (\d+\.\d+)`)
	// Starters every project has or that carry no design decision.
	plainStarter = map[string]bool{"parent": true, "test": true, "classic": true, "test-classic": true}
)

const skillRefs = ".claude/skills/spring-boot-4/references"

type stackInfo struct {
	tools, boots, uses, refs []string
}

// readStack reads the build files under dir as text: it runs no build, so dependencies that only come
// in transitively or from a parent outside the repository are not seen.
func readStack(dir string) stackInfo {
	tools, boots, found, refs := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		n := d.Name()
		if d.IsDir() {
			switch n {
			case ".git", "target", "build", "node_modules", ".gradle", ".idea", "out", ".claude", ".spring-sdd-kit", "resources":
				if p != dir {
					return filepath.SkipDir
				}
			}
			return nil
		}
		gradle := strings.HasSuffix(n, ".gradle") || strings.HasSuffix(n, ".gradle.kts")
		if n != "pom.xml" && n != "gradle.properties" && !gradle && !strings.HasSuffix(n, ".versions.toml") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		if n == "pom.xml" {
			tools["maven"] = true
		} else if gradle {
			tools["gradle"] = true
		}
		text := stripComments(filepath.Ext(n), string(data))
		if v := bootIn(text); v != "" {
			boots[v] = true
		}
		for _, a := range artifact.FindAllString(text, -1) {
			a = strings.TrimSuffix(a, "-test")
			known := false
			for _, t := range techs {
				if t.re.MatchString(a) {
					found[t.name], known = true, true
					if t.ref != "" {
						refs[t.ref] = true
					}
				}
			}
			if s := strings.TrimPrefix(a, "spring-boot-starter-"); !known && s != a && !plainStarter[s] {
				found[s] = true
			}
		}
		return nil
	})
	return stackInfo{sorted(tools), sorted(boots), sorted(found), sorted(refs)}
}

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// refsDir finds the installed skill from dir upwards, so it also works inside a module or service.
func refsDir(dir string) string {
	for {
		if p := filepath.Join(dir, filepath.FromSlash(skillRefs)); exists(p) {
			return p
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}

// newer compares two major.minor versions.
func newer(a, b string) bool {
	var a1, a2, b1, b2 int
	fmt.Sscanf(a, "%d.%d", &a1, &a2)
	fmt.Sscanf(b, "%d.%d", &b1, &b2)
	return a1 > b1 || a1 == b1 && a2 > b2
}

func stack() int {
	s := readStack(root())
	if len(s.tools) == 0 {
		fmt.Println("FAIL no pom.xml or Gradle build file under the current directory")
		return 2
	}
	boot := "Spring Boot version not found"
	if len(s.boots) > 0 {
		boot = "Spring Boot " + strings.Join(s.boots, ", ")
	}
	uses := "no known Spring dependency"
	if len(s.uses) > 0 {
		uses = strings.Join(s.uses, ", ")
	}
	fmt.Printf("stack: %s | %s\nuses: %s\n", boot, strings.Join(s.tools, "+"), uses)
	if len(s.boots) > 1 {
		fmt.Println("rules: several Spring Boot versions; run sdd stack inside each service")
		return 0
	}
	if len(s.boots) == 1 {
		if major, _ := strconv.Atoi(strings.SplitN(s.boots[0], ".", 2)[0]); major != 4 {
			fmt.Println("rules: none, the spring-boot-4 skill does not apply to this version; use its official docs")
			return 0
		}
	} else if len(s.uses) == 0 {
		return 0
	}
	dir := refsDir(root())
	if dir == "" {
		fmt.Println("rules: the spring-boot-4 skill is not installed here")
		return 0
	}
	var read, missing []string
	refs := map[string]bool{"config-web": true, "testing": true} // configuration and tests concern every Boot project
	for _, r := range s.refs {
		refs[r] = true
	}
	for _, r := range sorted(refs) {
		if exists(filepath.Join(dir, r+".md")) {
			read = append(read, r+".md")
		} else {
			missing = append(missing, r)
		}
	}
	rel, err := filepath.Rel(root(), dir)
	if err != nil {
		rel = dir
	}
	if skill, err := os.ReadFile(filepath.Join(dir, "..", "SKILL.md")); err == nil && len(s.boots) == 1 {
		if m := verified.FindSubmatch(skill); m != nil && newer(s.boots[0], string(m[1])) {
			fmt.Printf("rules verified against Spring Boot %s, the project is ahead: check the release notes since then\n", m[1])
		}
	}
	if len(s.boots) == 0 {
		fmt.Println("check that this is Spring Boot 4 before applying the rules")
	}
	fmt.Printf("rules (read those your task touches) in %s: %s\n", filepath.ToSlash(rel), strings.Join(read, ", "))
	if len(missing) > 0 {
		fmt.Printf("no rules yet, use the official docs: %s\n", strings.Join(missing, ", "))
	}
	return 0
}
