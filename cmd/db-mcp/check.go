package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const flywayImage = "flyway/flyway:13.15.0-alpine"

func historyTable() string {
	if t := os.Getenv("FLYWAY_TABLE"); t != "" {
		return t
	}
	return "flyway_schema_history"
}

func hasDocker() bool { _, err := exec.LookPath("docker"); return err == nil }

var sslMode = regexp.MustCompile(`\bsslmode\s*=\s*'?([a-z-]+)`)

// target is a database as the external tools need it.
type target struct {
	dsn                              string
	host, port, user, password, name string
	ssl                              string
}

func parseTarget(dsn string) (target, error) {
	c, err := pgx.ParseConfig(dsn)
	if err != nil {
		return target{}, err
	}
	t := target{dsn, c.Host, strconv.Itoa(int(c.Port)), c.User, c.Password, c.Database, os.Getenv("PGSSLMODE")}
	if m := sslMode.FindStringSubmatch(dsn); m != nil {
		t.ssl = m[1]
	}
	return t, nil
}

func (t target) local() bool {
	ip := net.ParseIP(t.host)
	return t.host == "localhost" || ip != nil && ip.IsLoopback()
}

// docker returns the options that let a container reach t, and the host name to use from inside.
func (t target) docker() (args []string, host string) {
	if !t.local() {
		return nil, t.host
	}
	if runtime.GOOS == "linux" {
		return []string{"--network", "host"}, t.host
	}
	return nil, "host.docker.internal"
}

// execTool runs bin with env added; passwords go in the environment, never in the arguments.
func execTool(ctx context.Context, env []string, bin string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return stdout.String(), fmt.Errorf("%s: %w\n%s", filepath.Base(bin), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// inDocker runs an image that is removed at the end, passing env by name so values stay out of ps.
func inDocker(ctx context.Context, env, opts []string, image string, args ...string) (string, error) {
	run := append([]string{"run", "--rm"}, opts...)
	for _, e := range env {
		k, _, _ := strings.Cut(e, "=")
		run = append(run, "-e", k)
	}
	return execTool(ctx, env, "docker", append(append(run, image), args...)...)
}

var firstNumber = regexp.MustCompile(`\d+`)

func pgDump(ctx context.Context, t target, major int, args ...string) (string, error) {
	env := func(host string) []string {
		e := []string{"PGHOST=" + host, "PGPORT=" + t.port, "PGUSER=" + t.user, "PGPASSWORD=" + t.password, "PGDATABASE=" + t.name}
		if t.ssl != "" {
			e = append(e, "PGSSLMODE="+t.ssl)
		}
		return e
	}
	args = append([]string{"--no-owner", "--no-privileges", "--no-comments", "--inserts"}, args...)
	var out string
	v, err := execTool(ctx, nil, "pg_dump", "--version")
	if n, _ := strconv.Atoi(firstNumber.FindString(v)); err == nil && n >= major {
		out, err = execTool(ctx, env(t.host), "pg_dump", args...)
	} else if hasDocker() {
		opts, host := t.docker()
		out, err = inDocker(ctx, env(host), opts, fmt.Sprintf("postgres:%d-alpine", major), append([]string{"pg_dump"}, args...)...)
	} else {
		return "", fmt.Errorf("pg_dump %d or later is not on PATH and Docker was not found: install one of them", major)
	}
	if err != nil {
		return "", err
	}
	// \restrict is a psql command with a random key: not SQL, and different on every dump.
	lines := slices.DeleteFunc(strings.Split(out, "\n"), func(l string) bool {
		return strings.HasPrefix(l, `\restrict `) || strings.HasPrefix(l, `\unrestrict `)
	})
	return strings.Join(lines, "\n"), nil
}

// flyway runs the CLI against t. Project settings such as FLYWAY_PLACEHOLDERS_* pass through.
func flyway(ctx context.Context, t target, schema string, dirs []string, args ...string) (string, error) {
	if strings.HasPrefix(t.host, "/") {
		return "", errors.New("Flyway connects over TCP: use a host and a password in the DSN, not a socket")
	}
	native, _ := exec.LookPath("flyway")
	if native == "" && !hasDocker() {
		return "", errors.New("neither flyway nor Docker is on PATH: install one of them")
	}
	opts, host := t.docker()
	if native != "" {
		host = t.host
	}
	jdbc := "jdbc:postgresql://" + net.JoinHostPort(host, t.port) + "/" + url.PathEscape(t.name)
	if t.ssl != "" {
		jdbc += "?sslmode=" + t.ssl
	}
	var locations []string
	for i, d := range dirs {
		if native == "" {
			inside := fmt.Sprintf("/flyway/m%d", i)
			opts = append(opts, "-v", d+":"+inside+":ro")
			d = inside
		}
		locations = append(locations, "filesystem:"+d)
	}
	ours := []string{"FLYWAY_URL=" + jdbc, "FLYWAY_USER=" + t.user, "FLYWAY_PASSWORD=" + t.password,
		"FLYWAY_LOCATIONS=" + strings.Join(locations, ","), "FLYWAY_CLEAN_DISABLED=true", "REDGATE_DISABLE_TELEMETRY=true",
		"JAVA_ARGS=-XX:TieredStopAtLevel=1 -XX:+UseSerialGC"} // short runs: start faster and with less CPU
	if schema != "" { // empty: Flyway takes the default schema of the connection
		ours = append(ours, "FLYWAY_DEFAULT_SCHEMA="+schema)
	}
	var env []string
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(k, "FLYWAY_") && !slices.ContainsFunc(ours, func(o string) bool { return strings.HasPrefix(o, k+"=") }) {
			env = append(env, e)
		}
	}
	env = append(env, ours...)
	var out string
	var err error
	if native != "" {
		out, err = execTool(ctx, env, native, args...)
	} else {
		out, err = inDocker(ctx, env, opts, flywayImage, args...)
	}
	if err != nil && ctx.Err() == nil {
		err = errors.New("flyway: " + errorLines(err.Error()+"\n"+out))
	}
	return out, err
}

type migration struct{ Category, Version, Description, State, Filepath string }

func pending(ctx context.Context, t target, schema string, dirs []string) ([]migration, error) {
	out, err := flyway(ctx, t, schema, dirs, "-outputType=json", "info")
	var info struct {
		Migrations []migration
		Error      *struct{ Message string }
	}
	if i := strings.Index(out, "{"); i >= 0 {
		if jerr := json.Unmarshal([]byte(out[i:]), &info); jerr != nil && err == nil {
			err = jerr
		}
	} else if err == nil {
		err = errors.New("flyway info gave no JSON: " + out)
	}
	if info.Error != nil {
		return nil, errors.New("flyway info: " + info.Error.Message)
	}
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(info.Migrations, func(m migration) bool { return m.State != "Pending" && m.State != "Outdated" }), nil
}

// dirs resolves the folders, which must be inside the project.
func (a migrationArgs) dirs() ([]string, error) {
	locs := a.Locations
	if len(locs) == 0 {
		locs = []string{"src/main/resources/db/migration"}
	}
	var out []string
	for _, l := range locs {
		if !filepath.IsLocal(l) || strings.ContainsAny(l, ",:") {
			return nil, fmt.Errorf("%q is not a folder relative to the project", l)
		}
		abs, err := filepath.Abs(l)
		if err != nil {
			return nil, err
		}
		if st, err := os.Stat(abs); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("migration folder %q not found", l)
		}
		out = append(out, abs)
	}
	return out, nil
}

// scratch creates an empty disposable database and returns how to remove it.
func (c config) scratch(ctx context.Context, major int) (target, func(), error) {
	name := "db_mcp_check_" + strings.ToLower(rand.Text()[:10])
	// Clean up even when the caller's context has expired.
	later := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.Background(), 30*time.Second)
	}
	if c.testDSN != "" {
		t, err := parseTarget(c.testDSN)
		if err != nil {
			return target{}, nil, err
		}
		admin, err := pgx.Connect(ctx, c.testDSN)
		if err != nil {
			return target{}, nil, fmt.Errorf("DB_TEST_DSN: %w", err)
		}
		defer admin.Close(ctx)
		if _, err := admin.Exec(ctx, "create database "+name); err != nil {
			return target{}, nil, fmt.Errorf("DB_TEST_DSN: %w", err)
		}
		t.name = name
		return t, func() {
			ctx, cancel := later()
			defer cancel()
			admin, err := pgx.Connect(ctx, c.testDSN)
			if err == nil {
				defer admin.Close(ctx)
				_, err = admin.Exec(ctx, "drop database "+name+" with (force)")
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "db-mcp: database %s was not removed: %v\n", name, err)
			}
		}, nil
	}
	if !hasDocker() {
		return target{}, nil, errors.New("no place to try migrations: " + c.checkSetup())
	}
	t := target{host: "127.0.0.1", user: "postgres", password: rand.Text(), name: "postgres", ssl: "disable"}
	image := os.Getenv("DB_TEST_IMAGE")
	if image == "" {
		image = fmt.Sprintf("postgres:%d-alpine", major)
	}
	if _, err := inDocker(ctx, []string{"POSTGRES_PASSWORD=" + t.password}, []string{"-d", "--name", name, "-p", "127.0.0.1::5432"}, image); err != nil {
		return target{}, nil, err
	}
	stop := func() {
		ctx, cancel := later()
		defer cancel()
		if _, err := execTool(ctx, nil, "docker", "rm", "-f", "-v", name); err != nil {
			fmt.Fprintf(os.Stderr, "db-mcp: container %s was not removed: %v\n", name, err)
		}
	}
	out, err := execTool(ctx, nil, "docker", "port", name, "5432/tcp")
	if err == nil {
		_, t.port, err = net.SplitHostPort(strings.TrimSpace(out))
	}
	for err == nil {
		var conn *pgx.Conn
		if conn, err = t.connect(ctx); err == nil {
			conn.Close(ctx)
			return t, stop, nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(300 * time.Millisecond):
			err = nil
		}
	}
	stop()
	return target{}, nil, err
}

func (t target) connect(ctx context.Context) (*pgx.Conn, error) {
	if t.dsn == "" {
		t.dsn = "sslmode=" + t.ssl
	}
	c, err := pgx.ParseConfig(t.dsn)
	if err != nil {
		return nil, err
	}
	port, err := strconv.ParseUint(t.port, 10, 16)
	if err != nil {
		return nil, err
	}
	c.Host, c.Port, c.User, c.Password, c.Database = t.host, uint16(port), t.user, t.password, t.name
	return pgx.ConnectConfig(ctx, c)
}

func (t target) script(ctx context.Context, sql string) error {
	conn, err := t.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.PgConn().Exec(ctx, sql).ReadAll()
	return err
}

func (t target) tables(ctx context.Context) (map[string]table, error) {
	conn, err := t.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)
	var n int
	if err := conn.QueryRow(ctx, `select count(*) from pg_tables where schemaname !~ '^pg_' and schemaname <> 'information_schema' and tablename <> all($1)`, []string{historyTable(), draftHistory}).Scan(&n); err != nil {
		return nil, err
	}
	out := map[string]table{}
	if n == 0 {
		return out, nil
	}
	list, err := readTables(ctx, conn, "", nil)
	for _, t := range list {
		out[t.Name] = t
	}
	return out, err
}

// hidden finds the "already exists, skipping" notices by code, since the server translates the text:
// duplicate table or index, column, object and schema.
var hidden = regexp.MustCompile(`(?m)^.*SQL State: 42(?:P07|701|710|P06)\b.*$`)

const draftHistory = "db_mcp_draft_history" // loose DDL keeps out of the project's history

const copyHelp = "For an extension that is not available: pass schema to copy only that one, set DB_TEST_IMAGE to an image that has it (Docker), or have an administrator create it in template1 of the test server. If the schema refers to others, do not pass schema."

const diagramTitle = "Diagram after the change:"

const maxTwice = 15 // each script starts Flyway twice; more would exceed the tool timeout

func (c config) check(ctx context.Context, in checkArgs) (string, error) {
	t, err := c.tryMigrations(ctx, in)
	return t.report, err
}

// trial is the result of a check that passed.
type trial struct {
	report  string
	pending []migration
}

// clusterWide finds statements that reach beyond the database, so not even a trial may run them. It
// guards against accidents; the limit is the role of DB_TEST_DSN.
var clusterWide = regexp.MustCompile(`(?i)\b(create|drop|alter)\s+(database|role|user|group|tablespace|system|subscription)\b`)

func (c config) tryMigrations(ctx context.Context, in checkArgs) (trial, error) {
	var dirs []string
	var err error
	if in.SQL == "" || len(in.Locations) > 0 {
		if dirs, err = in.dirs(); err != nil {
			return trial{}, err
		}
	} else if d, derr := in.dirs(); derr == nil && !in.sqlOnly { // a draft may come before the first migration folder
		dirs = d
	}
	if m := clusterWide.FindString(in.SQL); m != "" {
		return trial{}, fmt.Errorf("%q affects the whole server, not this database: ask the user to run it", m)
	}
	only := in.Schema != ""
	if in.Schema == "" {
		in.Schema = os.Getenv("FLYWAY_DEFAULT_SCHEMA")
	}
	source, err := parseTarget(c.dsn)
	if err != nil {
		return trial{}, err
	}
	conn, err := c.connect(ctx)
	if err != nil {
		return trial{}, err
	}
	defer conn.Close(ctx)
	var num int
	var hasHistory bool
	err = conn.QueryRow(ctx, `select current_setting('server_version_num')::int, coalesce(nullif($1, ''), current_schema(), 'public')`, in.Schema).Scan(&num, &in.Schema)
	if err != nil {
		return trial{}, err
	}
	history := pgx.Identifier{in.Schema, historyTable()}.Sanitize()
	if err := conn.QueryRow(ctx, `select to_regclass($1) is not null`, history).Scan(&hasHistory); err != nil {
		return trial{}, err
	}
	major := num / 10000

	db, remove, err := c.scratch(ctx, major)
	if err != nil {
		return trial{}, err
	}
	defer remove()

	args, copied := []string{"--schema-only"}, "schemas"
	if only {
		args, copied = append(args, "--schema="+pgx.Identifier{in.Schema}.Sanitize()), "schema "+in.Schema
	}
	dump, err := pgDump(ctx, source, major, args...)
	if err != nil {
		return trial{}, err
	}
	if hasHistory {
		rows, err := pgDump(ctx, source, major, "--data-only", "--table="+history)
		if err != nil {
			return trial{}, err
		}
		dump += "\n" + rows
	}
	if err := db.script(ctx, dump); err != nil {
		return trial{}, fmt.Errorf("the %s could not be copied to the disposable database: %w\n%s", copied, err, copyHelp)
	}
	before, err := db.tables(ctx)
	if err != nil {
		return trial{}, err
	}

	var b strings.Builder
	var list []migration
	if len(dirs) > 0 {
		if list, err = pending(ctx, db, in.Schema, dirs); err != nil {
			return trial{}, err
		}
	}
	if m := clusterWide.FindString(scripts(list, dirs)); m != "" {
		return trial{}, fmt.Errorf("a pending migration has %q, which affects the whole server: it is not tried or applied", m)
	}
	fmt.Fprintf(&b, "Tried on a disposable PostgreSQL %d copy of the %s, without rows.\n", major, copied)
	if len(dirs) > 0 {
		fmt.Fprintf(&b, "%d pending migrations.\n", len(list))
	}
	if in.sqlOnly && hasHistory {
		fmt.Fprintf(&b, "WARNING: Flyway manages schema %s and this change will not be in its history: a migration is safer.\n", in.Schema)
	}
	if !hasHistory && len(dirs) > 0 {
		fmt.Fprintf(&b, "No Flyway history in schema %s: every migration counts as pending.\n", in.Schema)
	}
	guards := func(out string) {
		for _, l := range hidden.FindAllString(out, -1) {
			b.WriteString("  HIDDEN? " + strings.TrimSpace(l) + ": the guard skipped it; compare the existing definition with the script.\n")
		}
	}
	fail := func(what string, err error) (trial, error) {
		if ctx.Err() != nil {
			return trial{}, ctx.Err()
		}
		fmt.Fprintf(&b, "FAIL %s\n%s\n", what, err)
		return trial{}, errors.New(b.String())
	}
	// Repeatable migrations have no version to stop at: Flyway runs them all together at the end.
	repeatable := false
	for i, m := range list {
		if m.Version == "" {
			repeatable = true
			continue
		}
		id := "V" + m.Version + " " + m.Description
		if err := runTwice(ctx, db, in.Schema, dirs, history, id, i < maxTwice, &b, guards, "-target="+m.Version); err != nil {
			return fail(id, err)
		}
	}
	if len(list) > maxTwice {
		fmt.Fprintf(&b, "Only the first %d were run twice to see if they are idempotent.\n", maxTwice)
	}
	if len(dirs) > 0 && (repeatable || len(list) == 0) { // with nothing pending this still validates checksums
		if err := runTwice(ctx, db, in.Schema, dirs, history, "repeatable migrations and validation", repeatable, &b, guards); err != nil {
			return fail("repeatable migrations or validation", err)
		}
	}
	if in.SQL != "" {
		tmp, err := os.MkdirTemp("", "db-mcp-")
		if err != nil {
			return trial{}, err
		}
		defer os.RemoveAll(tmp)
		if err := errors.Join(os.Chmod(tmp, 0o755), os.WriteFile(filepath.Join(tmp, "V1__draft.sql"), []byte(in.SQL), 0o644)); err != nil {
			return trial{}, err
		}
		if err := runTwice(ctx, db, in.Schema, []string{tmp}, pgx.Identifier{in.Schema, draftHistory}.Sanitize(), "draft", !in.sqlOnly, &b, guards,
			"-table="+draftHistory, "-baselineOnMigrate=true", "-baselineVersion=0"); err != nil {
			return fail("draft", err)
		}
	}

	after, err := db.tables(ctx)
	if err != nil {
		return trial{}, err
	}
	if err := c.changes(ctx, conn, &b, before, after); err != nil {
		return trial{}, err
	}
	b.WriteString("Not covered: errors caused by existing rows (NOT NULL, UNIQUE, CHECK, foreign keys, type changes) and lock time. Count the offending rows with query. An INSERT that needs existing rows can fail here only because the copy is empty.\n")
	return trial{b.String(), list}, nil
}

// runTwice migrates and, if twice, forgets the new history rows and migrates again: the second run must
// neither fail nor change anything.
func runTwice(ctx context.Context, db target, schema string, dirs []string, history, id string, twice bool, b *strings.Builder, guards func(string), flags ...string) error {
	args := append(slices.Clone(flags), "migrate")
	var rank int
	conn, err := db.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	var exists bool
	if err := conn.QueryRow(ctx, `select to_regclass($1) is not null`, history).Scan(&exists); err != nil {
		return err
	}
	if exists {
		if err := conn.QueryRow(ctx, `select coalesce(max(installed_rank), 0) from `+history).Scan(&rank); err != nil {
			return err
		}
	}
	out, err := flyway(ctx, db, schema, dirs, args...)
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "OK %s\n", id)
	guards(out)
	if !twice {
		return nil
	}
	first, err := db.snapshot(ctx, history)
	if err != nil {
		return err
	}
	forget := func() error {
		_, err := conn.Exec(ctx, `delete from `+history+` where installed_rank > $1 and type not in ('SCHEMA', 'BASELINE')`, rank)
		return err
	}
	if err := forget(); err != nil {
		return err
	}
	if _, err := flyway(ctx, db, schema, dirs, args...); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fmt.Fprintf(b, "  NOT IDEMPOTENT: the second run fails.\n%s\n", err)
		// Put the history back so that the next migration can be tried.
		if err := forget(); err != nil {
			return err
		}
		_, err := flyway(ctx, db, schema, dirs, append([]string{"-skipExecutingMigrations=true"}, args...)...)
		return err
	}
	second, err := db.snapshot(ctx, history)
	if err != nil {
		return err
	}
	if d := difference(first, second); d != "" {
		b.WriteString("  NOT IDEMPOTENT: the second run changes the database:\n" + d)
	}
	return nil
}

// snapshot is the schema and rows as sorted lines, since an UPDATE changes the order of the rows.
func (t target) snapshot(ctx context.Context, history string) ([]string, error) {
	conn, err := t.connect(ctx)
	if err != nil {
		return nil, err
	}
	var num int
	err = conn.QueryRow(ctx, `select current_setting('server_version_num')::int`).Scan(&num)
	conn.Close(ctx)
	if err != nil {
		return nil, err
	}
	out, err := pgDump(ctx, t, num/10000, "--exclude-table="+history)
	if err != nil {
		return nil, err
	}
	lines := slices.DeleteFunc(strings.Split(out, "\n"), func(l string) bool {
		return l == "" || strings.HasPrefix(l, "--") || strings.HasPrefix(l, "SELECT pg_catalog.setval(")
	})
	slices.Sort(lines)
	return lines, nil
}

// difference lists up to six lines that are only in one of two sorted lists.
func difference(a, b []string) string {
	var out []string
	for i, j := 0, 0; i < len(a) || j < len(b); {
		switch {
		case j == len(b) || i < len(a) && a[i] < b[j]:
			out = append(out, "    - "+a[i])
			i++
		case i == len(a) || b[j] < a[i]:
			out = append(out, "    + "+b[j])
			j++
		default:
			i++
			j++
		}
	}
	if len(out) > 6 {
		out = append(out[:6], "    ...")
	}
	if out == nil {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

var errorLine = regexp.MustCompile(`^(ERROR|SQL State|Message|Location|Line|Detail|Hint|Migration checksum|Detected|-> )`)

func errorLines(out string) string {
	var keep []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); errorLine.MatchString(l) && !slices.Contains(keep, l) {
			keep = append(keep, l)
		}
	}
	if keep == nil {
		return strings.TrimSpace(out)
	}
	return strings.Join(keep, "\n")
}

// changes reports the tables that differ, with their real row counts, and draws the new ones.
func (c config) changes(ctx context.Context, conn *pgx.Conn, b *strings.Builder, before, after map[string]table) error {
	var draw []table
	changed := false
	same := func(x, y table) bool {
		return slices.Equal(x.Columns, y.Columns) && slices.Equal(x.Constraints, y.Constraints) && slices.Equal(x.Indexes, y.Indexes)
	}
	names := map[string]bool{}
	for n := range before {
		names[n] = true
	}
	for n := range after {
		names[n] = true
	}
	var sorted []string
	for n := range names {
		sorted = append(sorted, n)
	}
	slices.Sort(sorted)
	for _, n := range sorted {
		old, was := before[n]
		now, is := after[n]
		if was && is && same(old, now) {
			continue
		}
		changed = true
		size := ""
		if was {
			var err error
			if size, err = countRows(ctx, conn, n); err != nil {
				return err
			}
		}
		switch {
		case !was:
			fmt.Fprintf(b, "NEW table %s\n", n)
		case !is:
			fmt.Fprintf(b, "DROPPED table %s (%s)\n", n, size)
			continue
		default:
			fmt.Fprintf(b, "CHANGED table %s (%s)\n", n, size)
			for _, c := range old.Columns {
				if !slices.ContainsFunc(now.Columns, func(x column) bool { return x.Name == c.Name }) {
					fmt.Fprintf(b, "  dropped column %s %s\n", c.Name, c.Type)
				}
			}
		}
		draw = append(draw, now)
	}
	if !changed {
		b.WriteString("No table changes.\n")
	}
	if len(draw) == 0 {
		return nil
	}
	d, err := diagram("physical", draw, before)
	if err != nil {
		b.WriteString("Diagram: " + err.Error() + "\n")
		return nil
	}
	b.WriteString(diagramTitle + "\n```mermaid\n" + d + "```\n")
	return nil
}

// countRows counts for real, up to a limit: the planner's estimate can say 0 for a table with rows.
func countRows(ctx context.Context, conn *pgx.Conn, name string) (string, error) {
	const limit = 100000
	schema, tbl, _ := strings.Cut(name, ".")
	var n int
	err := conn.QueryRow(ctx, fmt.Sprintf("select count(*) from (select from %s limit %d) x", pgx.Identifier{schema, tbl}.Sanitize(), limit+1)).Scan(&n)
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &pg):
		return "rows unknown: " + pg.Message, nil
	case err != nil:
		return "", err
	case n > limit:
		return fmt.Sprintf("more than %d rows", limit), nil
	}
	return fmt.Sprintf("%d rows", n), nil
}

// scripts joins the text of the migrations found in dirs.
func scripts(list []migration, dirs []string) string {
	var b strings.Builder
	for _, m := range list {
		name := m.Filepath[strings.LastIndexAny(m.Filepath, `/\`)+1:]
		for _, d := range dirs {
			filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
				if err == nil && !e.IsDir() && e.Name() == name {
					if text, err := os.ReadFile(p); err == nil {
						fmt.Fprintf(&b, "-- %s\n%s\n", name, strings.TrimSpace(string(text)))
					}
				}
				return nil
			})
		}
	}
	return b.String()
}

// fingerprint tells whether the folders changed while the user was deciding.
func fingerprint(dirs []string) (string, error) {
	h := sha256.New()
	for _, d := range dirs {
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			text, err := os.ReadFile(p)
			fmt.Fprintf(h, "%s %d\n%s", p, len(text), text)
			return err
		})
		if err != nil {
			return "", err
		}
	}
	return string(h.Sum(nil)), nil
}

const maxShown = 6000 // characters of SQL in the confirmation

var risky = regexp.MustCompile(`(?im)^.*\b(drop|truncate|delete|update|type)\b.*$`)

// What the user must not miss, worst first.
var worst = []*regexp.Regexp{
	regexp.MustCompile(`(?m)^DROPPED table .*$`),
	regexp.MustCompile(`(?m)^ +dropped column .*$`),
	regexp.MustCompile(`(?im)^.*\b(truncate|delete\s+from|update)\b.*$`),
	regexp.MustCompile(`(?m)^(CHANGED|NEW) table .*$`),
}

// summary is the change in one line: clients cut a long message (Claude Code shows its first lines only).
func summary(sql, effect string) string {
	var parts []string
	for _, re := range worst {
		for _, l := range re.FindAllString(effect+"\n"+sql, -1) {
			parts = append(parts, strings.Join(strings.Fields(l), " "))
		}
	}
	if len(parts) == 0 {
		return strings.Join(strings.Fields(sql), " ")
	}
	return strings.Join(parts, "; ")
}

// question is the text of the confirmation: where, what and with which effect.
func question(t target, sql, report string) string {
	if len(sql) > maxShown {
		lines := risky.FindAllString(sql, 41)
		if len(lines) > 40 {
			lines[40] = "..."
		}
		sql = fmt.Sprintf("%d characters of SQL, too long to show here: read the files. Lines that delete or change data or types:\n%s", len(sql), strings.Join(lines, "\n"))
	}
	effect, _, _ := strings.Cut(report, diagramTitle)
	return fmt.Sprintf("Apply to database %s on %s:%s as %s? %s\n\n%s\n\n%s", t.name, t.host, t.port, t.user, summary(sql, effect), strings.TrimSpace(sql), strings.TrimSpace(effect))
}

func (c config) planMigrate(ctx context.Context, in migrationArgs) (plan, error) {
	dirs, err := in.dirs()
	if err != nil {
		return plan{}, err
	}
	was, err := fingerprint(dirs)
	if err != nil {
		return plan{}, err
	}
	tried, err := c.tryMigrations(ctx, checkArgs{migrationArgs: in})
	if err != nil {
		return plan{}, fmt.Errorf("nothing was applied, the check failed: %w", err)
	}
	if len(tried.pending) == 0 {
		return plan{}, errors.New("nothing to apply: there are no pending migrations")
	}
	t, err := parseTarget(c.dsn)
	if err != nil {
		return plan{}, err
	}
	return plan{message: question(t, scripts(tried.pending, dirs), tried.report), database: t.name, apply: func(ctx context.Context) (string, error) {
		if now, err := fingerprint(dirs); err != nil || now != was {
			return "", errors.Join(errors.New("nothing was applied: the migration files changed after the check, call the tool again"), err)
		}
		out, err := flyway(ctx, t, in.Schema, dirs, "migrate")
		if err != nil {
			return "", fmt.Errorf("%w\nCheck describe_schema and the Flyway history: earlier migrations of this run stay applied", err)
		}
		return tried.report + "\nConfirmed by the user and applied to the database:\n" + out, nil
	}}, nil
}

func (c config) planSQL(ctx context.Context, in sqlArgs) (plan, error) {
	if strings.TrimSpace(in.SQL) == "" {
		return plan{}, errors.New("sql is empty")
	}
	if len(in.SQL) > maxShown {
		return plan{}, fmt.Errorf("the user must be able to read all of it before confirming: at most %d characters, split it or use a migration", maxShown)
	}
	if m := transaction.FindString(in.SQL); m != "" {
		return plan{}, fmt.Errorf("remove %q: everything runs in one transaction", strings.TrimSpace(m))
	}
	tried, err := c.tryMigrations(ctx, checkArgs{migrationArgs: migrationArgs{Schema: in.Schema}, SQL: in.SQL, sqlOnly: true})
	if err != nil {
		return plan{}, fmt.Errorf("nothing was applied, the check failed: %w", err)
	}
	t, err := parseTarget(c.dsn)
	if err != nil {
		return plan{}, err
	}
	return plan{message: question(t, in.SQL, tried.report), database: t.name, apply: func(ctx context.Context) (string, error) {
		if err := t.script(ctx, in.SQL); err != nil {
			return "", fmt.Errorf("nothing was applied, the database refused it: %w", err)
		}
		return tried.report + "\nConfirmed by the user and applied to the database.\n", nil
	}}, nil
}

// transaction finds commands that would split the implicit transaction of a multi-statement query.
var transaction = regexp.MustCompile(`(?im)(?:^|;)\s*(begin|start\s+transaction|commit|rollback|abort)\s*(transaction|work)?\s*;`)
