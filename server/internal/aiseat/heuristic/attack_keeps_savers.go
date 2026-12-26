package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_keeps_savers.go — #7538 (Config.AttackKeepsSavers): a creature
// whose {T} ability saves a creature stays home unless its damage is
// needed for a kill.
//
// Ian and Luke watched a heuristic seat attack with Mother of Runes on a
// live table. Attacking taps her (CR 508.1f), and a tapped creature
// can't pay a {T} cost (CR 602.5a; the tap is the cost), so for the whole
// turn cycle her protection answers no removal and saves no blocker. A
// 1/1's point of damage is worth far less than that. #7191
// (attack_cast_mana.go) prices the same loss for a mana creature by the
// casts its mana pays for; a save has no such cast to count, so the
// attack is taken off the table instead.
//
// A saver is read off the activation's declared purpose, never its name:
// a {T} row, not one that sacrifices its source, that grants a target
// protection, hexproof, shroud or indestructible until end of turn
// (Mother of Runes, Giver of Runes), or that declares a `protect` or
// `survive` answer (ADR 0142) for a target or for its controller's other
// permanents (Samite Elder).
//
// With the switch on, a saver without vigilance (CR 702.20b: attacking
// doesn't tap it) is offered no attack, except at a seat an all-in swing
// kills (lethalPush) that the swing no longer kills with the saver home:
// there its damage is needed, and the kill is worth more than any save.

// tapSaver reports whether c has a {T} activation that saves a creature.
func tapSaver(c *protocol.CardView) bool {
	for i := range c.ActivatedAbilities {
		ab := &c.ActivatedAbilities[i]
		if !ab.TapCost || ab.SacrificeSelf || ab.Purpose == nil {
			continue
		}
		if savesPurpose(ab.Purpose) {
			return true
		}
	}
	return false
}

// savesPurpose reports whether an activation's declared purpose saves a
// creature: it grants a target protection, hexproof, shroud or
// indestructible until end of turn, or declares a `protect` or `survive`
// answer for a target or for its controller's other permanents.
func savesPurpose(pp *protocol.PurposeView) bool {
	targeted := pp.Targets != nil && len(*pp.Targets) > 0
	if (pp.Declares("protect") || pp.Declares("survive")) && (targeted || pp.Saves != nil) {
		return true
	}
	if !targeted {
		return false
	}
	for _, e := range *pp.Targets {
		if e.UntilEndOfTurn != targetBenefit || e.Pump == nil {
			continue
		}
		for _, k := range e.Pump.Keywords {
			switch k {
			case "protection", "hexproof", "shroud", "indestructible":
				return true
			}
		}
	}
	return false
}

// keepSaversHome is the attack window's moves less the attacks of the
// bot's savers (tapSaver) without vigilance, except where the saver's
// damage completes a kill. back maps a decision on the returned moves to
// the same move in `moves`. With the switch off, or nothing to drop, it
// returns `moves` and the identity.
func (p *Policy) keepSaversHome(st *state, moves []legal.Move) ([]legal.Move, func(aiseat.Decision) aiseat.Decision) {
	same := func(d aiseat.Decision) aiseat.Decision { return d }
	if !p.cfg.AttackKeepsSavers || !st.myTurn {
		return moves, same
	}
	savers := map[string]*protocol.CardView{}
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		c := st.bf[decode[attackParams](moves[i].Params).Attacker]
		if c == nil || c.Tapped || hasKeyword(c, "vigilance") || !tapSaver(c) {
			continue
		}
		savers[c.InstanceID] = c
	}
	if len(savers) == 0 {
		return moves, same
	}
	// The kills an all-in swing makes, read on the whole window (kill_tax
	// counts who is offered an attack at whom), and for each saver the
	// seats where the kill is lost with it home.
	p.noteAttackOffers(st, moves)
	needed := map[string]map[string]bool{}
	for _, o := range st.opps {
		if !p.lethalPush(st, o) {
			continue
		}
		for id, c := range savers {
			home := *c
			home.Tapped = true
			if !p.lethalPushAs(st, o, &home) {
				if needed[id] == nil {
					needed[id] = map[string]bool{}
				}
				needed[id][o.ID] = true
			}
		}
	}
	kept := make([]legal.Move, 0, len(moves))
	idx := make([]int, 0, len(moves))
	for i := range moves {
		if moves[i].Kind == legal.KindAttack {
			ap := decode[attackParams](moves[i].Params)
			if savers[ap.Attacker] != nil && !needed[ap.Attacker][ap.Target] {
				continue
			}
		}
		kept = append(kept, moves[i])
		idx = append(idx, i)
	}
	if len(kept) == len(moves) {
		return moves, same
	}
	return kept, func(d aiseat.Decision) aiseat.Decision {
		if d.Index >= 0 && d.Index < len(idx) {
			d.Index = idx[d.Index]
		}
		return d
	}
}
