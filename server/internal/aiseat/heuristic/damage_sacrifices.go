package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_sacrifices.go is Config.BlockReadsDamageSacrifices (#7727,
// judged-fe0de35c-1867-s3): an attacker whose controller sacrifices
// permanents instead of it being dealt damage.
//
// Dralnu, Lich Lord (3/3: "if damage would be dealt to it, sacrifice
// that many permanents instead") attacked the bot, and Deathbloom
// Ritualist (3/5) already blocked it. Adding Frenzied Devils (3/3) to
// the block raises the sacrifice from three of its controller's nine
// permanents to six. decideBlock read Dralnu as a 3/3 the Ritualist
// already kills, so the Devils added only a loss (-4.33) and the bot was
// done blocking. The card now declares `damage_sacrifices_permanents`.
// With the switch on:
//
//   - a block kills nothing of such an attacker (blockKillValue is
//     zero): the damage is never dealt to it;
//   - the damage a block's creatures would deal it is worth its
//     controller's cheapest permanents, one a point (CR 701.21a: they
//     choose, and with fewer they sacrifice all they have), credited in
//     blockLossValue against what the block costs, so a block is priced
//     by the sacrifices it adds.

// damageSacrifices reports whether atk declares that damage to it
// sacrifices permanents instead, with the switch on.
func (p *Policy) damageSacrifices(atk *protocol.CardView) bool {
	return p.cfg.BlockReadsDamageSacrifices && atk != nil && atk.Purpose != nil && atk.Purpose.DamageSacrificesPermanents
}

// damageSacrificeValue is what the damage blockers would deal atk costs
// its controller: their combat damage, one permanent a point, the
// cheapest first. Zero unless damageSacrifices.
func (p *Policy) damageSacrificeValue(st *state, atk *protocol.CardView, blockers []*protocol.CardView) float64 {
	if !p.damageSacrifices(atk) {
		return 0
	}
	dmg := 0
	for _, b := range blockers {
		if combatPower(b) <= 0 || protectedFrom(atk, b) {
			continue
		}
		dmg += combatDamage(b)
	}
	if dmg <= 0 {
		return 0
	}
	var vals []float64
	for _, c := range st.bfCards() {
		if c.Controller == atk.Controller {
			vals = append(vals, st.permanentValue(c))
		}
	}
	slices.Sort(vals)
	v := 0.0
	for i := 0; i < dmg && i < len(vals); i++ {
		v += vals[i]
	}
	return v
}
