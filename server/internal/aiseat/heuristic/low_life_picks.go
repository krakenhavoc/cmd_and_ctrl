package heuristic

import (
	"regexp"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// low_life_picks.go is Config.LowLifePicks (#7500): at low life the target
// of the bot's own trigger is chosen for what keeps the bot alive.
//
// judged-76e76d36-1566-s3: at 2 life with no fliers, the bot's tap-and-stun
// trigger went to Vein Ripper, the biggest body. Its ward is "sacrifice a
// creature" and it drains 2 whenever a creature dies, so paying the ward
// killed the bot. The next opponent's 3/4 flier was the attack to stop.
//
// With the switch on, at Weights.DangerLife or less:
//
//   - an opposing creature or other permanent whose ward is paid by
//     sacrificing a creature costs the life the opponents' declared "a
//     creature dies" drains then take, on the life curve, and LethalBonus
//     when that is all the bot has;
//   - a trigger that stuns or destroys its target gains LethalBonus at a
//     creature without which the first lethal attack to come is no longer
//     lethal. Opponents attack in turn order, so only the first seat whose
//     swing kills the bot counts.

var wardSacrificeRe = regexp.MustCompile(`(?i)\bward\b[\s,:—–-]+sacrifice a creature\s*(\.|$)`)

// wardSacrificesCreature reports a ward whose cost is sacrificing a
// creature, on c's ability list or a triggered row.
func wardSacrificesCreature(c *protocol.CardView) bool {
	for _, a := range c.Abilities {
		if wardSacrificeRe.MatchString(a) {
			return true
		}
	}
	for i := range c.AbilityRows {
		if c.AbilityRows[i].Kind == "triggered" && wardSacrificeRe.MatchString(c.AbilityRows[i].Label) {
			return true
		}
	}
	return false
}

// creatureDeathDrain is the life the bot loses to its opponents' declared
// death drains when one of its own creatures dies. A targeted drain is
// taken to be aimed at the bot.
func (st *state) creatureDeathDrain() int {
	extra := map[string]int{}
	for _, c := range st.bf {
		if c.Controller != st.me {
			extra[c.Controller] += deathExtraTriggers(c)
		}
	}
	n := 0
	for _, c := range st.bf {
		if c.Controller == st.me {
			continue
		}
		for _, r := range deathDrainRows(c) {
			if r.any {
				n += (r.each + r.target) * (1 + extra[c.Controller])
			}
		}
	}
	return n
}

// lowLifePickValue is what a pick_target answer of the bot's own trigger
// adds at low life. Zero with the switch off and for any other move.
func (p *Policy) lowLifePickValue(st *state, m legal.Move) (float64, string) {
	if !p.cfg.LowLifePicks || st.view == nil || m.Type == legal.TypeDiscardSelection {
		return 0, ""
	}
	life := st.myLife()
	if life <= 0 || life > st.w.DangerLife {
		return 0, ""
	}
	cp := decode[choiceParams](m.Params)
	ch := st.choices[cp.ChoiceID]
	if ch == nil || ch.Kind != choicePickTarget || ch.PickTarget == nil || (ch.PickTarget.ChosenFor != "" && ch.PickTarget.ChosenFor != st.me) {
		return 0, ""
	}
	targets := cp.Targets
	if cp.Target != nil {
		targets = append(append([]targetRef(nil), targets...), *cp.Target)
	}
	picked := map[string]bool{}
	drain := 0
	for _, t := range targets {
		c := st.bf[t.ID]
		// A teammate's creature never attacks the bot (CR 102.3, #8653).
		if t.Kind == "player" || c == nil || c.Controller == st.me || (p.cfg.LowLifeSkipsTeammate && st.mate(c.Controller)) || picked[c.InstanceID] {
			continue
		}
		picked[c.InstanceID] = true
		if wardSacrificesCreature(c) {
			drain += st.creatureDeathDrain()
		}
	}
	if drain >= life {
		return -p.cfg.LethalBonus, "pick target: paying its ward drains the last of my life"
	}
	v, why := 0.0, ""
	if drain > 0 {
		v, why = -st.w.LifeCostValue(life, drain), "pick target: paying its ward drains me"
	}
	if len(picked) > 0 && (st.pickStunsOnly(p.cfg, ch) || st.pickDestroysOnly(p.cfg, ch)) && st.stopsNextKill(life, picked, p.cfg.LowLifeSkipsTeammate, p.cfg.KillWalkReadsRange) {
		v += p.cfg.LethalBonus
		why = "pick target: stop the attack that kills me next"
	}
	return v, why
}

// stopsNextKill reports whether the first opponent's attack to come that
// kills the bot at life no longer does without the creatures in gone. A
// creature of the bot's in gone blocks that attack today but not once
// they are gone (a sweep takes it too, #8077). At a team table the
// teammate's seat attacks no one on the bot's team, and its untapped
// creatures block beside the bot's (CR 805.10d, #8653). Both need team,
// Config.LowLifeSkipsTeammate. With ranged (Config.KillWalkReadsRange,
// kill_walk_range.go) a seat that can't attack the bot is passed over.
func (st *state) stopsNextKill(life int, gone map[string]bool, team, ranged bool) bool {
	stops, _ := st.nextKillWalk(life, gone, team, false, ranged)
	return stops
}

// nextKillWalk is stopsNextKill's walk. With keptBlockers
// (Config.SweepStopsKillKeepsBlockers, sweep_kill_blockers.go, #10079)
// each seat it passes is also read with what it keeps against the
// blockers gone leaves: a seat that kills the bot only that way ends the
// walk, and opens reports it.
func (st *state) nextKillWalk(life int, gone map[string]bool, team, keptBlockers, ranged bool) (stops, opens bool) {
	seats := st.view.Seats
	at := -1
	active := st.view.Turn.ActiveSeat
	if active < 0 || active >= len(seats) {
		return false, false
	}
	for i := range seats {
		if seats[i].ID == st.me {
			at = i
		}
	}
	if at < 0 {
		return false, false
	}
	var blockers, kept []*protocol.CardView
	for _, c := range st.bf {
		if (c.Controller == st.me || (team && st.sharedTeams && st.mate(c.Controller))) && isCreature(c) && !c.Tapped {
			blockers = append(blockers, c)
			if !gone[c.InstanceID] {
				kept = append(kept, c)
			}
		}
	}
	// The active player attacks first, if its attack is still to come;
	// the bot's own turn starts the round after it.
	start := active
	leading := true
	for k := 0; k < len(seats); k++ {
		i := (start + k) % len(seats)
		s := &seats[i]
		if i == at || (team && st.mate(s.ID)) {
			// The bot's team's own turn comes first when it is under
			// way; after an opponent, the bot's seat ends the walk.
			if i == at && !leading {
				return false, false
			}
			continue
		}
		leading = false
		now := i == active
		if s.Eliminated || (now && !beforeAttackers(st.step)) {
			continue
		}
		if ranged && st.cantAttackMe(s.ID) {
			continue
		}
		var all, left []*protocol.CardView
		for _, c := range st.bf {
			if c.Controller != s.ID || !isCreature(c) || combatPower(c) <= 0 || hasKeyword(c, "defender") {
				continue
			}
			if now && (c.Tapped || (c.SummoningSick && !hasKeyword(c, "haste"))) {
				continue
			}
			if c.Tapped && c.Counters["stun"] > 0 {
				continue
			}
			all = append(all, c)
			if !gone[c.InstanceID] {
				left = append(left, c)
			}
		}
		kills := crackBackPower(st, st.grownTeam(s.ID, all), blockers) >= life
		if keptBlockers && keptBlockersKill(st, s.ID, left, gone, kept, life) {
			return false, !kills
		}
		if kills {
			return len(left) < len(all) && crackBackPower(st, st.grownTeam(s.ID, left, gone), kept) < life, false
		}
	}
	return false, false
}

// beforeAttackers reports a step before the active player's attackers are
// declared.
func beforeAttackers(step string) bool {
	switch step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
		return true
	}
	return false
}
