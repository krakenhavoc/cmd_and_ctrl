package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_conqueror_untapped_trig153_test.go — #10018
// (trig151's audit, seed 151102 turn 6): Charismatic Conqueror's "whenever
// an artifact or creature an opponent controls enters untapped" declared no
// entry filter, so a board wipe under Village Pillagers asked "Charismatic
// Conqueror watches permanents entering the battlefield" for a batch whose
// every token enters tapped. A tapped token can't trigger it, so the order
// can't change the game (CR 603.3b).

const (
	deathGainTrig153     = "test-trig153-death-gain"
	deathTreasureTrig153 = "test-trig153-death-treasure"
)

func registerConquerorProbesTrig153(t *testing.T) {
	t.Helper()
	died := func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		dead, ok := effects.DiedCreature(ev, g)
		return ok && effects.LeftUnderControlOf(ev, dead) != source.Controller
	}
	effectstest.RegisterForTest(t, effects.Spec{OracleID: deathGainTrig153, Name: "Death Gainer", Triggered: []game.TriggeredAbility{
		effects.On(game.EventLTB, died, "Death Gainer — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
	}})
	effectstest.RegisterForTest(t, effects.Spec{OracleID: deathTreasureTrig153, Name: "Death Treasurer", Triggered: []game.TriggeredAbility{
		effects.On(game.EventLTB, died, "Death Treasurer — create a Treasure token",
			effects.Do(effects.CreateTokenAdvanced{Spec: effects.Token(effects.TreasureToken()), N: 1})),
	}})
}

// conquerorBoardTrig153 is an opponent's Charismatic Conqueror and Bear
// with a +1/+1 counter, and my Death Gainer beside maker, which makes my
// token when the Bear dies. It kills the Bear and returns the first order
// prompt.
func conquerorBoardTrig153(t *testing.T, maker [3]string) (g *game.Game, me *game.Player, ch *game.PendingChoice) {
	t.Helper()
	registerConquerorProbesTrig153(t)
	g = effectstest.NewCatalogGame(t)
	orderPromptsConquerorTrig153(g)
	me = g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, opp.ID, "Charismatic Conqueror", "Creature — Vampire Soldier", effectstest.OracleByName("Charismatic Conqueror"), false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, maker[0], maker[1], maker[2], false)
	effectstest.PushCatalogPermanent(g, me.ID, "Death Gainer", "Enchantment", deathGainTrig153, false)
	// A tapland's own "enters tapped" is a replacement that declares no
	// modification, but it changes only its own entry (151102 had three).
	effectstest.PushCatalogPermanent(g, opp.ID, "Isolated Chapel", "Land", effectstest.OracleByName("Isolated Chapel"), false)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(bear, game.CounterPlusOne, 1); err != nil {
			t.Fatal(err)
		}
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	return g, me, effectstest.SettleUntilOrderPrompt(t, g)
}

func TestCharismaticConquerorDeclaresItsEntryFilter(t *testing.T) {
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Charismatic Conqueror")) {
		if r.EntryWatch.Untapped && r.EntryWatch.Opponent {
			return
		}
	}
	t.Fatal("no Charismatic Conqueror row declares an opponent's untapped entry")
}

func TestVillagePillagersTappedTreasureDeclaresItEntersTapped(t *testing.T) {
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Village Pillagers")) {
		for _, s := range r.Footprint {
			if s.Kind == game.FootprintCreateToken && s.TokenTapped && !s.TokenUntapped {
				return
			}
		}
	}
	t.Fatal("Village Pillagers' Treasure step doesn't declare that it enters tapped")
}

// Village Pillagers' tapped Treasure beside a life gain, under an
// opponent's Charismatic Conqueror. On develop it asked "Charismatic
// Conqueror watches permanents entering the battlefield."
func TestATappedTreasureBesideAnOpponentsConquerorDoesNotAsk(t *testing.T) {
	g, me, ch := conquerorBoardTrig153(t, [3]string{"Village Pillagers", "Creature — Human Rogue", effectstest.OracleByName("Village Pillagers")})
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Treasure" {
			found = true
			if !c.Tapped {
				t.Error("the Treasure entered untapped")
			}
		}
	}
	if !found {
		t.Error("no Treasure was made")
	}
}

// The same batch with a Treasure that enters untapped still asks: the
// Conqueror sees it, and its opponent's choice comes before or after the
// gain.
func TestAnUntappedTreasureBesideAnOpponentsConquerorStillAsks(t *testing.T) {
	_, _, ch := conquerorBoardTrig153(t, [3]string{"Death Treasurer", "Enchantment", deathTreasureTrig153})
	if ch == nil {
		t.Fatal("an untapped Treasure beside an opponent's Conqueror did not ask")
	}
	if want := "Charismatic Conqueror watches permanents entering the battlefield."; ch.TriggerOrderWhy != want {
		t.Errorf("why %q, want %q", ch.TriggerOrderWhy, want)
	}
}

// My own Conqueror doesn't see my Treasure enter: "an opponent controls".
func TestAnUntappedTreasureBesideMyOwnConquerorDoesNotAsk(t *testing.T) {
	registerConquerorProbesTrig153(t)
	g := effectstest.NewCatalogGame(t)
	orderPromptsConquerorTrig153(g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Charismatic Conqueror", "Creature — Vampire Soldier", effectstest.OracleByName("Charismatic Conqueror"), false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, "Death Treasurer", "Enchantment", deathTreasureTrig153, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Death Gainer", "Enchantment", deathGainTrig153, false)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}

func orderPromptsConquerorTrig153(g *game.Game) {
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
}

// 151102 turn 6's second batch, in small: a Vampire that Clavileño made a
// Demon dies, so its granted "draw a card and create a tapped 4/3 Vampire
// Demon" triggers beside Zulaport Cutthroat's drain, under an opponent's
// Charismatic Conqueror. The Demon enters tapped.
func TestClavilenosTappedDemonBesideAnOpponentsConquerorDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Charismatic Conqueror", "Creature — Vampire Soldier", effectstest.OracleByName("Charismatic Conqueror"), false)
	effectstest.B12Push(g, me.ID, "Clavileño, First of the Blessed", "Legendary Creature — Vampire Cleric", effectstest.OracleByName("Clavileño, First of the Blessed"), 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.OracleByName("Zulaport Cutthroat"), false)
	vamp := effectstest.B12Creature(g, me.ID, "My Vampire", "Creature — Vampire", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, vamp)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		effectstest.PickCard(t, g, me.ID, vamp)
	}
	effectstest.PassPriorityAroundTable(t, g)
	orderPromptsConquerorTrig153(g)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(vamp); err != nil {
			t.Fatal(err)
		}
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n, tapped := effectstest.CountTokensNamed(g, me.ID, "Vampire Demon"); n != 1 || tapped != 1 {
		t.Errorf("Vampire Demon tokens %d (%d tapped), want one tapped", n, tapped)
	}
}
