package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func has(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}

func TestEnvFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "env")
	os.WriteFile(f, []byte("# note\nDB_DSN='host=file password=a=b'\nexport DB_ACCESS=test\n"), 0o600)
	for _, k := range []string{"DB_DSN", "DB_TEST_DSN", "DB_ACCESS"} {
		t.Setenv(k, "") // restored at the end
		os.Unsetenv(k)
	}
	t.Setenv("DB_ACCESS", "read")
	c, err := loadConfig(f)
	if err != nil || c.dsn != "host=file password=a=b" || c.access != "read" {
		t.Fatalf("%+v %v", c, err)
	}
	t.Setenv("DB_ACCESS", "admin")
	if _, err := loadConfig(f); err == nil {
		t.Fatal("an unknown access level must fail")
	}
}

func TestDirsStayInTheProject(t *testing.T) {
	for _, l := range []string{"../db-mcp", "/tmp", "testdata/good:/x", "nope"} {
		if _, err := (migrationArgs{Locations: []string{l}}).dirs(); err == nil {
			t.Errorf("%q accepted", l)
		}
	}
}

func TestDiagram(t *testing.T) {
	tables := []table{
		{Name: "s.a", Constraints: []string{"pk PRIMARY KEY (id)", "positive CHECK ((price > 0))"}, Columns: []column{{Name: "id", Type: "bigint", NotNull: true, PK: true}, {Name: "price", Type: "numeric(10,2)", Default: `'x"y'`}}},
		{Name: "s.b", Columns: []column{{Name: "id", Type: "uuid", PK: true}, {Name: "año fiscal", Type: "integer"}, {Name: "a_id", Type: "bigint", FK: true}},
			FKs: []foreignKey{{Name: "f", Ref: "s.a", Cols: []string{"a_id"}, Nullable: true}}},
		{Name: "s.a_b", Columns: []column{{Name: "a_id", PK: true, FK: true}, {Name: "b_id", PK: true, FK: true}},
			FKs: []foreignKey{{Ref: "s.a", Cols: []string{"a_id"}}, {Ref: "s.b", Cols: []string{"b_id"}}}},
	}
	get := func(kind string, before map[string]table) string {
		d, err := diagram(kind, tables, before)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	has(t, get("conceptual", nil), `"s.a" }o--o{ "s.b" : "s.a_b"`)
	has(t, get("logical", nil), "integer id PK", "decimal price", `integer año_fiscal "año fiscal"`, `"s.a" |o--o{ "s.b" : "a_id"`)
	has(t, get("physical", map[string]table{"s.a": {Columns: tables[0].Columns[:1]}}),
		`numeric(10,2) price "NEW; default 'x'y'"`, "%% NEW table s.b", "%% positive CHECK")
	if _, err := diagram("other", tables, nil); err == nil {
		t.Error("unknown kind accepted")
	}
}

func TestDifference(t *testing.T) {
	if d := difference([]string{"a", "b"}, []string{"a", "b"}); d != "" {
		t.Error(d)
	}
	if d := difference([]string{"a", "c"}, []string{"b", "c", "d"}); d != "    - a\n    + b\n    + d\n" {
		t.Error(d)
	}
}

// source creates a database to act as the user's one. DB_TEST_DSN is a user with CREATEDB, not superuser.
func source(t *testing.T, setup string) config {
	t.Helper()
	c := config{testDSN: os.Getenv("DB_TEST_DSN"), access: "test"}
	if c.testDSN == "" {
		t.Skip("DB_TEST_DSN is not set")
	}
	db, remove, err := c.scratch(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(remove)
	p, err := pgx.ParseConfig(c.testDSN)
	if err != nil {
		t.Fatal(err)
	}
	c.dsn = strings.Replace(c.testDSN, "/"+p.Database, "/"+db.name, 1)
	if c.dsn == c.testDSN {
		t.Fatal("DB_TEST_DSN must be a postgres:// URL with a database name")
	}
	if err := db.script(context.Background(), setup); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestReadOnly(t *testing.T) {
	t.Parallel()
	c := source(t, `create table t (id int primary key); insert into t values (1), (2), (3)`)
	ctx := context.Background()
	for _, sql := range []string{
		`with d as (delete from t returning id) select * from d`,
		`select 1; delete from t`,
		`copy t to program 'true'`,
		`commit`,
		`select set_config('transaction_read_only', 'off', false) from t`,
	} {
		if out, err := c.query(ctx, sql, 0); err == nil {
			t.Errorf("%s: accepted: %s", sql, out)
		}
	}
	out, err := c.query(ctx, `select id from t order by id`, 2)
	if err != nil {
		t.Fatal(err)
	}
	has(t, out, "[1]\n[2]\n", "more than 2 rows")
	if out, _ = c.query(ctx, `select count(*) from t`, 0); !strings.Contains(out, "[3]") {
		t.Error("rows were lost: ", out)
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		dir, sql string
		docker   bool
		fails    bool
		want     []string
		not      string
	}{
		{dir: "good", want: []string{"2 pending", "OK V2 orders", "NEW table public.orders", `"public.customer" ||--o{ "public.orders"`}, not: "NOT IDEMPOTENT: the second run changes"},
		{dir: "good", docker: true, want: []string{"OK V2 orders", "NEW table public.orders"}},
		{dir: "hidden", want: []string{"OK V3 email", "HIDDEN?", "customer", "42P07"}},
		{dir: "broken", fails: true, want: []string{"FAIL V3 bad", "missing", "42P01"}},
		{dir: "twice", want: []string{"OK V3 column\n  NOT IDEMPOTENT: the second run fails", "OK V4 next"}},
		{dir: "rows", want: []string{"NOT IDEMPOTENT: the second run changes the database"}},
		{dir: "good", sql: "alter table orders add column if not exists note text", want: []string{"OK draft", `text note`}},
		{dir: "good", sql: "alter table nope add column note text", fails: true, want: []string{"FAIL draft", "nope", "42P01"}},
	} {
		t.Run(tc.dir+"/"+tc.sql, func(t *testing.T) {
			t.Parallel()
			c := source(t, "")
			if tc.docker {
				c.testDSN = ""
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			out, err := c.check(ctx, checkArgs{migrationArgs: migrationArgs{Locations: []string{"testdata/" + tc.dir}}, SQL: tc.sql})
			if tc.fails != (err != nil) {
				t.Fatalf("fails = %v: %v\n%s", tc.fails, err, out)
			}
			if err != nil {
				out = err.Error()
			}
			has(t, out, tc.want...)
			if tc.not != "" && strings.Contains(out, tc.not) {
				t.Errorf("unexpected %q in:\n%s", tc.not, out)
			}
			if _, err := c.tables(ctx, "", nil); err == nil {
				t.Error("the check wrote to the source database")
			}
		})
	}
}

// The whole server over the protocol: migrate an existing database, then see a changed file rejected.
func TestServerMigrate(t *testing.T) {
	t.Parallel()
	c := source(t, "")
	c.access = "migrate"
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	u := &user{}
	s, call := u.connect(t, ctx, c)
	has(t, s.InitializeResult().Instructions, "PostgreSQL ", "https://www.postgresql.org/docs/")
	u.accept(t, c)
	out, bad := call("migrate", map[string]any{"locations": []string{"testdata/good"}})
	if bad {
		t.Fatal(out)
	}
	has(t, u.asked, "V2__orders.sql", "create table if not exists orders", "NEW table public.orders")
	out, _ = call("describe_schema", nil)
	has(t, out, "public.orders", "total numeric(10,2) not null default 0", "FOREIGN KEY (customer_id)", "orders_customer_idx")
	out, bad = call("check_migrations", map[string]any{"locations": []string{"testdata/good"}, "sql": "alter table customer add column phone text"})
	if bad {
		t.Fatal(out)
	}
	has(t, out, "0 pending", "OK draft\n  NOT IDEMPOTENT", "CHANGED table public.customer", `text phone "NEW"`)
	out, bad = call("migrate", map[string]any{"locations": []string{"testdata/broken"}})
	if !bad || !strings.Contains(out, "nothing was applied") {
		t.Fatal(out)
	}
	conn, err := c.connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, `update flyway_schema_history set checksum = 1 where version = '2'`); err != nil {
		t.Fatal(err)
	}
	out, bad = call("check_migrations", map[string]any{"locations": []string{"testdata/good"}})
	if !bad {
		t.Fatal("an edited migration was accepted: ", out)
	}
	has(t, out, "checksum mismatch")
}

// user answers the server's dialog, as the person at the client would.
type user struct {
	answer mcp.ElicitResult
	asked  string
}

func (u *user) accept(t *testing.T, c config) {
	p, err := pgx.ParseConfig(c.dsn)
	if err != nil {
		t.Fatal(err)
	}
	u.answer = mcp.ElicitResult{Action: "accept", Content: map[string]any{"database": p.Database}}
}

func (u *user) connect(t *testing.T, ctx context.Context, c config) (*mcp.ClientSession, func(string, map[string]any) (string, bool)) {
	t.Helper()
	opts := &mcp.ClientOptions{}
	if u != nil {
		opts.ElicitationHandler = func(_ context.Context, r *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			u.asked = r.Params.Message
			a := u.answer
			return &a, nil
		}
	}
	client, server := mcp.NewInMemoryTransports()
	go newServer(c).Run(ctx, server)
	s, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, opts).Connect(ctx, client, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, func(name string, args map[string]any) (string, bool) {
		r, err := s.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			return err.Error(), true
		}
		return r.Content[0].(*mcp.TextContent).Text, r.IsError
	}
}

// Create, alter, fill and drop a table: each change only with the user's answer.
func TestApplySQL(t *testing.T) {
	t.Parallel()
	c := source(t, `create table keep (id int primary key)`)
	c.access = "migrate"
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	u := &user{}
	_, call := u.connect(t, ctx, c)
	run := func(sql string) (string, bool) { return call("apply_sql", map[string]any{"sql": sql}) }
	names := func() string {
		tables, err := c.tables(ctx, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		return describe(tables)
	}
	refused := func(sql, why string) {
		t.Helper()
		before := names()
		if out, bad := run(sql); !bad || !strings.Contains(out, why) {
			t.Errorf("%s: want a refusal with %q, got %v:\n%s", sql, why, bad, out)
		}
		if after := names(); after != before {
			t.Errorf("%s changed the database:\n%s", sql, after)
		}
	}
	done := func(sql string) {
		t.Helper()
		u.accept(t, c)
		if out, bad := run(sql); bad {
			t.Fatalf("%s: %s", sql, out)
		}
	}

	const create = `create table product (id int primary key, name text not null, old int)`
	u.answer = mcp.ElicitResult{Action: "decline"}
	refused(create, "did not confirm")
	has(t, u.asked, create, "NEW table public.product")
	u.answer = mcp.ElicitResult{Action: "accept", Content: map[string]any{"database": "other"}}
	refused(create, "is not the database's")
	done(create)
	done(`insert into product values (1, 'a', 1), (2, 'b', 2)`)
	done(`alter table product rename name to title; alter table product drop column old; alter table product add column price numeric(10,2); create index on product (title)`)
	has(t, u.asked, "CHANGED table public.product (2 rows)", "dropped column old integer")
	has(t, names(), "title text not null", "price numeric(10,2)", "product_title_idx")

	// The copy has no rows, so this passes there; the real database must refuse all of it.
	refused(`alter table product add column a int; alter table product add column b int not null`, "nothing was applied, the database refused it")
	refused(`create database other`, "affects the whole server")
	refused(`drop table product; commit; select 1`, "one transaction")

	u.answer = mcp.ElicitResult{Action: "cancel"}
	refused(`drop table product`, "did not confirm")
	has(t, u.asked, "DROPPED table public.product (2 rows)")
	if strings.Contains(u.asked, "No table changes") {
		t.Error("the dialog contradicts the drop: ", u.asked)
	}
	_, mute := (*user)(nil).connect(t, ctx, c)
	if out, bad := mute("apply_sql", map[string]any{"sql": `drop table product`}); !bad {
		t.Fatal("a client that cannot ask the user applied a change: ", out)
	}
	has(t, names(), "public.product")

	done(`drop table product`)
	if strings.Contains(names(), "product") {
		t.Error("product was not dropped")
	}
}

// Claude Code shows only the first lines of the question, so the first one must say what changes.
func TestSummary(t *testing.T) {
	effect := "OK draft\nCHANGED table public.b (3 rows)\n  dropped column x text\nDROPPED table public.a (2 rows)\n"
	for _, c := range [][3]string{
		{"alter table b drop column x;\ndrop table a;\nupdate b\nset y = 1", effect,
			"DROPPED table public.a (2 rows); dropped column x text; update b; CHANGED table public.b (3 rows)"},
		{"create index\n  i on b (y)", "OK draft\nNo table changes.\n", "create index i on b (y)"},
	} {
		if got := summary(c[0], c[1]); got != c[2] {
			t.Errorf("got  %s\nwant %s", got, c[2])
		}
	}
}
