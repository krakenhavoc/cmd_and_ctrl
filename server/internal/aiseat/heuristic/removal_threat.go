package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_threat.go is Config.RemovalByThreat (#6719, #6660): a removal
// target priced by the threat its controller poses to the bot.
//
// A removal pick is priced at what it takes (the permanent's value),
// times RemovalConfidence, times LeaderBoost when the pick's controller
// is the "leader". That leader was Weights.Threat's: the seat to point
// damage at, which counts the life a seat has already lost, so a seat at
// 8 with a small board ranks above a seat at 40 with the engine that
// wins the game. In round 9 and round 11's lost games (#3615) the bot
// spent removal on a non-threat while the eventual winner's engine
// stayed: 14 decisive games in each set. And an opposing commander was
// priced at its tax and one turn of its body (#2679's cap) even when its
// next hit was the bot's 21st point of commander damage (#6660).
//
// With RemovalByThreat on:
//
//   - LeaderBoost on a removal pick goes to the table threat model's
//     leader (table_threat.go): the opponent closest to winning, by its
//     board, its hand, the power and evasion it swings with and the
//     commander damage it has dealt. Weights.Threat still picks where
//     damage goes.
//   - An opposing commander whose next hit kills the bot by commander
//     damage (what it has dealt the bot plus its combat power reaching
//     the table's limit, 21 by CR 903.10a, checked by CR 704.6c) is
//     not capped at its tax: it does not come back in time to matter.
//     It is priced at least LethalClockFloor, above developing the
//     board.

// lethalClockFloor is Config.LethalClockFloor's default: about the
// removal price of Sheoldred, the Apocalypse (9.8 in
// judged-e3028884-1446-s3), above a five-drop's development.
const lethalClockFloor = 10.0

// removalBoost is LeaderBoost for a removal pick of permanent c, or 1.
func (st *state) removalBoost(cfg Config, c *protocol.CardView) float64 {
	return st.removalSeatBoost(cfg, c.Controller)
}

// removalSeatBoost is removalBoost for a pick controlled by seat, scaled
// down at a Star table for an ally of convenience (star_removal.go).
func (st *state) removalSeatBoost(cfg Config, seat string) float64 {
	if b, ok := st.teamDuelBoost(cfg, seat); ok {
		// #9871 (team_duel_boost.go): a 2HG team is one opponent.
		return b
	}
	return st.removalLeaderBoost(cfg, seat) * st.starAllyShare(cfg, seat)
}

// removalLeaderBoost is LeaderBoost for a pick controlled by seat, or 1.
func (st *state) removalLeaderBoost(cfg Config, seat string) float64 {
	if !cfg.RemovalByThreat {
		return st.leaderBoost(cfg, seat)
	}
	if l := st.table().Leader(); l != nil && l.ID == seat && seat != st.me {
		if cfg.GradeLeaderBoost {
			return st.gradedLeaderBoost(cfg)
		}
		return cfg.LeaderBoost
	}
	return 1
}

// gradedLeaderBoost is Config.GradeLeaderBoost (#7213): the leader's
// removal boost follows how far its Score leads the second opponent's,
// r = leader / second, instead of being all or nothing. Golgari-reanimator
// at 103 against the other seat's 28 (882969c9-2515) got the same 1.5 as a
// 3% lead (fbec3218-635), and its Sheoldred stayed while Generous Gift
// went at the other seat's Nighthawk.
//
//   - Below LeaderTieRatio the leader is near-tied, and the boost falls
//     toward 1 with its lead. A ratio of 1 or less leaves this half off.
//   - From LeaderRunawayRatio up the leader is running away, and the
//     boost climbs from LeaderBoost to LeaderBoostMax, which it reaches at
//     twice that ratio. LeaderBoostMax at LeaderBoost leaves this half off.
//   - Between the two, LeaderBoost, as before.
//
// A duel keeps LeaderBoost: with one opponent there is nobody to grade it
// against. A second opponent with no Score is a runaway.
func (st *state) gradedLeaderBoost(cfg Config) float64 {
	t := st.table()
	lb := cfg.LeaderBoost
	if len(t.Ranked) < 2 {
		return lb
	}
	lead, second := t.Ranked[0].Score, t.Ranked[1].Score
	if lead <= 0 {
		return lb
	}
	run := cfg.LeaderRunawayRatio
	if second <= 0 {
		return max(lb, cfg.LeaderBoostMax)
	}
	r := lead / second
	if tie := cfg.LeaderTieRatio; tie > 1 && r < tie {
		return 1 + (lb-1)*max(r-1, 0)/(tie-1)
	}
	if run > 1 && r > run && cfg.LeaderBoostMax > lb {
		return lb + (cfg.LeaderBoostMax-lb)*min((r-run)/run, 1)
	}
	return lb
}

// commanderLethalNext reports whether opposing commander c kills the bot
// with its next hit by commander damage (CR 903.10a, 704.6c), or, with
// Config.LethalHitByLife, by the life it has left (CR 704.5a), or, with
// Config.CommanderSwingLethal, whether it is what makes its seat's next
// swing lethal (commanderMakesSwingLethal).
func (st *state) commanderLethalNext(cfg Config, c *protocol.CardView) bool {
	if !cfg.RemovalByThreat || c == nil || !c.IsCommander || c.Controller == st.me || st.seat == nil || !isCreature(c) {
		return false
	}
	if st.threatHit(c) <= 0 || st.enterDoomed(cfg) {
		return false
	}
	grow := 0
	if cfg.CommanderReadsTeamGrowth {
		// team_growth_lethal.go: Olivia's Treasure counters.
		grow = st.teamGrowthFor(c)
	}
	if cfg.CommanderReadsHostPump {
		// host_attack_pump.go: Razorfield Ripper's +X/+X.
		grow += st.hostAttackPumpFor(c)
	}
	// cmdr_damage_amps.go: Angrath's Marauders doubles the hit.
	p := st.cmdrHit(c, grow)
	if st.seat.CommanderDamage[c.InstanceID]+p >= st.commanderDamageLimit() {
		return true
	}
	// #6771: a hit for the bot's whole life total kills it as surely
	// (CR 704.5a), and the commander is no less back in time for it.
	// Ureni's 6 at 2 life went at a Lyra and left Adeline, 9 power.
	if cfg.LethalHitByLife && st.seat.Life > 0 && p >= st.seat.Life {
		return true
	}
	return cfg.CommanderSwingLethal && st.commanderMakesSwingLethal(c)
}

// commanderMakesSwingLethal reports whether opposing commander c's
// controller kills the bot by life with its next swing only with c in
// it (#6660): every creature that seat controls (no defender) attacks
// the bot, against every creature the bot controls as a blocker, and
// what goes through (crackBackPower, which errs toward lethal) reaches
// the bot's life with c and falls short without it. The seat's
// declared "whenever you attack" tokens join the swing (attackTokensOf,
// #6723's seam from the other side), as 1/1s, when anything attacks.
// The bot's creatures all blocking errs the other way, toward
// "survivable". In judged-c3ad5edc-1189-s2 a 19/4 Adeline beside
// fifteen Humans against three blockers at 32 life is that commander:
// 29 goes through without her, 31 and her Human with her. Her removal
// is the bot's next turn, and #2679's "it comes back" is too late.
func (st *state) commanderMakesSwingLethal(c *protocol.CardView) bool {
	life := st.seat.Life
	if life <= 0 {
		return false
	}
	var theirs, without, mine []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		x := &st.view.Battlefield.Cards[i]
		if !isCreature(x) {
			continue
		}
		switch {
		case x.Controller == st.me:
			mine = append(mine, x)
		case x.Controller == c.Controller && !hasKeyword(x, "defender"):
			theirs = append(theirs, x)
			if x.InstanceID != c.InstanceID {
				without = append(without, x)
			}
		}
	}
	// #7546: as big as the seat's own activated growth makes them, and
	// without c's own rows when c is gone.
	theirs = st.grownTeam(c.Controller, theirs)
	without = st.grownTeam(c.Controller, without, map[string]bool{c.InstanceID: true})
	tokens := st.attackTokensOf(c.Controller, st.me)
	theirs = append(theirs, tokens...)
	if len(without) > 0 {
		own := "attack-token:" + c.InstanceID + ":"
		for _, t := range tokens {
			if !strings.HasPrefix(t.InstanceID, own) {
				without = append(without, t)
			}
		}
	}
	return crackBackPower(st, theirs, mine) >= life && crackBackPower(st, without, mine) < life
}

// threatRemovalValue is the price of removing opposing permanent c whose
// value before RemovalConfidence and the boost is full: the commander cap
// (net_removal.go) unless its next hit kills the bot, then the boost, and
// the LethalClockFloor under a commander that would.
func (st *state) threatRemovalValue(cfg Config, c *protocol.CardView, full float64) float64 {
	// #8011 (drain_loop.go): a half of an assembled drain loop.
	lethal := st.commanderLethalNext(cfg, c) || st.lockedTurnKiller(cfg, c) || st.drainLoopPiece(cfg, c)
	base := full
	if !lethal {
		// #2679: a commander comes back from the command zone.
		// #6719 (commander_clock.go): the less so, the nearer it is to
		// killing the bot.
		// #8195 (commander_cap_counters.go): but not with its counters.
		capped := st.capCountersLost(cfg, c, st.commanderRemovalValue(cfg, c, full), full)
		base = st.clockedRemovalValue(cfg, c, capped, full)
	}
	v := base * cfg.RemovalConfidence * st.removalBoost(cfg, c)
	if lethal {
		v = max(v, cfg.LethalClockFloor)
	}
	// #8277 (alt_win.go): Felidar Sovereign at 40 life.
	v = max(v, st.altWinFloor(cfg, c, c.Controller, false))
	// #8587 (one_draw_win.go): a lone Sanguine Bond whose partner the bot
	// has seen in its controller's hand.
	v = max(v, st.oneDrawLoopFloor(cfg, c, c.Controller, false))
	if share := st.engineKillShare(cfg, c); share > 0 {
		// #6719 (token_engine_lethal.go): Krenko beside Purphoros.
		// #7633 (draw_punisher_lethal.go): Scrawling Crawler at 4 life.
		floor := share * tokenEngineFloor * cfg.LethalClockFloor
		if _, team := st.teamDuelBoost(cfg, c.Controller); cfg.GradeLeaderBoost && cfg.LeaderBoost > 0 && !team {
			// #7213 raises the price of everything a runaway leader has.
			// What kills the bot next turn keeps its place above that,
			// whichever seat controls it.
			floor *= max(1, st.gradedLeaderBoost(cfg)/cfg.LeaderBoost)
		}
		v = max(v, floor)
	}
	// #8587 (one_draw_lethal.go): the creature that puts its seat's next
	// swing at the bot within one card of lethal.
	v = max(v, st.oneDrawLethalFloor(cfg, c))
	// #9055 (ready_sweep_removal.go): the board an opponent's Disk is
	// about to take.
	v = max(v, st.readySweepFloor(cfg, c))
	// #8923 (one_draw_tracks.go): the same on commander damage and poison.
	v = max(v, st.oneDrawTrackFloor(cfg, c))
	return v
}
