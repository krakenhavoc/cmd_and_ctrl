package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// benefit_threat_test.go is #6757's Config.BenefitsNoThreat: an
// opponent's item that declares a benefit on the bot's creature is not
// removal.

const omoLabel = "Omo, Queen of Vesuva — put an everything counter on each of up to one target land and up to one target creature"

// omoTrigger is seat 1's Omo, Queen of Vesuva with its attack trigger on
// the stack, aimed at creature target in its creature slot (1). With
// declared, the row declares both slots a lasting benefit, as the
// catalog does since #6757.
func omoTrigger(target string, declared bool) (protocol.CardView, protocol.StackItemView) {
	omo := creature(cardID(5), 1, "Omo, Queen of Vesuva", 1, 5)
	row := protocol.AbilityRowView{Kind: "triggered", Label: "Put an everything counter on each of up to one target land and up to one target creature"}
	if declared {
		row.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Lasting: "benefit"}, {Slot: 1, Lasting: "benefit"}}}
	}
	omo.AbilityRows = []protocol.AbilityRowView{row}
	return omo, protocol.StackItemView{
		ID: "omo-trigger", Kind: "triggered", Controller: seatID(1).String(), SourceCardID: omo.InstanceID,
		Label: omoLabel, Targets: []protocol.TargetRefView{{Kind: "card", ID: target, Slot: 1}},
	}
}

// Seed 32022's Mortivore: Omo's everything counter on the bot's
// regenerating creature is no reason to regenerate it. Undeclared, the
// trigger is still presumed removal, and with the switch off a declared
// one is too. Those two read without IndestructibleReadsItemText (#9886):
// its text says neither destroy nor damage, so with it a regeneration
// shield, which only replaces destruction, answers it either way.
func TestABenefitAimedAtTheBotsCreatureIsNoThreat(t *testing.T) {
	noText := heuristic.DefaultConfig()
	noText.IndestructibleReadsItemText = false
	off := noText
	off.BenefitsNoThreat = false
	for _, tc := range []struct {
		name     string
		declared bool
		pol      *heuristic.Policy
		want     string
	}{
		{"declared a benefit", true, heuristic.New(), "Pass priority"},
		{"declares nothing", false, heuristic.NewWithConfig(noText), "Regenerate"},
		{"declares nothing, text read", false, heuristic.New(), "Pass priority"},
		{"declared, switch off", true, heuristic.NewWithConfig(off), "Regenerate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			omo, item := omoTrigger(cardID(1), tc.declared)
			cards := append([]protocol.CardView{troll(), omo}, manaLands(2, 0, 100)...)
			v := newView(
				[]protocol.PlayerView{newSeat(0), newSeat(1)},
				withBattlefield(cards...),
				withStackItems(item),
				withTurn(5, 1, "declare_attackers"),
			)
			in := input(0, v, passMove(0), activate(t, 0, cardID(1), "Regenerate", nil))
			d := decide(t, tc.pol, in)
			if got := chose(t, in, d); got != tc.want {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, tc.want)
			}
		})
	}
	if heuristic.BaselineConfig().BenefitsNoThreat {
		t.Fatal("baseline must read every targeted item as removal, as before")
	}
}

// A spell that declares a pump for its target (an opponent's Giant
// Growth on the bot's creature) is no threat either; a Bolt still is.
func TestAPumpSpellAimedAtTheBotsCreatureIsNoThreat(t *testing.T) {
	growth := spell(cardID(9), 1, "Giant Growth", "{G}")
	growth.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{Power: 3, Toughness: 3}}}}
	gi := protocol.StackItemView{ID: "item-growth", Kind: "spell", Controller: seatID(1).String(), SourceCardID: growth.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(1)}}}
	cards := append([]protocol.CardView{troll()}, manaLands(2, 0, 100)...)
	in := input(0, respond(cards, growth, gi), passMove(0), activate(t, 0, cardID(1), "Regenerate", nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("against a Giant Growth chose %q, want a pass", got)
	}
	b, bi := bolt(1, cardID(9), cardID(1), 3)
	in = input(0, respond(cards, b, bi), passMove(0), activate(t, 0, cardID(1), "Regenerate", nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Regenerate" {
		t.Errorf("against a Bolt chose %q, want Regenerate", got)
	}
}
