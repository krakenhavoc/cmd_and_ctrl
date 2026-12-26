package heuristic

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rare_cast_engine_internal_test.go pins #7331's Config.RareCastEngines:
// which "whenever you cast" permanents a surveil lets go, and which keep
// their price.

// masteryRows are the rows the server sends for Ugin's Mastery.
func masteryRows() []protocol.AbilityRowView {
	return []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Manifest the top card of your library", Purpose: &protocol.PurposeView{Fires: "you_cast", CastSpells: "colorless_creature", Manifests: 1}},
		{Kind: "triggered", Label: "You may turn a face-down creature you control face up"},
	}
}

func engineTestCard(name, line, cost string, colors ...string) protocol.CardView {
	return protocol.CardView{InstanceID: name, Name: name, Owner: "me", Controller: "me", KnownByYou: true, TypeLine: line, ManaCost: cost, Colors: colors, Power: 2, Toughness: 2}
}

func TestRareCastEngine(t *testing.T) {
	cfg := DefaultConfig()
	off := cfg
	off.RareCastEngines = false
	blue := func(n int) []protocol.CardView {
		out := make([]protocol.CardView, n)
		for i := range out {
			out[i] = engineTestCard(fmt.Sprintf("blue %d", i), "Creature — Bird", "{U}", "U")
		}
		return out
	}
	myr := engineTestCard("myr", "Artifact Creature — Myr", "{2}")
	morph := engineTestCard("morph", "Creature — Wizard", "{2}{U}", "U")
	morph.AlternativeCosts = []protocol.AlternativeCostView{{Key: "morph"}}
	faceDown := protocol.CardView{InstanceID: "down", Name: "down", Owner: "me", Controller: "me", TypeLine: "Creature", Power: 2, Toughness: 2, FaceDown: true}
	mastery := engineTestCard("mastery", "Enchantment", "{4}")
	mastery.AbilityRows = masteryRows()
	with := func(edit func(*protocol.CardView)) protocol.CardView {
		c := mastery
		c.AbilityRows = masteryRows()
		edit(&c)
		return c
	}
	for _, tc := range []struct {
		name            string
		card            protocol.CardView
		hand, graveyard []protocol.CardView
		permanent       *protocol.CardView
		lower           bool
	}{
		{name: "one colorless creature in ten", card: mastery, graveyard: append(blue(9), myr), lower: true},
		{name: "none in ten", card: mastery, graveyard: blue(10), lower: true},
		{name: "too few cards seen", card: mastery, graveyard: blue(9)},
		{name: "one in five", card: mastery, graveyard: append(blue(8), myr, engineTestCard("golem", "Artifact Creature — Golem", "{5}"))},
		{name: "one in hand", card: mastery, hand: []protocol.CardView{myr}, graveyard: blue(12)},
		{name: "a morph card in hand", card: mastery, hand: []protocol.CardView{morph}, graveyard: blue(12)},
		{name: "a face-down creature out", card: mastery, graveyard: blue(12), permanent: &faceDown},
		{name: "a row that says nothing", card: with(func(c *protocol.CardView) { c.AbilityRows[1].Label = "Gain control of target creature" }), graveyard: blue(12)},
		{name: "a trigger not declared", card: with(func(c *protocol.CardView) { c.AbilityRows[0].Purpose = nil }), graveyard: blue(12)},
		{name: "a creature", card: with(func(c *protocol.CardView) { c.TypeLine = "Enchantment Creature — God" }), graveyard: blue(12)},
		{name: "a kind the deck is full of", card: with(func(c *protocol.CardView) { c.AbilityRows[0].Purpose.CastSpells = "creature" }), graveyard: blue(12)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := surveilTable(cfg, "{U}", "{U}", "{U}", "{U}")
			st.seat.Hand.Cards, st.seat.Graveyard.Cards = tc.hand, tc.graveyard
			if tc.permanent != nil {
				st.bf[tc.permanent.InstanceID] = tc.permanent
			}
			binned := []*protocol.CardView{&tc.card}
			got := NewWithConfig(cfg).rareEngineLoss(st, binned)
			if (got > 0) != tc.lower {
				t.Errorf("the engine loses %.2f of its price, want a loss: %v", got, tc.lower)
			}
			if v := NewWithConfig(off).rareEngineLoss(st, binned); v != 0 {
				t.Errorf("with the switch off it loses %.2f", v)
			}
		})
	}
}

// The looked-at cards are not evidence of what the deck holds: the bot may
// be about to bin them.
func TestRareCastEngineLeavesOutTheLookedAtCards(t *testing.T) {
	cfg := DefaultConfig()
	st := surveilTable(cfg)
	st.seat.Graveyard.Cards = []protocol.CardView{engineTestCard("bird", "Creature — Bird", "{U}", "U"), engineTestCard("myr", "Artifact Creature — Myr", "{2}")}
	myr := &st.seat.Graveyard.Cards[1]
	if _, seen, of, _ := st.seenOfKind("colorless_creature", "", []*protocol.CardView{myr}); seen != 1 || of != 0 {
		t.Errorf("seen %d, %d of the kind; want 1 and 0", seen, of)
	}
	if _, seen, of, _ := st.seenOfKind("colorless_creature", "", nil); seen != 2 || of != 1 {
		t.Errorf("seen %d, %d of the kind; want 2 and 1", seen, of)
	}
}

// A manifest is a vanilla 2/2, on top of whatever else one firing gives.
func TestCastFiringCountsManifests(t *testing.T) {
	cfg := DefaultConfig()
	st := surveilTable(cfg)
	got := st.castFiring(cfg, &protocol.PurposeView{Fires: "you_cast", Manifests: 2})
	if want := 2 * st.w.CreatureValue(&protocol.CardView{Power: 2, Toughness: 2}); got != want {
		t.Errorf("two manifests are worth %.2f, want %.2f", got, want)
	}
}
