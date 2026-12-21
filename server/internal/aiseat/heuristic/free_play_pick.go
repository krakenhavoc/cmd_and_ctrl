package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// free_play_pick.go is Config.PricePlayFreePicks (#6764): a choose_cards
// prompt whose named card is PLAYED for free, not given up.
//
// #3615's round-12 study found Evercoat Ursine's "whenever this creature
// deals combat damage to a player, … you may play one of them without
// paying its mana cost" answered "choose nothing" 7 times out of 7 (seed
// 27703). The prompt said nothing about what the pick does, so every
// answer took choose_cards' flat 0.5 and the enumerator's first, the
// empty answer, won. The prompt now declares `choose_destination:
// "play_free_exile"` (game.ChoosePlayFreeFromExile), and the pick is
// priced as the play:
//
//   - a land is putGain: the mana source it becomes, the ramp it is
//     while the bot is short of sources, its colours and the landfall it
//     sets off; nothing when the bot has no land drop left, since the
//     engine then skips the play;
//   - any other card is what it resolves into for no mana
//     (resolvedValueFor), as a free cast from hand is (puts.go).
//
// Choosing nothing is 0: an unplayed card stays exiled for a later hit,
// but a later hit is not promised, and the Ursine's controller can only
// play one card a hit. A pick whose value is not positive is still
// declined.

// choosePlayFreeFromExile is game.ChoosePlayFreeFromExile on the wire.
const choosePlayFreeFromExile = "play_free_exile"

// valuePlayFree scores one answer to a play_free_exile pick by what the
// named cards are worth played for nothing. The second return is false
// when the rule has no opinion: the Config is off, or the prompt declares
// another destination.
func (p *Policy) valuePlayFree(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PricePlayFreePicks || ch == nil || ch.ChooseDestination != choosePlayFreeFromExile {
		return 0, false
	}
	opts := make(map[string]*protocol.CardView, len(ch.Options))
	for i := range ch.Options {
		opts[ch.Options[i].InstanceID] = &ch.Options[i]
	}
	var v float64
	for _, id := range named {
		c := opts[id]
		if c == nil {
			continue
		}
		if isLand(c) {
			if st.seat != nil && st.seat.LandDropsPerTurn > st.seat.LandsPlayedThisTurn {
				v += p.putGain(st, c, false)
			}
			continue
		}
		v += p.resolvedValueFor(st, c, 0, cardPurpose(c), false, false)
	}
	return v, true
}
