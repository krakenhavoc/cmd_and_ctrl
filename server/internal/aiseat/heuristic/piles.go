package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// piles.go prices the two prompts of a pile split (#3615): Fact or
// Fiction's "an opponent separates those cards into two piles" and the
// pick of a pile that follows it.
//
// Before, neither had a rule. The split is a reveal_pick, which fell to
// "unrecognised choice", so the splitter kept the enumerator's first
// answer, "choose nothing": one empty pile and one of all five. The pick
// is an option_pick, which fell the same way, so the caster took pile 1,
// the empty one, and Fact or Fiction drew nothing.
//
// Both read the piles by what their cards are worth to the player who
// gets them (cardValue, plus pileCardBase a card so that a face-down or
// hidden card still counts). The pick takes the pile worth most when
// the cards are the bot's own, and gives an opponent the pile worth
// least. The split, by an opponent of the owner, makes the bigger pile
// as small as it can; by the owner, it makes the smaller pile as big as
// it can, since an opponent picks.
//
// Only piles of cards off the battlefield are priced: those are the
// "put that pile into your hand" splits (Fact or Fiction, Steam Augury,
// Truth or Tale, Brilliant Ultimatum, Boneyard Parley). A split of
// permanents (Liliana of the Veil's −6, Do or Die) loses the pile it
// names, the other direction, and keeps its old answer.

// pileCardBase is what any card in a pile is worth on top of its
// cardValue: a card is a card, even one whose face the bot cannot see.
const pileCardBase = 0.5

// pileValue is what a pile of cards is worth to whoever gets it.
func (st *state) pileValue(cfg Config, cards []*protocol.CardView) float64 {
	var v float64
	for _, c := range cards {
		v += st.cardValue(cfg, c) + pileCardBase
	}
	return v
}

// offBattlefield reports whether none of the cards is a permanent on the
// battlefield.
func (st *state) offBattlefield(cards []*protocol.CardView) bool {
	for _, c := range cards {
		if c == nil || st.bf[c.InstanceID] != nil {
			return false
		}
	}
	return true
}

// pilePickValue prices the take of one pile of an option_pick whose
// options are piles of cards. ok is false for any other option_pick.
func (st *state) pilePickValue(cfg Config, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	// A council vote over two cards (Custodi Squire) has the same shape
	// and its own rule (vote.go).
	if !cfg.PricePiles || ch == nil || ch.CouncilVote != nil || index == nil || len(ch.PickOptions) != 2 || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "", false
	}
	var all []*protocol.CardView
	for i := range ch.PickOptions {
		for j := range ch.PickOptions[i].Cards {
			all = append(all, &ch.PickOptions[i].Cards[j])
		}
	}
	if len(all) == 0 || !st.offBattlefield(all) {
		return 0, "", false
	}
	opt := &ch.PickOptions[*index]
	pile := make([]*protocol.CardView, 0, len(opt.Cards))
	for j := range opt.Cards {
		pile = append(pile, &opt.Cards[j])
	}
	v := st.pileValue(cfg, pile)
	if owner := pileOwner(ch, all); owner != "" && owner != st.me {
		return -v, "pile: give them the smaller pile", true
	}
	return v, "pile: take the bigger pile", true
}

// pileOwner is the player whose cards the piles are: the prompt's
// FromPlayer, else the cards' owner.
func pileOwner(ch *protocol.PendingChoiceView, cards []*protocol.CardView) string {
	if ch.FromPlayer != "" {
		return ch.FromPlayer
	}
	for _, c := range cards {
		if c.Owner != "" {
			return c.Owner
		}
	}
	return ""
}

// isPileSplit reports whether a reveal_pick is the first leg of a pile
// split: any subset of the revealed cards is an answer (no floor, a
// ceiling of all of them), where Gifts Ungiven and Intuition fix the
// count.
func isPileSplit(ch *protocol.PendingChoiceView) bool {
	return ch != nil && ch.ChooseMin == 0 && len(ch.Options) > 1 && ch.ChooseMax == len(ch.Options)
}

// pileSplitValue prices one split: the named cards are one pile, the
// rest the other.
func (st *state) pileSplitValue(cfg Config, ch *protocol.PendingChoiceView, named []string) (float64, string, bool) {
	if !cfg.PricePiles || !isPileSplit(ch) {
		return 0, "", false
	}
	all := make([]*protocol.CardView, 0, len(ch.Options))
	for i := range ch.Options {
		all = append(all, &ch.Options[i])
	}
	if !st.offBattlefield(all) {
		return 0, "", false
	}
	in := make(map[string]bool, len(named))
	for _, id := range named {
		in[id] = true
	}
	var one, two []*protocol.CardView
	for _, c := range all {
		if in[c.InstanceID] {
			one = append(one, c)
		} else {
			two = append(two, c)
		}
	}
	a, b := st.pileValue(cfg, one), st.pileValue(cfg, two)
	if pileOwner(ch, all) == st.me {
		return min(a, b), "pile split: make the smaller pile as big as it can be", true
	}
	return -max(a, b), "pile split: make the bigger pile as small as it can be", true
}
