package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shroud_window.go is Config.RemovalBeforeShroud: an instant-speed answer
// aimed at an opponent's creature that an equip on the stack is about to
// give shroud or hexproof clears PassThreshold, not InstantThreshold.
//
// InstantThreshold is higher than PassThreshold because holding an
// instant is a real option: the same removal is on offer next turn. Not
// at a creature whose controller has just activated Lightning Greaves' or
// Swiftfoot Boots' equip onto it: once the equip resolves, the creature
// can no longer be targeted (CR 702.18a, 702.11b), so this is the last
// window. In #3615 judged33 (seed 860507, turn 54) the bot, at 7 life
// with Go for the Throat and Infernal Grasp in hand, let an opponent's
// Greaves equip resolve onto Atraxa, Praetors' Voice: Go for the Throat
// at Atraxa priced 0.40 after Teval's life charge, under the 1.50
// instant bar, and the bot passed.
//
// A move qualifies when it targets at least one opponent's creature
// without shroud or hexproof that is the target of an opponent's equip
// on the stack whose Equipment grants shroud or hexproof. The move's own
// price still has to clear PassThreshold, so a cast the bot prices at a
// loss is not made.

// beforeShroud reports whether m aims at an opponent's creature that an
// equip on the stack is about to make untargetable.
func (p *Policy) beforeShroud(st *state, m legal.Move) bool {
	if !p.cfg.RemovalBeforeShroud || len(st.view.StackItems) == 0 {
		return false
	}
	var targets []targetRef
	switch m.Kind {
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if card == nil {
			return false
		}
		targets = spellTargets(card, cp)
	case legal.KindActivate:
		targets = decode[activateParams](m.Params).Targets
	default:
		return false
	}
	shrouding := st.aboutToShroud()
	if len(shrouding) == 0 {
		return false
	}
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller == st.me || !isCreature(c) || hasKeyword(c, "shroud") || hasKeyword(c, "hexproof") {
			continue
		}
		if slices.Contains(shrouding, t.ID) {
			return true
		}
	}
	return false
}

// aboutToShroud lists the creatures an opponent's equip on the stack is
// attaching an Equipment to that grants shroud or hexproof.
func (st *state) aboutToShroud() []string {
	var out []string
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "activated" || it.Controller == st.me {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil || !isEquipment(src) || !equipRow(src, it) || !grantsUntargetable(src) {
			continue
		}
		for _, ref := range it.Targets {
			if ref.Kind == "card" {
				out = append(out, ref.ID)
			}
		}
	}
	return out
}

// equipRow reports whether stack item it is src's equip ability.
func equipRow(src *protocol.CardView, it *protocol.StackItemView) bool {
	for i := range src.ActivatedAbilities {
		a := &src.ActivatedAbilities[i]
		if a.Equip && (a.Label == it.Label || a.Label == it.AbilityText) {
			return true
		}
	}
	return false
}

// grantsUntargetable reports whether Equipment e gives the creature it is
// attached to shroud or hexproof.
func grantsUntargetable(e *protocol.CardView) bool {
	g, ok := readEquipGrant(e)
	if !ok {
		return false
	}
	return slices.Contains(g.keywords, "shroud") || slices.Contains(g.keywords, "hexproof")
}
