package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// rule flags an API that is removed or discouraged. minBoot gates rules that only apply from that
// Spring Boot version (major*100+minor, 402 is 4.2). Sources: Spring Boot 4.0 migration guide, 4.1 and 4.2 release notes, Spring Security 6/7 reference,
// Spring Data JPA and Hibernate 7 docs (see templates/skills/spring-boot-4/references/).
type rule struct {
	id, severity string // severity: E (breaks on that version) or W (works but wrong)
	minBoot      int
	files        string // comma-separated extensions the rule applies to
	re           *regexp.Regexp
	fix          string
}

const (
	extCode  = ".java,.kt,.groovy"
	extBuild = ".xml,.gradle,.kts,.toml"
	extProps = ".properties,.yml,.yaml"
)

var rules = []rule{
	// Spring Security 6+ (Boot 3+)
	{"security-adapter", "E", 300, extCode, regexp.MustCompile(`extends\s+WebSecurityConfigurerAdapter`), "removed; declare a @Bean SecurityFilterChain(HttpSecurity http)"},
	{"security-ant-matchers", "E", 300, extCode, regexp.MustCompile(`\.(antMatchers|mvcMatchers|regexMatchers)\(`), "removed; use requestMatchers(...)"},
	{"security-authorize-requests", "W", 300, extCode, regexp.MustCompile(`\.authorizeRequests\(`), "superseded; use authorizeHttpRequests(...)"},
	{"security-global-method", "W", 300, extCode, regexp.MustCompile(`@EnableGlobalMethodSecurity`), "deprecated; use @EnableMethodSecurity"},
	{"security-noop-encoder", "E", 300, extCode, regexp.MustCompile(`NoOpPasswordEncoder`), "insecure; use PasswordEncoderFactories.createDelegatingPasswordEncoder()"},
	{"jakarta-namespace", "E", 300, extCode, regexp.MustCompile(`import\s+javax\.(persistence|validation|servlet|annotation\.PostConstruct|transaction\.Transactional)`), "Boot 3+ uses jakarta.*"},
	{"jpa-eager", "W", 300, extCode, regexp.MustCompile(`FetchType\.EAGER`), "prefer LAZY plus a fetch join or @EntityGraph where needed (N+1 risk)"},
	{"field-injection", "W", 300, extCode, regexp.MustCompile(`@Autowired\s+(private|protected|public)?\s*[\w<>,\s]+\s+\w+\s*;`), "use constructor injection (final field, single constructor, no @Autowired)"},
	{"enable-webmvc", "W", 300, extCode, regexp.MustCompile(`@EnableWebMvc`), "turns off Boot's MVC auto-configuration; implement WebMvcConfigurer without it"},
	{"ddl-auto", "W", 300, extProps, regexp.MustCompile(`ddl-auto\s*[:=]\s*(update|create|create-drop)\b`), "manage the schema with Flyway or Liquibase; use validate or none"},
	// Spring Boot 4
	{"mockbean", "E", 400, extCode, regexp.MustCompile(`@(MockBean|SpyBean)\b|boot\.test\.mock\.mockito`), "removed in Boot 4; use @MockitoBean / @MockitoSpyBean (org.springframework.test.context.bean.override.mockito)"},
	{"starter-web", "W", 400, extBuild, regexp.MustCompile(`spring-boot-starter-web(['"<:]|\s*$)`), "deprecated; use spring-boot-starter-webmvc"},
	{"starter-oauth2", "W", 400, extBuild, regexp.MustCompile(`spring-boot-starter-oauth2-`), "deprecated; renamed to spring-boot-starter-security-oauth2-*"},
	{"starter-aop", "E", 400, extBuild, regexp.MustCompile(`spring-boot-starter-aop\b`), "removed; renamed to spring-boot-starter-aspectj (only if you use AspectJ annotations)"},
	{"starter-undertow", "E", 400, extBuild, regexp.MustCompile(`spring-boot-starter-undertow`), "Undertow is removed; use Tomcat, Jetty or Reactor Netty"},
	{"jpamodelgen", "W", 400, extBuild, regexp.MustCompile(`hibernate-jpamodelgen`), "use org.hibernate.orm:hibernate-processor"},
	{"spring-nullable", "W", 400, extCode, regexp.MustCompile(`org\.springframework\.lang\.(Nullable|NonNull)`), "use org.jspecify.annotations.Nullable / NonNull"},
	{"jackson-component", "E", 400, extCode, regexp.MustCompile(`@Json(Component|Mixin)\b`), "use @JacksonComponent / @JacksonMixin (Jackson 3)"},
	{"jackson2-import", "W", 400, extCode, regexp.MustCompile(`import\s+com\.fasterxml\.jackson\.databind`), "Boot 4 prefers Jackson 3 (tools.jackson.*); Jackson 2 needs spring-boot-jackson2"},
	{"jackson-props", "E", 400, extProps, regexp.MustCompile(`spring\.jackson\.(read|write)\.`), "moved to spring.jackson.json.read.* / spring.jackson.json.write.*"},
	{"entityscan-package", "E", 400, extCode, regexp.MustCompile(`boot\.autoconfigure\.domain\.EntityScan`), "import org.springframework.boot.persistence.autoconfigure.EntityScan"},
	{"webmvctest-package", "E", 400, extCode, regexp.MustCompile(`boot\.test\.autoconfigure\.web\.servlet\.`), "moved to org.springframework.boot.webmvc.test.autoconfigure"},
	{"datajpatest-package", "E", 400, extCode, regexp.MustCompile(`boot\.test\.autoconfigure\.orm\.jpa\.`), "moved to org.springframework.boot.data.jpa.test.autoconfigure"},
	{"testresttemplate", "W", 400, extCode, regexp.MustCompile(`boot\.test\.web\.client\.TestRestTemplate`), "prefer RestTestClient (@AutoConfigureRestTestClient); TestRestTemplate moved to org.springframework.boot.resttestclient"},
	{"prop-dao-translation", "E", 400, extProps, regexp.MustCompile(`spring\.dao\.exceptiontranslation`), "renamed to spring.persistence.exceptiontranslation.enabled"},
	{"prop-tracing", "E", 400, extProps, regexp.MustCompile(`management\.tracing\.enabled`), "renamed to management.tracing.export.enabled"},
	{"prop-session-redis", "E", 400, extProps, regexp.MustCompile(`spring\.session\.redis\.`), "renamed to spring.session.data.redis.*"},
	// Spring Boot 4.2
	{"starter-amqp", "W", 402, extBuild, regexp.MustCompile(`spring-boot-starter-amqp(-test)?(['"<:]|\s*$)`), "now generic AMQP 1.0; for RabbitMQ over AMQP 0.9 (@RabbitListener, spring.rabbitmq.*) use spring-boot-starter-rabbitmq"},
	{"amqp-package", "E", 402, extCode, regexp.MustCompile(`springframework\.boot\.amqp\.[\w.]*Rabbit`), "moved to org.springframework.boot.rabbitmq"},
	{"starter-pulsar", "W", 402, extBuild, regexp.MustCompile(`spring-boot-starter-pulsar`), "deprecated; use the starter of Apache Pulsar support for Spring"},
	{"env-post-processor", "E", 402, extCode, regexp.MustCompile(`boot\.env\.EnvironmentPostProcessor`), "moved to org.springframework.boot.EnvironmentPostProcessor"},
	{"resttemplate", "W", 402, extCode, regexp.MustCompile(`\bRestTemplate(Builder|Customizer)?\b|resttestclient\.TestRestTemplate`), "deprecated for removal; use RestClient (RestTestClient in tests)"},
	{"prop-forward-headers", "W", 402, extProps, regexp.MustCompile(`server\.forward-headers-strategy`), "deprecated; use server.request.header.forwarded.strategy (native is now web-server); setting both fails startup"},
	{"prop-tomcat-servlet", "W", 402, extProps, regexp.MustCompile(`server\.tomcat\.(additional-tld-skip-patterns|redirect-context-root|use-relative-redirects)`), "deprecated; moved to server.tomcat.servlet.*"},
	{"prop-pathmatch", "W", 402, extProps, regexp.MustCompile(`spring\.mvc\.pathmatch\.matching-strategy`), "deprecated without replacement; delete it"},
	{"prop-log-rotation", "E", 402, extProps, regexp.MustCompile(`logging\.(file\.(clean-history-on-start|max-history|max-size|total-size-cap)|pattern\.rolling-file-name)`), "removed; use logging.logback.rollingpolicy.*"},
	{"prop-ignored-meters", "E", 402, extProps, regexp.MustCompile(`management\.metrics\.observations\.ignored-meters`), "removed; LongTaskTimer is off by default (include-active-long-task-timer turns it on)"},
}

// bootVersion captures major.minor.
var bootVersion = []*regexp.Regexp{
	regexp.MustCompile(`<artifactId>spring-boot-(?:starter-parent|dependencies)</artifactId>\s*<version>(\d+\.\d+)`),
	regexp.MustCompile(`spring-boot-(?:dependencies|gradle-plugin):(\d+\.\d+)`),
	regexp.MustCompile(`<spring-boot\.version>(\d+\.\d+)`),
	regexp.MustCompile(`org\.springframework\.boot['"]\)?\s*,?\s*version\s*=?\s*['"](\d+\.\d+)`),
	regexp.MustCompile(`(?mi)^\s*spring[-_.]?boot(?:[-_.]?version)?\s*=\s*['"]?(\d+\.\d+)`),
}

// bootIn returns the Spring Boot version (major.minor) a build file declares, or "".
func bootIn(text string) string {
	for _, re := range bootVersion {
		if m := re.FindStringSubmatch(text); m != nil {
			return m[1]
		}
	}
	return ""
}

// detectBoot returns the Spring Boot version (major*100+minor) from the build files in dir, or 0 if unknown.
func detectBoot(dir string) int {
	for _, f := range []string{"pom.xml", "build.gradle", "build.gradle.kts", "gradle/libs.versions.toml", "gradle.properties"} {
		data, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			continue
		}
		if v := bootIn(stripComments(filepath.Ext(f), string(data))); v != "" {
			var major, minor int
			fmt.Sscanf(v, "%d.%d", &major, &minor)
			return major*100 + minor
		}
	}
	return 0
}

func hasExt(list, ext string) bool { return ext != "" && strings.Contains(","+list+",", ","+ext+",") }

type finding struct {
	path, sev, id, fix string
	line               int
}

var (
	// Strings are matched too, so that "http://x" is not taken for a comment.
	codeComment = regexp.MustCompile(`(?s)""".*?"""|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|//[^\n]*|/\*.*?\*/`)
	xmlComment  = regexp.MustCompile(`(?s)<!--.*?-->`)
	yamlKey     = regexp.MustCompile(`^(\s*)["']?([\w.\-\[\]]+)["']?\s*:(?:\s|$)`)
)

// stripComments blanks comments and keeps the line numbers.
func stripComments(ext, text string) string {
	blank := func(m string) string { return strings.Repeat("\n", strings.Count(m, "\n")) }
	switch ext {
	case ".java", ".kt", ".groovy", ".gradle", ".kts":
		return codeComment.ReplaceAllStringFunc(text, func(m string) string {
			if m[0] == '/' {
				return blank(m)
			}
			return m
		})
	case ".xml":
		return xmlComment.ReplaceAllStringFunc(text, blank)
	}
	lines := strings.Split(text, "\n") // properties, YAML, TOML
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

// flattenYAML writes each key with its parents ("spring.jackson.read.x: true"), one output line per
// input line, so the property rules also match nested YAML.
func flattenYAML(text string) string {
	type level struct {
		indent int
		key    string
	}
	var stack []level
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "---") {
			stack = nil
			continue
		}
		m := yamlKey.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		for len(stack) > 0 && stack[len(stack)-1].indent >= len(m[1]) {
			stack = stack[:len(stack)-1]
		}
		prefix := ""
		for _, s := range stack {
			prefix += s.key + "."
		}
		stack = append(stack, level{len(m[1]), m[2]})
		lines[i] = prefix + strings.TrimSpace(l)
	}
	return strings.Join(lines, "\n")
}

// scan applies the rules for boot to the file contents. With boot 0 (unknown) all rules apply, but
// those of Boot 4 only warn: the API may be valid in this project.
func scan(path, text string, boot int) []finding {
	ext := filepath.Ext(path)
	text = stripComments(ext, text)
	if ext == ".yml" || ext == ".yaml" {
		text = flattenYAML(text)
	}
	var out []finding
	prev := ""
	for i, l := range strings.Split(text, "\n") {
		line := l
		if strings.TrimSpace(prev) == "@Autowired" { // annotation on its own line, field below
			line = "@Autowired " + l
		}
		prev = l
		for _, r := range rules {
			if (boot != 0 && boot < r.minBoot) || !hasExt(r.files, ext) || !r.re.MatchString(line) ||
				((r.id == "field-injection" || r.id == "enable-webmvc") && strings.Contains(path, "src/test/")) || // idiomatic in tests
				(r.id == "jackson-props" && boot > 400) { // valid again since 4.1, for features common to all formats
				continue
			}
			sev := r.severity
			if boot == 0 && r.minBoot >= 400 {
				sev = "W"
			}
			out = append(out, finding{path, sev, r.id, r.fix, i + 1})
		}
	}
	return out
}

func check() int {
	root := root()
	boot := detectBoot(root)
	var found []finding
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "target", "build", "node_modules", ".gradle", ".idea", "out", ".claude", ".spring-sdd-kit":
				return filepath.SkipDir
			}
			return nil
		}
		if !hasExt(extCode+","+extBuild+","+extProps, filepath.Ext(p)) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		found = append(found, scan(filepath.ToSlash(rel), string(data), boot)...)
		return nil
	})
	version := "Spring Boot version unknown, all rules applied"
	if boot != 0 {
		version = fmt.Sprintf("Spring Boot %d.%d", boot/100, boot%100)
	}
	errs := 0
	var lines []string
	shown, files := map[string]int{}, map[string]map[string]bool{}
	for _, f := range found {
		if f.sev == "E" {
			errs++
		}
		if files[f.id] == nil {
			files[f.id] = map[string]bool{}
		}
		files[f.id][f.path] = true
		if shown[f.id]++; shown[f.id] <= 3 { // the fix is the same for every hit: 3 examples are enough
			lines = append(lines, fmt.Sprintf("%s:%d %s %s: %s", f.path, f.line, f.sev, f.id, f.fix))
		}
	}
	for id, n := range shown {
		if n > 3 {
			lines = append(lines, fmt.Sprintf("  +%d more %s in %d files", n-3, id, len(files[id])))
		}
	}
	if len(found) == 0 {
		fmt.Printf("OK check (%s)\n", version)
		return 0
	}
	fmt.Printf("%s check: %d errors, %d warnings (%s)\n", map[bool]string{true: "FAIL", false: "WARN"}[errs > 0], errs, len(found)-errs, version)
	printLines(capLines(lines, 60))
	if errs > 0 {
		return 1
	}
	return 0
}
