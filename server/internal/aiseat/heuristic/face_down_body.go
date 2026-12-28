package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_down_body.go — #7916: a row that manifests or cloaks a card under
// its controller declares the face-down 2/2 it puts onto the battlefield
// (Purpose.FaceDown): Mastery of the Unseen's "{3}{W}: Manifest the top
// card of your library." and Scroll of Fate's "{T}: Manifest a card from
// your hand." Before it the row declared only what it answers and kept
// the flat activation price (+0.50), under the pass bar in every window:
// Mastery's manifest was taken in 0 of 67 offers in data72's 32 games.
//
// A face-down 2/2 is not a token, but it is priced as a 2/2 creature
// token's declared body is (tokenBodyValue): a vanilla 2/2, summoning sick, that the same
// removal and sweeps end. What turning it face up would give is the
// turn_face_up action's price, not this one's.

// PriceFaceDownEntries prices what that left: a spell's or an enters
// trigger's face-down 2/2s (declared on the card), an upkeep or end-step
// row's, one firing for each turn of engine_yield.go's window (Veiled
// Ascension's cast was a flat +2.50 in all 32 of its windows in judged72's
// games), and Scroll of Fate's, which are cards of the bot's own hand
// (FaceDownFromHand). Those cost what the bot loses by the card it will
// pick, priced as the pick is (valueKeptInHand), so the row is worth taking
// for a spare land or a dead card and not for the best spell in hand. With
// the switch off all of them are priced as if undeclared.

// readsFaceDown reports whether this Config prices the face-down 2/2s ps
// declares.
func (p *Policy) readsFaceDown(ps purposeSet) bool {
	return p.cfg.PriceFaceDownBodies && ps.faceDown > 0 &&
		(p.cfg.PriceFaceDownEntries || !ps.faceDownFromHand && !ps.faceDownOfCard)
}

// faceDownValue is what the face-down 2/2s of ps are worth to the bot,
// less the cards of its hand it gives up for them. self is the card being
// cast, no longer in the hand it picks from.
func (p *Policy) faceDownValue(st *state, ps purposeSet, self *protocol.CardView) float64 {
	if !p.readsFaceDown(ps) {
		return 0
	}
	if !ps.faceDownFromHand {
		return st.faceDownBodies(p.cfg, ps.faceDown)
	}
	n, loss := st.manifestLoss(p.cfg, ps.faceDown, self)
	return st.faceDownBodies(p.cfg, n) - loss
}

// faceDownBodies is what n face-down 2/2s are worth: tokenBodyValue each,
// and nothing for one the bot's own entering damage kills as it enters
// (#7183).
func (st *state) faceDownBodies(cfg Config, n int) float64 {
	if n <= 0 {
		return 0
	}
	body := faceDownBody()
	if st.doomedTokenBody(cfg, body) {
		return 0
	}
	return float64(n) * st.tokenBodyValue(cfg, body)
}

// manifestLoss is how many of the bot's hand cards a manifest of n takes,
// and what it loses by the ones it will name: each one's keep value less
// manifestedKeep, the least first, as valueKeptInHand picks them.
func (st *state) manifestLoss(cfg Config, n int, self *protocol.CardView) (int, float64) {
	var losses []float64
	hand := st.seatHand()
	for i := range hand {
		if c := &hand[i]; self == nil || c.InstanceID != self.InstanceID {
			losses = append(losses, st.handKeepValue(cfg, c)-st.manifestedKeep(cfg, c))
		}
	}
	slices.Sort(losses)
	n = min(n, len(losses))
	var v float64
	for _, l := range losses[:n] {
		v += l
	}
	return n, v
}

// faceDownFiring is what the face-down 2/2s one firing of a triggered row
// puts down are worth. A row that takes them from the hand is not priced:
// no such row says how often it fires.
func (st *state) faceDownFiring(cfg Config, pp *protocol.PurposeView) float64 {
	if !cfg.PriceFaceDownBodies || !cfg.PriceFaceDownEntries || pp.FaceDownFromHand {
		return 0
	}
	return st.faceDownBodies(cfg, pp.FaceDown)
}

// endStepFaceDownYield is what an end-step row's face-down 2/2s yield over
// the engine window (endStepTokensYield prices a token row alone).
func (st *state) endStepFaceDownYield(cfg Config, pp *protocol.PurposeView) float64 {
	if pp.CreatureTokens > 0 || pp.Targets != nil {
		return 0
	}
	return st.faceDownFiring(cfg, pp) * engineTurns
}

// faceDownBody is a manifested card as it enters: a 2/2 creature with no
// text, summoning sick.
func faceDownBody() *protocol.CardView {
	return &protocol.CardView{Power: 2, Toughness: 2, FaceDown: true, SummoningSick: true,
		TypeLine: "Creature"}
}
