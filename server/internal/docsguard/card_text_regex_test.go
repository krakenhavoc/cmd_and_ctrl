package docsguard_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const cardTextRegexFile = "testdata/card_text_regexes.txt"

// cardTextRegexDirs are the packages that read card text with patterns:
// the trigger-order suggestions, the target hints and the bot.
var cardTextRegexDirs = []string{"protocol", "legal", "aiseat/heuristic"}

// TestCardTextRegexesOnlyFall is #7519's ratchet. The bot and the
// trigger-order suggestions read card text with regular expressions, so
// rewording a label can silently change a suggestion or a bot's play. The
// alternative is a fact declared on the card (`Purpose`, ADR 0126).
//
// testdata/card_text_regexes.txt pins how many patterns each file of those
// packages compiles. A file above its line, or a file with patterns and no
// line, fails: declare the fact on the card instead. A file below its line
// fails until the line is lowered, so the count cannot climb back. The pins
// are per file so that two branches that each remove one merge cleanly.
//
// A line ending in "pending" allows its count without requiring it: a pull
// request whose checks passed before this test existed brings it.
func TestCardTextRegexesOnlyFall(t *testing.T) {
	pinned, pending := map[string]int{}, map[string]bool{}
	raw, err := os.ReadFile(cardTextRegexFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if l = strings.TrimSpace(l); l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		l, wait := strings.CutSuffix(l, " pending")
		file, n, ok := strings.Cut(l, " ")
		count, err := strconv.Atoi(n)
		if !ok || err != nil || count < 1 {
			t.Fatalf("%s: %q is not \"<file> <count>\"", cardTextRegexFile, l)
		}
		pinned[file], pending[file] = count, wait
	}

	found := map[string]int{}
	for _, dir := range cardTextRegexDirs {
		files, err := filepath.Glob(filepath.Join("..", dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no Go files in %s (%v)", dir, err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			if n := regexCompiles(t, path); n > 0 {
				found[dir+"/"+filepath.Base(path)] = n
			}
		}
	}

	files := map[string]bool{}
	for f := range pinned {
		files[f] = true
	}
	for f := range found {
		files[f] = true
	}
	for _, f := range sortedNames(files) {
		switch have, want := found[f], pinned[f]; {
		case have > want:
			t.Errorf("internal/%s compiles %d regular expressions, %d are allowed: declare the fact on the card (`Purpose`, ADR 0126) instead of reading its text", f, have, want)
		case have < want && !pending[f]:
			t.Errorf("internal/%s compiles %d regular expressions, down from %d: lower its line in internal/docsguard/%s (delete it at 0)", f, have, want, cardTextRegexFile)
		}
	}
}

// regexCompiles counts calls to the regexp package's functions that take a
// pattern.
func regexCompiles(t *testing.T, path string) int {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	name := ""
	for _, imp := range f.Imports {
		if imp.Path.Value == `"regexp"` {
			name = "regexp"
			if imp.Name != nil {
				name = imp.Name.Name
			}
		}
	}
	if name == "" {
		return 0
	}
	n := 0
	ast.Inspect(f, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); !ok || id.Name != name {
			return true
		}
		switch sel.Sel.Name {
		case "Compile", "MustCompile", "CompilePOSIX", "MustCompilePOSIX", "Match", "MatchString", "MatchReader":
			n++
		}
		return true
	})
	return n
}
