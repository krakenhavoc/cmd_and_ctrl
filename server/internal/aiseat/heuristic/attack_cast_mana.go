package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_cast_mana.go — #7191 (Config.AttackKeepsCastMana): an attack
// with a mana creature spends its mana for the turn.
//
// A creature that attacks without vigilance is tapped, and a tapped
// creature can't pay its {T} mana ability (CR 302.6 only bars the
// summoning-sick; the tap itself is the cost). The attack price saw the
// damage and the defence the attacker takes home (keepValue), but not
// the mana: judged21's Llanowar Elves swung for 1 with Forest, Birds and
// the Elves untapped and a Chromatic Lantern ({3}) in hand, so the
// Lantern waited a turn for one point of damage.
//
// The attack is now charged what the bot's hand casts this turn with
// the mana it can make now, plus a land drop from its hand when it
// still has one, less what it casts with the attackers' mana gone
// (castableHandValue, as tax_before_main.go prices a tax). A hand with
// nothing that needs the mana costs the attack nothing, so a dork with
// spare mana still swings.

// castManaCost is what tapping `attackers` to attack costs the casts the
// bot's hand can make this turn. Zero unless one of them is an untapped
// mana creature without vigilance that could pay its mana now.
func (p *Policy) castManaCost(st *state, attackers []*protocol.CardView) float64 {
	if !p.cfg.AttackKeepsCastMana || !st.myTurn {
		return 0
	}
	skip := map[string]bool{}
	for _, a := range attackers {
		if a == nil || a.Tapped || a.ActivationSick() || hasKeyword(a, "vigilance") || len(a.ManaAbilities) == 0 {
			continue
		}
		skip[a.InstanceID] = true
	}
	if len(skip) == 0 {
		return 0
	}
	mm := p.manaModel(st)
	with := st.manaAvailable(mm)
	mm.skip = skip
	without := st.manaAvailable(mm)
	if len(without) == len(with) {
		return 0
	}
	if u, ok := st.landDropUnit(); ok {
		with = append(with, u)
		without = append(without, u)
	}
	return max(st.castableHandValue(p.cfg, with)-st.castableHandValue(p.cfg, without), 0)
}
