package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opponent_discard.go — #6665: an activated row that declared nothing
// and so kept the flat ActivateBase, less its tapped blocker, and was
// never used.
//
// Tinybones, Bauble Burglar's "{3}{B}, {T}: Each opponent discards a
// card. Activate only as a sorcery." now declares
// `each_opponent_discards: 1` (Purpose.EachOpponentDiscards). Under
// Config.PriceOpponentDiscards it is priced as a targeted discard's
// entry is (giftsValue, target_purpose.go): each opponent with a card in
// hand loses DiscardWeight per card, at the opposition weights' share.
// With no opponent holding a card it buys nothing and is below passing.

// idleOpponentDiscard prices an each-opponent discard when no opponent
// holds a card: below passing.
const idleOpponentDiscard = -0.25

// opponentsDiscardValue prices row's discard for each opponent, and
// whether row declares one under this Config.
func (p *Policy) opponentsDiscardValue(st *state, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceOpponentDiscards || row == nil || row.Purpose == nil || row.Purpose.EachOpponentDiscards <= 0 {
		return 0, false
	}
	gifts := map[string]*giftAmounts{}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == st.me || s.Eliminated || s.Hand.Count == 0 {
			continue
		}
		gifts[s.ID] = &giftAmounts{discards: min(row.Purpose.EachOpponentDiscards, s.Hand.Count)}
	}
	if len(gifts) == 0 {
		return idleOpponentDiscard, true
	}
	return p.giftsValue(st, gifts, nil), true
}
