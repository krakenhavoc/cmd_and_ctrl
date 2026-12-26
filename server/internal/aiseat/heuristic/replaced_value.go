package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// replaced_value.go is Config.PriceReplacedValue (#7119): an offer that
// replaces something the bot has is weighed against what it replaces.
//
// Three judged windows took the new thing because it was worth something:
//
//   - Pantlaza's discover hit March of the Canonized and the bot cast it
//     free. A free cast's X is 0 (CR 107.3b), so it made nothing, where
//     "don't cast" puts the card into hand to be cast for a real X
//     (judged-93eb2719-710-s0);
//   - the bot dredged Life from the Loam in place of Temple Bell's draw
//     with five lands in hand and one land drop a turn
//     (judged-ac21c868-2304-s0);
//   - Mimic Vat exiled a dying Kari Zev, which put the imprinted Regal
//     Behemoth into the graveyard (judged-f991b103-1222-s0).

// freeXForHand reports whether cast m is a discover's free cast of a card
// with {X} in its cost: X is 0, and declining puts the card into the
// bot's hand (CR 701.57a). A cascade's decline loses the card, so its
// free cast is taken whatever X is.
func (p *Policy) freeXForHand(st *state, m legal.Move, cp castParams) bool {
	if !p.cfg.PriceReplacedValue || m.ResolutionCast == "" || cp.XValue > 0 {
		return false
	}
	for i := range st.view.PendingChoices {
		ch := &st.view.PendingChoices[i]
		if ch.ID != m.ResolutionCast || ch.MayCastKeyword != "discover" {
			continue
		}
		for j := range ch.Options {
			if o := &ch.Options[j]; o.InstanceID == cp.InstanceID && strings.Contains(o.ManaCost, "{X}") {
				return true
			}
		}
	}
	return false
}

// dredgeForUnplayableLands reports whether a dredge returns only lands the
// bot cannot use: with the lands it wants on the battlefield and two or
// more in hand, one land drop a turn is spent for this turn and the next.
// The dredged card is a land, or one whose spell targets cards in a
// graveyard: among the cards with dredge, Life from the Loam alone.
func (p *Policy) dredgeForUnplayableLands(st *state, card *protocol.CardView) bool {
	if !p.cfg.PriceReplacedValue || card == nil || st.myMana < p.cfg.LandsWanted {
		return false
	}
	if !isLand(card) && card.TargetMode != "card_in_graveyard" {
		return false
	}
	n := 0
	for _, h := range st.seatHand() {
		if isLand(&h) {
			n++
		}
	}
	return n >= 2
}

// imprintDowngrade reports whether a "yes" to an imprint swap gives up
// more than it takes: "you may exile that card. If you do, return each
// other card exiled with this artifact to its owner's graveyard". The card
// given up is the one exiled with the prompt's source. The one taken just
// died, so it is the last creature card of some graveyard; the best of
// those is read, so a swap is declined only when no candidate is worth the
// old imprint.
func (p *Policy) imprintDowngrade(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.PriceReplacedValue || ch == nil || !strings.Contains(strings.ToLower(ch.AutoAnswerKey), "return each other card exiled with this") {
		return false
	}
	old := st.imprintOf(ch.Source)
	if old != nil && old.ExiledWith == "" && p.cfg.ImprintNeedsItsExile && !st.exiledBy(old.InstanceID, ch.Source) {
		// #8458: an empty Vat beside an encored Broodmate Tyrant.
		old = nil
	}
	if old == nil {
		return false
	}
	taken := 0.0
	for i := range st.view.Seats {
		cards := st.view.Seats[i].Graveyard.Cards
		for j := len(cards) - 1; j >= 0; j-- {
			if isCreature(&cards[j]) {
				taken = max(taken, st.w.CreatureValue(&cards[j]))
				break
			}
		}
	}
	return taken > 0 && st.w.CreatureValue(old) > taken
}

// exiledBy reports whether the view's log shows card id put into exile in
// a batch where an ability of the permanent src resolved: Mimic Vat's
// "exile that card" (#8458). The log is a window, so an imprint taken long
// ago is not seen, and then nothing is read as imprinted.
func (st *state) exiledBy(id, src string) bool {
	batches := map[uint64]bool{}
	for i := range st.view.Log {
		if e := &st.view.Log[i]; e.Kind == "resolve" && e.CardID == src {
			batches[e.Batch] = true
		}
	}
	for i := range st.view.Log {
		if e := &st.view.Log[i]; e.CardID == id && e.NewZone == "exile" && batches[e.Batch] {
			return true
		}
	}
	return false
}

// imprintOf is the creature card exiled with the permanent id. A view
// recorded before `exiled_with` was sent marks no card; then it is the only
// creature card in exile, if there is exactly one.
func (st *state) imprintOf(id string) *protocol.CardView {
	var only *protocol.CardView
	n, marked := 0, false
	for i := range st.view.Exile.Cards {
		c := &st.view.Exile.Cards[i]
		marked = marked || c.ExiledWith != ""
		if !isCreature(c) {
			continue
		}
		if c.ExiledWith == id {
			return c
		}
		only = c
		n++
	}
	if marked || n != 1 {
		return nil
	}
	return only
}
