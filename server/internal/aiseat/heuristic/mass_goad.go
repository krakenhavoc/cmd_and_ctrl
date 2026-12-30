package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// mass_goad.go — #7154: a mass goad (Disrupt Decorum, Fast Forward,
// Taunt from the Rampart) priced by the attacks it turns away
// (Config.PriceMassGoad).
//
// Disrupt Decorum ("Goad all creatures you don't control") declared no
// purpose, so its cast kept the flat 1.20 of a spell with nothing
// declared, and in #3615's precons5 sweep it was cast in 0 of 62 windows
// on the mkc table. A targeted goad is priced as removal of its pick
// (goadTargetsValue); a mass goad has no pick. The cards now declare
// Purpose.GoadsOpponents, and with the switch on the cast adds, for each
// opposing creature it goads (CR 701.15b: until the bot's next turn it
// attacks each combat if able, and a player other than the bot if able):
//
//   - the tap Bident of Thassa's forced attack is priced at
//     (forced_attack.go): a creature without vigilance that must attack
//     is still tapped on the bot's next turn, where it cannot block, at
//     tapAttackShare of the creature, scaled by RemovalConfidence;
//   - while its controller has another live opponent to attack, the
//     same share again for the attack it turns away from the bot.
//
// That is half of a removal at most (two tap shares of 0.25), on purpose:
// the goad lasts one round, and the creature is still there afterwards,
// so pricing it as removal of every opposing creature would make a mass
// goad a one-sided wipe (the issue's own objection). A creature with
// defender, one the bot has goaded already (goadedAway) and the bot's own
// creatures add nothing. Where the only opponent left is the creature's
// controller, the goad makes it attack the bot: it gets the tap share
// only, and when such creatures' power reaches the bot's life the cast is
// priced below passing, as the forced attack is.
//
// #8291: Kardur, Doomscourge's enter trigger makes the same two
// requirements of every opposing creature until the bot's next turn, so
// the card declares GoadsOpponents and its cast adds the same on top of
// its 4/3 body.

// goadsOpponents reports whether c declares a mass goad of the opposing
// creatures.
func goadsOpponents(c *protocol.CardView) bool {
	return c != nil && !c.Unimplemented && c.Purpose != nil && c.Purpose.GoadsOpponents
}

// massGoadValue is what casting c adds under Config.PriceMassGoad. ok is
// false with the switch off or for any other card.
func (p *Policy) massGoadValue(st *state, c *protocol.CardView) (v float64, why string, ok bool) {
	if !p.cfg.PriceMassGoad || !goadsOpponents(c) || st.view == nil {
		return 0, "", false
	}
	live := 0
	for _, s := range st.view.Seats {
		if s.ID != st.me && !s.Eliminated && s.Life > 0 {
			live++
		}
	}
	share := tapAttackShare * p.cfg.RemovalConfidence
	team := p.cfg.TeamMassGoad && len(st.mates) > 0
	var atMates map[string]int
	n, atMe := 0, 0
	for _, o := range st.bfCards() {
		if o == nil || o.Controller == st.me || !isCreature(o) || hasKeyword(o, "defender") || st.goadedAwayFromMe(o) {
			continue
		}
		// #8814 (team_mass_goad.go): a team table reads the goad by who
		// the creature can attack.
		if team {
			if st.mate(o.Controller) {
				continue
			}
			n++
			v += st.teamGoadValue(p.cfg, o, share, &atMe, &atMates)
			continue
		}
		n++
		body := *o
		body.Tapped, body.SummoningSick = false, false
		cv := st.w.CreatureValue(&body)
		// bot132 (goad_heads_up.go): heads-up, only an attack the bot
		// holds is worth forcing.
		if !hasKeyword(o, "vigilance") && (live >= 2 || !p.cfg.HeadsUpGoadNeedsHold || st.holdsAttack(o)) {
			v += share * cv
		}
		if live >= 2 {
			// Another player for it to attack: the attack turned away.
			v += share * cv
		} else {
			atMe += max(o.Power, 0)
		}
	}
	if n == 0 {
		return 0, "", true
	}
	if me := st.evals[st.me]; atMe > 0 && me != nil && !me.CantLoseLife && atMe >= me.Life {
		return idleForcedAttack, " (mass goad: the goaded attackers could kill the bot)", true
	}
	if st.goadKillsMate(atMates) {
		return idleForcedAttack, " (mass goad: the goaded attackers could kill my teammate)", true
	}
	return v, " (mass goad)", true
}

// goadedAwayFromMe is goadedAway without the crack-back's switch: c is
// goaded by the bot already, so a new goad turns nothing more away.
func (st *state) goadedAwayFromMe(c *protocol.CardView) bool {
	for _, g := range c.Goaders {
		if g == st.me {
			return true
		}
	}
	return false
}
