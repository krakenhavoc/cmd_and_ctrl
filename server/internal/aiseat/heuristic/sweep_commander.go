package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_commander.go is #8512's two halves of a wipe's price.
//
// Config.SweepCommanderRecast: removal prices an opposing commander at
// what its owner pays to have it back (#2679, #6719), because it goes to
// the command zone and is cast again (CR 903.9a, 903.9b). A declared
// sweep charged it its whole board value, so Austere Command was cast on
// turn 5 against full hands to kill a lone Meren of Clan Nel Toth
// (judged-bb5bbf6f-651-s0) that a Murder would have priced at its
// recast. The bot's own commander keeps its whole value: the bot pays
// the tax and the turn too, but a wipe that takes its own board is the
// cost the reserve was never meant to waive.
//
// Config.WipeReserveThinsOnBoards: #6658's reserve keeps a wipe for "a
// board worth wiping". It charged Showstopping Surprise the same reserve
// for seven opposing creatures as Austere Command for one, so cutting a
// swept commander to its recast tipped the seven-creature sweep
// (counted-sweep-5b90cd0c-1019-s1, Kaust among them) under the instant
// bar into a pass. A sweep that takes opposing creatures worth more than
// wipeReserveBoard takes the board the reserve was waiting for, so it
// pays wipeReserveBoard over that worth of the reserve. It is a worth,
// not a count, so Toxic Deluge on four mana creatures (about 9.5) still
// waits (judged-46f4f633-430-s3).

// wipeReserveBoard is the worth of opposing creatures a sweep can take
// and still pay the whole reserve. The boards #6658's judged windows
// waited on were 3 to 10 (Day of Judgment on a 1/1 and a Plague Belcher,
// four mana creatures); seven creatures at an end step were 26.6.
const wipeReserveBoard = 20.0

// sweptValue is what a sweep's taking permanent c costs its controller:
// its whole board value, or for an opposing commander its owner still
// controls, under SweepCommanderRecast, the recast price removal uses.
func (st *state) sweptValue(cfg Config, c *protocol.CardView) float64 {
	full := st.permanentValue(c)
	if !cfg.SweepCommanderRecast || c == nil || !c.IsCommander || c.Owner != c.Controller || !st.isOpponent(c.Controller) {
		return full
	}
	return min(full, max(st.commanderRemovalValue(cfg, c, full), st.commanderRecastCost(cfg, c)))
}

// wipeBoardShare is the share of the wipe reserve a cast sweep pays
// under WipeReserveThinsOnBoards: 1 while the opposing creatures it
// removes are worth wipeReserveBoard or less (a commander at its recast),
// then wipeReserveBoard over their worth. A sweep of attacking creatures
// and a partial one count nothing, and a creature an opponent can save
// for free counts nothing, as in wipeReserveShare.
func (st *state) wipeBoardShare(cfg Config, sweeps []protocol.SweepView, x int, spares map[string]bool) float64 {
	if !cfg.WipeReserveThinsOnBoards || len(sweeps) == 0 {
		return 1
	}
	saved := st.freelySaved(cfg, sweeps)
	var v float64
	for _, c := range st.bfCards() {
		if !st.isOpponent(c.Controller) || !isCreature(c) || spares[c.InstanceID] || saved[c.InstanceID] {
			continue
		}
		for i := range sweeps {
			s := &sweeps[i]
			if s.Matches == "attacking_creatures" || s.Partial {
				continue
			}
			if t := st.sweepShare(c, s, x); t > 0 {
				v += t * st.sweptValue(cfg, c)
				break
			}
		}
	}
	if v <= wipeReserveBoard {
		return 1
	}
	return wipeReserveBoard / v
}
