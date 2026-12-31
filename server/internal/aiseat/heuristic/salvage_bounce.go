package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// salvage_bounce.go is Config.SalvageSkipsBounce (#10366): a permanent the
// stack only returns to its owner's hand is not lost, so there is nothing
// to salvage.
//
// SalvageDoomedOwn (#7206, net_removal.go) prices removal with a declared
// return at the bot's own permanent at the return alone when an
// opponent's item on the stack already removes it. stackHarmTo reads any
// spell that declares AnswerRemove as removing its pick, a bounce
// included. In an all-heuristic game (curated table 1, seed 38720100,
// turn 10, seq 2048) esper-control cast Cyclonic Rift at simic-ramp's
// attacking Craterhoof Behemoth, above its own Aetherize, and the bot
// answered with Rapid Hybridization at its own Craterhoof (+3.15): the card
// went to the graveyard for a 3/3 Lizard, where the Rift would have put
// it back in its hand.
//
// With the switch on, a nontoken permanent whose only dooming pick is one
// spell whose statement declares RemovesByBounce is not doomed for the
// salvage. The own-removal price then reads the pick as it would without
// the Rift: the 3/3 less the Craterhoof. A token returned to hand ceases
// to exist (#9690) and is still salvaged. Two bounces at one permanent, or
// a bounce beside another removal, are left to the old read.

// bounceOnlyDoom reports whether the stack's only harm to permanent c is
// one opponent's spell that returns it to its owner's hand.
func (p *Policy) bounceOnlyDoom(st *state, c *protocol.CardView) bool {
	if !p.cfg.SalvageSkipsBounce || c == nil || c.IsToken || st.view == nil {
		return false
	}
	bounce := ""
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == c.Controller || it.Kind != "spell" {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID != c.InstanceID {
				continue
			}
			t := targetRef{Kind: "card", ID: ref.ID, Slot: ref.Slot, Mode: ref.Mode}
			cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
			pv := castStatementPurpose(card, cp, t)
			if pv == nil || !pv.RemovesByBounce || !plainPick(castEntryFor(card, cp, t)) {
				continue
			}
			if bounce != "" && bounce != it.SourceCardID {
				return false
			}
			bounce = it.SourceCardID
		}
	}
	if bounce == "" {
		return false
	}
	h, ok := st.stackHarmToBesides(c, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack, bounce)
	if !ok {
		return true
	}
	return !h.exiled && !h.removed && !(isCreature(c) && damageKills(h.source, c, h.damage))
}
