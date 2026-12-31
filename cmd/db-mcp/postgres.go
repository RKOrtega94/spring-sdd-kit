package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

type column struct {
	Name, Type, Default string
	NotNull, PK, FK, UK bool
}

type foreignKey struct {
	Name, Ref        string
	Cols             []string
	Nullable, Unique bool
}

type table struct {
	Name, Comment        string
	Rows                 int64
	Columns              []column
	FKs                  []foreignKey
	Constraints, Indexes []string
}

func (c config) connect(ctx context.Context) (*pgx.Conn, error) { return pgx.Connect(ctx, c.dsn) }

func (c config) engineInfo(ctx context.Context) (string, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close(ctx)
	var v, db, user string
	var num int
	var super, writes bool
	err = conn.QueryRow(ctx, `select current_setting('server_version'), current_setting('server_version_num')::int,
		current_database(), current_user, r.rolsuper,
		r.rolsuper or has_database_privilege(current_database(), 'CREATE') or exists (
			select from pg_class c join pg_namespace n on n.oid = c.relnamespace
			where c.relkind in ('r','p') and n.nspname !~ '^pg_' and n.nspname <> 'information_schema'
			and has_table_privilege(c.oid, 'INSERT,UPDATE,DELETE'))
		from pg_roles r where r.rolname = current_user`).Scan(&v, &num, &db, &user, &super, &writes)
	if err != nil {
		return "", err
	}
	major := num / 10000
	var b strings.Builder
	fmt.Fprintf(&b, "PostgreSQL %s, database %s, user %s, access level %s\n", v, db, user, c.access)
	fmt.Fprintf(&b, "Documentation for this version: https://www.postgresql.org/docs/%d/index.html\n", major)
	fmt.Fprintf(&b, "Release notes: https://www.postgresql.org/docs/%d/release.html\n", major)
	if super {
		b.WriteString("WARNING: the user is a superuser, so the query tool is disabled. " + readOnlyRole + "\n")
	} else if writes {
		b.WriteString("WARNING: the user can write. " + readOnlyRole + "\n")
	}
	rows, err := conn.Query(ctx, `select quote_ident(schemaname) || '.' || quote_ident(tablename) from pg_tables where tablename = $1 order by 1`, historyTable())
	if err != nil {
		return "", err
	}
	hist, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", err
	}
	if len(hist) > 0 {
		fmt.Fprintf(&b, "Flyway history: %s\n", strings.Join(hist, ", "))
	}
	if c.access != "read" {
		b.WriteString("Migration checks: " + c.checkSetup() + "\n")
	}
	return b.String(), nil
}

const readOnlyRole = "Suggest a read-only role: CREATE ROLE dba_reader LOGIN PASSWORD '...'; GRANT pg_read_all_data TO dba_reader;"

func (c config) checkSetup() string {
	has := func(bin string) bool { _, err := exec.LookPath(bin); return err == nil }
	if has("docker") {
		return "ready (Docker found)"
	}
	var missing []string
	if c.testDSN == "" {
		missing = append(missing, "DB_TEST_DSN, a local PostgreSQL user with CREATEDB")
	}
	for _, bin := range []string{"flyway", "pg_dump"} {
		if !has(bin) {
			missing = append(missing, bin+" on PATH")
		}
	}
	if missing == nil {
		return "ready (local tools)"
	}
	return "not available. Suggest to the user either Docker or: " + strings.Join(missing, "; ") + ". Everything else works without it."
}

func (c config) tables(ctx context.Context, schema string, only []string) ([]table, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)
	return readTables(ctx, conn, schema, only)
}

// readTables reads the catalog; partitions and tables owned by extensions are left out.
func readTables(ctx context.Context, conn *pgx.Conn, schema string, only []string) ([]table, error) {
	rows, err := conn.Query(ctx, `select c.oid, n.nspname || '.' || c.relname, coalesce(obj_description(c.oid, 'pg_class'), ''),
		greatest(c.reltuples, -1)::bigint
		from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where c.relkind in ('r','p') and not c.relispartition and n.nspname !~ '^pg_' and n.nspname <> 'information_schema'
		and c.relname <> all($3) and ($1 = '' or n.nspname = $1)
		and (coalesce(cardinality($2::text[]), 0) = 0 or c.relname = any($2) or n.nspname || '.' || c.relname = any($2))
		and not exists (select from pg_depend d where d.objid = c.oid and d.classid = 'pg_class'::regclass and d.deptype = 'e')
		order by 2`, schema, only, []string{historyTable(), draftHistory})
	if err != nil {
		return nil, err
	}
	var out []table
	var oids []uint32
	byOID := map[uint32]int{}
	var oid uint32
	var t table
	_, err = pgx.ForEachRow(rows, []any{&oid, &t.Name, &t.Comment, &t.Rows}, func() error {
		byOID[oid] = len(out)
		oids, out = append(oids, oid), append(out, t)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("no tables match (or the user cannot see them)")
	}

	rows, err = conn.Query(ctx, `select a.attrelid, a.attname, format_type(a.atttypid, a.atttypmod), a.attnotnull,
		case when a.attidentity <> '' then 'identity' when a.attgenerated <> '' then 'generated: ' || pg_get_expr(d.adbin, d.adrelid)
		else coalesce(pg_get_expr(d.adbin, d.adrelid), '') end
		from pg_attribute a left join pg_attrdef d on d.adrelid = a.attrelid and d.adnum = a.attnum
		where a.attrelid = any($1) and a.attnum > 0 and not a.attisdropped order by a.attrelid, a.attnum`, oids)
	if err != nil {
		return nil, err
	}
	var col column
	_, err = pgx.ForEachRow(rows, []any{&oid, &col.Name, &col.Type, &col.NotNull, &col.Default}, func() error {
		p := &out[byOID[oid]]
		p.Columns = append(p.Columns, col)
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Unique keys come from indexes, so that CREATE UNIQUE INDEX counts as much as a constraint.
	rows, err = conn.Query(ctx, `select i.indrelid, i.indisprimary, i.indisunique and i.indpred is null and i.indexprs is null,
		array(select a.attname::text from unnest(i.indkey[0:i.indnkeyatts-1]) k join pg_attribute a on a.attrelid = i.indrelid and a.attnum = k),
		case when exists (select from pg_constraint x where x.conindid = i.indexrelid and x.contype in ('p','u','x')) then '' else pg_get_indexdef(i.indexrelid) end
		from pg_index i where i.indrelid = any($1) order by i.indrelid, i.indexrelid`, oids)
	if err != nil {
		return nil, err
	}
	uniques := map[uint32][][]string{}
	var primary, unique bool
	var cols []string
	var def string
	_, err = pgx.ForEachRow(rows, []any{&oid, &primary, &unique, &cols, &def}, func() error {
		p := &out[byOID[oid]]
		if unique {
			uniques[oid] = append(uniques[oid], slices.Clone(cols))
		}
		for i := range p.Columns {
			if slices.Contains(cols, p.Columns[i].Name) {
				p.Columns[i].PK = p.Columns[i].PK || primary
				p.Columns[i].UK = p.Columns[i].UK || unique && !primary && len(cols) == 1
			}
		}
		if def != "" {
			p.Indexes = append(p.Indexes, def)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	rows, err = conn.Query(ctx, `select x.conrelid, x.conname, x.contype::text, pg_get_constraintdef(x.oid),
		coalesce(rn.nspname || '.' || r.relname, ''),
		array(select a.attname::text from unnest(x.conkey) with ordinality k(n, o) join pg_attribute a on a.attrelid = x.conrelid and a.attnum = k.n order by k.o)
		from pg_constraint x left join pg_class r on r.oid = x.confrelid left join pg_namespace rn on rn.oid = r.relnamespace
		where x.conrelid = any($1) and x.contype in ('p','u','f','c','x') and x.conparentid = 0 order by x.conrelid, x.contype, x.conname`, oids)
	if err != nil {
		return nil, err
	}
	var name, kind, ref string
	_, err = pgx.ForEachRow(rows, []any{&oid, &name, &kind, &def, &ref, &cols}, func() error {
		p := &out[byOID[oid]]
		p.Constraints = append(p.Constraints, name+" "+def)
		if kind != "f" {
			return nil
		}
		fk := foreignKey{Name: name, Ref: ref, Cols: slices.Clone(cols)}
		for i := range p.Columns {
			if slices.Contains(cols, p.Columns[i].Name) {
				p.Columns[i].FK = true
				fk.Nullable = fk.Nullable || !p.Columns[i].NotNull
			}
		}
		for _, u := range uniques[oid] {
			fk.Unique = fk.Unique || !slices.ContainsFunc(u, func(c string) bool { return !slices.Contains(cols, c) })
		}
		p.FKs = append(p.FKs, fk)
		return nil
	})
	return out, err
}

const manyTables = 40

func describe(tables []table) string {
	var b strings.Builder
	for _, t := range tables {
		b.WriteString(t.Name)
		if t.Rows >= 0 {
			fmt.Fprintf(&b, " (~%d rows)", t.Rows)
		}
		if t.Comment != "" {
			b.WriteString(" -- " + t.Comment)
		}
		b.WriteByte('\n')
		if len(tables) > manyTables {
			continue
		}
		for _, c := range t.Columns {
			b.WriteString("  " + c.Name + " " + c.Type)
			if c.NotNull {
				b.WriteString(" not null")
			}
			if c.Default != "" {
				b.WriteString(" default " + c.Default)
			}
			b.WriteByte('\n')
		}
		for _, d := range slices.Concat(t.Constraints, t.Indexes) {
			b.WriteString("  - " + d + "\n")
		}
	}
	if len(tables) > manyTables {
		fmt.Fprintf(&b, "%d tables, names only: filter by schema or tables for the details.\n", len(tables))
	}
	return b.String()
}

var readStatement = regexp.MustCompile(`(?i)^\s*(select|with|values|show|explain)\b`)

func (c config) query(ctx context.Context, sql string, limit int) (string, error) {
	if !readStatement.MatchString(sql) { // READ ONLY still allows COPY ... TO PROGRAM and session changes
		return "", errors.New("only one SELECT, WITH, VALUES, SHOW or EXPLAIN statement, without a leading comment")
	}
	if limit <= 0 {
		limit = 50
	}
	limit = min(limit, 500)
	conn, err := c.connect(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close(ctx)
	var super bool
	if err := conn.QueryRow(ctx, `select rolsuper from pg_roles where rolname = current_user`).Scan(&super); err != nil {
		return "", err
	}
	if super { // a superuser reaches files and programs from a plain SELECT
		return "", errors.New("query is disabled for a superuser. " + readOnlyRole)
	}
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `set local statement_timeout = '30s'`); err != nil {
		return "", err
	}
	// The extended protocol takes one statement only, so nothing can close the transaction and write.
	rows, err := tx.Query(ctx, sql)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var b strings.Builder
	var names []string
	for _, f := range rows.FieldDescriptions() {
		names = append(names, f.Name)
	}
	b.WriteString(strings.Join(names, " | ") + "\n")
	n := 0
	for rows.Next() {
		if n == limit {
			fmt.Fprintf(&b, "... more than %d rows\n", limit)
			return b.String(), nil
		}
		vals, err := rows.Values()
		if err != nil {
			return "", err
		}
		j, err := json.Marshal(vals)
		if err != nil {
			return "", err
		}
		b.Write(append(j, '\n'))
		n++
	}
	return b.String(), rows.Err()
}
