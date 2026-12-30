package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fabricate_payoff.go — #10185: fabricate's counters-or-Servos choice,
// when a pending trigger of the bot's own pays for each creature it
// sacrifices.
//
// Seed 170401 T7: Angelic Aberration entered under Cayth, Famed
// Mechanist, whose granted fabricate 1 resolved first. Its confirm ("Put 1
// +1/+1 counter(s) on it", or else one 1/1 Servo) was answered by
// choiceConfirm's generic "take the offer", so the Aberration became a 5/5
// and its own trigger, still on the stack, found no Servo to trade for a
// 4/4 flying, vigilant Angel.
//
// The fabricate prompt now says what each answer makes (AcceptCounters on
// its source, DeclineTokens Servos for the chooser). With
// Config.FabricateFeedsPayoff, when one of the bot's own triggers on the
// stack declares a SacrificePayoff that pays for each creature given up
// (SacrificePayoff.Each, #9900), each Servo is worth the better of what
// that payoff buys for it and its own 1/1 body, and the counters what
// they add to the source. The larger side wins. With no such trigger
// pending, ok is false and the confirm is answered as before.

// fabricateEachPayoff is the bot's own pending trigger whose row pays for
// each creature sacrificed, and the row's source; nil when there is none.
func (st *state) fabricateEachPayoff() (*protocol.SacrificePayoffView, *protocol.CardView) {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			continue
		}
		pv := st.stackAbilityPurpose(it)
		if pv == nil || pv.SacrificePayoff == nil || !pv.SacrificePayoff.Each {
			continue
		}
		switch pv.SacrificePayoff.Of {
		case "", "creature", "artifact", "creature_or_artifact":
		default:
			continue // a Servo is an artifact creature
		}
		src := st.bf[it.SourceCardID]
		if src == nil {
			continue
		}
		return pv.SacrificePayoff, src
	}
	return nil, nil
}

// fabricatePayoffAnswer scores one answer to a counters-or-tokens confirm
// while a pending payoff would eat the tokens; ok is false otherwise.
func (p *Policy) fabricatePayoffAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if !p.cfg.FabricateFeedsPayoff || !p.cfg.PriceEachSacrificePayoff || ch == nil || ch.Kind != choiceConfirm ||
		ch.Chooser != st.me || ch.AcceptCounters <= 0 || ch.DeclineTokens <= 0 {
		return 0, "", false
	}
	host := st.bf[ch.Source]
	if host == nil || host.Controller != st.me || !isCreature(host) {
		return 0, "", false
	}
	sp, src := st.fabricateEachPayoff()
	if sp == nil {
		return 0, "", false
	}
	servo := declaredTokenBody(1, 1, "")
	servo.Controller = st.me
	keep := st.tokenBodyValue(p.cfg, servo)
	each := max(keep, p.sacrificePayoffGain(st, sp, src, servo))
	tokens := each * float64(ch.DeclineTokens)

	grown := *host
	n := ch.AcceptCounters * st.counterMultiplier()
	grown.Power += n
	grown.Toughness += n
	counters := st.w.CreatureValue(&grown) - st.w.CreatureValue(host)

	why := fmt.Sprintf("fabricate: the counters %.2f, the tokens for %s %.2f", counters, src.Name, tokens)
	if yes == (counters >= tokens) {
		return 1, why, true
	}
	return 0.25, why, true
}
