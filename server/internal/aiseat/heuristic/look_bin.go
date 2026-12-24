package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_bin.go is Config.LookBinsByUse, from #7643's audit of the
// heuristic's graveyard picks: a look that puts the cards it names into
// the hand and the rest into the graveyard (Forbidden Alchemy, Professor
// Onyx's +1, Taigam, Underrealm Lich, Waker of Waves) also chooses what
// it bins.
//
// valueTakenFromLibrary priced only the card taken into the hand. With a
// Reanimate in hand, Forbidden Alchemy took the eight-mana Griselbrand it
// can't cast and binned a land, where binning Griselbrand sets up the
// reanimation and the land is the card the hand wants. #7566 priced the
// same question for a search into the graveyard (Entomb); this reads that
// price (graveyardPickValue) for every card the answer leaves, so a
// reanimation target, a flashback or escape card, and a creature card
// under Syr Konrad's payoff are worth binning, and a card that does
// nothing there costs nothing to bin.

// restIntoYourGraveyard reports whether a look into the bot's hand puts
// the cards it does not name into the bot's graveyard: "put one of them
// into your hand and the rest into your graveyard", "the other into your
// graveyard", "(the rest go to your graveyard)".
func restIntoYourGraveyard(ch *protocol.PendingChoiceView) bool {
	if !intoYourHand(ch) {
		return false
	}
	r := strings.ToLower(ch.Reason)
	return strings.Contains(r, "your graveyard") && (strings.Contains(r, "the rest") || strings.Contains(r, "the other"))
}

// lookBinValue is what the cards a look leaves for the bot's graveyard
// do there, for the answer that names named: the graveyard price of
// every option not named. valueTakenFromLibrary has already checked that
// every option is in the bot's library.
func (p *Policy) lookBinValue(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if !p.cfg.LookBinsByUse || !p.cfg.GraveyardPickByUse || !restIntoYourGraveyard(ch) {
		return 0
	}
	taken := make(map[string]bool, len(named))
	for _, id := range named {
		taken[id] = true
	}
	pl := st.graveyardPlanFor(p.cfg, ch)
	if pl.share < graveyardPickSoon {
		// With no reanimation in sight a binned creature is no target.
		// Entomb compares graveyard prices only, so a quarter for "some
		// day" ranks its options; here it would be paid against the card
		// taken into the hand, and a castable creature left behind would
		// make the look take an uncastable one.
		pl.share = 0
	}
	var v float64
	for i := range ch.Options {
		c := &ch.Options[i]
		if !taken[c.InstanceID] {
			v += st.graveyardPickValue(p.cfg, pl, c)
		}
	}
	return v
}
