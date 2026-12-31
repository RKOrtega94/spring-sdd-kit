package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var notInType = regexp.MustCompile(`[^\p{L}\p{N}_\-\[\](),]+`)

// word makes s valid as a Mermaid attribute type or name.
func word(s string) string {
	s = notInType.ReplaceAllString(s, "_")
	if s == "" || s[0] >= '0' && s[0] <= '9' || s[0] == '-' {
		s = "_" + s
	}
	return s
}

// shortTypes holds PostgreSQL's own aliases for its long type names.
var shortTypes = strings.NewReplacer("character varying", "varchar", " without time zone", "", "timestamp with time zone", "timestamptz", "time with time zone", "timetz")

var genericTypes = []struct {
	re   *regexp.Regexp
	name string
}{
	{regexp.MustCompile(`^(small|big)?int`), "integer"},
	{regexp.MustCompile(`^(varchar|char|text|citext|name)`), "text"},
	{regexp.MustCompile(`^(numeric|money|real|double)`), "decimal"},
	{regexp.MustCompile(`^timestamp`), "datetime"},
	{regexp.MustCompile(`^time`), "time"},
	{regexp.MustCompile(`^json`), "document"},
	{regexp.MustCompile(`^bytea`), "binary"},
}

func genericType(t string) string {
	for _, g := range genericTypes {
		if g.re.MatchString(t) && !strings.HasPrefix(t, "interval") {
			if strings.HasSuffix(t, "[]") {
				return g.name + "[]"
			}
			return g.name
		}
	}
	return t
}

// junction reports a table that only links two others: a many-to-many relationship in a conceptual model.
func junction(t table) bool {
	if len(t.FKs) != 2 {
		return false
	}
	return !slices.ContainsFunc(t.Columns, func(c column) bool { return !c.FK || !c.PK })
}

// diagram draws tables as a Mermaid erDiagram. With before, it marks what is new or changed.
func diagram(kind string, tables []table, before map[string]table) (string, error) {
	if !slices.Contains([]string{"conceptual", "logical", "physical", "erd"}, kind) {
		return "", fmt.Errorf("kind %q: use conceptual, logical, physical or erd", kind)
	}
	if kind != "conceptual" && len(tables) > manyTables {
		return "", fmt.Errorf("%d tables do not fit in a readable %s diagram: filter by schema or tables (at most %d)", len(tables), kind, manyTables)
	}
	quote := func(s string) string { return `"` + strings.ReplaceAll(s, `"`, "'") + `"` }
	var b strings.Builder
	b.WriteString("erDiagram\n")
	for _, t := range tables {
		if kind == "conceptual" {
			if !junction(t) {
				b.WriteString("  " + quote(t.Name) + "\n")
			}
			continue
		}
		old, existed := before[t.Name]
		if before != nil && !existed {
			b.WriteString("  %% NEW table " + t.Name + "\n")
		}
		b.WriteString("  " + quote(t.Name) + " {\n")
		for _, c := range t.Columns {
			typ := shortTypes.Replace(c.Type)
			if kind == "logical" {
				typ = genericType(typ)
			}
			line := "    " + word(typ) + " " + word(c.Name)
			var keys, notes []string
			for _, k := range []struct {
				on   bool
				name string
			}{{c.PK, "PK"}, {c.FK, "FK"}, {c.UK, "UK"}} {
				if k.on {
					keys = append(keys, k.name)
				}
			}
			if keys != nil {
				line += " " + strings.Join(keys, ", ")
			}
			if existed {
				i := slices.IndexFunc(old.Columns, func(o column) bool { return o.Name == c.Name })
				if i < 0 {
					notes = append(notes, "NEW")
				} else if old.Columns[i] != c {
					notes = append(notes, "CHANGED")
				}
			}
			if word(c.Name) != c.Name {
				notes = append(notes, c.Name)
			}
			if kind == "physical" {
				if word(typ) != typ {
					notes = append(notes, typ)
				}
				if c.NotNull {
					notes = append(notes, "not null")
				}
				if c.Default != "" {
					notes = append(notes, "default "+c.Default)
				}
			}
			if notes != nil {
				line += " " + quote(strings.Join(strings.Fields(strings.Join(notes, "; ")), " "))
			}
			b.WriteString(line + "\n")
		}
		b.WriteString("  }\n")
		if kind == "physical" {
			checks := slices.DeleteFunc(slices.Clone(t.Constraints), func(c string) bool {
				return !strings.Contains(c, " CHECK (") && !strings.Contains(c, " EXCLUDE ")
			})
			for _, i := range slices.Concat(checks, t.Indexes) {
				b.WriteString("  %% " + strings.Join(strings.Fields(i), " ") + "\n")
			}
		}
	}
	for _, t := range tables {
		if kind == "conceptual" && junction(t) {
			fmt.Fprintf(&b, "  %s }o--o{ %s : %s\n", quote(t.FKs[0].Ref), quote(t.FKs[1].Ref), quote(t.Name))
			continue
		}
		for _, fk := range t.FKs {
			parent, child := "||", "o{"
			if fk.Nullable {
				parent = "|o"
			}
			if fk.Unique {
				child = "o|"
			}
			label := strings.Join(fk.Cols, ", ")
			fmt.Fprintf(&b, "  %s %s--%s %s : %s\n", quote(fk.Ref), parent, child, quote(t.Name), quote(label))
		}
	}
	return b.String(), nil
}
