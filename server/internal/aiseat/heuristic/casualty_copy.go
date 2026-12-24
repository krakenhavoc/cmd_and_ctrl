package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// casualty_copy.go is #7719's Config.PriceCasualtyCopy: a cast that pays
// casualty is priced with the copy it makes.
//
// Casualty's second ability copies the spell when it is cast, and the
// copy may take new targets. The cast price counted the creature the
// cost sacrifices and nothing the copy does, so a casualty Go for the
// Throat priced as one removal spell less the Elves (+14.15 against the
// plain cast's +15.60), and the hold kept it: the bot passed with Questing
// Beast, Titania and Goreclaw at the last opponent
// (judged-15cb6502-1068-s3).
//
// The copy is priced as the same spell aimed at the best other pick it
// could take: one of the card's legal targets, not the one the cast
// picks and not a creature the cost sacrifices, priced by the same
// harm function the cast's own pick reads. A pick worth nothing (or
// none left) keeps the copy at nothing, since it may keep the old
// target. Only a targeted instant or sorcery with one pick is read; a
// copied permanent spell, or a copy of an untargeted one, keeps the
// old price.

// castPaysCasualty reports whether the cast pays a casualty cost the
// card offers.
func castPaysCasualty(card *protocol.CardView, cp castParams) bool {
	for _, i := range cp.OptionalCosts {
		for j := range card.OptionalCosts {
			if oc := &card.OptionalCosts[j]; oc.Index == i && oc.Key == "casualty" {
				return true
			}
		}
	}
	return false
}

// casualtyCopyValue is what a casualty cast's copy adds: the best price
// of the spell at one other of its legal targets, or 0.
func (p *Policy) casualtyCopyValue(st *state, card *protocol.CardView, cp castParams, targets []targetRef, harmful func(targetRef) bool, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.PriceCasualtyCopy || card == nil || card.LegalTargets == nil || len(targets) != 1 || targets[0].Kind != "card" {
		return 0
	}
	tl := strings.ToLower(card.TypeLine)
	if !strings.Contains(tl, "instant") && !strings.Contains(tl, "sorcery") {
		return 0
	}
	if !castPaysCasualty(card, cp) {
		return 0
	}
	skip := map[string]bool{targets[0].ID: true}
	for _, id := range cp.SacrificeIDs {
		skip[id] = true
	}
	best := 0.0
	for _, id := range card.LegalTargets.Cards {
		if skip[id] {
			continue
		}
		t := targetRef{Kind: "card", ID: id, Slot: targets[0].Slot, Mode: targets[0].Mode}
		if v, _ := p.pricedTargetsHarm(st, []targetRef{t}, harmful, entryOf, card, card); v > best {
			best = v
		}
	}
	return best
}
