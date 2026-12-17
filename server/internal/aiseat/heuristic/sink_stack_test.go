package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sink_stack_test.go is #6692's Config.SinkWaitsForStack: an untargeted
// mana sink waits while anything is on the stack.

const entityRow = "{X}: Until end of turn, creatures you control have base power and toughness X/X and gain all creature types."

func sinkOnStack() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SinkWaitsForStack = false
	return heuristic.NewWithConfig(c)
}

// entityTable: the bot's Mirror Entity and five untapped Plains in its own
// first main phase; opts put something on the stack.
func entityTable(t *testing.T, opts ...viewOpt) (in aiseat.Input, label string) {
	t.Helper()
	ent := creature(cardID(1), 0, "Mirror Entity", 1, 1)
	ent.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: entityRow, ManaCost: "{X}", DemandsX: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}},
	}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		append([]viewOpt{withBattlefield(append([]protocol.CardView{ent}, manaLands(5, 0, 100)...)...), withTurn(8, 0, "precombat_main")}, opts...)...)
	label = "Mirror Entity: X=5"
	m := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(ent.InstanceID), Cost: &legal.MoveCost{Mana: "{5}"},
		Params: mustJSON(t, map[string]any{"source_card_id": ent.InstanceID, "ability_index": 0, "x_value": 5}),
	}
	return input(0, v, passMove(0), m), label
}

func TestManaSinkWaitsForTheStack(t *testing.T) {
	mine := spell(cardID(30), 0, "Wild Slash", "{R}")
	theirs := spell(cardID(31), 1, "Smothering Tithe", "{3}{W}")
	for _, tc := range []struct {
		name string
		opts []viewOpt
		wait bool
	}{
		{"its own spell on the stack", []viewOpt{withStack(mine), withStackItems(protocol.StackItemView{ID: "i1", Kind: "spell", Controller: seatID(0).String(), SourceCardID: mine.InstanceID})}, true},
		{"an opponent's spell that threatens nothing", []viewOpt{withStack(theirs), withStackItems(protocol.StackItemView{ID: "i2", Kind: "spell", Controller: seatID(1).String(), SourceCardID: theirs.InstanceID})}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := entityTable(t, tc.opts...)
			if got := chose(t, in, decide(t, sinkOnStack(), in)); got != label {
				t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "wait for the stack to resolve") {
				t.Errorf("chose %q (%q), want a pass that waits for the stack", got, d.Reason)
			}
		})
	}
}

func TestManaSinkAnswersAThreatOnTheStack(t *testing.T) {
	murder, item := removal(1, cardID(31), cardID(1))
	in, _ := entityTable(t, withStack(murder), withStackItems(item))
	on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, sinkOnStack(), in))
	if on != off {
		t.Errorf("with removal at the bot's creature on the stack: chose %q with the switch, %q without", on, off)
	}
}

func TestBaselineTakesASinkOnTheStack(t *testing.T) {
	if heuristic.BaselineConfig().SinkWaitsForStack {
		t.Error("BaselineConfig holds a sink for the stack; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().SinkWaitsForStack {
		t.Error("DefaultConfig takes a mana sink with something on the stack")
	}
}
