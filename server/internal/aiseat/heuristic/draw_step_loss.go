package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// draw_step_loss.go is Config.DrawPunishersCountTheStep (#9577): an
// opposing draw punisher is read by every card the coming draw step brings
// to every player on the bot's life total.
//
// Two rules ask how soon an opponent's per-draw life loss kills the bot.
// atPunisherBest (punisher_pick.go) keeps an upkeep answer at the punisher
// when the draw step would kill, and counted one card for it.
// drawPunisherClock (draw_punisher_lethal.go) counted the bot's own draws
// alone. In seed 9520061, turn 7, a Two-Headed Giant team was on 4 life
// under an opponent's Spiteful Visions, which gives each player a second
// card and deals 1 damage for each card drawn. Both teammates draw two, so
// the draw step kills the team. The bot read a loss of 1 and moved its Beast
// Within from the Visions to a 6/6.
//
// With the switch on:
//
//   - a draw step is its own card plus what the DrawStepDraws rows on the
//     battlefield add (Howling Mine, Spiteful Visions), up to the player's
//     draw limit. This holds at every table.
//   - the draws of a teammate who shares the life total (CR 810.9) count
//     beside the bot's. A teammate's own punisher that hits only its
//     opponents takes nothing from the team and is left out.
//
// The view tells the bot nothing about the teammate's pace beyond the draw
// step, so the library clock stays the bot's alone.

// drawStepCards is how many cards seat id draws in its next draw step.
func (st *state) drawStepCards(id string) int {
	n := 1
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Unimplemented || (c.Tapped && !isCreature(c)) {
			// Howling Mine gives nothing while it's tapped, as
			// sharedDrawLoss has it (shared_draw_engines.go).
			continue
		}
		for j := range c.AbilityRows {
			if r := &c.AbilityRows[j]; r.Kind == "triggered" && r.Purpose != nil {
				n += max(r.Purpose.DrawStepDraws, 0)
			}
		}
	}
	if s := st.seatByID(id); s != nil && s.DrawLimit != nil {
		n = min(n, s.DrawLimit.Max)
	}
	return n
}

// mateStepCards is the draw-step cards of the teammates whose life is the
// bot's. 0 at a table with no shared life.
func (st *state) mateStepCards() int {
	n := 0
	if !st.sharedTeams {
		return 0
	}
	for id := range st.mates {
		if e := st.evals[id]; e != nil && !e.Eliminated && !e.CantLoseLife {
			n += st.drawStepCards(id)
		}
	}
	return n
}

// stepDraws is how many draws of the bot's next draw step take its life, for
// the upkeep's answer: 1 with the switch off.
func (st *state) stepDraws(cfg Config) int {
	if !cfg.DrawPunishersCountTheStep {
		return 1
	}
	return st.drawStepCards(st.me) + st.mateStepCards()
}

// turnDraws is stepDraws for a whole turn: the bot's library clock when that
// is more than its draw step.
func (st *state) turnDraws(cfg Config) float64 {
	own := max(st.drawsPerTurn, 1)
	if !cfg.DrawPunishersCountTheStep {
		return own
	}
	return max(own, float64(st.drawStepCards(st.me))) + float64(st.mateStepCards())
}

// sparesOurDraws reports whether c is a teammate's punisher that hits only
// its controller's opponents, so not the bot's team.
func (st *state) sparesOurDraws(cfg Config, c *protocol.CardView) bool {
	if !cfg.DrawPunishersCountTheStep || !st.mate(c.Controller) {
		return false
	}
	for i := range c.AbilityRows {
		if p := c.AbilityRows[i].Purpose; p != nil && p.Fires == "opponent_draw" && p.DrawerAnyPlayer {
			return false
		}
	}
	return true
}
