package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// enters_land_tokens.go is Config.PriceEntersLandTokens (#8079): a
// permanent whose enters effect makes a creature token for each land its
// controller controls (Avenger of Zendikar: "When this creature enters,
// create a 0/1 green Plant creature token for each land you control").
// The trigger declared nothing, so the bot priced Avenger as a plain
// seven-mana 5/5 at any land count (4.36), and Finale of Devastation at
// about 22 lands took Rampaging Baloths over it (bot85, seed 8500100
// T13). The card now declares Purpose.TokensCounted "lands_you_control"
// and each token's body, as Garruk, Primal Hunter's −6 does on its row
// (#7912, land_counted_tokens.go).
//
// The tokens are counted off the bot's battlefield as it stands, and
// priced as any declared token is (tokensValue: TokenWeight each, and the
// token's body under PriceTokenBodies):
//
//   - on a cast, and wherever else the card's enters effect is priced
//     (purposeValue, via withLandTokens);
//   - on a search pick (searchLandTokensValue), when the search puts the
//     card onto the battlefield, or where the bot casts it within its
//     next turn (searchedCardComesSoon, as #7317's enter payoffs are).
//
// Off (`heuristic-without:PriceEntersLandTokens`), the card is priced by
// its body alone, as before.

// landsControlled is how many lands the bot controls.
func (st *state) landsControlled() int {
	n := 0
	for _, c := range st.bfCards() {
		if c != nil && c.Controller == st.me && isLand(c) {
			n++
		}
	}
	return n
}

// withLandTokens is ps with its land-counted tokens made, one for each
// land the bot controls; unchanged with Config.PriceEntersLandTokens off
// or for a purpose that makes none.
func (p *Policy) withLandTokens(st *state, ps purposeSet) purposeSet {
	if !p.cfg.PriceEntersLandTokens || ps.landTokenBody == nil {
		return ps
	}
	n := st.landsControlled()
	if n <= 0 {
		return ps
	}
	ps.tokens += n
	ps.creatureTokens += n
	ps.tokenBody = ps.landTokenBody
	ps.bodiedTokens += n
	return ps
}

// searchLandTokensValue is what the land-counted tokens of searched card
// c's enters effect are worth to the bot, when the search puts it where
// they will be made soon: zero for a search into the graveyard, for a
// card that makes none, and with Config.PriceEntersLandTokens off.
func (p *Policy) searchLandTokensValue(st *state, ch *protocol.PendingChoiceView, c *protocol.CardView) float64 {
	if !p.cfg.PriceEntersLandTokens || c == nil || c.Unimplemented || isLand(c) || intoYourGraveyard(ch) {
		return 0
	}
	ps := cardPurpose(c)
	if ps.landTokenBody == nil {
		return 0
	}
	made := p.withLandTokens(st, purposeSet{landTokenBody: ps.landTokenBody})
	if made.tokens == 0 || !p.searchedCardComesSoon(st, ch, c) {
		return 0
	}
	return p.tokensValue(st, made)
}

// plannedLandTokens is what the lands this turn's plan (`now`) puts onto
// the battlefield add to next turn's cast of c, when c's enters effect
// makes a token for each land: the two-turn comparison (rocknow.go)
// prices next turn's casts on this turn's board, so without it Hour of
// Promise's two lands made Avenger of Zendikar no bigger than Solemn
// Simulacrum's one. Zero with Config.PriceEntersLandTokens off, for a
// card that makes none, and for a plan that puts no land out.
func (p *Policy) plannedLandTokens(st *state, c *protocol.CardView, now []*planCandidate) float64 {
	if !p.cfg.PriceEntersLandTokens || c == nil {
		return 0
	}
	body := cardPurpose(c).landTokenBody
	if body == nil {
		return 0
	}
	extra := 0
	for _, n := range now {
		if n != nil && n.card != nil {
			extra += castPurpose(n.card, decode[castParams](n.move.Params)).lands
		}
	}
	if extra <= 0 {
		return 0
	}
	have := st.landsControlled()
	at := func(k int) float64 {
		return p.tokensValue(st, purposeSet{tokens: k, creatureTokens: k, tokenBody: body, bodiedTokens: k})
	}
	return at(have+extra) - at(have)
}
