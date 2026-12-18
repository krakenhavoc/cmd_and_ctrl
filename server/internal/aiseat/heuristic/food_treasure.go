package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// food_treasure.go is #6901's Config.FoodByLife: "create a Food token or
// a Treasure token" (Tireless Provisioner) answered by what each buys.
//
// The option pick was unrecognised, so the first option, the Treasure,
// always won: at 8 life under Sheoldred, the Apocalypse, with a land base
// that already cast everything in hand, the bot took one mana over 3
// life. With the switch a Food is priced at the 3 life it gains, at the
// marginal price of life (MarginalLife, dearer in the danger zone), and a
// Treasure at a mana source's worth when the hand holds a card the bot's
// mana sources cannot yet cast, and half that when they can. A Clue is a
// card drawn later, at half the Hand weight.

const foodLife = 3

// foodTreasureValue prices one option of a token choice. ok is false
// when the option is not a Food, a Treasure or a Clue.
func (st *state) foodTreasureValue(ch *protocol.PendingChoiceView, idx *int) (float64, string, bool) {
	if ch == nil || idx == nil || *idx < 0 || *idx >= len(ch.PickOptions) || st.myEval == nil {
		return 0, "", false
	}
	l := strings.ToLower(ch.PickOptions[*idx].Label)
	if !strings.HasPrefix(l, "create a ") {
		return 0, "", false
	}
	switch {
	case strings.Contains(l, "food"):
		return foodLife * st.w.MarginalLife(st.myEval.Life), "a Food: 3 life", true
	case strings.Contains(l, "treasure"):
		v := st.w.ManaSource / 2
		if st.handNeedsMana() {
			v = st.w.ManaSource
		}
		return v, "a Treasure: one more mana", true
	case strings.Contains(l, "clue"):
		return st.w.Hand / 2, "a Clue: a card later", true
	}
	return 0, "", false
}

// handNeedsMana reports whether the hand or the command zone holds a
// nonland card whose mana value is more than the bot's mana sources.
func (st *state) handNeedsMana() bool {
	sources := 0
	for _, c := range st.bf {
		if c.Controller == st.me && len(c.ManaAbilities) > 0 {
			sources++
		}
	}
	for _, c := range st.mine {
		if isType(c, "land") {
			continue
		}
		if manaValue(c.ManaCost, 0) > sources {
			return true
		}
	}
	return false
}
