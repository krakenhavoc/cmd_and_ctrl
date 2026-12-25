package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// riot_price.go is Config.RiotPricesHaste (#8306): riot's "a +1/+1 counter
// or haste" priced by what each buys.
//
// ADR 0109 §10 decision 6 took haste whenever the creature entered in the
// bot's own turn before attackers and could attack (riot.go). Under Rhythm
// of the Wild in bot136's games (gruul-counters, seed 1361006, turn 10),
// Grumgully, the Generous and Taurean Mauler took haste and neither
// attacked, and Gyre Sage did the same (seed 1361002, turn 15): the counter
// each gave up stays on the creature for good, and Hardened Scales or a
// doubler adds more of them.
//
// With the switch, haste wins only when this turn's best attack with the
// creature (hasteAttackValue, the price a dash or blitz body's haste gets)
// is worth more than the counters, or when the haste turns the team's swing
// at an opponent lethal (unblockedPower over the bot's untapped creatures
// that can attack, as the crack-back reads it). The counters are worth
// Weights.Power + Weights.Toughness each, as counter_move.go prices one,
// times what the bot's board puts for one (Hardened Scales, Doubling
// Season), twice that for a creature that doubles its own counters in the
// bot's upkeep. An entry count the view does not carry (a Hydra's X) keeps
// decision 6's haste, since the creature's size as it enters is unknown.

// riotHasteIdle reports that riot's haste, which decision 6 would take,
// buys less than the counter. False when the switch is off or the prompt is
// outside the main phase and beginning of combat.
func (p *Policy) riotHasteIdle(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.RiotPricesHaste || (st.step != "precombat_main" && st.step != "begin_combat") {
		return false
	}
	c := st.enteringCard(ch.Source)
	if c == nil {
		return false
	}
	body := *c
	if c.Purpose != nil && c.Purpose.EntryCounters != nil {
		for _, e := range *c.Purpose.EntryCounters {
			if e.Kind != "+1/+1" {
				continue
			}
			if e.AmountIsX || e.AmountPerKick > 0 {
				return false
			}
			body.Power += e.Amount
			body.Toughness += e.Amount
		}
	}
	body.Tapped, body.SummoningSick, body.AttackingTarget = false, false, ""
	if st.hasteMakesLethal(&body) {
		return false
	}
	return p.hasteAttackValue(st, &body) < st.riotCounterValue(c)
}

// riotCounterValue is what riot's +1/+1 counter on c is worth on the board.
func (st *state) riotCounterValue(c *protocol.CardView) float64 {
	if c.CantHaveCounters {
		return 0
	}
	n := (1 + st.extraCountersOn(c)) * st.counterMultiplier()
	if doublesOwnCountersAtUpkeep(c) {
		n *= 2
	}
	return float64(n) * (st.w.Power + st.w.Toughness)
}

// hasteMakesLethal reports that body, hasted, turns the bot's swing at some
// opponent lethal: its untapped creatures that can attack, with body, get
// the opponent's life through its untapped blockers, and without it do not.
func (st *state) hasteMakesLethal(body *protocol.CardView) bool {
	var team []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.InstanceID == body.InstanceID || c.Tapped || !isCreature(c) ||
			hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") || sickToAttack(c) {
			continue
		}
		team = append(team, c)
	}
	with := append(append([]*protocol.CardView(nil), team...), body)
	for _, o := range st.opps {
		if o.CantLoseLife {
			continue
		}
		blockers := defenderBlockers(st, o.ID)
		if unblockedPower(st, o.ID, with, blockers) >= o.Life && unblockedPower(st, o.ID, team, blockers) < o.Life {
			return true
		}
	}
	return false
}
