package game

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Every Game field is either rewound by RestoreFrom, put back to rest by
// RestoreAfterPanic, or on this list with the reason it may stand after
// a mutation that panicked (#7507).
func TestRestoreAfterPanicAccountsForEveryField(t *testing.T) {
	stands := map[string]string{
		"mu":                     "the lock itself; every unlock is deferred (TestGameLockIsReleasedByDefer)",
		"wallClock":              "the table clock is live state an undo keeps; its writes are single assignments",
		"logProjection":          "a fold of the event log, refolded when eventLogGen moves, which RestoreFrom bumps",
		"cardIndex":              "a hint checked against the live zone on every read",
		"tableRollNext":          "carried forward by an undo too, so a roll is never replayed",
		"tableRolls":             "RestoreFrom emits them again",
		"simulating":             "only ever set on a throwaway copy",
		"openingHands":           "read once, by the deal; practice tables only",
		"libraryTopWatch":        "re-armed by the layer pass RestoreFrom forces",
		"calendarHourWatch":      "re-armed by the layer pass RestoreFrom forces",
		"recomputeCount":         "a test instrument",
		"testReplacements":       "a test hook",
		"noLoopCycle":            "a test knob, never set in production (ADR 0253)",
		"nextReplacementEventID": "an id mint; a gap is harmless",
	}
	src, err := os.ReadFile("clone.go")
	if err != nil {
		t.Fatal(err)
	}
	own, err := os.ReadFile("panic_recovery.go")
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(src), "func (g *Game) RestoreFrom(")
	if !ok {
		t.Fatal("RestoreFrom not found in clone.go")
	}
	body, _, _ = strings.Cut(body, "\n}\n")
	body += string(own)
	body = regexp.MustCompile(`//[^\n]*`).ReplaceAllString(body, "")

	typ := reflect.TypeOf(Game{})
	seen := map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		seen[name] = true
		handled := regexp.MustCompile(`\bg\.` + name + `\b`).MatchString(body)
		if _, listed := stands[name]; handled && listed {
			t.Errorf("%s is handled and also on the stands list; drop it from the list", name)
		} else if !handled && !listed {
			t.Errorf("Game.%s: after a panic it keeps whatever the half-done mutation left. Rewind it in RestoreFrom, reset it in RestoreAfterPanic, or say here why it may stand", name)
		}
	}
	for name := range stands {
		if !seen[name] {
			t.Errorf("%s is on the stands list but is not a Game field", name)
		}
	}
}

// A panic under the game's lock must not leave it held: the room that
// panicked is closed or rolled back, and either would then hang on it.
func TestGameLockIsReleasedByDefer(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	unlock := regexp.MustCompile(`\bg\.mu\.R?Unlock\(\)`)
	// The two in rlockFresh, which hands the lock to its caller and
	// releases it itself on a panic.
	allowed := map[string]int{"game.go": 2}
	scanned := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		scanned++
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		bare := 0
		for _, line := range strings.Split(string(src), "\n") {
			code, _, _ := strings.Cut(line, "//")
			if unlock.MatchString(code) && !strings.Contains(code, "defer ") {
				bare++
			}
		}
		if bare != allowed[f] {
			t.Errorf("%s has %d g.mu unlocks that are not deferred, want %d: a panic before one leaves the game locked for good (#7507)", f, bare, allowed[f])
		}
	}
	if scanned < 100 {
		t.Fatalf("scanned %d files; the guard is not looking at the package", scanned)
	}
}

// A read whose layer refresh panics leaves the game unlocked. The hook
// stands for a card's static ability, which the refresh runs under the
// write lock.
func TestReadSnapshotPanicLeavesTheGameUnlocked(t *testing.T) {
	prev := CatalogStaticAbilities
	defer func() { CatalogStaticAbilities = prev }()

	g := NewGame()
	CatalogStaticAbilities = func(string) []StaticAbility { panic("a static ability") }
	g.WithWriteLock(func() {
		g.Battlefield.Cards = append(g.Battlefield.Cards, Card{InstanceID: uuid.New(), OracleID: uuid.NewString(), TypeLine: "Creature"})
		g.layerVersion.Add(1)
	})
	func() {
		defer func() {
			if got := recover(); got != "a static ability" {
				t.Errorf("recovered %v, want the static ability's panic", got)
			}
		}()
		g.ReadSnapshot(func() { t.Error("the read ran; the refresh did not panic") })
	}()
	if !g.mu.TryLock() {
		t.Fatal("the game is still locked after the panic")
	}
	g.mu.Unlock()
}
