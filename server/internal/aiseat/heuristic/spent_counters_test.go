package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spent_counters_test.go — #7150, Config.StoredCountersMakeTokens
// (spent_counters.go): judged-96b6bf79-2199-s0 passed its own end step
// with six mana, an empty hand and three counters on Spawning Pit.

const (
	pitTokenLabel  = "{1}, Remove two charge counters from this artifact: Create a 2/2 colorless Spawn artifact creature token"
	pitOutletLabel = "Sacrifice a creature: Put a charge counter on this artifact"
)

// spawningPit has its token row at index 0, where activateMove reads it.
func spawningPit(edit func(*protocol.CardView)) protocol.CardView {
	c := rock(cardID(1), 0, "Spawning Pit", "{2}")
	c.ManaAbilities = nil
	c.Counters = map[string]int{"charge": 3}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{Index: 0, Label: pitTokenLabel, ManaCost: "{1}", CounterCostN: 2, CounterCostKind: "charge", CounterCostSelf: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}}},
		{Index: 1, Label: pitOutletLabel, Purpose: &protocol.PurposeView{Answers: &[]string{"sac_outlet"}}},
	}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: pitOutletLabel}, {Kind: "activated", Label: pitTokenLabel}}
	if edit != nil {
		edit(&c)
	}
	return c
}

func TestStoredCountersMakeATokenAtTheEndStep(t *testing.T) {
	held := spell(cardID(8), 0, "Terminate", "{B}{R}")
	kind := func(k string) func(*protocol.CardView) {
		return func(c *protocol.CardView) {
			c.Counters = map[string]int{k: 3}
			c.ActivatedAbilities[0].CounterCostKind = k
		}
	}
	otherRow := func(r protocol.AbilityRowView) func(*protocol.CardView) {
		return func(c *protocol.CardView) { c.AbilityRows = append(c.AbilityRows, r) }
	}
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		pit    protocol.CardView
		lands  int
		hand   []protocol.CardView
		active int
		step   string
		want   bool
	}{
		{"its own end step", heuristic.New(), spawningPit(nil), 6, nil, 0, "end", true},
		{"the end step before its turn", heuristic.New(), spawningPit(nil), 6, nil, 2, "end", true},
		{"switch off", withConfig(func(c *heuristic.Config) { c.StoredCountersMakeTokens = false }), spawningPit(nil), 6, nil, 0, "end", false},
		{"baseline", baseline(), spawningPit(nil), 6, nil, 0, "end", false},
		{"another end step", heuristic.New(), spawningPit(nil), 6, nil, 1, "end", false},
		{"its main phase", heuristic.New(), spawningPit(nil), 6, nil, 0, "postcombat_main", false},
		{"a held instant wants the mana", heuristic.New(), spawningPit(nil), 2, []protocol.CardView{held}, 0, "end", false},
		{"mana for both", heuristic.New(), spawningPit(nil), 3, []protocol.CardView{held}, 0, "end", true},
		{"+1/+1 counters are a body", heuristic.New(), spawningPit(kind("+1/+1")), 6, nil, 0, "end", false},
		{"time counters keep it alive", heuristic.New(), spawningPit(kind("time")), 6, nil, 0, "end", false},
		{"a static row counts them", heuristic.New(),
			spawningPit(otherRow(protocol.AbilityRowView{Kind: "static", Label: "Creatures you control get +1/+1 for each charge counter on this artifact"})), 6, nil, 0, "end", false},
		{"another row spends them", heuristic.New(),
			spawningPit(otherRow(protocol.AbilityRowView{Kind: "activated", Label: "Remove a charge counter from this artifact: Draw a card"})), 6, nil, 0, "end", false},
		{"a trigger only adds one", heuristic.New(),
			spawningPit(otherRow(protocol.AbilityRowView{Kind: "triggered", Label: "Put a charge counter on this artifact"})), 6, nil, 0, "end", true},
		{"it sacrifices its source", heuristic.New(), spawningPit(func(c *protocol.CardView) { c.ActivatedAbilities[0].SacrificeSelf = true }), 6, nil, 0, "end", false},
		{"it declares no token", heuristic.New(), spawningPit(func(c *protocol.CardView) { c.ActivatedAbilities[0].Purpose = nil }), 6, nil, 0, "end", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kind := tc.pit.ActivatedAbilities[0].CounterCostKind
			cost := &legal.MoveCost{Mana: "{1}", Counters: []legal.CounterPrice{{CardID: uuid.MustParse(tc.pit.InstanceID), Counter: kind, N: 2}}}
			v := newView([]protocol.PlayerView{newSeat(0, withHand(tc.hand...)), newSeat(1), newSeat(2)},
				withBattlefield(append(manaLands(tc.lands, 0, 40), tc.pit)...), withTurn(9, tc.active, tc.step))
			next := (tc.active + 1) % 3
			v.Turn.NextSeat = &next
			v.Turn.PriorityHolder = 0
			in := input(0, v, passMove(0), activateMove(t, 0, tc.pit.InstanceID, pitTokenLabel, cost))
			d := decide(t, tc.policy, in)
			if got := chose(t, in, d) == pitTokenLabel; got != tc.want {
				t.Errorf("made the token: %v (%s), want %v", got, d.Reason, tc.want)
			}
		})
	}
}

// The end step never gives up a creature for this: the bot keeps its Goat
// as a blocker and spends the counters it has.
func TestStoredCountersKeepTheBlocker(t *testing.T) {
	pit := spawningPit(nil)
	goat := creature(cardID(5), 0, "Goat", 0, 1, sick())
	goat.IsToken = true
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(append(manaLands(3, 0, 40), pit, goat)...), withTurn(9, 0, "end"))
	cost := &legal.MoveCost{Mana: "{1}", Counters: []legal.CounterPrice{{CardID: uuid.MustParse(pit.InstanceID), Counter: "charge", N: 2}}}
	eat := activateMove(t, 0, pit.InstanceID, pitOutletLabel, nil)
	eat.Params = mustJSON(t, map[string]any{"source_card_id": pit.InstanceID, "ability_index": 1, "sacrifice_ids": []string{goat.InstanceID}})
	in := input(0, v, passMove(0), eat, activateMove(t, 0, pit.InstanceID, pitTokenLabel, cost))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != pitTokenLabel {
		t.Errorf("chose %q, want the token", got)
	}
	in.Moves = in.Moves[:2]
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want a pass: the Goat is a blocker", got)
	}
}

func TestLandReturnAndStoredCountersAreOnOnlyInDefaultConfig(t *testing.T) {
	if d := heuristic.DefaultConfig(); !d.LandReturnPayoffs || !d.StoredCountersMakeTokens {
		t.Error("DefaultConfig: a switch is off")
	}
	if b := heuristic.BaselineConfig(); b.LandReturnPayoffs || b.StoredCountersMakeTokens {
		t.Error("BaselineConfig: a switch is on")
	}
}
