package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_move_test.go — #7150's Config.PriceCounterMoves (counter_move.go).

const (
	hydraMoveLabel  = "{T}, Remove a +1/+1 counter from this creature: Put a +1/+1 counter on another target creature you control."
	upkeepDoubling  = "Double its +1/+1 counters"
	oneMoreCounter  = "+1 +1/+1 counter"
	landfallDoubles = "Double its +1/+1 counters (landfall)"
)

// counterMoveWindow is judged-74f7d0ea-983-s3 at a readable size: a 2/2
// Benevolent Hydra with one counter beside a 7/7 whose triggered row is
// doubling.
func counterMoveWindow(t *testing.T, active int, step, doubling string, edit func(hydra, target *protocol.CardView)) aiseat.Input {
	t.Helper()
	hydra := creature(cardID(1), 0, "Benevolent Hydra", 2, 2)
	hydra.Counters = map[string]int{"+1/+1": 1}
	hydra.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: oneMoreCounter}}
	hydra.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: hydraMoveLabel, TapCost: true,
		CounterCostN: 1, CounterCostKind: "+1/+1", CounterCostSelf: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}}}}
	target := creature(cardID(2), 0, "Primordial Hydra", 7, 7, sick())
	target.Counters = map[string]int{"+1/+1": 7}
	if doubling != "" {
		target.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: doubling}}
	}
	if edit != nil {
		edit(&hydra, &target)
	}
	upcoming := []string{"end"}
	if step == "precombat_main" {
		upcoming = []string{"declare_attackers", "postcombat_main", "end"}
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(hydra, target), withTurn(9, active, step), withUpcoming(upcoming...))
	return input(0, v, passMove(0), activateMove(t, 0, hydra.InstanceID, hydraMoveLabel,
		&legal.MoveCost{Counters: []legal.CounterPrice{{CardID: uuid.MustParse(hydra.InstanceID), Counter: "+1/+1", N: 1}}},
		map[string]string{"kind": "card", "id": target.InstanceID}))
}

func TestACounterMovesToWhereItGrows(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.PriceCounterMoves = false })
	twoStatics := func(hydra, _ *protocol.CardView) { hydra.AbilityRows = append(hydra.AbilityRows, hydra.AbilityRows[0]) }
	noStatic := func(hydra, _ *protocol.CardView) { hydra.AbilityRows = nil }
	for _, tc := range []struct {
		name     string
		policy   *heuristic.Policy
		active   int
		step     string
		doubling string
		edit     func(hydra, target *protocol.CardView)
		want     bool
	}{
		{"onto a creature that doubles, at the bot's end step", heuristic.New(), 0, "end", upkeepDoubling, nil, true},
		{"switch off", off, 0, "end", upkeepDoubling, nil, false},
		{"after its own combat", heuristic.New(), 0, "postcombat_main", upkeepDoubling, nil, true},
		{"not before its own combat", heuristic.New(), 0, "precombat_main", upkeepDoubling, nil, false},
		{"not on a turn whose next is another opponent's", heuristic.New(), 1, "end", upkeepDoubling, nil, false},
		{"a landfall doubling waits for the free tap", heuristic.New(), 0, "end", landfallDoubles, nil, false},
		{"a creature that doubles nothing waits for the free tap", heuristic.New(), 0, "end", "", nil, false},
		{"and gets three counters for one there", heuristic.New(), 2, "end", "", twoStatics, true},
		{"two for one is under the bar on an opponent's turn", heuristic.New(), 2, "end", "", nil, false},
		{"one for one is no gain, even free", heuristic.New(), 2, "end", "", noStatic, false},
		{"a creature that can't have counters", heuristic.New(), 0, "end", upkeepDoubling,
			func(_, target *protocol.CardView) { target.CantHaveCounters = true }, false},
		{"nor when the source dies without its last counter", heuristic.New(), 0, "end", upkeepDoubling,
			func(hydra, _ *protocol.CardView) {
				hydra.Power, hydra.Toughness = 9, 1
				hydra.Abilities = []string{"flying", "double strike", "lifelink"}
			}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := counterMoveWindow(t, tc.active, tc.step, tc.doubling, tc.edit)
			d := decide(t, tc.policy, in)
			if got := d.Index == 1; got != tc.want {
				t.Errorf("moved the counter: %v (%s), want %v", got, d.Reason, tc.want)
			}
		})
	}
}

func TestTheFreeValueSwitchesOf7150AreOnlyInDefault(t *testing.T) {
	for name, on := range map[string]func(heuristic.Config) bool{
		"PriceCounterMoves":      func(c heuristic.Config) bool { return c.PriceCounterMoves },
		"EquipSplitsKill":        func(c heuristic.Config) bool { return c.EquipSplitsKill },
		"TrimCountsLethalCombat": func(c heuristic.Config) bool { return c.TrimCountsLethalCombat },
		"MarginReadsAnswerMana":  func(c heuristic.Config) bool { return c.MarginReadsAnswerMana },
	} {
		if !on(heuristic.DefaultConfig()) || on(heuristic.BaselineConfig()) {
			t.Errorf("%s: want on in DefaultConfig and off in BaselineConfig", name)
		}
	}
}
