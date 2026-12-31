// Command db-mcp is an MCP server (stdio) that lets an agent read a PostgreSQL schema, draw it, run
// read-only queries and try Flyway migrations on a disposable copy. It has its own module so that sdd
// stays stdlib-only.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var version = "dev" // set by the release build

type config struct {
	dsn     string
	testDSN string // server where disposable databases are created; empty means a Docker container
	access  string // read, test or migrate
}

func loadConfig(envFile string) (config, error) {
	if envFile != "" {
		if err := loadEnvFile(envFile); err != nil {
			return config{}, err
		}
	}
	c := config{dsn: os.Getenv("DB_DSN"), testDSN: os.Getenv("DB_TEST_DSN"), access: os.Getenv("DB_ACCESS")}
	if c.access == "" {
		c.access = "read"
	}
	if c.dsn == "" {
		return c, errors.New("DB_DSN is not set")
	}
	switch c.access {
	case "read", "test", "migrate":
		return c, nil
	}
	return c, fmt.Errorf("DB_ACCESS=%q: use read, test or migrate", c.access)
}

// loadEnvFile sets the KEY=VALUE lines of path; variables already in the environment win.
func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimPrefix(strings.TrimSpace(sc.Text()), "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if len(v) > 1 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
	}
	return sc.Err()
}

type noArgs struct{}

type schemaArgs struct {
	Schema string   `json:"schema,omitempty" jsonschema:"only this schema; default: all"`
	Tables []string `json:"tables,omitempty" jsonschema:"only these tables, as table or schema.table"`
}

type diagramArgs struct {
	Kind   string   `json:"kind" jsonschema:"conceptual, logical, physical or erd"`
	Schema string   `json:"schema,omitempty" jsonschema:"only this schema; default: all"`
	Tables []string `json:"tables,omitempty" jsonschema:"only these tables, as table or schema.table"`
}

type queryArgs struct {
	SQL   string `json:"sql" jsonschema:"one SELECT, WITH, VALUES, SHOW or EXPLAIN statement"`
	Limit int    `json:"limit,omitempty" jsonschema:"maximum rows, default 50, at most 500"`
}

type migrationArgs struct {
	Locations []string `json:"locations,omitempty" jsonschema:"migration folders relative to the project; default src/main/resources/db/migration"`
	Schema    string   `json:"schema,omitempty" jsonschema:"Flyway default schema, the one with the history table; check_migrations then copies only this schema. Default: the connection's, and all are copied"`
}

type sqlArgs struct {
	SQL    string `json:"sql" jsonschema:"the statements to run, without transaction commands"`
	Schema string `json:"schema,omitempty" jsonschema:"copy only this schema for the trial; default: all"`
}

type checkArgs struct {
	migrationArgs
	SQL string `json:"sql,omitempty" jsonschema:"draft DDL to try after the pending migrations, before any file exists"`

	sqlOnly bool // leave the pending migrations out
}

// tool registers a tool that answers with plain text.
func tool[In any](s *mcp.Server, name, desc string, readOnly bool, limit time.Duration, f func(context.Context, In) (string, error)) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly}},
		func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
			ctx, cancel := context.WithTimeout(ctx, limit)
			defer cancel()
			out, err := f(ctx, in)
			if err != nil {
				if out != "" {
					err = fmt.Errorf("%w\n%s", err, out)
				}
				return nil, nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: out}}}, nil, nil
		})
}

func newServer(c config) *mcp.Server {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	info, err := c.engineInfo(ctx)
	if err != nil { // the database may start later; every tool connects again
		info = "Database not reachable at startup: " + err.Error() + "\nCall engine_info when it is up."
	}
	s := mcp.NewServer(&mcp.Implementation{Name: "db-mcp", Version: version}, &mcp.ServerOptions{Instructions: info})
	const quick = 45 * time.Second
	tool(s, "engine_info", "Engine, exact version, its official documentation, access level and the tools available to try migrations.", true, quick,
		func(ctx context.Context, _ noArgs) (string, error) { return c.engineInfo(ctx) })
	tool(s, "describe_schema", "Tables with columns, keys, constraints, indexes and estimated rows. Lists only names when there are many tables: filter then.", true, quick,
		func(ctx context.Context, in schemaArgs) (string, error) {
			t, err := c.tables(ctx, in.Schema, in.Tables)
			return describe(t), err
		})
	tool(s, "diagram", "Mermaid erDiagram of the existing database: conceptual (entities), logical (generic types, keys), erd (engine types, keys) or physical (also nullability, defaults, indexes).", true, quick,
		func(ctx context.Context, in diagramArgs) (string, error) {
			t, err := c.tables(ctx, in.Schema, in.Tables)
			if err != nil {
				return "", err
			}
			return diagram(in.Kind, t, nil)
		})
	tool(s, "query", "Run one read-only statement. Rows are real data: select counts and only the columns you need.", true, quick,
		func(ctx context.Context, in queryArgs) (string, error) { return c.query(ctx, in.SQL, in.Limit) })
	if c.access != "read" {
		tool(s, "check_migrations", "Try the pending Flyway migrations, and optional draft DDL, on a disposable copy of the schema without rows. Reports errors, guards that hid a difference, scripts that cannot run twice and the resulting diagram. Never writes to the database.", true, 10*time.Minute,
			func(ctx context.Context, in checkArgs) (string, error) { return c.check(ctx, in) })
	}
	if c.access == "migrate" {
		confirmed(s, "migrate", "Apply the pending Flyway migrations to the real database, after trying them on a disposable copy.", c.planMigrate)
		confirmed(s, "apply_sql", "Run loose SQL on the real database in one transaction (create, alter or drop tables, indexes, data fixes), after trying it on a disposable copy. With Flyway prefer a migration: loose changes are not in its history.", c.planSQL)
	}
	return s
}

func main() {
	envFile := flag.String("env-file", "", "file with DB_DSN, DB_TEST_DSN and DB_ACCESS; the environment wins")
	flag.Parse()
	c, err := loadConfig(*envFile)
	if err != nil {
		log.Fatal("db-mcp: ", err)
	}
	if err := newServer(c).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal("db-mcp: ", err)
	}
}
