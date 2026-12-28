package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// winning_loop.go — Config.WinningLoopsRunOn (#9289, bot257): a loop of the
// bot's own that is draining the table runs on past the cap.
//
// StopCastLoops, StopActivationLoops (cast_loop.go) and StopOptionalLoops
// (optional_loop.go) stop a loop only the bot can stop at castLoopCap /
// optionalLoopCap iterations in a turn, because CR 732.2a leaves the
// number of iterations to the loop's controller and a bot that never
// says "stop" never ends its turn. They stop it whatever it does. A loop
// with a death or cast drain in it (Blood Artist or Zulaport Cutthroat
// beside data70's Oathsworn Vampire, Marauding Raptor and Pitiless
// Plunderer; a "you may" drain that feeds itself) takes a point from the
// table each time round, so at a four-seat Commander table it was cut off
// at 25 of the 120 points it needed. A player would announce the shortcut
// and win (CR 732.2a, CR 104.2a); the bot handed the game back with every
// opponent alive.
//
// So past the cap a capped move is still offered while the loop is
// making progress, read from the board alone: the opponents' remaining
// life (each alive opponent's life, floored at 0; a teammate is no
// opponent) is strictly lower than when the bot last made the same move
// this turn, and the bot's own life is no lower. The second half keeps a
// symmetric drain, which kills the bot as fast as anybody, stopped.
//
// It still ends. Every iteration past the cap must lower a whole number
// that never goes below 0, so the loop runs at most that number more
// times, and winningLoopCeiling bounds it outright. A loop that only
// grows a board (Skeleton Crew's Pirates in seed 7007407) or gains life
// moves no opponent's life and stops at the cap as before.

// winningLoopCeiling is the most times in one turn the bot makes the same
// capped move however much each one drains: four opponents at 40 life
// lose 160, and a loop worth running further than this is one the table
// should see shortcut by a person.
const winningLoopCeiling = 400

// loopMark is the board a capped move was made on: the opponents'
// remaining life and the bot's own.
type loopMark struct {
	opps, mine int
}

// loopMarkOf reads a loopMark off v for seat me.
func (p *Policy) loopMarkOf(v *protocol.GameView, me string) loopMark {
	var m loopMark
	if v == nil {
		return m
	}
	var mates map[string]bool
	if p.cfg.TeamAware {
		teams, _ := tableTeams(v, p.cfg.ArchenemyTeam)
		mates = matesIn(teams, me)
	}
	for _, s := range v.Seats {
		switch {
		case s.ID == me:
			m.mine = s.Life
		case s.Eliminated || mates[s.ID]:
		case s.Life > 0:
			m.opps += s.Life
		}
	}
	return m
}

// loopRunsOn reports whether the capped move key, already made count
// times this turn, is a loop still draining the table: past the cap it
// may be made again only on a board that has moved since the last time.
func (p *Policy) loopRunsOn(h *turnPickCounts, key string, count int, now loopMark) bool {
	if !p.cfg.WinningLoopsRunOn || h == nil || count >= winningLoopCeiling {
		return false
	}
	last, ok := h.marks[key]
	return ok && now.opps < last.opps && now.mine >= last.mine
}

// noteLoopMark records the board the capped move key was made on.
func (h *turnPickCounts) noteLoopMark(key string, now loopMark) {
	if h.marks == nil {
		h.marks = map[string]loopMark{}
	}
	h.marks[key] = now
}
