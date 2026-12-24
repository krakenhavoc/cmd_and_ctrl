package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// face_down_flip.go is #7585's Config.FaceDownKeepsFlip: a morph,
// megamorph or disguise cast is worth a little more than the same card
// cast face up while its "when this is turned face up" trigger has
// something of an opponent's to hit.
//
// The two casts priced alike, because the price is the card's, so the
// cheaper one, listed first, won. With three lands open and nothing else
// to spend them on, the bot cast Ainok Survivalist face up for {1}{G}
// (judged-3ded498a-440-s2, seed 7720304, round 3), with Mind Stone and
// Wizard Class there for its megamorph trigger to destroy. A creature
// already face up never triggers it (CR 708.8).
//
// The premium only has to beat the face-up cast of the same card and
// close calls. The turn plan still weighs the face-down cast's {3}
// against everything else that mana buys, and a face-down cast the mana
// can't pay for isn't on offer at all.
//
// The server lists the trigger's targets (TurnedUpTargets) but not what
// the trigger does to them. A list naming one of the bot's own permanents
// may be a pump's ("target creature gets +3/+3"), so it earns nothing.
// That leaves out Skinthinner while the bot has a nonblack creature.

// faceDownFlipPremium is what keeping the trigger is worth.
const faceDownFlipPremium = 0.3

// faceDownFlipValue is the premium for casting card face down by cp, and
// the reason's suffix.
func (p *Policy) faceDownFlipValue(st *state, card *protocol.CardView, cp castParams) (float64, string) {
	if !p.cfg.FaceDownKeepsFlip || card == nil || cp.AlternativeCost == "" {
		return 0, ""
	}
	for i := range card.AlternativeCosts {
		ac := &card.AlternativeCosts[i]
		if ac.Key != cp.AlternativeCost || len(ac.TurnedUpTargets) == 0 {
			continue
		}
		for _, id := range ac.TurnedUpTargets {
			if c := st.bf[id]; c == nil || c.Controller == st.me {
				return 0, ""
			}
		}
		return faceDownFlipPremium, " (keeps its turned-face-up trigger)"
	}
	return 0, ""
}
