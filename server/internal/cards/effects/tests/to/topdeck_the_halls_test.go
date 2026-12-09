package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsto "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/to"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// topdeck_the_halls_test.go — Topdeck the Halls (S82 gap9, owner answer
// Q26 a, #6479): decorated cards in hand have miracle {S}, and an upkeep
// win at twelve decorated permanents.

func TestTopdeckTheHallsIsRegisteredWithItsReading(t *testing.T) {
	spec, ok := effects.Lookup(cardsto.TopdeckTheHallsOracleID)
	if !ok || spec.Name != "Topdeck the Halls" {
		t.Fatal("Topdeck the Halls is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
		t.Errorf("completeness %s, caveats %v; want the one reading caveat", spec.Completeness, spec.Caveats)
	}
	def := effects.BuildDef(spec)
	reveals, others := 0, 0
	for _, tr := range def.Triggered {
		if tr.Key == game.GrantedMiracleTriggerLabel {
			reveals++
		} else {
			others++
		}
	}
	if reveals != 1 || others != 1 {
		t.Errorf("triggers: %d granted-miracle reveals and %d others, want 1 and 1", reveals, others)
	}
}

// drawDecorated puts a card on top of seat's library, decorated or not,
// and walks into that seat's draw step so it is drawn.
func drawDecorated(t *testing.T, g *game.Game, seat int, name, typeLine, cost string, decorated bool) uuid.UUID {
	t.Helper()
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	p := g.Seats[seat]
	id := uuid.New()
	c := game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID}
	if decorated {
		c.Printed = &game.PrintedFacts{SetCode: "hho", Promo: true, Decorated: true}
	} else {
		c.Printed = &game.PrintedFacts{SetCode: "m10"}
	}
	g.WithWriteLock(func() { p.Library.PushTop(c) })
	for g.Turn.Step != game.StepDraw {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep to the draw step: %v", err)
		}
	}
	if !p.Hand.Contains(id) {
		t.Fatalf("%s was not drawn", name)
	}
	return id
}

func addSnow(g *game.Game, p *game.Player, color string) {
	g.WithWriteLock(func() {
		p.ManaPool = append(p.ManaPool, game.ManaToken{Color: color, SourceKinds: game.ManaSourceSnow | game.ManaSourceLand})
	})
}

// A decorated sorcery drawn first is revealed and cast for {S}: ordinary
// mana does not pay it, one snow mana does.
func TestTopdeckTheHallsDecoratedCardIsCastForOneSnow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Topdeck the Halls", "Enchantment", cardsto.TopdeckTheHallsOracleID, false)
	spell := drawDecorated(t, g, 1, "Pyre Sweep", "Sorcery", "{4}{R}{R}", true)
	effectstest.RevealAndResolve(t, g, me)
	if !effectstest.HasMiracleGrantUnder(me, spell, game.AltCostKeyGrantedMiracle) {
		t.Fatal("the resolved trigger granted no miracle cast")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}"); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedMiracle}); err == nil {
		t.Fatal("miracle {S} was paid with non-snow mana")
	}
	g.WithWriteLock(func() { me.ManaPool = nil })
	addSnow(g, me, "R")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedMiracle}); err != nil {
		t.Fatalf("the miracle {S} cast: %v", err)
	}
	if me.Hand.Contains(spell) {
		t.Error("the cast card is still in hand")
	}
}

// A plain (undecorated) printing gets no reveal and no {S} cast.
func TestTopdeckTheHallsPlainCardGetsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Topdeck the Halls", "Enchantment", cardsto.TopdeckTheHallsOracleID, false)
	spell := drawDecorated(t, g, 1, "Pyre Sweep", "Sorcery", "{4}{R}{R}", false)
	if effectstest.MiraclePrompt(g, me.ID) != nil {
		t.Error("an undecorated card was offered a miracle reveal")
	}
	addSnow(g, me, "R")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedMiracle}); err == nil {
		t.Error("an undecorated card was cast for miracle {S}")
	}
}

// pushDecoratedPermanents puts n decorated permanents under owner.
func pushDecoratedPermanents(g *game.Game, owner uuid.UUID, n int) []uuid.UUID {
	var ids []uuid.UUID
	for i := 0; i < n; i++ {
		ids = append(ids, effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Bauble", TypeLine: "Artifact", Owner: owner, Controller: owner,
			Printed: &game.PrintedFacts{SetCode: "sld", Decorated: true},
		}))
	}
	return ids
}

// Twelve decorated permanents win in your upkeep; eleven (plus undecorated
// permanents and a token, which has no printing) do not.
func TestTopdeckTheHallsWinsAtTwelveDecoratedPermanents(t *testing.T) {
	for _, n := range []int{11, 12} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Topdeck the Halls", "Enchantment", cardsto.TopdeckTheHallsOracleID, 0, 0)
		pushDecoratedPermanents(g, me.ID, n)
		for i := 0; i < 3; i++ {
			effectstest.B12Permanent(g, me.ID, "Plain Rock", "Artifact")
		}
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Treasure", TypeLine: "Token Artifact — Treasure", TokenCard: true, Owner: me.ID, Controller: me.ID,
		})
		effectstest.WalkToUpkeepOfSeat0(t, g)
		_ = g.PassPriority()
		effectstest.PassPriorityAroundTable(t, g)
		if won := g.Outcome != nil; won != (n == 12) {
			t.Errorf("%d decorated permanents: game over=%v", n, won)
		}
	}
}

// Another player's decorated permanents do not count.
func TestTopdeckTheHallsCountsOnlyYourPermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Topdeck the Halls", "Enchantment", cardsto.TopdeckTheHallsOracleID, 0, 0)
	pushDecoratedPermanents(g, me.ID, 6)
	pushDecoratedPermanents(g, opp.ID, 6)
	effectstest.WalkToUpkeepOfSeat0(t, g)
	_ = g.PassPriority()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Outcome != nil {
		t.Error("an opponent's decorated permanents counted")
	}
}
