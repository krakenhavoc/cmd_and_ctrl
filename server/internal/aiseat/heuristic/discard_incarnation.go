package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_incarnation.go is #7242's Config.DiscardSeesIncarnation: an
// incarnation does its work from the graveyard, so discarding it costs
// little. Anger says "as long as this card is in your graveyard and you
// control a Mountain, creatures you control have haste" (#7141's
// GraveyardTeamWith "mountain", GraveyardTeamKeyword "haste"). Its keep
// value priced it as a four-mana 2/2, so the bot discarded Ulvenwald Hydra
// to hand size with a Mountain out (judged-42c4382e-1797-s0) and gave
// Disinformation Campaign Coram, the Undertaker (judged-7edd50c5-1208-s2).
//
// A discard of an implemented incarnation the bot owns, with no card of its
// name already in the bot's graveyard (a second copy adds nothing), is
// credited:
//
//   - its whole keep value while the bot controls a land of its type: in
//     the graveyard it gives the team its keyword at once, which the body
//     cast from hand never does;
//   - FuelRecast of its keep value while it controls none: it starts
//     working when the land arrives, the share a card that works again
//     from the graveyard keeps everywhere else.
//
// The credit is taken only at a discard, and not while a permanent of the
// bot's exiles what it discards (Bag of Holding). #8057's
// IncarnationDiscardKill, which keeps a lethal incarnation at nothing, is
// unchanged. Off (the baseline and `heuristic-without:DiscardSeesIncarnation`)
// the incarnation is charged its whole keep value, as before.

// incarnationCredit is what discarding hand card c gives back.
func (st *state) incarnationCredit(cfg Config, c *protocol.CardView) float64 {
	if !cfg.DiscardSeesIncarnation || c == nil || c.Unimplemented || c.Purpose == nil ||
		c.Purpose.GraveyardTeamWith == "" || c.Purpose.GraveyardTeamKeyword == "" ||
		st.seat == nil || c.Owner != st.me || st.exilesDiscards() == exilesDiscardAlways {
		return 0
	}
	if slices.ContainsFunc(st.seat.Graveyard.Cards, func(g protocol.CardView) bool { return g.Name == c.Name }) {
		return 0
	}
	share := 1.0
	if st.landsOfType(c.Purpose.GraveyardTeamWith, "") == 0 {
		share = min(max(cfg.FuelRecast, 0), 1)
	}
	return share * max(st.handKeepValue(cfg, c), 0)
}

// discardBackCredit is what the graveyard gives back for discarding hand
// card c: a return of its own (discard_return.go) or an incarnation's
// keyword.
func (st *state) discardBackCredit(cfg Config, c *protocol.CardView) float64 {
	return st.returnCredit(cfg, c) + st.incarnationCredit(cfg, c)
}
