package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// draw_punisher_lethal.go is Config.PriceLethalDrawPunisher (#7633): an
// opposing permanent that makes the bot lose life for each card it draws is
// priced, as a removal target, by how soon the cards the bot is going to
// draw anyway kill it.
//
// #6920 (draw_punisher.go) charges the draws the bot chooses. It does not
// charge the ones it can't decline: its draw step, and what a group-hug
// table's Dictate of Kruphix and Temple Bell draw for it. In
// judged-ec295ae8-2363-s3 the bot was at 4 life with Scrawling Crawler (1
// life a card) across from it and four cards to come before its next main
// phase. Its removal went at a 2/2 Bird, and the Crawler was priced as a 3/2.
//
// The cards to come are the library clock (library_clock.go): what the bot's
// library has lost per turn of its own over its last few turns, at least its
// draw step. The table's own draw engines mostly declare no draw, so the
// clock is the only count of them the view gives. It also counts cards the
// bot chose to draw, which are punished as well.
//
// When one turn of the clock takes the bot's life the permanent has the floor
// of a token engine that kills next turn (token_engine_lethal.go), for the
// same reason: no blocker stops it. Instant removal at it is not held for an
// opponent's turn either. When it takes two or three turns, the floor counts
// in the share 1/N, as a commander's clock does (commander_clock.go). Only
// declared life loss counts (drawer_loses_life): Orcish Bowmasters' damage
// goes where its controller aims it.

// drawPunisherClock is how many turns of the library clock's draws kill the
// bot through its opponents' declared per-draw life loss, when permanent c
// is one of the punishers: 1 is within the next turn. 0 is not one, or more
// than commanderClockHits turns.
func (st *state) drawPunisherClock(cfg Config, c *protocol.CardView) int {
	if !cfg.PriceLethalDrawPunisher || c == nil || c.Controller == st.me || drawerLoses(c) <= 0 || st.sparesOurDraws(cfg, c) ||
		st.myEval == nil || st.myEval.Life <= 0 || st.myEval.CantLoseLife {
		return 0
	}
	per := 0
	for i := range st.view.Battlefield.Cards {
		if x := &st.view.Battlefield.Cards[i]; x.Controller != st.me && !st.sparesOurDraws(cfg, x) {
			per += drawerLoses(x)
		}
	}
	lost := float64(per) * st.turnDraws(cfg) // #9577 (draw_step_loss.go)
	for n := 1; n <= commanderClockHits; n++ {
		if lost*float64(n) >= float64(st.myEval.Life) {
			return n
		}
	}
	return 0
}

// engineKillShare is the share of the lethal engine floor removing opposing
// permanent c is worth: 1 for one that kills the bot by its next turn, 1/N
// for a draw punisher N turns from it, 0 for neither.
func (st *state) engineKillShare(cfg Config, c *protocol.CardView) float64 {
	if st.tokenEngineLethal(cfg, c) || st.graveyardKills(cfg, c) || st.seenDrainLethal(cfg, c) { // stack_graveyard_kill.go, #6767; seen_drain_lethal.go, #10034
		return 1
	}
	if n := st.drawPunisherClock(cfg, c); n > 0 {
		return 1 / float64(n)
	}
	return 0
}

// drawerLoses is the life c's declared rows make an opponent of its
// controller lose for each card that opponent draws.
func drawerLoses(c *protocol.CardView) int {
	if c.Unimplemented {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "opponent_draw" {
			n += max(r.Purpose.DrawerLosesLife, 0)
		}
	}
	return n
}
