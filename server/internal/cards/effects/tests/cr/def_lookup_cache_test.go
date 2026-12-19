package testscr

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7006: LookupDef through the key-identity cache answers what the map
// answers, for the key the cache filled and for an equal key in other
// bytes, and a FileDef or ForgetDef after a lookup is seen by the next.
func TestCachedLookupDefAnswersAsTheMap(t *testing.T) {
	const key = "fixture-7006-cache"
	first := &game.CardDef{}
	effects.FileDef(key, first)
	t.Cleanup(func() { effects.ForgetDef(key) })

	// Another string with the same bytes, at another address.
	other := strings.Clone(key)
	for range 3 {
		if effects.LookupDef(key) != first || effects.LookupDef(other) != first {
			t.Fatalf("lookup of a filed key missed its definition")
		}
	}
	second := &game.CardDef{}
	effects.FileDef(key, second)
	if effects.LookupDef(key) != second || effects.LookupDef(other) != second {
		t.Fatalf("a re-filed definition was answered from the cache")
	}
	effects.ForgetDef(key)
	if effects.LookupDef(key) != nil || effects.LookupDef(other) != nil {
		t.Fatalf("a forgotten definition was answered from the cache")
	}
	effects.FileDef(key, first)
	if effects.LookupDef(key) != first {
		t.Fatalf("a definition filed after a nil answer was not seen")
	}
	if effects.LookupDef("") != effects.LookupDefUncached("") {
		t.Fatalf("the empty key")
	}
}

// Many goroutines, many keys, a table smaller than the keys: every
// answer is the map's (run under -race in CI).
func TestCachedLookupDefConcurrent(t *testing.T) {
	keys := make([]string, 0, 3*effects.DefCacheSlots/2)
	for i := range cap(keys) {
		k := "fixture-7006-" + strings.Repeat("x", i%7) + string(rune('a'+i%26)) + strconv.Itoa(i)
		keys = append(keys, k)
		effects.FileDef(k, &game.CardDef{})
	}
	t.Cleanup(func() {
		for _, k := range keys {
			effects.ForgetDef(k)
		}
	})
	var wg sync.WaitGroup
	for w := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := range 4 {
				for i := range keys {
					k := keys[(i*(w+1)+r)%len(keys)]
					if effects.LookupDef(k) != effects.Defs[k] {
						t.Errorf("key %s answered other than the map", k)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
}

// The cache is current only because every write of Defs bumps its
// generation: no Go file under internal/ or cmd/ writes or deletes an
// entry of Defs except FileDef and ForgetDef.
func TestDefsAreWrittenOnlyThroughFileDef(t *testing.T) {
	write := regexp.MustCompile(`(^|[^A-Za-z0-9_])(effects\.)?Defs\[[^\]]*\]\s*=[^=]|delete\(\s*(effects\.)?Defs\s*,`)
	root := serverRoot(t)
	var bad []string
	walk := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "../../testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Contains(src, []byte("Defs")) {
			return nil
		}
		for i, line := range strings.Split(string(src), "\n") {
			if !write.MatchString(line) {
				continue
			}
			if strings.HasSuffix(path, filepath.Join("effects", "carddef.go")) {
				continue
			}
			bad = append(bad, path+":"+strconv.Itoa(i+1)+": "+strings.TrimSpace(line))
		}
		return nil
	}
	for _, dir := range []string{"internal", "cmd"} {
		if err := filepath.WalkDir(filepath.Join(root, dir), walk); err != nil {
			t.Fatal(err)
		}
	}
	if len(bad) > 0 {
		t.Fatalf("Defs written outside FileDef/ForgetDef, which LookupDef's cache would not see:\n%s", strings.Join(bad, "\n"))
	}
}

// serverRoot is the module root (server/), found from the test's
// directory by its go.mod.
func serverRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the test")
		}
		dir = parent
	}
}

// BenchmarkLookupDef is #7006's lookup: a catalog-sized map (35,000
// definitions) and a board's worth of cards (300) asked in turn, each
// card's key the string the card carries. "cached" is LookupDef,
// "map" the lookup before #7006.
func BenchmarkLookupDef(b *testing.B) {
	const catalog, board = 35000, 300
	keys := make([]string, catalog)
	for i := range keys {
		keys[i] = "bench-7006-" + strconv.Itoa(i*7919%100000) + "-0000-0000-000000000000"
		if _, ok := effects.Defs[keys[i]]; !ok {
			effects.FileDef(keys[i], &game.CardDef{})
		}
	}
	b.Cleanup(func() {
		for _, k := range keys {
			effects.ForgetDef(k)
		}
	})
	cards := make([]string, board)
	for i := range cards {
		cards[i] = strings.Clone(keys[(i*101)%catalog])
	}
	for _, mode := range []struct {
		name   string
		lookup func(string) *game.CardDef
	}{{"cached", effects.LookupDef}, {"map", effects.LookupDefUncached}} {
		b.Run(mode.name, func(b *testing.B) {
			for i := range b.N {
				if mode.lookup(cards[i%board]) == nil {
					b.Fatal("missing")
				}
			}
		})
	}
}
