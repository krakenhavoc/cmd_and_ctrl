package heuristic

// own_draw_triggers.go is Config.CreditOwnDrawTriggers (#7681): a card the
// bot gives an opponent also pays the bot what its own triggers on that
// draw give it.
//
// Loran of the Third Path's "You and target opponent each draw a card" was
// priced at the bot's card less the opponent's, with Consecrated Sphinx and
// Smothering Tithe out on the bot's side: two more cards and a Treasure
// that no price read (judged-ef3707ec-1685-s2).
//
// giftsValue adds, for each card a live opponent draws, what each of the
// bot's triggered rows that declares Fires "opponent_draw" gives:
//
//   - its Draws, priced as draw_value.go prices a draw, in the hand room
//     left by the cards the same move draws the bot (state.moveDraws). The
//     Sphinx's draw is a "you may", so it is never worth less than nothing;
//   - its Tokens at TokenWeight, and drawTaxPaidShare of that while the
//     opponent has mana to pay with: Smothering Tithe, the one such row in
//     the catalog, makes its Treasure unless that player pays {2}.
//
// The life a row takes from the player who drew (DrawerLosesLife) is not
// read here; ownPunisherDrain counts it for an each-player draw.

// drawTaxPaidShare is the share of an opponent_draw row's tokens the bot
// expects from an opponent who has open mana.
const drawTaxPaidShare = 0.5

// ownDrawTriggers is what the bot's own opponent_draw rows give it for the
// cards gifts hands each opponent.
func (p *Policy) ownDrawTriggers(st *state, gifts map[string]*giftAmounts) float64 {
	if !p.cfg.CreditOwnDrawTriggers || st.view == nil {
		return 0
	}
	draws, tokens := 0, 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "opponent_draw" {
				draws += r.Purpose.Draws
				tokens += r.Purpose.Tokens
			}
		}
	}
	if draws <= 0 && tokens <= 0 {
		return 0
	}
	// Whole and half counts only, so the map's order changes no sum.
	cards, made := 0, 0.0
	for seat, g := range gifts {
		e := st.evals[seat]
		if seat == st.me || g.draws <= 0 || e == nil || e.Eliminated {
			continue
		}
		cards += draws * g.draws
		n := float64(tokens * g.draws)
		if tokens > 0 && st.openManaOf(seat) > 0 {
			n *= drawTaxPaidShare
		}
		made += n
	}
	v := p.cfg.TokenWeight * made
	if cards > 0 {
		first := float64(st.moveDraws)
		if g := gifts[st.me]; g != nil {
			first += float64(g.draws)
		}
		v += max(0, p.drawsValue(st, first+float64(cards), nil)-p.drawsValue(st, first, nil))
	}
	return v
}
