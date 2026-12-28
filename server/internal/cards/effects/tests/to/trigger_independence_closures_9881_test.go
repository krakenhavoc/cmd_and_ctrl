package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_9881_test.go — #9881 (judged125): three
// rows the trigger-order check couldn't read asked where the order can't
// change the game. Rhystic Study's "you may draw a card unless that player
// pays {1}" is read like Smothering Tithe's tax (#8736); evoke's sacrifice
// declares its step; Korvold's counter and draw are written with
// primitives that declare theirs. Each still asks beside an item that
// reads or reacts to what it does.

const opponentCastGainProbe = "test-9881-opponent-cast-gain"

func init() {
	// "Whenever an opponent casts a spell, you gain 1 life": a declared
	// step that neither reveals nor decides anything.
	effects.Register(effects.Spec{
		OracleID: opponentCastGainProbe,
		Name:     "Opponent Cast Gain Probe",
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventCast},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return g.IsOpponent(source.Controller, ev.Actor)
			},
			Key:    "Opponent Cast Gain Probe — gain 1 life",
			Effect: effects.Do(effects.GainLife{Amount: 1}),
		}},
	})
}

var (
	taxGainProbe = taxPermanent{"Opponent Cast Gain Probe", "Enchantment", opponentCastGainProbe, 0}
	taxNiv       = taxPermanent{"Niv-Mizzet, Parun", "Legendary Creature — Dragon Wizard", "33666a98-812f-4892-9f8d-33e0cbecc340", 5}
)

// Rhystic Study and Mystic Remora beside a life gain on the same cast: no
// prompt, paid or declined, and a decline draws the card.
func TestRhysticStudyBesideALifeGainDoesNotAsk(t *testing.T) {
	for _, tax := range []taxPermanent{taxStudy, taxRemora} {
		for _, pay := range []bool{false, true} {
			g, caster, taxer, _ := taxTable(t, tax, taxGainProbe)
			if pay {
				effectstest.PushLands(g, caster.ID, 4)
			}
			hand, life := taxer.Hand.Size(), taxer.Life
			effectstest.CastNoncreature(t, g)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("%s pay=%v: asked for an order: %q", tax.name, pay, ch.TriggerOrderWhy)
			}
			asked, _ := settleTaxes(t, g, caster.ID, func(int) bool { return pay })
			if len(asked) != 1 {
				t.Errorf("%s pay=%v: taxes asked %v, want one", tax.name, pay, asked)
			}
			wantDraw := 1
			if pay {
				wantDraw = 0
			}
			if got := taxer.Hand.Size() - hand; got != wantDraw {
				t.Errorf("%s pay=%v: %d cards drawn, want %d", tax.name, pay, got, wantDraw)
			}
			if taxer.Life != life+1 {
				t.Errorf("%s pay=%v: life %d, want %d", tax.name, pay, taxer.Life, life+1)
			}
		}
	}
}

// Still asks: beside Niv-Mizzet, Parun's draw, whose "whenever you draw a
// card, deal 1 damage to any target" reacts to the Study's draw and could
// take a mana creature from the payer before they decide.
func TestRhysticStudyBesideNivMizzetStillAsks(t *testing.T) {
	g, _, _, _ := taxTable(t, taxStudy, taxNiv)
	effectstest.CastNoncreature(t, g)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no order prompt beside Niv-Mizzet")
	}
	t.Logf("asks: %q", ch.TriggerOrderWhy)
}

// Mulldrifter cast for its evoke cost: its "draw two cards" and its evoke
// sacrifice don't ask, and both happen.
func TestEvokedMulldrifterDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushLands(g, me.ID, 3)
	hand := me.Hand.Size()
	id := effectstest.CastWithAltCost(t, g, "Mulldrifter", "Creature — Elemental", effectstest.MulldrifterOracle, "evoke")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if !me.Graveyard.Contains(id) {
		t.Error("the evoked Mulldrifter was not sacrificed")
	}
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("%d cards drawn, want 2", got)
	}
}

// Still asks: beside Blood Artist, whose death trigger the sacrifice makes.
func TestEvokedMulldrifterBesideADeathWatcherStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushLands(g, me.ID, 3)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", effectstest.OracleByName("Blood Artist"), false)
	effectstest.CastWithAltCost(t, g, "Mulldrifter", "Creature — Elemental", effectstest.MulldrifterOracle, "evoke")
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no order prompt beside Blood Artist")
	}
	t.Logf("asks: %q", ch.TriggerOrderWhy)
}

// korvoldTable seats Korvold and the named permanents with the active
// player, and two Bears to sacrifice at once.
func korvoldTable(t *testing.T, names ...string) (g *game.Game, me *game.Player, korvold uuid.UUID, bears []uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	korvold = effectstest.PushCatalogPermanent(g, me.ID, "Korvold, Fae-Cursed King", "Legendary Creature — Dragon Noble", effectstest.OracleByName("Korvold, Fae-Cursed King"), false)
	for _, n := range names {
		effectstest.PushCatalogPermanent(g, me.ID, n, "Creature", effectstest.OracleByName(n), false)
	}
	for i := 0; i < 2; i++ {
		bears = append(bears, effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false))
	}
	effectstest.SettleWithoutPrompts(t, g)
	return g, me, korvold, bears
}

func sacrificeTogether(t *testing.T, g *game.Game, ids []uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.SacrificeAllKeyedForEffect(uuid.Nil, ids, game.KeyedTail{}); err != nil {
			t.Fatalf("SacrificeAllKeyedForEffect: %v", err)
		}
	})
}

func TestKorvoldDeclaresItsCounterAndDraw(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Korvold, Fae-Cursed King"))
	if len(rows) != 2 {
		t.Fatalf("%d rows, want 2", len(rows))
	}
	fp := rows[1].Footprint
	if len(fp) != 2 || fp[0].Kind != game.FootprintCounterOnSource || fp[0].Counter != game.CounterPlusOne || fp[0].N != 1 ||
		fp[1].Kind != game.FootprintDraw || fp[1].N != 1 {
		t.Errorf("Korvold's sacrifice row declares %+v, want a +1/+1 counter on it and one draw", fp)
	}
}

// Two Bears sacrificed at once beside Zulaport Cutthroat: no prompt, and
// Korvold gets both counters and both cards.
func TestKorvoldBesideZulaportDoesNotAsk(t *testing.T) {
	g, me, korvold, bears := korvoldTable(t, "Zulaport Cutthroat")
	hand := me.Hand.Size()
	sacrificeTogether(t, g, bears)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CounterCount(g, korvold, game.CounterPlusOne); got != 2 {
		t.Errorf("Korvold has %d counters, want 2", got)
	}
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("%d cards drawn, want 2", got)
	}
}

// Still asks: with Niv-Mizzet, Parun out, whose "whenever you draw a card"
// reacts to Korvold's draws.
func TestKorvoldBesideADrawWatcherStillAsks(t *testing.T) {
	g, _, _, bears := korvoldTable(t, "Zulaport Cutthroat", "Niv-Mizzet, Parun")
	sacrificeTogether(t, g, bears)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no order prompt beside Niv-Mizzet")
	}
	t.Logf("asks: %q", ch.TriggerOrderWhy)
}
