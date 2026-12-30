package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// krrik_convoke_claim_test.go — tap124 (#9534, after tap88): with K'rrik, Son of
// Yawgmoth out, a convoke spell whose {B} symbols are claimed by life
// lets the convoking creatures pay its generic instead. CR 702.51a:
// "each creature you tap while casting this spell pays for {1} or one
// mana of that creature's color".

const lethalSchemeOracle = "c4660b3c-a234-4a3e-83e7-e2fa9d556685"

// krrikSchemeBoard is seat 0's main phase with K'rrik (black), one
// other black creature, no lands, Lethal Scheme ({2}{B}{B}, convoke) in
// hand and an opponent's creature to target.
func krrikSchemeBoard(t *testing.T) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	krrik := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "K'rrik, Son of Yawgmoth", OracleID: effectstest.E2KrrikOracle,
		TypeLine: "Legendary Creature — Phyrexian Horror Minion", Colors: []string{"B"},
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	other := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Black Creature", TypeLine: "Creature — Zombie", Colors: []string{"B"},
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	victim := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Victim", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID,
	})
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Lethal Scheme", TypeLine: "Instant", ManaCost: "{2}{B}{B}",
		Colors: []string{"B"}, OracleID: lethalSchemeOracle, Owner: me.ID, Controller: me.ID})
	return g, me, spell, []uuid.UUID{krrik, other}, victim
}

// The headline: both black creatures pay {2}, and 4 life pays {B}{B}.
func TestKrrikLethalSchemeConvokesTheGenericUnderAClaim(t *testing.T) {
	g, me, spell, taps, victim := krrikSchemeBoard(t)
	life := me.Life
	err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, TapIDs: taps, PhyrexianLife: 2,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}})
	if err != nil {
		t.Fatalf("Lethal Scheme convoked by two black creatures, {B}{B} by life: %v", err)
	}
	if !g.Stack.Contains(spell) {
		t.Fatal("the cast is not on the stack")
	}
	if me.Life != life-2*game.PhyrexianLifePerSymbol {
		t.Errorf("life = %d, want %d", me.Life, life-2*game.PhyrexianLifePerSymbol)
	}
}

// One symbol by life: one creature pays a {B}, the other a {1}, and
// with no lands the last {1} is unpaid, so the cast is refused for the
// mana and costs no life.
func TestKrrikLethalSchemeOneClaimStillShortWithoutLands(t *testing.T) {
	g, me, spell, taps, victim := krrikSchemeBoard(t)
	life := me.Life
	err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, TapIDs: taps, PhyrexianLife: 1,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}})
	if err == nil {
		t.Fatal("{2}{B}{B} with two convokers and one claim paid with no lands")
	}
	if me.Life != life {
		t.Errorf("a refused cast cost %d life", life-me.Life)
	}
}

// Guard: with no claim the creatures still convoke the {B}{B}, and two
// Swamps' worth of mana pays the {2}.
func TestKrrikLethalSchemeWithoutAClaimConvokesTheBlack(t *testing.T) {
	g, me, spell, taps, victim := krrikSchemeBoard(t)
	life := me.Life
	me.ManaPool.AddMana(game.ManaToken{Color: "R"}, game.ManaToken{Color: "R"})
	err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, TapIDs: taps,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}})
	if err != nil {
		t.Fatalf("Lethal Scheme convoked by two black creatures with {R}{R} floating: %v", err)
	}
	if me.Life != life {
		t.Errorf("a cast with no claim cost %d life", life-me.Life)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want the {R}{R} spent on {2}", n)
	}
}
