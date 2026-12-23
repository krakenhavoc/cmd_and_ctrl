package heuristic

import (
	"strings"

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
	for _, c := range st.bf {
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

// #7439 (Config.RefuseEmptyImprintCopies): judged42's
// judged-ea036c30-2047-s1 paid {3} and tapped Mimic Vat with no card
// exiled with it, over a castable Arcane Signet. The row declares a
// creature token, but "create a token that's a copy of a card exiled
// with this artifact" makes nothing while the Vat holds no card.

// imprintCopyWording is the row text that copies a card exiled with its
// source: Mimic Vat's "a token that's a copy of a card exiled with this
// artifact".
var imprintCopyWording = []string{"copy of a card exiled with", "copy of the card exiled with"}

// emptyImprintCopy reports that row, an activated row of src, copies a
// card exiled with src while no card in exile is marked as exiled with
// it. The live view marks every such card (`exiled_with`, #7119), so an
// unmarked creature card in exile, Wildsear in the judged window, is not
// the Vat's.
func (st *state) emptyImprintCopy(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if src == nil || row == nil {
		return false
	}
	label := strings.ToLower(row.Label)
	copies := false
	for _, w := range imprintCopyWording {
		copies = copies || strings.Contains(label, w)
	}
	if !copies {
		return false
	}
	for i := range st.view.Exile.Cards {
		if st.view.Exile.Cards[i].ExiledWith == src.InstanceID {
			return false
		}
	}
	return true
}
