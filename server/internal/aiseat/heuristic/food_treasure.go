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
//
// With Config.FoodReadsThreat (#7475) the Food's life is priced at
// the life the bot would be on after the biggest opposing board's next
// swing (foodLifeAfterSwing), not at its life now: at 12 life against a
// 28-power board the bot took a Treasure it had nothing to spend on
// (judged45's judged-2eadc212-1765-s2), because 12 is above the danger
// line and the Food's 3 life read as 0.36 against the Treasure's 0.50.
//
// With Config.FoodBareLabels (#7699) an option labelled bare "Clue",
// "Food" or "Treasure" is read too, as long as every option on offer is
// one of the three. The Third Doctor's "create a Clue, a Food or a
// Treasure token?" labels its options that way, so the price never ran
// and the Clue, listed first, won 7 of 7 times in data58's games. Maître
// Tree labels its Treasure and Food the same way beside a Squirrel and a
// Beast this file does not price, so that prompt keeps its old answer.

const foodLife = 3

// foodTreasureValue prices one option of a token choice. ok is false
// when the option is not a Food, a Treasure or a Clue.
func (st *state) foodTreasureValue(ch *protocol.PendingChoiceView, idx *int, threat, bare bool) (float64, string, bool) {
	if ch == nil || idx == nil || *idx < 0 || *idx >= len(ch.PickOptions) || st.myEval == nil {
		return 0, "", false
	}
	l := strings.ToLower(ch.PickOptions[*idx].Label)
	if !strings.HasPrefix(l, "create a ") && !(bare && allBareTokenOptions(ch)) {
		return 0, "", false
	}
	switch {
	case strings.Contains(l, "food"):
		life := st.myEval.Life
		if threat {
			life = st.foodLifeAfterSwing()
		}
		return foodLife * st.w.MarginalLife(life), "a Food: 3 life", true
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

// allBareTokenOptions reports whether every option of ch is labelled
// bare "Clue", "Food" or "Treasure" (The Third Doctor's token choice).
func allBareTokenOptions(ch *protocol.PendingChoiceView) bool {
	if len(ch.PickOptions) == 0 {
		return false
	}
	for _, o := range ch.PickOptions {
		switch strings.ToLower(strings.TrimSpace(o.Label)) {
		case "clue", "food", "treasure":
		default:
			return false
		}
	}
	return true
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

// foodLifeAfterSwing is the bot's life less the power of the biggest
// opposing board: every creature an opponent still in the game controls
// with power above 0 and no defender, the next attack it could make at
// the bot. Never below 1.
func (st *state) foodLifeAfterSwing() int {
	swing := map[string]int{}
	for _, c := range st.bf {
		if c == nil || c.Controller == st.me || !isCreature(c) || c.Power <= 0 || hasKeyword(c, "defender") {
			continue
		}
		if ev := st.evals[c.Controller]; ev == nil || ev.Eliminated {
			continue
		}
		swing[c.Controller] += c.Power
	}
	most := 0
	for _, p := range swing {
		most = max(most, p)
	}
	return max(st.myEval.Life-most, 1)
}
