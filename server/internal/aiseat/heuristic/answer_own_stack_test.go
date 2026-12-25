package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// answer_own_stack_test.go is #7587's Config.AnswerWaitsForOwnCopy.

const (
	hydraRow = "{2}{G}, Remove a +1/+1 counter from this creature: Destroy target artifact or enchantment."
	elderRow = "{G}, Remove a -1/-1 counter from this creature: Destroy target artifact or enchantment."
)

func destroyRow(label, mana, counter string) protocol.ActivatedAbilityView {
	return protocol.ActivatedAbilityView{Index: 0, Label: label, ManaCost: mana, CounterCostView: protocol.CounterCostView{
		CounterCostN: 1, CounterCostKind: counter, CounterCostSelf: true,
	}}
}

func destroyMove(t *testing.T, src protocol.CardView, counter, target string) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate, HasTargets: true,
		Label: src.Name, Source: uuid.MustParse(src.InstanceID),
		Cost: &legal.MoveCost{Counters: []legal.CounterPrice{{CardID: uuid.MustParse(src.InstanceID), Counter: counter, N: 1}}},
		Params: mustJSON(t, map[string]any{"source_card_id": src.InstanceID, "ability_index": 0,
			"targets": []map[string]any{{"kind": "card", "id": target}}}),
	}
}

// hydraTable is judged-79629853-1774-s2 cut down: Steelbane Hydra can
// destroy an opponent's Wurmcoil Engine while the bot's Wickerbough
// Elder is on the stack (or, resolved, on the battlefield with its own
// row on offer).
func hydraTable(t *testing.T, resolved bool, stackRow string, opts ...viewOpt) aiseat.Input {
	t.Helper()
	hydra := creature(cardID(1), 0, "Steelbane Hydra", 4, 4)
	hydra.Counters = map[string]int{"+1/+1": 4}
	hydra.ActivatedAbilities = []protocol.ActivatedAbilityView{destroyRow(hydraRow, "{2}{G}", "+1/+1")}
	elder := creature(cardID(2), 0, "Wickerbough Elder", 4, 4)
	elder.ManaCost = "{3}{G}"
	elder.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: stackRow}}
	engine := creature(cardID(20), 1, "Wurmcoil Engine", 6, 6)
	engine.TypeLine, engine.ManaCost = "Artifact Creature — Phyrexian Wurm", "{6}"
	bf := append([]protocol.CardView{engine}, manaLands(3, 0, 100)...)
	moves := []legal.Move{passMove(0), destroyMove(t, hydra, "+1/+1", engine.InstanceID)}
	if resolved {
		elder.Power, elder.Toughness, elder.SummoningSick = 3, 3, true
		elder.Counters = map[string]int{"-1/-1": 1}
		elder.ActivatedAbilities = []protocol.ActivatedAbilityView{destroyRow(elderRow, "{G}", "-1/-1")}
		bf = append(bf, hydra, elder)
		moves = append(moves, destroyMove(t, elder, "-1/-1", engine.InstanceID))
	} else {
		bf = append(bf, hydra)
		opts = append([]viewOpt{withStack(elder), withStackItems(protocol.StackItemView{
			ID: elder.InstanceID, Kind: "spell", Controller: elder.Controller, SourceCardID: elder.InstanceID})}, opts...)
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		append([]viewOpt{withBattlefield(bf...), withTurn(10, 0, "precombat_main")}, opts...)...)
	return input(0, v, moves...)
}

func TestAnswerWaitsForItsCheaperCopyOnTheStack(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.AnswerWaitsForOwnCopy = false
	// #8350's ActivationWaitsForOwnPermanent holds any paid activation under
	// the bot's own permanent spell; off, so this switch is the one tested.
	cfg.ActivationWaitsForOwnPermanent = false
	off := heuristic.NewWithConfig(cfg)

	in := hydraTable(t, false, elderRow)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with Wickerbough Elder on the stack chose %q, want to let it resolve", got)
	}
	if got := chose(t, in, decide(t, off, in)); got != "Steelbane Hydra" {
		t.Errorf("with the switch off chose %q: the test shows nothing", got)
	}

	// Once it has resolved the cheaper row is the one used.
	in = hydraTable(t, true, elderRow)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Wickerbough Elder" {
		t.Errorf("with both on the battlefield chose %q, want Wickerbough Elder's {G}", got)
	}
}

func TestAnswerDoesNotWaitForAnythingElse(t *testing.T) {
	// AnswerWaitsForOwnCopy alone: #8350's ActivationWaitsForOwnPermanent
	// holds the Hydra under any permanent spell of the bot's, so it is off.
	cfg := heuristic.DefaultConfig()
	cfg.ActivationWaitsForOwnPermanent = false
	only := heuristic.NewWithConfig(cfg)
	in := hydraTable(t, false, "{G}: Destroy target artifact.")
	if got := chose(t, in, decide(t, only, in)); got != "Steelbane Hydra" {
		t.Errorf("with a different ability on the way chose %q, want the Hydra's", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with #8350's switch on chose %q, want the Elder spell to resolve first", got)
	}
	// An opponent's item on the stack: the activation may be an answer.
	in = hydraTable(t, false, elderRow, func(v *protocol.GameView) {
		v.StackItems = append(v.StackItems, protocol.StackItemView{ID: "theirs", Kind: "triggered", Controller: seatID(1).String(), SourceCardID: cardID(20)})
	})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Steelbane Hydra" {
		t.Errorf("with an opponent's item on the stack chose %q, want the Hydra's", got)
	}
}

func TestAnswerWaitsForOwnCopyIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().AnswerWaitsForOwnCopy || !heuristic.DefaultConfig().AnswerWaitsForOwnCopy {
		t.Error("AnswerWaitsForOwnCopy must be on in DefaultConfig and off in BaselineConfig")
	}
}
