package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_focus.go: the focus seat's bonus sized by the damage the attack
// does (#6608, Config.FocusByDamage).
//
// FocusBonus is pressure on the seat the rotation settled on. Flat, it
// was worth the same on a 1/1 Goblin as on a 7/7: a one-damage poke at
// the focus seat earned 1.00, three times its own damage, and outweighed
// what the Goblin was worth at home against an infect trampler
// (judged-df04bd5c-692-s1), or what Zulaport Cutthroat was worth as the
// aristocrats engine (judged-ebe19919-966-s0). With the switch on, the
// bonus is FocusBonus times the attacker's damage over FocusFullPower,
// at most the whole bonus. Infect damage counts as the share of the
// seat's life the same poison is of the poison budget.

// focusBonus is what attacking the focus seat with atk adds.
func (p *Policy) focusBonus(atk *protocol.CardView) float64 {
	if !p.cfg.FocusByDamage || p.cfg.FocusFullPower <= 0 || atk == nil {
		return p.cfg.FocusBonus
	}
	d := float64(combatPower(atk))
	if hasKeyword(atk, "infect") {
		d *= float64(StartingLife) / poisonLethal
	}
	return p.cfg.FocusBonus * min(1, max(d, 0)/p.cfg.FocusFullPower)
}
