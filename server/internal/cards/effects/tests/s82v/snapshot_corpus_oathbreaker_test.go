package testss82v

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// corpusOathbreakerSignatureSpellHome is #8522's restore point (ADR 0249):
// a two-seat Oathbreaker table where seat 0 has cast its Oathbreaker and
// then its signature spell once. The spell resolved and went home, so the
// command zone holds a card with isSignatureSpell, and the seat's
// commanderCasts has one entry for each card: two separate taxes. The
// decks are 12 cards, like NewCorpusGame's, to keep the file small: the
// 60-card rule is the lobby's deck check, and Start does not ask it.
func corpusOathbreakerSignatureSpellHome(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	f := game.FormatOathbreaker
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Format: &f}); err != nil {
		t.Fatalf("setup: UpdateSettings: %v", err)
	}
	for i, name := range []string{"P1", "P2"} {
		deck := []game.Card{
			{
				InstanceID: uuid.New(), Name: fmt.Sprintf("Test Oathbreaker %d", i+1),
				TypeLine: "Legendary Planeswalker — Test", ManaCost: "{1}", StartingLoyalty: 3,
				IsCommander: true,
			},
			{
				InstanceID: uuid.New(), Name: fmt.Sprintf("Test Signature Spell %d", i+1),
				TypeLine: "Instant", ManaCost: "{1}", IsCommander: true,
			},
		}
		for range 10 {
			deck = append(deck, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"})
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatalf("setup: AddPlayer: %v", err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(522, 6)); err != nil {
		t.Fatalf("setup: StartWithSource: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("setup: KeepHand: %v", err)
		}
	}
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	var ob, sig uuid.UUID
	for _, c := range me.Command.Cards {
		if c.SignatureSpell() {
			sig = c.InstanceID
		} else if c.IsCommander {
			ob = c.InstanceID
		}
	}
	if ob == uuid.Nil || sig == uuid.Nil {
		t.Fatalf("setup: command zone %v lacks an Oathbreaker or a signature spell", me.Command.Cards)
	}
	g.WithWriteLock(func() {
		for range 2 {
			me.ManaPool.AddMana(game.ManaToken{Color: "C"})
		}
	})
	for _, id := range []uuid.UUID{ob, sig} {
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "command"}); err != nil {
			t.Fatalf("setup: CastSpell: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !g.Battlefield.Contains(ob) || !me.Command.Contains(sig) {
		t.Fatal("setup: want the Oathbreaker on the battlefield and the signature spell home")
	}
	if me.CommanderCasts[ob] != 1 || me.CommanderCasts[sig] != 1 {
		t.Fatalf("setup: casts %v, want one of each", me.CommanderCasts)
	}
	return g
}
