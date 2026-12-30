package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counted_life_loss.go is Config.PriceCountedLifeLoss (#7584): a life loss
// counted from the bot's board is worth what it takes.
//
// Ishkanah, Grafwidow's "{6}{B}: Target opponent loses 1 life for each
// Spider you control" declared no amount, so with one Spider in play its 1
// life was priced like a full drain, and the bot spent seven mana on it
// (judged-67550432-1270-s1). The clause now declares
// TargetPurpose.LifeLossPerControlled, and the entry is priced as the life
// loss the board makes of it. Off, the entry is not read.

// countedLossEntry is the bot's own entry e with LifeLoss set to what
// LifeLossPerControlled counts on the bot's side now, or nil when it
// declares one and Config.PriceCountedLifeLoss is off. A copy, so the
// card's own view is untouched.
func (p *Policy) countedLossEntry(st *state, e *protocol.TargetPurposeView) *protocol.TargetPurposeView {
	if e == nil || e.LifeLossPerControlled == "" {
		return e
	}
	if !p.cfg.PriceCountedLifeLoss {
		return nil
	}
	out := *e
	out.LifeLoss = st.creatureTypeCountOf(st.me, e.LifeLossPerControlled)
	out.LifeLossPerControlled = ""
	return &out
}

// creatureTypeCountOf counts the permanents player controls of creature
// type sub, a changeling creature among them (CR 702.73a: it is every
// creature type). Every LifeLossPerControlled the catalog declares is a
// creature type (Ishkanah's Spiders, Bishop of the Bloodstained's
// Vampires). data180, seed 18010209: Ishkanah counted 4 Spiders beside
// three Shapeshifter tokens and drained 7 a time, not 4, so its second
// drain was spent on a seat the first had killed.
func (st *state) creatureTypeCountOf(player, sub string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c != nil && c.Controller == player &&
			(hasSubtypeWord(c, sub) || isCreature(c) && hasKeyword(c, "changeling")) {
			n++
		}
	}
	return n
}
