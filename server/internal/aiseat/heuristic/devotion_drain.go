package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// devotion_drain.go is Config.DevotionDrains (#6724): a permanent whose
// enters effect drains each opponent by its controller's devotion.
//
// In A 5008 sw (#3615 round 9, devotion-drain-93bbde3d-1553-s3) the last
// opponent was on 3 and the bot held Gray Merchant of Asphodel with
// Vindictive Vampire on the battlefield: four devotion to black, a
// drain of 4, the game. It recast Syr Konrad instead and lost. The
// catalog declared nothing the drain does, so neither the kill search
// (lethal_search.go) nor the finisher price (finisher.go) saw it. The
// card now declares the colours it counts, and the bot counts them as
// CR 700.5 does once the card is on the battlefield: the symbols of the
// mana costs of its permanents, the card's own included (st.devotion).

// devotionDrain is the life each opponent loses as card enters under
// the bot's control, by its declared devotion drain: 0 with the config
// off or no such declaration.
func (p *Policy) devotionDrain(st *state, card *protocol.CardView) int {
	if !p.cfg.DevotionDrains || card == nil || card.Purpose == nil || card.Purpose.DevotionDrain == "" {
		return 0
	}
	return st.devotion(card.Purpose.DevotionDrain, card)
}
