package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const gathanRaidersOracle = "31ea0a21-9c47-4917-9df9-3469b6e5243d"

func TestGathanRaidersIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(gathanRaidersOracle)
	if !ok || spec.Name != "Gathan Raiders" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// gathanTable casts Gathan Raiders face down for {3} and resolves it, with
// `extra` more cards left in its controller's hand.
func gathanTable(t *testing.T, extra int) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	raiders := effectstest.RfdHandCard(me, "Gathan Raiders", "Creature — Human Warrior", "{3}{R}{R}", gathanRaidersOracle, 3, 3)
	var hand []uuid.UUID
	for i := 0; i < extra; i++ {
		hand = append(hand, effectstest.RfdHandCard(me, "Filler", "Sorcery", "{1}", "", 0, 0))
	}
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, raiders, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, raiders); !ok || !c.FaceDown {
		t.Fatalf("the face-down Raiders is not on the battlefield")
	}
	return g, me, raiders, hand
}

func gathanWantPT(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	c := effectstest.LayeredCard(t, g, id)
	if e := c.Effective(); e.Power != p || e.Toughness != tough {
		t.Fatalf("P/T = %d/%d, want %d/%d", e.Power, e.Toughness, p, tough)
	}
}

// Morph—Discard a card: discarding the last card turns it up hellbent, a
// 5/5 (CR 702.37e, 701.9a).
func TestGathanRaidersTurnsUpByDiscardingIntoHellbent(t *testing.T) {
	g, me, raiders, hand := gathanTable(t, 1)
	if err := g.PerformSpecialAction(me.ID, raiders, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, DiscardID: hand[0]}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if !me.Graveyard.Contains(hand[0]) {
		t.Fatal("the named card was not discarded")
	}
	if c, _ := effectstest.BattlefieldCard(g, raiders); c.FaceDown {
		t.Fatal("the Raiders stayed face down")
	}
	gathanWantPT(t, g, raiders, 5, 5)
}

// With a card still in hand after paying, it is a 3/3.
func TestGathanRaidersWithACardLeftIsA33(t *testing.T) {
	g, me, raiders, hand := gathanTable(t, 2)
	if err := g.PerformSpecialAction(me.ID, raiders, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, DiscardID: hand[1]}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	gathanWantPT(t, g, raiders, 3, 3)
	if !me.Hand.Contains(hand[0]) || me.Hand.Contains(hand[1]) {
		t.Fatal("the wrong card was discarded")
	}
}

// The refusals: no card named, a card not in hand, a card that is in
// another player's hand. A refused action discards nothing.
func TestGathanRaidersRefusesWhatCannotPay(t *testing.T) {
	g, me, raiders, hand := gathanTable(t, 1)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := effectstest.RfdHandCard(opp, "Their Card", "Sorcery", "{1}", "", 0, 0)
	for name, id := range map[string]uuid.UUID{"none": uuid.Nil, "itself": raiders, "their card": theirs} {
		if err := g.PerformSpecialAction(me.ID, raiders, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, DiscardID: id}); err == nil {
			t.Fatalf("%s: turned face up", name)
		}
	}
	if !me.Hand.Contains(hand[0]) || !opp.Hand.Contains(theirs) {
		t.Fatal("a refused action discarded a card")
	}
	if c, _ := effectstest.BattlefieldCard(g, raiders); !c.FaceDown {
		t.Fatal("a refused action turned the Raiders up")
	}
}

// With an empty hand the action is not offered at all.
func TestGathanRaidersIsNotOfferedWithAnEmptyHand(t *testing.T) {
	g, me, raiders, _ := gathanTable(t, 0)
	var offered bool
	g.WithWriteLock(func() {
		c, _ := effectstest.BattlefieldCard(g, raiders)
		offered = len(g.SpecialActionsOfferedLocked(me.ID, c, game.ZoneBattlefield)) > 0
	})
	if offered {
		t.Fatal("turn face up offered with nothing to discard")
	}
	if err := g.PerformSpecialAction(me.ID, raiders, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err == nil {
		t.Fatal("turned face up with nothing to discard")
	}
}
