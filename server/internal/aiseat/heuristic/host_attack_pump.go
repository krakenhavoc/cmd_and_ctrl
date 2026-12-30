package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// host_attack_pump.go is Config.CommanderReadsHostPump (#10293): an
// opposing commander's next hit counts the pump an attached Equipment's
// attack trigger gives it.
//
// commanderLethalNext (removal_threat.go) reads the commander's combat
// power, its controller's activated team growth (team_growth_lethal.go)
// and the amplifiers on the damage (cmdr_damage_amps.go). In judged135's
// heads-up seed 13510202, round 5, the Dimir seat had taken 11 commander
// damage from Satya, Aetherflux Genius (3/5), with Razorfield Ripper
// attached to her and five energy on her controller. Ripper's "you get
// {E}, then it gets +X/+X, where X is the amount of {E} you have" made
// her 11/13 on the next attack, 22 commander damage, but the row declared
// nothing, so she was priced as a 3-power commander 10 short and Higure's
// ninjutsu (+5.89) went over Withering Torment at her (+3.84).
//
// The row now declares Purpose.AttackerPump with AttackerPumpPerEnergy
// and Energy 1 (ADR 0126's amendment of 2026-12-30). With the switch,
// the commander's power for that question adds each host_attacks pump on
// an Equipment attached to it: the printed power, plus, for a per-energy
// pump, its controller's energy after the attack's own gains, every
// declared Energy on those Equipment rows and on the commander's own
// self_attacks rows (Satya's {E}{E}). Their order is the controller's
// choice, so all of them count first, erring toward lethal as
// crackBackPower does.

// hostAttackPumpFor is the power the Equipment attached to opposing
// creature c give it when it attacks.
func (st *state) hostAttackPumpFor(c *protocol.CardView) int {
	if c == nil {
		return 0
	}
	fixed, perEnergy, energy := 0, 0, 0
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_attacks" {
			energy += r.Purpose.Energy
		}
	}
	for i := range st.view.Battlefield.Cards {
		e := &st.view.Battlefield.Cards[i]
		if e.AttachedTo == nil || e.AttachedTo.ID != c.InstanceID {
			continue
		}
		for j := range e.AbilityRows {
			r := &e.AbilityRows[j]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "host_attacks" {
				continue
			}
			energy += r.Purpose.Energy
			if pm := r.Purpose.AttackerPump; pm != nil {
				fixed += pm.Power
				if r.Purpose.AttackerPumpPerEnergy {
					perEnergy++
				}
			}
		}
	}
	if perEnergy == 0 {
		return fixed
	}
	if s := st.seatByID(c.Controller); s != nil {
		energy += s.Energy
	}
	return fixed + perEnergy*energy
}

// heldAnswersLethalCommander reports whether held cast m targets an
// opposing commander whose next hit kills the bot (commanderLethalNext),
// under Config.HeldLethalAnswerKeepsMana. takeSpendsHeld (held_spend.go,
// #7084) then keeps the hold's mana at its whole price, not
// holdRemovalShare of it: losing that window is losing the game, not a
// card's chance. In seed 13510202 round 5, with Ripper read, Withering
// Torment at Satya was held at +10.36 and Higure's ninjutsu (+5.89, over
// half of it) spent the {2}{U}{U} it needed.
func (p *Policy) heldAnswersLethalCommander(st *state, m legal.Move) bool {
	if !p.cfg.HeldLethalAnswerKeepsMana || m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	for _, t := range cp.Targets {
		if c := st.bf[t.ID]; t.Kind == "card" && c != nil && st.commanderLethalNext(p.cfg, c) {
			return true
		}
	}
	return false
}

// anyHeldAnswersLethalCommander reports whether one of the held casts
// does (heldAnswersLethalCommander).
func (p *Policy) anyHeldAnswersLethalCommander(st *state, moves []legal.Move, held []int) bool {
	for _, h := range held {
		if h >= 0 && h < len(moves) && p.heldAnswersLethalCommander(st, moves[h]) {
			return true
		}
	}
	return false
}

// handActivationCost is the printed mana cost of an activation of a card
// in the bot's hand (a zone ability: ninjutsu), which moveCost doesn't
// read: sinkCost looks for its source on the battlefield.
func (st *state) handActivationCost(m legal.Move) (manaCost, bool) {
	if m.Kind != legal.KindActivate {
		return manaCost{}, false
	}
	ap := decode[activateParams](m.Params)
	src := st.mine[ap.SourceCardID]
	if src == nil || st.bf[ap.SourceCardID] != nil {
		return manaCost{}, false
	}
	for i := range src.ZoneAbilities {
		// A card in hand activates its zone abilities (ninjutsu).
		if row := &src.ZoneAbilities[i]; row.Index == ap.AbilityIndex && row.ManaCost != "" && !strings.Contains(row.ManaCost, "X") {
			return parseManaCost(row.ManaCost, 0), true
		}
	}
	return manaCost{}, false
}
