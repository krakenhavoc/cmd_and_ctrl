package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_face_up.go is #6764's Config.PriceFreeFaceUp: "you may turn a
// permanent you control face up", for free.
//
// Zimone, Mystery Unraveler's second landfall, Bustle and Ugin's Mastery
// ask which of the bot's own face-down permanents to turn face up, none or
// one, at no cost (an own_permanents pick for the first two, a
// choose_cards pick over the battlefield for the third). Every answer
// scored the same ("unrecognised choice", or choose_cards' flat 0.5), so
// the enumerator's "choose nothing" won: the round-13 study counted
// Zimone choosing nothing 8 of 8 times in 7 games, in the dsc-jump-scare
// deck built around turning manifested creatures up.
//
// Turned up for free, a face-down creature is what the turn-face-up
// special action (valueOfTurnFaceUp) would have bought without its mana:
// SpecialActionValue, plus the mana spared at SpellPerMana per mana of its
// face (the cost CR 701.40b or its morph would ask), plus what its face
// declares it does as it turns up (Unstable Hulk's skipped turn counts
// against it). Choosing nothing is 0, so the bot turns the best one up
// and declines only a face that costs it more than it gives.
//
// The prompt carries no purpose; its wire text is the signal, as for
// manifest dread (manifestDreadReason). The engine-backed test in
// aiseat fails if the wording drifts.

// faceUpGiftReason matches the question every free turn-face-up prompt
// in the catalog asks.
func faceUpGiftReason(reason string) bool {
	r := strings.ToLower(reason)
	return strings.Contains(r, "you may turn a ") && strings.HasSuffix(r, " face up")
}

// faceUpGiftValue prices an answer to a free turn-face-up prompt by the
// permanents it names. ok is false for any other prompt and with the
// switch off.
func (p *Policy) faceUpGiftValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceFreeFaceUp || ch == nil || !faceUpGiftReason(ch.Reason) {
		return 0, false
	}
	var v float64
	for _, id := range named {
		c := st.bf[id]
		if c == nil || c.Controller != st.me {
			continue
		}
		v += p.faceUpWorth(st, c)
	}
	return v, true
}

// faceUpWorth is what turning the bot's face-down c up for free is worth.
//
// #10386 (Config.FaceUpDeathIsLoss): a free flip into a 0/0 loses the
// creature, the same price valueOfTurnFaceUp gives the paid flip, so
// "choose nothing" wins. In seed 23502000 the bot turned a face-down
// Steelbane Hydra (Yedora's Forest land) up through Zimone 26 times in
// one turn: each flip died to CR 704.5f, Yedora returned it face down,
// and the land's landfall asked again.
func (p *Policy) faceUpWorth(st *state, c *protocol.CardView) float64 {
	if p.faceUpDies(c, false) {
		return -p.cfg.SpecialActionValue - st.w.CreatureValue(c)
	}
	up, _ := p.turnedFaceUpValue(st, c)
	return p.cfg.SpecialActionValue + p.cfg.SpellPerMana*float64(manaValue(c.ManaCost, 0)) + up
}
