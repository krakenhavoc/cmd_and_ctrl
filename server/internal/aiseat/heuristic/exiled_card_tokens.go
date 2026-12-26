package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// exiled_card_tokens.go is Config.PriceExiledCardTokens (#6665): a row that
// trades a card exiled with its source for a token is worth that token.
//
// judged-8dc05ac1-1055-s1: Currency Converter's "{T}: Put a card exiled with
// this artifact into its owner's graveyard. If it's a land card, create a
// Treasure token. If it's a nonland card, create a 2/2 black Rogue creature
// token." had a nonland card under it and priced the flat ActivateBase, the
// same as its "{2}, {T}: Draw a card, then discard a card". The bot looted
// with its last two lands. The row now declares the trade
// (PurposeView.ExiledCardForToken), priced as the best token its exiled
// cards make: the price its prompt's pick already has (convert_pick.go).

// exiledCardTokenValue is what the activated row of the bot's own src pays
// when it trades an exiled card for a token. ok is false when the rule has
// nothing to say: the row declares no such trade, or no card is exiled with
// src (empty_copy_rows.go refuses that).
func (p *Policy) exiledCardTokenValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceExiledCardTokens || src == nil || row == nil || row.Purpose == nil || !row.Purpose.ExiledCardForToken {
		return 0, false
	}
	best, found := 0.0, false
	for i := range st.view.Exile.Cards {
		c := &st.view.Exile.Cards[i]
		if c.ExiledWith != src.InstanceID {
			continue
		}
		if v := st.convertTokenValue(p.cfg, isLand(c)); !found || v > best {
			best, found = v, true
		}
	}
	return best, found
}
