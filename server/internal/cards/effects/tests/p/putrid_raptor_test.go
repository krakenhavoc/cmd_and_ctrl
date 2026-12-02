package testsp

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const putridRaptorOracle = "31b43ad8-a20b-4948-bfd2-56d7fe1a78f0"

func TestPutridRaptorIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(putridRaptorOracle)
	if !ok || spec.Name != "Putrid Raptor" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// putridRaptorTable casts Putrid Raptor face down and resolves it, with a
// Zombie card and a non-Zombie card left in hand.
func putridRaptorTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	raptor := effectstest.RfdHandCard(me, "Putrid Raptor", "Creature — Zombie Dinosaur Beast", "{4}{B}{B}", putridRaptorOracle, 4, 4)
	zombie := effectstest.RfdHandCard(me, "Gravedigger Test", "Creature — Zombie", "{3}{B}", "", 2, 2)
	other := effectstest.RfdHandCard(me, "Bear Test", "Creature — Bear", "{1}{G}", "", 2, 2)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, raptor, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, raptor); !ok || !c.FaceDown {
		t.Fatalf("the face-down Raptor is not on the battlefield")
	}
	return g, me, raptor, zombie, other
}

// Morph—Discard a Zombie card: a non-Zombie card can't pay it; a Zombie
// card does, and the Raptor is a 4/4.
func TestPutridRaptorTurnsUpByDiscardingAZombieCard(t *testing.T) {
	g, me, raptor, zombie, other := putridRaptorTable(t)
	if err := g.PerformSpecialAction(me.ID, raptor, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, DiscardID: other}); err == nil {
		t.Fatal("turned face up by discarding a non-Zombie card")
	}
	if !me.Hand.Contains(other) {
		t.Fatal("the refused card left the hand")
	}
	if err := g.PerformSpecialAction(me.ID, raptor, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, DiscardID: zombie}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if !me.Graveyard.Contains(zombie) || !me.Hand.Contains(other) {
		t.Fatal("the Zombie card was not the one discarded")
	}
	c := effectstest.LayeredCard(t, g, raptor)
	if c.FaceDown {
		t.Fatal("the Raptor stayed face down")
	}
	if e := c.Effective(); e.Power != 4 || e.Toughness != 4 {
		t.Fatalf("P/T = %d/%d, want 4/4", e.Power, e.Toughness)
	}
}

// The picker lists only the Zombie card, and with none in hand the
// turn-up is not offered.
func TestPutridRaptorOffersOnlyZombieCards(t *testing.T) {
	g, me, raptor, zombie, other := putridRaptorTable(t)
	var opts []string
	found := false
	v := protocol.ViewOfGameFor(g, me.ID.String())
	for _, c := range v.Battlefield.Cards {
		if c.InstanceID != raptor.String() {
			continue
		}
		for _, sa := range c.SpecialActions {
			if sa.Kind == string(game.SpecialActionTurnFaceUp) {
				found = true
				opts = sa.DiscardOptions
				if sa.Label != "Turn face up — discard a Zombie card" {
					t.Errorf("label %q", sa.Label)
				}
			}
		}
	}
	if !found || len(opts) != 1 || opts[0] != zombie.String() || slices.Contains(opts, other.String()) {
		t.Fatalf("turn-up offered %v with discard options %v, want only the Zombie card", found, opts)
	}
	g.WithWriteLock(func() { me.Hand.Remove(zombie) })
	v = protocol.ViewOfGameFor(g, me.ID.String())
	for _, c := range v.Battlefield.Cards {
		if c.InstanceID != raptor.String() {
			continue
		}
		for _, sa := range c.SpecialActions {
			if sa.Kind == string(game.SpecialActionTurnFaceUp) {
				t.Errorf("turn-up offered with no Zombie card in hand: %+v", sa)
			}
		}
	}
}
