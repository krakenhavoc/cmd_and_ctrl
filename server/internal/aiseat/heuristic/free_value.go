package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_value.go is #6764's Config.PriceFreeChoiceValue: three prompts the
// round-10 judged study found answered against the bot's own interest.
//
//   - "You may put two +1/+1 counters on a creature you control" (Agitator
//     Ant, an own_permanents pick of zero or one): every answer scored 0,
//     so the enumerator's "choose nothing" won. Counters on the bot's own
//     creature are priced as engine_yield.go prices a +1/+1 counter, a
//     point of power and of toughness each.
//   - Explore's "put <card> into your graveyard?" (a confirm): every
//     confirm takes its accept branch, so a nonland card the bot wants to
//     draw was binned. It is priced as a scry of that card: the graveyard
//     is ScryKeep less the card as the next draw (scry_value.go), the top
//     nothing.
//   - Brainstorm's put-back order (put_in_library, placement top): the
//     card left on top was priced by cardValue, which reads a land by the
//     untapped mana, so a tenth land went on top over Ponder. It is priced
//     by drawValue, as a scry's top card is.

// counterGiftReason matches an own_permanents prompt that puts counters
// on the creature it names.
var counterGiftReason = regexp.MustCompile(`put (one|two|three|four|five|a|an|\d+) \+1/\+1 counters? on a creature you control`)

var smallNumbers = map[string]int{"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5}

// counterGiftValue prices an own_permanents answer that puts n +1/+1
// counters on each creature it names. ok is false for any other prompt.
func (p *Policy) counterGiftValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceFreeChoiceValue || ch == nil {
		return 0, false
	}
	m := counterGiftReason.FindStringSubmatch(strings.ToLower(ch.Reason))
	if m == nil {
		return 0, false
	}
	n, ok := smallNumbers[m[1]]
	if !ok {
		n = 0
		for _, r := range m[1] {
			n = n*10 + int(r-'0')
		}
	}
	var v float64
	for _, id := range named {
		c := st.bf[id]
		if c == nil || c.Controller != st.me || !isCreature(c) {
			continue
		}
		v += float64(n) * (st.w.Power + st.w.Toughness) * float64(st.counterMultiplier())
		v -= p.counterGiftShortfall(st, ch, c, n)
	}
	return v, true
}

// exploreReason is the engine's explore confirm (game/explore.go).
const exploreReasonPrefix = "Explore — put "

// exploreBinValue prices explore's confirm: the accept bins the revealed
// card, priced as a scry to the bottom of it; the decline keeps it on top
// at nothing. ok is false for any other confirm, or when the revealed card
// is not in the view's reveals.
func (p *Policy) exploreBinValue(st *state, ch *protocol.PendingChoiceView, accept bool) (float64, bool) {
	if !p.cfg.PriceFreeChoiceValue || ch == nil || !strings.HasPrefix(ch.Reason, exploreReasonPrefix) {
		return 0, false
	}
	name := strings.TrimSuffix(strings.TrimPrefix(ch.Reason, exploreReasonPrefix), " into your graveyard?")
	c := st.revealedCard(name)
	if c == nil {
		return 0, false
	}
	if !accept {
		return 0, true
	}
	// #7331: a creature a free return brings back is not lost
	// (binned_returns.go).
	// #9420: an {X} creature at the X the bot could pay (x_by_mana.go).
	return p.cfg.ScryKeep - st.drawValue(p.cfg, st.revealedX(p.cfg, c)) + p.binnedReturnValue(st, "", []*protocol.CardView{c}), true
}

// revealedCard is the latest reveal with this name, as a CardView the
// pricing can read.
func (st *state) revealedCard(name string) *protocol.CardView {
	if st.view == nil || name == "" {
		return nil
	}
	for i := len(st.view.Reveals) - 1; i >= 0; i-- {
		r := &st.view.Reveals[i]
		for j := range r.Cards {
			rc := &r.Cards[j]
			if rc.Name != name {
				continue
			}
			c := &protocol.CardView{Name: rc.Name, ManaCost: rc.ManaCost, TypeLine: rc.TypeLine, Owner: st.me, Controller: st.me}
			if isCreature(c) {
				// A reveal shows no power or toughness: a body of its
				// mana value each, the curve's usual rate.
				mv := manaValue(c.ManaCost, 0)
				c.Power, c.Toughness = mv, mv
			}
			return c
		}
	}
	return nil
}
