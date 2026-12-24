package heuristic

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func combatRowCard(id string, power int, pp protocol.PurposeView) protocol.CardView {
	pp.Fires = "your_combat"
	return protocol.CardView{InstanceID: id, TypeLine: "Creature — Plant Wurm", Power: power, Toughness: power,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &pp}}}
}

// What each attacker's power is after its controller's combat rows.
func TestCombatGrown(t *testing.T) {
	bear := protocol.CardView{InstanceID: "bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	merfolk := protocol.CardView{InstanceID: "fish", TypeLine: "Creature — Merfolk", Power: 1, Toughness: 1}
	ouro := combatRowCard("ouro", 3, protocol.PurposeView{TeamCountersSourcePower: true})
	two := combatRowCard("two", 1, protocol.PurposeView{TeamCounters: 2})
	doubler := protocol.CardView{InstanceID: "dbl", TypeLine: "Enchantment", Purpose: &protocol.PurposeView{DoublesPlusOneCounters: true}}
	extra := protocol.CardView{InstanceID: "ext", TypeLine: "Enchantment", Purpose: &protocol.PurposeView{ExtraPlusOneCounters: 1}}
	with := func(c protocol.CardView, edit func(*protocol.CardView)) protocol.CardView { edit(&c); return c }
	mine := func(c *protocol.CardView) { c.Controller = "me" }

	for name, tc := range map[string]struct {
		cards  []protocol.CardView
		active int
		step   string
		stack  string
		gone   string
		want   map[string]int
	}{
		"the source's power":              {cards: []protocol.CardView{ouro, bear}, want: map[string]int{"ouro": 6, "bear": 5}},
		"a printed number":                {cards: []protocol.CardView{two, bear}, want: map[string]int{"two": 3, "bear": 4}},
		"printed first, then the power":   {cards: []protocol.CardView{ouro, two, bear}, want: map[string]int{"ouro": 10, "two": 8, "bear": 9}},
		"doubled":                         {cards: []protocol.CardView{ouro, bear, doubler}, want: map[string]int{"ouro": 9, "bear": 8}},
		"one extra, then doubled":         {cards: []protocol.CardView{ouro, bear, doubler, extra}, want: map[string]int{"ouro": 11, "bear": 10}},
		"the bot's doubler is not theirs": {cards: []protocol.CardView{ouro, bear, with(doubler, mine)}, want: map[string]int{"ouro": 6, "bear": 5}},
		"the bot's row is not theirs":     {cards: []protocol.CardView{with(ouro, mine), bear}, want: map[string]int{"bear": 2}},
		"a dead doubler":                  {cards: []protocol.CardView{ouro, bear, doubler}, gone: "dbl", want: map[string]int{"ouro": 6, "bear": 5}},
		"a dead source":                   {cards: []protocol.CardView{ouro, bear}, gone: "ouro", want: map[string]int{"bear": 2}},
		"a subtype": {cards: []protocol.CardView{combatRowCard("hak", 2, protocol.PurposeView{TeamCounters: 1, TeamSubtype: "Merfolk"}), bear, merfolk},
			want: map[string]int{"hak": 2, "bear": 2, "fish": 2}},
		"a creature that can't have counters": {cards: []protocol.CardView{ouro, with(bear, func(c *protocol.CardView) { c.CantHaveCounters = true })},
			want: map[string]int{"ouro": 6, "bear": 2}},
		"no power to give":          {cards: []protocol.CardView{with(ouro, func(c *protocol.CardView) { c.Power = 0 }), bear}, want: map[string]int{"ouro": 0, "bear": 2}},
		"its own turn, still ahead": {cards: []protocol.CardView{ouro, bear}, active: 1, step: "precombat_main", want: map[string]int{"ouro": 6, "bear": 5}},
		"its trigger on the stack":  {cards: []protocol.CardView{ouro, bear}, active: 1, step: "begin_combat", stack: "ouro", want: map[string]int{"ouro": 6, "bear": 5}},
		"its trigger resolved":      {cards: []protocol.CardView{ouro, bear}, active: 1, step: "begin_combat", want: map[string]int{"ouro": 3, "bear": 2}},
		"already attacking":         {cards: []protocol.CardView{ouro, bear}, active: 1, step: "declare_blockers", want: map[string]int{"ouro": 3, "bear": 2}},
	} {
		t.Run(name, func(t *testing.T) {
			st := growthState(tc.active, tc.cards...)
			st.crackCombat = true
			st.view.Turn.Step = tc.step
			if tc.stack != "" {
				st.view.StackItems = []protocol.StackItemView{{SourceCardID: tc.stack}}
			}
			gone := map[string]bool{tc.gone: true}
			var theirs []*protocol.CardView
			for i := range st.view.Battlefield.Cards {
				if c := &st.view.Battlefield.Cards[i]; c.Controller == "opp" && isCreature(c) && !gone[c.InstanceID] {
					theirs = append(theirs, c)
				}
			}
			before := fmt.Sprint(st.view.Battlefield.Cards)
			got := map[string]int{}
			for i, c := range st.combatGrown("opp", theirs, gone) {
				got[c.InstanceID] = c.Power
				if c.Toughness-theirs[i].Toughness != c.Power-theirs[i].Power {
					t.Errorf("%s grew to %d/%d; counters add the same to both", c.InstanceID, c.Power, c.Toughness)
				}
			}
			if fmt.Sprint(got) != fmt.Sprint(tc.want) {
				t.Errorf("powers %v, want %v", got, tc.want)
			}
			if fmt.Sprint(st.view.Battlefield.Cards) != before {
				t.Error("the view was changed")
			}
			st.crackCombat = false
			for i, c := range st.combatGrown("opp", theirs, gone) {
				if c != theirs[i] {
					t.Error("switch off: a creature was copied")
				}
			}
		})
	}
}

// Beside Purphoros's activated row each growth counts once: the triggered
// row is not activated, and the activated row does not fire.
func TestCombatCountersAndActivatedGrowthCountOnce(t *testing.T) {
	cards := append(growthMana(3, false), purphorosRow(),
		combatRowCard("two", 1, protocol.PurposeView{TeamCounters: 2}))
	for _, tc := range []struct {
		combat, activated bool
		want              int
	}{{true, true, 4}, {true, false, 3}, {false, true, 2}, {false, false, 1}} {
		st := growthState(0, cards...)
		st.crackCombat, st.crackGrowth = tc.combat, tc.activated
		out := st.grownTeam("opp", []*protocol.CardView{st.bf["two"]})
		if out[0].Power != tc.want {
			t.Errorf("combat %v, activated %v: power %d, want %d", tc.combat, tc.activated, out[0].Power, tc.want)
		}
	}
}
