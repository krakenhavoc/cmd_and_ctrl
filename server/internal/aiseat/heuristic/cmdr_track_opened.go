package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cmdr_track_opened.go is Config.OpensCommanderTrack (#7715): removing
// the one creature able to block the bot's commander opens its hit on the
// commander-damage track.
//
// judged-d94f784c-1389-s0: with 6 mana the bot held Suspended Sentence
// (or cast Giggling Skitterspike) where the judge cast the Sentence at
// Aurelia, the Law Above, the only flier able to block the bot's 14/14
// Valgavoth, at a seat on 38 that Valgavoth had not hit yet. cantBlockValue
// (cant_block.go) is the attack a removal opens, and it read 0: the attack
// planner's attackValue prices a chump by the life it saves, and 14 of 38
// life is no reason to throw a 4/4 commander away, so Valgavoth was read as
// connecting whether Aurelia was there or not. But 14 is two thirds of
// Valgavoth's way to 21 commander damage (CR 903.10a), and a defender
// chumps to stop that.
//
// With the switch on, cantBlockValue adds, per commander of the bot's that
// can still attack the seat, has no trample, and that some untapped
// creature of the seat can block while none is left once the picks
// cannot: the hit the chump would have stopped, its damage and its share
// of the commander-damage track (the life curve at the points the
// commander has left, LifeCostValue, as commanderSaved prices the bot's
// own block), when the seat would block: that share is worth more than
// the cheapest chump (defenderBlockerLoss), or the hit leaves the
// commander one more hit from lethal. Aurelia is not worth throwing in
// front of 14 at 21 to go, but the next hit is lethal and she blocks
// that one, so the clock is three hits with her and two without. A seat
// that still has another blocker for it, a trampler, and a hit too small
// to chump for and too far from lethal add nothing.

// commanderTrackOpened is what the picks, unable to block, open for the
// bot's commanders' hits at seat o.
func (p *Policy) commanderTrackOpened(st *state, o *SeatEval, picks []*protocol.CardView) float64 {
	if !p.cfg.OpensCommanderTrack || st.step == "declare_attackers" {
		return 0
	}
	seat := st.seatByID(o.ID)
	if seat == nil {
		return 0
	}
	picked := map[string]bool{}
	for _, c := range picks {
		picked[c.InstanceID] = true
	}
	defenders := defenderBlockers(st, o.ID)
	gain := 0.0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		power := combatPower(c)
		if c.Controller != st.me || !c.IsCommander || !isCreature(c) || power <= 0 || c.Tapped || c.SummoningSick ||
			c.AttackingTarget != "" || hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") || hasKeyword(c, "trample") {
			continue
		}
		chump, left := -1.0, false
		for _, b := range defenders {
			if !couldBlock(st, o.ID, c, b) {
				continue
			}
			if !picked[b.InstanceID] {
				left = true
				break
			}
			if loss := p.defenderBlockerLoss(st, b); chump < 0 || loss < chump {
				chump = loss
			}
		}
		if left || chump < 0 {
			continue
		}
		toGo := st.commanderDamageLimit() - seat.CommanderDamage[c.InstanceID]
		if toGo <= 0 || p.reserveKeepsCommander(st, c, toGo) {
			// cmdr_track_reserve.go (judged159): the reserve keeps it home.
			continue
		}
		track := st.w.LifeCostValue(toGo, min(power, toGo))
		// The seat chumps this hit when it is worth more than the blocker,
		// and the next one when that one kills: a hit that leaves the
		// commander one hit from lethal is the one the blocker would
		// have pushed back a turn.
		if track <= chump && toGo-power > power {
			continue
		}
		gain += track + float64(power)*p.cfg.DamageToOpponent
	}
	return gain
}
