package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_hold_equip.go is #10417: an opponent's Equip on the stack is no
// reason to let a held untargeted sweep go when what it grants doesn't
// stop the sweep (Config.HoldThroughEquip, #6719, read for #9818's
// holdsInstantSweep).
//
// look51's seed 510001402 (wubrg-dragons, group-hug, orzhov-aristocrats,
// mono-green-stompy rotated; round 10, seq 1970): orzhov-aristocrats
// activated Lightning Greaves' Equip {0} at its own Kynaios and Tiro of
// Meletis in its precombat main, and wubrg-dragons, two turns before its
// untap, overloaded its held Cyclonic Rift in response. #6719's
// equipIsNoReason keeps the release for an Equip that grants a shield
// keyword, since shroud, hexproof, ward and protection stop a targeted
// answer cast later. A sweep that names no target is not stopped by any
// of them (protection's DEBT has no "sweep", CR 702.16), so answering the
// Equip saved its controller {0}.
//
// So for an instant sweep with no target an Equip at its controller's own
// creature is left out of the release when it grants no indestructible
// and has no triggered ability of its own (Skullclamp's draws come with
// a death); equipIsNoReason's other reading stands for everything else.

// sweepSkipsEquip reports whether opponent stack item it is an Equip that
// gives held untargeted sweep card no reason to go now.
func (st *state) sweepSkipsEquip(cfg Config, it *protocol.StackItemView) bool {
	if !cfg.HoldThroughEquip || it.Kind != "activated" || !strings.HasPrefix(strings.ToLower(it.Label), "equip") {
		return false
	}
	eq := st.bf[it.SourceCardID]
	if eq == nil || !isEquipment(eq) || eq.Unimplemented || eq.Controller != it.Controller {
		return false
	}
	for _, t := range it.Targets {
		if c := st.bf[t.ID]; c == nil || c.Controller != it.Controller {
			return false
		}
	}
	grant, ok := readEquipGrant(eq)
	if !ok {
		return false
	}
	keywords := grant.keywords
	for i := range eq.KeywordGrants {
		keywords = append(keywords, eq.KeywordGrants[i].Keyword)
	}
	if slices.ContainsFunc(keywords, func(k string) bool { return strings.HasPrefix(strings.ToLower(strings.TrimSpace(k)), "indestructible") }) {
		return false
	}
	return !slices.ContainsFunc(eq.AbilityRows, func(r protocol.AbilityRowView) bool { return r.Kind == "triggered" })
}

// sweepStackReleases is stackReleasesRemoval for held instant sweep card
// at its take id, with such an Equip left out too.
func (st *state) sweepStackReleases(cfg Config, card *protocol.CardView, id string) bool {
	if !st.stackReleasesRemoval(cfg, card, id) {
		return false
	}
	return st.opponentItemTargets(id, func(it *protocol.StackItemView) bool {
		return st.equipIsNoReason(cfg, card, it) || st.sweepSkipsEquip(cfg, it)
	})
}
