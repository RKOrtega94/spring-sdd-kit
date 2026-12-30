package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBootIn(t *testing.T) {
	for text, want := range map[string]string{
		"<artifactId>spring-boot-starter-parent</artifactId>\n <version>4.2.1</version>": "4.2",
		"id 'org.springframework.boot' version '4.0.0'":                                  "4.0",
		`id("org.springframework.boot") version "3.5.1"`:                                 "3.5",
		`boot = { id = "org.springframework.boot", version = "4.1.0" }`:                  "4.1",
		"classpath 'org.springframework.boot:spring-boot-gradle-plugin:4.0.2'":           "4.0",
		"spring-boot = \"4.2.0\"":                                                        "4.2",
		"springBootVersion=4.2.0":                                                        "4.2",
		"spring-boot-admin = \"3.4.0\"":                                                  "",
	} {
		if got := bootIn(text); got != want {
			t.Errorf("%q: got %q want %q", text, got, want)
		}
	}
}

func TestNewer(t *testing.T) {
	if !newer("4.10", "4.9") || !newer("5.0", "4.9") || newer("4.0", "4.0") || newer("4.0", "4.2") {
		t.Fatal("wrong version order")
	}
}

func TestReadStack(t *testing.T) {
	dir := t.TempDir()
	write := func(p, s string) {
		p = filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(s), 0o644)
	}
	write("build.gradle.kts", "plugins { id(\"org.springframework.boot\") version \"4.2.1\" }\n// implementation(\"org.springframework.boot:spring-boot-starter-webflux\")\n")
	write("gradle/libs.versions.toml", "kafka = { module = \"org.springframework.kafka:spring-kafka\" }\n")
	write("orders/build.gradle.kts", "implementation(\"org.springframework.boot:spring-boot-starter-webmvc\")\nimplementation(\"org.springframework.boot:spring-boot-starter-mail\")\ntestImplementation(\"org.springframework.boot:spring-boot-starter-security-test\")\n")
	write("buildSrc/src/main/groovy/base.gradle", "implementation 'org.springframework.boot:spring-boot-starter-data-jpa'\nimplementation 'x:my-spring-rabbit-demo:1'\n")
	write("build/x/build.gradle", "implementation 'org.springframework.boot:spring-boot-starter-batch'\n")
	s := readStack(dir)
	got := strings.Join(s.tools, ",") + "|" + strings.Join(s.boots, ",") + "|" + strings.Join(s.uses, ",") + "|" + strings.Join(s.refs, ",")
	if want := "gradle|4.2|jpa,kafka,mail,security,webmvc|config-web,data-jpa,kafka,security"; got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}
