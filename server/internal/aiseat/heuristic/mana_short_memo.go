package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// manaShortKey is one manaShort question (#10055). manaShort reads the
// hand, the bot's permanents, the lands a search has picked and three
// switches, so the key names each: the hand by its backing array and
// length (withHandOut swaps in a fresh copy, so a hand with cards set
// aside is a different key), the permanents by the map and its size.
//
// It is a memo because the discard prices are cubic in the hand:
// handKeepValue prices each card, a land's landKeepValue reprices every
// spell in hand with and without it, and each of those is a manaShort
// that walks the hand. At seven cards that is nothing; curated table 3
// seed 2628004 has izzet-spellslinger draw to 48, and its round-10
// passes took 30 s each, 55% of the replay's CPU under handKeepValue.
type manaShortKey struct {
	seat     *protocol.PlayerView
	hand     *protocol.CardView
	handLen  int
	bfLen    int
	picked   int
	lastPick *protocol.CardView
	card     string
	cost     string
	sources  int
	without  string
	pipsOnce bool
	colorles bool
}

// manaShortKeyFor is c's key, or false for a card with no identity (a
// card view built on the fly), which is priced afresh each time.
func (st *state) manaShortKeyFor(cfg Config, c *protocol.CardView, sources int, without string) (manaShortKey, bool) {
	if c == nil || c.InstanceID == "" || st.seat == nil {
		return manaShortKey{}, false
	}
	k := manaShortKey{
		seat: st.seat, handLen: len(st.seat.Hand.Cards), bfLen: len(st.bf), picked: len(st.searchPicked),
		card: c.InstanceID, cost: c.ManaCost, sources: sources, without: without,
		pipsOnce: cfg.ShortPaysPipsOnce, colorles: cfg.DiscardSeesUncastable,
	}
	if k.picked > 0 {
		k.lastPick = st.searchPicked[k.picked-1]
	}
	if k.handLen > 0 {
		k.hand = &st.seat.Hand.Cards[0]
	}
	return k, true
}
