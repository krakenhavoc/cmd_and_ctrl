package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lifelink_drain.go — #6919: a lifelink grant on the bot's attackers is
// worth the damage they deal, and a drain payoff turns that damage into
// a second point of loss at an opponent.
//
// Vito, Thorn of the Dusk Rose's "{3}{B}{B}: Creatures you control gain
// lifelink until end of turn" declares a team pump with no power. #6598
// holds such a pump for the blocks (pump_timing.go), and pumpAfterBlocks
// then priced lifelink by the power the pump adds, which is none: the
// grant was a flat −0.30 after its mana in all 15 windows it was offered
// on table D, and the bot passed attacks of 17, 27 and 28 damage that
// Vito's own "whenever you gain life, target opponent loses that much
// life" would have doubled into a kill.
//
// With Config.LifelinkTeamDrain, once attackers are declared, each
// attacker of the bot's that the pump gives lifelink it lacks gains its
// controller the damage it deals (CR 702.15b): its whole combat power,
// to the player or to its blockers alike, twice with double strike. That
// life is priced at the bot's life price, and each declared drain row
// (Purpose.Fires "life_gain" with LoseLifeThatMuch: Vito, Sanguine Bond)
// makes an opponent lose as much, at DamageToOpponent a point. Each
// creature's damage is its own life-gain event (CR 702.15e), so each
// drain trigger may target a different opponent, and all of them the
// same one: the drain counts toward the kill of any opponent, beside the
// combat damage that seat takes. A pump that makes that kill earns
// LethalBonus, as a pump that makes the damage through lethal does.
//
// Not priced: lifelink on a blocker, a first striker killed before it
// deals damage, and the life an opponent's lifelink or prevention takes
// back.

// drainRows is how many times one point of life the bot gains is lost
// again by an opponent: the declared "target opponent loses that much
// life" rows of the permanents it controls.
func (st *state) drainRows() int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != st.me {
			continue
		}
		for _, r := range src.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LoseLifeThatMuch {
				n++
			}
		}
	}
	return n
}

// grantsLifelink reports whether pump gives lifelink.
func grantsLifelink(pump *protocol.PumpView) bool {
	return pump != nil && slices.Contains(pump.Keywords, "lifelink")
}

// lifelinkDealt is the combat damage the bot's attacker c deals this
// combat, the life it gains with lifelink.
func lifelinkDealt(c *protocol.CardView) int {
	n := max(combatPower(c), 0)
	if hasKeyword(c, "double_strike") || hasKeyword(c, "double strike") {
		n *= 2
	}
	return n
}

// lifelinkAttackGain is what pump's lifelink adds to the bot's declared
// attack, with through the combat damage each defender takes after the
// pump: the life gained, the opponents' drained life, and LethalBonus
// when the drain makes a kill the combat damage alone does not and the
// pump has not already earned one (killed). ok is false when the Config
// does not price it or the pump grants no lifelink.
func (p *Policy) lifelinkAttackGain(st *state, pump *protocol.PumpView, through map[string]int, killed bool) (v float64, ok bool) {
	if !p.cfg.LifelinkTeamDrain || !grantsLifelink(pump) || st.myEval == nil {
		return 0, false
	}
	gained := 0
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller != st.me || a.AttackingTarget == "" || !isCreature(a) || hasKeyword(a, "lifelink") {
			continue
		}
		gained += lifelinkDealt(pumped(a, []*protocol.PurposeView{{Pump: pump}}))
	}
	if gained == 0 {
		return 0, true
	}
	v = float64(gained) * st.w.MarginalLife(st.myEval.Life)
	drained := gained * st.drainRows()
	if drained == 0 || killed {
		return v + float64(drained)*p.cfg.DamageToOpponent, true
	}
	v += float64(drained) * p.cfg.DamageToOpponent
	for _, o := range st.opps {
		if o.CantLoseLife {
			continue
		}
		if through[o.ID] < o.Life && through[o.ID]+drained >= o.Life {
			v += p.cfg.LethalBonus
			break
		}
	}
	return v, true
}
