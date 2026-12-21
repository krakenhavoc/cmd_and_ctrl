package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// granted_sacrifice.go: a row another permanent grants that sacrifices
// the card it is on (#7079).
//
// ADR 0126 owner decision 6 keeps the flat ActivateBase for a row with
// no priced purpose, and #4318 left such a row's self-sacrifice
// uncharged when it has no target: the proxy stands for what the card
// was printed to be cracked for (a Food, a Treasure). A GRANTED row is
// not that. Gourmand's Talent makes every artifact the bot controls a
// Food on its turn, with "{2}, {T}, Sacrifice this artifact: You gain 3
// life.", and the flat proxy with the artifact free sacrificed Sol Ring
// at 41 life, Lightning Greaves, Helm of the Host and a 7-mana Rolling
// Hamsphere for 3 life each (precon sweep, develop 4d39eb5f7). The card
// had another job, and the row gives it up: the row pays for the source
// as a priced row does (selfSacrificeCost, nothing when the source is
// dying anyway). A token keeps the proxy: a Treasure or Food token
// granted the same row is the fuel the proxy was for.

// grantedSacrificeCharged reports whether an unpriced, untargeted row
// pays for sacrificing its source under Config.ChargeGrantedSacrifice:
// the row is granted by another object and its source is not a token.
func (p *Policy) grantedSacrificeCharged(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	return p.cfg.ChargeGrantedSacrifice && src != nil && row != nil && row.SacrificeSelf &&
		row.GrantedBy != nil && !src.IsToken
}
