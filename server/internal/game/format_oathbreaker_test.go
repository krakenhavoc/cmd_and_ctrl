package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// format_oathbreaker_test.go: an Oathbreaker table (#8522). The table
// side of the deck slice: the format row, and the signature spell seated
// in the command zone beside its Oathbreaker and kept through a snapshot.
// The casting rules are the engine slice's.

// buildOathbreakerDeck is 60 cards: a planeswalker Oathbreaker, its
// signature spell and 58 others.
func buildOathbreakerDeck(name string) []Card {
	deck := make([]Card, 0, 60)
	walker := NewCommander(name, uuid.Nil)
	walker.TypeLine = "Legendary Planeswalker — Chandra"
	spell := NewCommander(name+"'s Bolt", uuid.Nil)
	spell.TypeLine = "Instant"
	spell.IsSignatureSpell = true
	deck = append(deck, walker, spell)
	for i := 0; i < 58; i++ {
		deck = append(deck, NewCard(fmt.Sprintf("Filler Card %d", i+1), uuid.Nil))
	}
	return deck
}

func newOathbreakerGame(t *testing.T) *Game {
	t.Helper()
	g := NewGame()
	setFormat(t, g, FormatOathbreaker)
	for i := range 2 {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildOathbreakerDeck(fmt.Sprintf("Walker %d", i+1))); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	return g
}

func TestOathbreakerTableStartsAtTwentyLife(t *testing.T) {
	g := newOathbreakerGame(t)
	if got := g.Settings.EffectiveFormat(); got != FormatOathbreaker {
		t.Fatalf("format = %q", got)
	}
	if g.Settings.StartingLife != 20 || g.SeatCap() != MaxPlayers {
		t.Errorf("starting life %d, seats %d; want 20 and %d", g.Settings.StartingLife, g.SeatCap(), MaxPlayers)
	}
	for _, p := range g.Seats {
		if p.Life != 20 {
			t.Errorf("%s starts at %d life", p.Name, p.Life)
		}
	}
}

func TestSignatureSpellSeatsInTheCommandZone(t *testing.T) {
	g := newOathbreakerGame(t)
	for _, p := range g.Seats {
		if p.Command.Size() != 2 || p.Library.Size() != 58 || p.StartingDeckSize != 60 {
			t.Fatalf("%s: command %d, library %d, deck %d", p.Name, p.Command.Size(), p.Library.Size(), p.StartingDeckSize)
		}
		var walkers, spells int
		for _, c := range p.Command.Cards {
			switch {
			case c.IsSignatureSpell && c.IsCommander:
				spells++
			case c.IsCommander && !c.IsSignatureSpell:
				walkers++
			default:
				t.Errorf("%s: command-zone card %+v", p.Name, c)
			}
		}
		if walkers != 1 || spells != 1 {
			t.Errorf("%s: %d Oathbreakers and %d signature spells", p.Name, walkers, spells)
		}
	}
}

// The flag is additive within the snapshot version (#522): it round-trips,
// and a file without it restores with no signature spell.
func TestSignatureSpellSurvivesASnapshot(t *testing.T) {
	g := newOathbreakerGame(t)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if restored.Settings.EffectiveFormat() != FormatOathbreaker {
		t.Errorf("format after restore = %q", restored.Settings.EffectiveFormat())
	}
	count := func(g *Game) int {
		n := 0
		for _, p := range g.Seats {
			for _, c := range p.Command.Cards {
				if c.IsSignatureSpell {
					n++
				}
			}
		}
		return n
	}
	if got := count(restored); got != 2 {
		t.Errorf("signature spells after restore = %d, want 2", got)
	}
	// A Commander game's cards write no key at all.
	plain := NewGame()
	if _, err := plain.AddPlayer("P1", buildTestDeck("Commander 1")); err != nil {
		t.Fatal(err)
	}
	plainRaw, err := json.Marshal(plain.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(plainRaw, []byte(`"isSignatureSpell"`)) {
		t.Error("a Commander snapshot carries isSignatureSpell")
	}
}
