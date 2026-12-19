package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_tax_relief.go is #6767's Config.PriceAttackTaxRelief: removing
// an opponent's attack tax (Propaganda, Ghostly Prison, Windborn Muse:
// "Creatures can't attack you unless their controller pays {2} for each
// creature they control that's attacking you", CR 508.1d, 508.1h) is
// also worth the attacks it stops the bot making.
//
// A tax enchantment has no body and makes no mana, so its removal price
// was its bare permanent value, and an opponent's 2/1 Ninja outbid it.
// Round 11's judged study had Ugin, Eye of the Storms exile
// Moon-Circuit Hacker over Propaganda while three Soldiers, an Elephant
// and a morph sat behind that tax at a seat on 19 (seed 24404, round
// 11, `judged-d7c8e7e3-2292-s1`).
//
// With the switch, an opposing permanent's static row that taxes attacks
// at a fixed {N} a creature adds, for each creature the bot controls that
// could attack (power above zero, not a defender, no "can't attack"
// restriction), the lesser of N at AttackTaxPenalty (what combat.go
// charges an attack for each point of tax) and one hit of that creature
// at DamageToOpponent. That is one combat's worth: the tax stays as long
// as the permanent does, but the bot can attack another seat instead, so
// the price does not count the turns after. A tax of {X} (Sphere of
// Safety, Collective Restraint) or of life is not read, since its size is
// not in the label. Off, the arena's `heuristic-notaxrelief`, the tax is
// priced as any permanent, as before.

var attackTaxRe = regexp.MustCompile(`(?i)^creatures can't attack you(?: or planeswalkers you control)? unless their controller pays \{(\d+)\} for each`)

// attackTaxPer is the mana c's static rows charge for each creature
// attacking its controller. Zero when none declares a fixed tax.
func attackTaxPer(c *protocol.CardView) int {
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		if m := attackTaxRe.FindStringSubmatch(strings.TrimSpace(r.Label)); m != nil {
			v, _ := strconv.Atoi(m[1])
			n += v
		}
	}
	return n
}

// attackTaxRelief is what removing the opponent's permanent c frees the
// bot's attacks from, before RemovalConfidence and leaderBoost.
func (st *state) attackTaxRelief(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceAttackTaxRelief || c == nil || c.Controller == st.me {
		return 0
	}
	tax := attackTaxPer(c)
	if tax <= 0 {
		return 0
	}
	per := float64(tax) * cfg.AttackTaxPenalty
	var v float64
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller != st.me || !isCreature(a) || a.Power <= 0 ||
			hasKeyword(a, "defender") || hasRestriction(a, "cant_attack") {
			continue
		}
		v += min(per, cfg.DamageToOpponent*float64(a.Power))
	}
	return v
}
