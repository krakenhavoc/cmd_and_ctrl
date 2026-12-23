package docsguard_test

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	protocolDir        = "../protocol"
	clientProtocolFile = "../../../client/src/lib/protocol.ts"
	clientMissingFile  = "testdata/protocol_ts_missing.txt"
)

var updateClientMissing = flag.Bool("update-protocol-ts", false, "rewrite "+clientMissingFile)

// TestClientProtocolHasEveryServerField is #7518's guard:
// client/src/lib/protocol.ts is kept in step with the Go views by hand,
// so a field added on the server only is silent on the client.
//
// Each exported struct in internal/protocol is compared with the
// TypeScript interface of the same name. A JSON field the interface
// lacks is reported as `Type.field`; a struct with no interface at all is
// reported once, as `Type`. What is missing on purpose, nearly all of it
// data only the bot seat reads, is listed in testdata/protocol_ts_missing.txt.
// A line there that is no longer missing fails too, so the list shrinks as
// the client catches up. One ending in "pending" does not: a pull request
// whose checks passed before this test existed brings that field.
//
// Only names are compared, not types.
func TestClientProtocolHasEveryServerField(t *testing.T) {
	src, err := os.ReadFile(clientProtocolFile)
	if err != nil {
		t.Fatal(err)
	}
	client := tsInterfaces(string(src))
	server := jsonStructs(t, protocolDir)
	if len(client) < 100 || len(server) < 100 {
		t.Fatalf("found %d client interfaces and %d server structs; the parser has lost its place", len(client), len(server))
	}

	missing := map[string]bool{}
	for name := range server {
		if !ast.IsExported(name) {
			continue
		}
		have, ok := tsFields(client, name, map[string]bool{})
		if !ok {
			missing[name] = true
			continue
		}
		for _, f := range goFields(server, name, map[string]bool{}) {
			if !have[f] {
				missing[name+"."+f] = true
			}
		}
	}

	listed, pending := map[string]bool{}, map[string]bool{}
	raw, err := os.ReadFile(clientMissingFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			l, wait := strings.CutSuffix(l, " pending")
			listed[l], pending[l] = true, wait
		}
	}
	if *updateClientMissing {
		writeClientMissing(t, missing, pending)
		return
	}
	for _, k := range sortedNames(missing) {
		if !listed[k] {
			t.Errorf("%s is sent by the server and missing from %s: add it there, or to internal/docsguard/%s if the client has no use for it", k, "client/src/lib/protocol.ts", clientMissingFile)
		}
	}
	for _, k := range sortedNames(listed) {
		if !missing[k] && !pending[k] {
			t.Errorf("%s is listed in internal/docsguard/%s but is not missing any more: delete the line", k, clientMissingFile)
		}
	}
}

// TestTSInterfacesParses pins the small TypeScript reader the guard uses.
func TestTSInterfacesParses(t *testing.T) {
	got := tsInterfaces(`
// export interface Commented { nope: string }
export interface A extends B, C<number> {
  /** doc: not_a_field: string; { */
  one: string;
  two?: { inner: number; deep?: { x: 1 } }[];
  "three-x": "a;b" | "}";
  readonly four: string; five: number
}
export interface B<P = unknown> { base?: P }
export interface C { c: 1 }
`)
	have, ok := tsFields(got, "A", map[string]bool{})
	if !ok {
		t.Fatal("A not found")
	}
	want := []string{"base", "c", "five", "four", "one", "three-x", "two"}
	if s := sortedNames(have); !reflect.DeepEqual(s, want) {
		t.Errorf("A's fields = %v, want %v", s, want)
	}
	if _, ok := got["Commented"]; ok {
		t.Error("a commented-out interface was read")
	}
}

type tsInterface struct {
	fields  map[string]bool
	extends []string
}

var (
	tsInterfaceHead = regexp.MustCompile(`(?m)^export interface (\w+)(?:<[^{]*?>)?(?:\s+extends\s+([^{]+?))?\s*\{`)
	tsField         = regexp.MustCompile(`^(?:readonly\s+)?(?:"([^"]+)"|(\w+))\??\s*:`)
	tsGenericArgs   = regexp.MustCompile(`<[^<>]*>`)
)

// tsInterfaces reads every `export interface` and its own top-level
// property names.
func tsInterfaces(src string) map[string]tsInterface {
	src = stripTSComments(src)
	out := map[string]tsInterface{}
	for _, m := range tsInterfaceHead.FindAllStringSubmatchIndex(src, -1) {
		in := tsInterface{fields: map[string]bool{}}
		if m[4] >= 0 {
			for _, b := range strings.Split(tsGenericArgs.ReplaceAllString(src[m[4]:m[5]], ""), ",") {
				in.extends = append(in.extends, strings.TrimSpace(b))
			}
		}
		// Split the body into its top-level members: a `;` or a newline at
		// depth 1, outside a string.
		depth, start, quote := 1, m[1], byte(0)
		member := func(end int) {
			if f := tsField.FindStringSubmatch(strings.TrimSpace(src[start:end])); f != nil {
				in.fields[f[1]+f[2]] = true
			}
			start = end + 1
		}
	body:
		for i := m[1]; i < len(src); i++ {
			switch c := src[i]; {
			case quote != 0:
				switch c {
				case '\\':
					i++
				case quote:
					quote = 0
				}
			case c == '"' || c == '\'' || c == '`':
				quote = c
			case c == '{' || c == '(' || c == '[':
				depth++
			case c == '}' || c == ')' || c == ']':
				if depth--; depth == 0 {
					member(i)
					break body
				}
			case depth == 1 && (c == ';' || c == '\n'):
				member(i)
			}
		}
		out[src[m[2]:m[3]]] = in
	}
	return out
}

// tsFields is an interface's fields with those of the interfaces it extends.
func tsFields(all map[string]tsInterface, name string, seen map[string]bool) (map[string]bool, bool) {
	in, ok := all[name]
	if !ok || seen[name] {
		return nil, ok
	}
	seen[name] = true
	out := map[string]bool{}
	for f := range in.fields {
		out[f] = true
	}
	for _, b := range in.extends {
		base, _ := tsFields(all, b, seen)
		for f := range base {
			out[f] = true
		}
	}
	return out, true
}

// stripTSComments blanks comments, leaving strings and line breaks alone.
func stripTSComments(src string) string {
	var b strings.Builder
	quote := byte(0)
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case quote != 0:
			b.WriteByte(c)
			if c == '\\' && i+1 < len(src) {
				i++
				b.WriteByte(src[i])
			} else if c == quote {
				quote = 0
			}
		case strings.HasPrefix(src[i:], "//"):
			for i < len(src) && src[i] != '\n' {
				i++
			}
			b.WriteByte('\n')
		case strings.HasPrefix(src[i:], "/*"):
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return b.String()
			}
			b.WriteString(strings.Repeat("\n", strings.Count(src[i:i+2+end], "\n")))
			i += 2 + end + 1
		default:
			if c == '"' || c == '\'' || c == '`' {
				quote = c
			}
			b.WriteByte(c)
		}
	}
	return b.String()
}

type goStruct struct {
	fields   []string
	embedded []string
}

// jsonStructs reads the package's structs that have at least one JSON
// field, or embed one that might.
func jsonStructs(t *testing.T, dir string) map[string]goStruct {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]goStruct{}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := spec.Type.(*ast.StructType)
			if !ok {
				return true
			}
			var s goStruct
			for _, field := range st.Fields.List {
				name, tagged := "", false
				if field.Tag != nil {
					tag, _ := strconv.Unquote(field.Tag.Value)
					var v string
					v, tagged = reflect.StructTag(tag).Lookup("json")
					name, _, _ = strings.Cut(v, ",")
				}
				if len(field.Names) == 0 && name == "" {
					typ := field.Type
					if p, ok := typ.(*ast.StarExpr); ok {
						typ = p.X
					}
					if id, ok := typ.(*ast.Ident); ok {
						s.embedded = append(s.embedded, id.Name)
					}
					continue
				}
				if !tagged || name == "-" {
					continue
				}
				if name == "" {
					name = field.Names[0].Name
				}
				s.fields = append(s.fields, name)
			}
			if len(s.fields)+len(s.embedded) > 0 {
				out[spec.Name.Name] = s
			}
			return true
		})
	}
	return out
}

func goFields(all map[string]goStruct, name string, seen map[string]bool) []string {
	if seen[name] {
		return nil
	}
	seen[name] = true
	s := all[name]
	out := append([]string(nil), s.fields...)
	for _, e := range s.embedded {
		out = append(out, goFields(all, e, seen)...)
	}
	return out
}

func sortedNames(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func writeClientMissing(t *testing.T, missing, pending map[string]bool) {
	t.Helper()
	lines := sortedNames(missing)
	for _, k := range sortedNames(pending) {
		if pending[k] && !missing[k] {
			lines = append(lines, k+" pending")
		}
	}
	sort.Strings(lines)
	const head = `# What internal/protocol sends and client/src/lib/protocol.ts does not declare
# (#7518, TestClientProtocolHasEveryServerField). "Type" is a struct with no
# interface of that name; "Type.field" is one field. Nearly all of it is data
# only the bot seat reads. Prefer declaring a field in protocol.ts to adding a
# line here. One line each, sorted; from server/, rewrite it with
#   go test ./internal/docsguard -run ClientProtocol -update-protocol-ts
# A line ending in "pending" waits for a pull request opened before this test.
`
	if err := os.WriteFile(clientMissingFile, []byte(head+strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
