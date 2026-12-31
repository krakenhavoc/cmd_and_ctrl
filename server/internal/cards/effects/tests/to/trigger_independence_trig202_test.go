package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_trig202_test.go — rows of trig201's audit (#10346)
// where the order can't matter but the batch asked, because the row was a
// closure the trigger-order check couldn't read: Solemn Simulacrum's basic
// land search (row 4), Bloodghast's return from the graveyard (row 1) and
// Fanatic of Mogis' devotion damage (row 8). Each now declares a step, and
// each position below plays the default (unasked) game against both forced
// orders.

func t202Library(p *game.Player, cards ...game.Card) {
	for _, c := range cards {
		c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
		p.Library.PushTop(c)
	}
}

// --- Solemn Simulacrum (row 4) ---------------------------------------

var t202Solemn = game.Card{Name: "Solemn Simulacrum", TypeLine: "Artifact Creature — Golem", ManaCost: "{4}", Power: 2, Toughness: 2}

func TestSolemnSimulacrumRowDeclaresItsSearch(t *testing.T) {
	t10126Row(t, "Solemn Simulacrum", game.FootprintMaySearchBasicLandTapped)
}

// Solemn enters under Purphoros, God of the Forge (the 201407 T13 batch's
// shape, where Tezzeret's counter, declared on trig201-1, is the
// partner): the tapped Forest and the 2 damage to each opponent give the
// same game in both orders. The land is no creature, so Purphoros can't
// see it, and the damage reads no library.
func TestSolemnBesidePurphorosDoesNotAsk(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", effectstest.OracleByName("Purphoros, God of the Forge"), false)
			t202Library(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"}, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
				game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, t202Solemn) },
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
	_, final := t10126Play(t, b, "")
	if !strings.Contains(final, "Forest") && !strings.Contains(final, "Island") {
		t.Errorf("Solemn found no land:\n%s", final)
	}
}

// Simulacrum Synthesizer's Construct (201202 T9) still asks, for the
// Construct: its "+1/+1 for each artifact you control" is a static the
// check doesn't read on an entering token. The search is no longer the
// reason.
func TestSolemnBesideSimulacrumSynthesizerAsksForTheConstruct(t *testing.T) {
	why, _ := t10126Why(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Simulacrum Synthesizer", "Artifact", "{2}{U}", 0, 0)
			t202Library(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, t202Solemn) },
	})
	if strings.Contains(why, "Solemn") {
		t.Errorf("asked %q: Solemn's search is declared", why)
	}
}

// Beside a draw from the library it searches, the order shows: which card
// is drawn depends on whether the search shuffled first. Mentor of the
// Meek's "you may pay {1}" sees Solemn enter, and the batch still asks.
func TestSolemnBesideADrawOnItsLibraryStillAsks(t *testing.T) {
	t10126Asks(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Mentor of the Meek", "Creature — Human Soldier", effectstest.OracleByName("Mentor of the Meek"), false)
			effectstest.PushCatalogPermanent(g, me.ID, "Plains", "Basic Land — Plains", "", false)
			t202Library(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"}, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
				game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Cast(t, g, me, t202Solemn)
		},
	})
}

// --- Fanatic of Mogis (row 8) -----------------------------------------

var t202Fanatic = game.Card{Name: "Fanatic of Mogis", TypeLine: "Creature — Minotaur Shaman", ManaCost: "{3}{R}", Power: 4, Toughness: 2, Colors: []string{"R"}}

func TestFanaticOfMogisRowDeclaresItsDamage(t *testing.T) {
	r := t10126Row(t, "Fanatic of Mogis", game.FootprintDamageEachOpponent)
	if len(r.Footprint) == 1 && r.Footprint[0].AmountFromDevotion != "R" {
		t.Errorf("the damage is sized by %q, want devotion to red", r.Footprint[0].AmountFromDevotion)
	}
}

// 201003 T7 and 201007 T6: Fanatic of Mogis enters under Purphoros, God of
// the Forge. Neither item changes my devotion to red, and both only damage
// opponents, so both orders give the same game.
func TestFanaticOfMogisBesidePurphorosDoesNotAsk(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", "{3}{R}", 6, 5)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, t202Fanatic) },
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}

// Altar of the Pantheon adds to devotion, which the check doesn't count:
// the batch still asks, naming the Fanatic.
func TestFanaticOfMogisBesideAltarOfThePantheonStillAsks(t *testing.T) {
	why, _ := t10126Why(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", "{3}{R}", 6, 5)
			t10126Push(g, me, "Altar of the Pantheon", "Artifact", "{3}", 0, 0)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, t202Fanatic) },
	})
	if !strings.Contains(why, "Fanatic of Mogis") {
		t.Errorf("asked %q, want the Fanatic named", why)
	}
}

// --- Bloodghast (row 1) -----------------------------------------------

func TestBloodghastRowDeclaresItsReturn(t *testing.T) {
	r := t10126Row(t, "Bloodghast", game.FootprintReturnSourceFromGraveyard)
	if len(r.Footprint) == 1 && r.Footprint[0].Counter != "" {
		t.Errorf("Bloodghast returns with a %q counter, want none", r.Footprint[0].Counter)
	}
}

// t202Landfall is a board with Bloodghast in my graveyard and a Forest in
// my hand that act plays.
func t202Landfall(setup func(g *game.Game, me *game.Player)) t10126Board {
	return t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t8645BloodghastInGraveyard(me)
			setup(g, me)
		},
		act: func(t *testing.T, g *game.Game, _, _ *game.Player) {
			effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", "")
		},
	}
}

// 201400 T4 and the rest of row 1: a land enters under Earthbender
// Ascension (with no quest counters yet), Mossborn Hydra, Courser of
// Kruphix or Moraug. A 2/1 from a graveyard enters with no counters, none
// of the partners reads it, and its entry triggers none of them, so every
// order is the same game. Beside Evolution Sage, Ob Nixilis, the Fallen
// and Lotus Cobra the batch still asks, but for those cards' own reasons
// ("watches counters", "watches permanents entering", the mana pick), not
// Bloodghast's.
func TestBloodghastsReturnBesideLandfallPartnersDoesNotAsk(t *testing.T) {
	for name, setup := range map[string]func(g *game.Game, me *game.Player){
		"Mossborn Hydra": func(g *game.Game, me *game.Player) {
			t10126Push(g, me, "Mossborn Hydra", "Creature — Elemental Hydra", "{2}{G}", 0, 0)
		},
		"Courser of Kruphix": func(g *game.Game, me *game.Player) {
			t10126Push(g, me, "Courser of Kruphix", "Enchantment Creature — Centaur", "{1}{G}{G}", 2, 4)
		},
		"Moraug, Fury of Akoum": func(g *game.Game, me *game.Player) {
			t10126Push(g, me, "Moraug, Fury of Akoum", "Legendary Creature — Minotaur Warrior", "{4}{R}{R}", 6, 6)
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := t202Landfall(setup)
			k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
			_, final := t10126Play(t, b, "")
			if !strings.Contains(final, "Bloodghast") {
				t.Errorf("no Bloodghast in the game:\n%s", final)
			}
		})
	}
}

// At three quest counters the Ascension's fourth puts a +1/+1 counter on a
// creature I choose as it resolves: if Bloodghast has returned first, it
// can be that creature. The order shows, and the batch still asks.
func TestBloodghastsReturnBesideAnAscensionAboutToGrowStillAsks(t *testing.T) {
	t10126Asks(t, t202Landfall(func(g *game.Game, me *game.Player) {
		id := effectstest.PushCatalogPermanent(g, me.ID, "Earthbender Ascension", "Enchantment", effectstest.OracleByName("Earthbender Ascension"), false)
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Counters = map[string]int{"quest": 3}
			}
		}
	}))
}
