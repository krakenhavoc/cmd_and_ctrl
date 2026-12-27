package testsa

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap82_commander_float_test.go — tap82 (#9154), from an audit of
// the auto-tapper beside commanders in the command zone, at 3- and
// 5-colour tables. tap76's float step (floatCostedOneMoreLocked) taps one
// more source so a Signet chain's spare mana floats for a held card, but it
// asked the costed planner only for the payment's cost plus the held
// card's pips. When the float is to pay the held card's generic (a partner's
// {1}, a commander's tax), that bigger cost books the land the held card's
// colour needs too: two taps more, past the bound. The cost alone is now
// planned again with each planned permanent left out in turn.

var (
	tap82Palace = tap74Source{"Opulent Palace", "Land", effectstest.B03OpulentPalaceOracle}
	tap82Dimir  = tap74Source{"Dimir Signet", "Artifact", effectstest.DimirSignetOracle}
	tap82Island = tap74Source{"Island", "Basic Land — Island", ""}
	tap82Swamp  = tap74Source{"Swamp", "Basic Land — Swamp", ""}
)

// tap82Commander puts a Sultai commander costing `cost` in seat 0's
// command zone, already cast `casts` times.
func tap82Commander(g *game.Game, me *game.Player, name, cost string, casts int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Command.PushTop(game.Card{
			InstanceID: id, ScryfallID: uuid.NewString(), OracleID: uuid.NewString(),
			Name: name, TypeLine: "Legendary Creature — Human", ManaCost: cost,
			ColorIdentity: strings.Split("UBG", ""), Owner: me.ID, Controller: me.ID,
			IsCommander: true, Power: 2, Toughness: 2,
		})
		me.CommanderCasts[id] = casts
	})
	return id
}

func tap82Cast(t *testing.T, g *game.Game, me *game.Player, card uuid.UUID, zone, what string) {
	t.Helper()
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, AutoTap: true, FromZone: zone}); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

// Partners: the {B}{B} one is cast first. Swamp and Island → Dimir Signet
// pay it and float {U}; Opulent Palace's {G} and the {U} pay the {1}{G} one.
func TestTap82PartnerFloatsTheOtherPartnersGeneric(t *testing.T) {
	g, me, ids := tap74Board(t, tap82Palace, tap82Dimir, tap82Island, tap82Swamp)
	first := tap82Commander(g, me, "Probe Partner of Night", "{B}{B}", 0)
	second := tap82Commander(g, me, "Probe Partner of Leaves", "{1}{G}", 0)
	tap82Cast(t, g, me, first, "command", "the {B}{B} partner")
	if tap74Tapped(g, ids["Opulent Palace"]) {
		t.Error("Opulent Palace was tapped for {B}{B}: the other partner's {G} is gone")
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, second) {
		t.Fatalf("the {1}{G} partner is not offered (pool %v)", me.ManaPool)
	}
	tap82Cast(t, g, me, second, "command", "the {1}{G} partner")
}

// A {G} commander cast once costs {2}{G}. A {B}{B} sorcery is paid with the
// Swamp and an Island → Dimir Signet, and the {U} it floats pays part of
// the tax.
func TestTap82SignetFloatPaysACommandersTax(t *testing.T) {
	g, me, ids := tap74Board(t, tap82Palace, tap82Dimir, tap82Island, tap82Swamp, tap82Island)
	cmd := tap82Commander(g, me, "Probe Commander", "{G}", 1)
	spell := effectstest.HandCardOf(g, me, "Probe Sorcery", "Sorcery", "{B}{B}", "")
	tap82Cast(t, g, me, spell, "", "the {B}{B} sorcery")
	if tap74Tapped(g, ids["Opulent Palace"]) {
		t.Error("Opulent Palace was tapped for {B}{B}: the commander's {G} is gone")
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, cmd) {
		t.Fatalf("the commander is not offered at {2}{G} (pool %v)", me.ManaPool)
	}
	tap82Cast(t, g, me, cmd, "command", "the commander")
}

// Guard: with the commander cast twice ({4}{G}) nothing pays both, so the
// {B}{B} is paid with two taps and nothing floats.
func TestTap82NoFloatForACommanderTheBoardCannotPay(t *testing.T) {
	g, me, _ := tap74Board(t, tap82Palace, tap82Dimir, tap82Island, tap82Swamp, tap82Island)
	tap82Commander(g, me, "Probe Commander", "{G}", 2)
	spell := effectstest.HandCardOf(g, me, "Probe Sorcery", "Sorcery", "{B}{B}", "")
	tap82Cast(t, g, me, spell, "", "the {B}{B} sorcery")
	tapped := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Tapped {
			tapped++
		}
	}
	if tapped != 2 || me.ManaPool.Total() != 0 {
		t.Errorf("%d permanents tapped, %d mana floating; want 2 and 0", tapped, me.ManaPool.Total())
	}
}
