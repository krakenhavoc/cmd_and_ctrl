package heuristic

import (
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_activations.go — #7183: an activation whose only result on this
// board is a loss (Config.RefuseEmptyActivations).
//
// Two judged20 windows activated an ability that only cost the bot:
//
//   - judged-9d3d033c-616-s0: Hourglass of the Lost, just entered with no
//     time counters, was activated at X = 0 ({T}, remove X time counters
//     and exile it). The row declares no purpose, so it took the flat
//     ActivateBase, and the bot exiled a fresh mana rock for nothing. A
//     row of the bot's own that declares nothing, gives up its source
//     (exile_self or sacrifice_self) and removes a variable number of
//     counters from it while the source holds none of that kind does
//     its X = 0 effect: zeroXGivesUpSource prices it below the pass.
//     The same row with counters on its source keeps ActivateBase.
//   - judged-9dc5766f-1253-s0: Glass-Cast Heart's {B}, {T}, pay 1 life made
//     a 1/1 Vampire while the bot's own Marauding Raptor deals 2 damage
//     to each other creature entering under its control. Marauding
//     Raptor's row now declares that damage (entering_damage on a
//     creature_enters row), and a creature token whose declared
//     toughness it reaches is worth nothing (doomedTokenBody): the token
//     dies as it enters. Its creature-enter payoffs still fire, and keep
//     their price.

// emptyActivation is what an activation that only gives up its source
// scores: below the pass, as an idle equip is.
const emptyActivation = idleEquipMove

// zeroXGivesUpSource reports that row, an activated row of the bot's own
// src, declares no purpose, gives up src as a cost and removes X
// counters of a kind src holds none of, so X can only be 0.
func zeroXGivesUpSource(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if src == nil || row == nil || row.Purpose != nil {
		return false
	}
	if !row.ExileSelf && !row.SacrificeSelf {
		return false
	}
	if !row.CounterCostSelf || !row.CounterCostVariable || row.CounterCostKind == "" {
		return false
	}
	return src.Counters[row.CounterCostKind] == 0
}

// enteringDamage is the damage the bot's own permanents deal together
// to each creature entering under its control (each creature_enters
// row's declared entering_damage, Marauding Raptor 2; two Raptors 4).
func (st *state) enteringDamage() int {
	total := 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "creature_enters" {
				continue
			}
			total += r.Purpose.EnteringDamage
		}
	}
	return total
}

// doomedTokenBody reports that a creature token of body dies as it
// enters under the bot's control: the bot's own entering damage reaches
// its toughness and it is not indestructible.
func (st *state) doomedTokenBody(cfg Config, body *protocol.CardView) bool {
	if !cfg.RefuseEmptyActivations || body == nil || body.Toughness <= 0 {
		return false
	}
	if hasKeyword(body, "indestructible") {
		return false
	}
	d := st.enteringDamage()
	return d > 0 && d >= body.Toughness
}

// zeroXDamageOnly reports that row, an activated row of the bot's own
// src, deals X damage and does nothing else, with X paid by removing
// counters of a kind src holds none of, so X can only be 0
// (Config.ZeroXDamageIsEmpty, #3615 judged40). judged40's
// `judged-24e92ca6-1324-s0`: Arcbound Javelineer, its modular counter
// gone, tapped to deal 0 damage to an attacker at another seat, priced
// +2.50 as a removal pick.
func zeroXDamageOnly(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if src == nil || row == nil || row.Purpose == nil || row.Purpose.Targets == nil || len(*row.Purpose.Targets) == 0 {
		return false
	}
	if !row.CounterCostSelf || !row.CounterCostVariable || row.CounterCostKind == "" {
		return false
	}
	if src.Counters[row.CounterCostKind] > 0 {
		return false
	}
	for _, e := range *row.Purpose.Targets {
		only := protocol.TargetPurposeView{Slot: e.Slot, DamageIsX: true}
		if !reflect.DeepEqual(e, only) {
			return false
		}
	}
	rest := *row.Purpose
	rest.Targets = nil
	return reflect.DeepEqual(rest, protocol.PurposeView{})
}
