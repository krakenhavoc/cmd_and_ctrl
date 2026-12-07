package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_09_five_finger_discount_test.go — Five-Finger Discount (S82 seam
// S8-09, #6479): "Put target nonland permanent into your hand. You may
// spend mana as though it were mana of any color the next time you cast
// that card."

const s809FiveFingerOracle = "bbcf8390-b712-4c58-94a3-01acf4663752"

func s809CastFiveFinger(t *testing.T, g *game.Game, me *game.Player, target uuid.UUID) {
	t.Helper()
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{U}{U}")
	effectstest.AvB1Cast(t, g, me, game.Card{Name: "Five-Finger Discount", TypeLine: "Sorcery", ManaCost: "{4}{U}{U}", OracleID: s809FiveFingerOracle},
		game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(target)})
	effectstest.B21SettleStack(t, g)
}

func TestS809FiveFingerDiscountSpendsAnyColorOnTheNextCastOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	blue := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Blue Idol", TypeLine: "Artifact",
		ManaCost: "{1}{U}{U}", Colors: []string{"U"}, Owner: me.ID, Controller: me.ID})
	// A card in hand that Five-Finger Discount did not touch keeps its colours.
	other := effectstest.AvB1Hand(me, game.Card{Name: "Other Idol", TypeLine: "Artifact", ManaCost: "{1}{U}{U}", Colors: []string{"U"}})
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, other, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("red mana paid {1}{U}{U} with no grant")
	}
	g.WithWriteLock(func() { me.ManaPool = nil })

	s809CastFiveFinger(t, g, me, blue)
	if !me.Hand.Contains(blue) {
		t.Fatal("the permanent is not in its owner's hand")
	}
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, other, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the grant reached another card in hand")
	}
	if err := g.CastSpell(me.ID, blue, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("red mana for {1}{U}{U} on the next cast: %v", err)
	}
	effectstest.B21SettleStack(t, g)
	if !g.Battlefield.Contains(blue) {
		t.Fatal("the card did not resolve")
	}

	// The next cast has been made: back in hand, its colours hold again.
	g.WithWriteLock(func() { _ = g.BounceToHandForEffect(blue) })
	if !me.Hand.Contains(blue) {
		t.Fatal("not bounced")
	}
	g.WithWriteLock(func() { me.ManaPool = nil })
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, blue, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the any-colour grant outlived the next cast")
	}
}

func TestS809FiveFingerDiscountGivesNothingForAnotherPlayersCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Idol", TypeLine: "Artifact",
		ManaCost: "{1}{U}{U}", Owner: opp.ID, Controller: opp.ID})
	mine, their := len(me.CastPermissions), len(opp.CastPermissions)
	s809CastFiveFinger(t, g, me, theirs)
	if !opp.Hand.Contains(theirs) || me.Hand.Contains(theirs) {
		t.Fatal("another player's permanent goes to its owner's hand (CR 400.3)")
	}
	if len(me.CastPermissions) != mine || len(opp.CastPermissions) != their {
		t.Errorf("permissions %d→%d (mine), %d→%d (theirs): the clause has no card of yours to reach",
			mine, len(me.CastPermissions), their, len(opp.CastPermissions))
	}
}
