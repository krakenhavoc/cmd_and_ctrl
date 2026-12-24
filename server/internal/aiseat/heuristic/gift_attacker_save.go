package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// gift_attacker_save.go is #7973's Config.GiftPicksSaveNothing (data74,
// seed 7407302, turn 6).
//
// The bot was at 12 life with no creature, and seat 0's Hakbal (7/7),
// Alandra (5/7) and a Squid were attacking it for 13. It cast Inscription
// of Abundance's "put two +1/+1 counters on target creature" at the
// attacking Hakbal, at +17.54. CounterBulletIsGift (counter_bullets.go,
// #7347) had priced the counters as the gift they are and taken back the
// pick's removal price. But CreditAttackerRemoval (attacker_save.go,
// #7089) reads a plain pick of an attacker as removal, so the pick was
// still credited with the lethal combat damage it "stopped"
// (shieldLethalSave). The helpful-statement gift (helpful_cast_pick.go,
// #7713) has the same hole.
//
// With the switch on, the cast's attacker-removal credit is taken back
// for the picks that only help an opponent's creature: a +1/+1 counter
// bullet, a helpful statement's pick, or a pick in a clause the card
// declares Beneficial. What the cast's other picks save is kept.

// giftAttackerSave is the attacker-removal credit the cast's gift picks
// earned, for the caller to take off.
func (p *Policy) giftAttackerSave(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.GiftPicksSaveNothing || !p.cfg.CreditAttackerRemoval || card == nil || len(targets) == 0 {
		return 0
	}
	var rest []targetRef
	gifts := false
	for _, t := range targets {
		if p.giftPick(st, card, cp, t, entryOf) {
			gifts = true
			continue
		}
		rest = append(rest, t)
	}
	if !gifts {
		return 0
	}
	return p.attackerRemovalSave(st, targets, entryOf, card) - p.attackerRemovalSave(st, rest, entryOf, card)
}

// giftPick reports whether pick t of the cast names an opponent's
// creature that the pick only helps.
func (p *Policy) giftPick(st *state, card *protocol.CardView, cp castParams, t targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) bool {
	c := st.bf[t.ID]
	if t.Kind != "card" || c == nil || c.Controller == st.me || !isCreature(c) {
		return false
	}
	if castBeneficial(card, cp, t) {
		return true
	}
	if p.cfg.HelpfulCastSparesOpponents && helpsItsPick(castStatementPurpose(card, cp, t)) {
		return true
	}
	if p.cfg.CounterBulletIsGift && card.Modes != nil && plainPick(entryOf(t)) && t.Mode >= 0 && t.Mode < len(cp.Modes) {
		if opt := cp.Modes[t.Mode]; opt >= 0 && opt < len(card.Modes.Options) && counterBulletCount(card.Modes.Options[opt].Label) > 0 {
			return true
		}
	}
	return false
}
