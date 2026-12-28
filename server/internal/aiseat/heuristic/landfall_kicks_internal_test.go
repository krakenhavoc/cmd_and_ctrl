package heuristic

import (
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func TestKickSetsAreTheEnumeratorsAnnouncements7995(t *testing.T) {
	kicker := func(i int, mana, group string) protocol.OptionalCostView {
		return protocol.OptionalCostView{Index: i, Key: "kicker", ManaCost: mana, MaxTimes: 1, ExclusiveGroup: group}
	}
	for name, tc := range map[string]struct {
		costs []protocol.OptionalCostView
		want  [][]int
	}{
		"kicker":      {[]protocol.OptionalCostView{kicker(0, "{4}", "")}, [][]int{{0}}},
		"multikicker": {[]protocol.OptionalCostView{{Key: "multikicker", ManaCost: "{1}{W}", MaxTimes: 20}}, [][]int{{0}, {0, 0}, {0, 0, 0}}},
		"two kickers": {[]protocol.OptionalCostView{kicker(0, "{2}{R}", ""), kicker(1, "{W}", "")}, [][]int{{1}, {0}, {0, 1}}},
		"one of two":  {[]protocol.OptionalCostView{kicker(0, "{2}{R}", "g"), kicker(1, "{W}", "g")}, [][]int{{1}, {0}}},
	} {
		if got := kickSets(&protocol.CardView{OptionalCosts: tc.costs}); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

func TestOnlyManaKicksAreRead7995(t *testing.T) {
	c := &protocol.CardView{OptionalCosts: []protocol.OptionalCostView{
		{Index: 0, Key: "multikicker", ManaCost: "{1}{W}", MaxTimes: 20},
		{Index: 1, Key: "kicker", ManaCost: "{X}"},
		{Index: 2, Key: "kicker", ManaCost: "{2}", DiscardCards: 1},
		{Index: 3, Key: "buyback", ManaCost: "{2}"},
	}}
	cost, mana, ok := withKicks(c, parseManaCost("{2}{W}{W}", 0), []int{0, 0})
	if !ok || cost.generic != 4 || len(cost.colored) != 4 || mana != "{1}{W}{1}{W}" {
		t.Errorf("two kicks of the Anthem: %+v, %q, %v; want {4}{W}{W}{W}{W}", cost, mana, ok)
	}
	for i := 1; i <= 3; i++ {
		if _, _, ok := withKicks(c, manaCost{}, []int{i}); ok {
			t.Errorf("read %+v as a kick paid in mana alone", c.OptionalCosts[i])
		}
	}
}

// The turn of seed 7507404, in green and white: 4, 4 and 1 mana value, the
// first also at 6.
func TestMaxSpendKickedPaysOneCostACard7995(t *testing.T) {
	w := func(cost string) manaCost { return parseManaCost(cost, 0) }
	cards := []spendCard{{id: "elves", cost: w("{G}")}, {id: "anthem", cost: w("{2}{W}{W}")}, {id: "whisperer", cost: w("{2}{G}{G}")}}
	kicks := map[int][]manaCost{1: {w("{3}{W}{W}{W}")}}
	seven := withAnyMana(nil, 7)
	if got := maxSpendKicked(seven, cards, nil, 0, false); got != 5 {
		t.Errorf("printed costs spend %d of 7, want 5", got)
	}
	if got := maxSpendKicked(seven, cards, kicks, 0, false); got != 7 {
		t.Errorf("with the kick %d of 7, want 7", got)
	}
	if got := maxSpendKicked(seven, cards, kicks, 1<<1, false); got != 5 {
		t.Errorf("with the Anthem gone %d, want 5", got)
	}
	if cards[1].cost.total() != 4 {
		t.Error("the search changed its cards")
	}
	twoWhite := []manaUnit{manaW, manaW, manaG, manaG, manaG, manaG, manaG}
	if got := maxSpendKicked(twoWhite, cards, kicks, 0, false); got != 5 {
		t.Errorf("with two white sources %d, want 5: the kick needs a third", got)
	}
}
