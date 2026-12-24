package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// commander_pick.go is Config.CommanderPickByRecast (#6719): when the bot
// answers a target prompt of its own effect, an opposing commander counts
// at what losing it costs its owner.
//
// net_removal.go caps an opposing commander at 2 × CommanderTax and one
// turn of it, because it comes back. That cap answers whether to spend a
// card on a commander. A target prompt comes after that: the trigger is
// already going on the stack, nothing is saved for later, and the prompt
// only asks which permanent goes. The cap left out the mana the owner
// pays to cast the commander again, so Bronzebeak Foragers exiled a 1/1
// mana creature over Mirko (judged-8e917e32-1261-s3) and Grasp of Fate
// took an idle enchantment over him at 4 life (judged-959419c4-2704-s3).
//
// #7316 (commander_kill.go) settled the same question for a division of
// combat damage, and this is its price: commanderRecastCost, never above
// the commander's uncapped price nor below its capped one. A spell or an
// activation still being weighed keeps the cap: early in the game every
// commander is dear to recast, and that is no reason to spend Swords to
// Plowshares on one (judged-152bdc18-352-s2).
//
// A prompt that also offers players ("any target") keeps the cap too. It
// is damage, and when its row does not declare how much, the price takes
// every permanent as removed. The higher one sent Pyrogoyf's 6 damage at a
// 5/9 commander it does not kill (judged-d8b11db9-1077-s3).

// commanderRecastCost is what losing commander c costs its owner when it
// goes back to the command zone: the mana of its next cast, {2} more for
// each earlier one (CR 903.8), its counters (CR 122.2) and one turn of it.
func (st *state) commanderRecastCost(cfg Config, c *protocol.CardView) float64 {
	v := cfg.SpellPerMana * float64(manaValue(c.ManaCost, 0)+2*st.commanderCastsOf(c))
	if isCreature(c) {
		fresh := copyBody(c)
		v += max(st.w.CreatureValue(c)-st.w.CreatureValue(&fresh), 0)
	}
	return v + cfg.DamageToOpponent*float64(max(c.Power, 0)) + st.commanderEngineTurn(cfg, c)
}

// answersOwnRemovalPrompt reports whether the bot is choosing among
// permanents alone for an effect of its own that is already happening.
func (st *state) answersOwnRemovalPrompt() bool {
	for _, ch := range st.choices {
		if ch != nil && ch.Kind == choicePickTarget && ch.Chooser == st.me && ch.PickTarget != nil && len(ch.PickTarget.Players) == 0 &&
			(ch.PickTarget.ChosenFor == "" || ch.PickTarget.ChosenFor == st.me) {
			return true
		}
	}
	return false
}

// pickedCommanderValue raises capped, the price of opposing commander c
// under #2679's cap, to its recast cost in a target prompt of the bot's
// own. A commander another opponent has stolen keeps the cap: its
// controller does not pay for it again.
func (st *state) pickedCommanderValue(cfg Config, c *protocol.CardView, capped, full float64) float64 {
	if !cfg.CommanderPickByRecast || c.Owner != c.Controller || !st.answersOwnRemovalPrompt() {
		return capped
	}
	return max(capped, min(full, st.commanderRecastCost(cfg, c)))
}
