package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_mana_spell_test.go is #8035's Config.CastWaitsForOwnManaSpell: a
// cast waits while the bot's own mana rock is on the stack.

// ownSpellTable is ownTriggerTable with the bot's own spell alone on the
// stack in place of the trigger: Thran Dynamo (a rock) or, with rock
// false, Divination (a sorcery that is no permanent).
func ownSpellTable(t *testing.T, rock bool) aiseat.Input {
	t.Helper()
	in := ownTriggerTable(t, false)
	s := spell(cardID(40), 0, "Thran Dynamo", "{4}")
	s.TypeLine = "Artifact"
	s.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Label: "{T}: Add {C}{C}{C}."}}
	if !rock {
		s = spell(cardID(40), 0, "Divination", "{2}{U}")
		s.TypeLine = "Sorcery"
	}
	in.View.Stack.Cards = []protocol.CardView{s}
	in.View.Stack.Count = 1
	in.View.StackItems = []protocol.StackItemView{{ID: "item-spell", Kind: "spell", Controller: s.Controller, SourceCardID: s.InstanceID}}
	return in
}

// judged-257c4622-761-s3: with only its own Thran Dynamo on the stack the
// bot lets it resolve; with the switch off it cast the removal.
func TestCastWaitsForTheBotsOwnManaRock(t *testing.T) {
	in := ownSpellTable(t, true)
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own Thran Dynamo on the stack the heuristic chose %q, want to let it resolve", got)
	}
	c := ownStackConfig()
	c.CastWaitsForOwnManaSpell = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got == "Pass priority" {
		t.Errorf("with CastWaitsForOwnManaSpell off the heuristic passed; the test no longer shows the difference")
	}
}

// A spell of its own that is no mana permanent does not hold the cast.
func TestCastNotHeldForAnOwnSpellThatAddsNoMana(t *testing.T) {
	in := ownSpellTable(t, false)
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got == "Pass priority" {
		t.Errorf("with its own Divination on the stack the heuristic passed; want the cast priced as before")
	}
}
