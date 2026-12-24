package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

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

// faceDownValue is what the face-down 2/2s of ps are worth to the bot
// under PriceFaceDownBodies: tokenBodyValue each, and nothing for one
// the bot's own entering damage kills as it enters (#7183).
func (p *Policy) faceDownValue(st *state, ps purposeSet) float64 {
	if !p.cfg.PriceFaceDownBodies || ps.faceDown <= 0 {
		return 0
	}
	body := faceDownBody()
	if st.doomedTokenBody(p.cfg, body) {
		return 0
	}
	return float64(ps.faceDown) * st.tokenBodyValue(p.cfg, body)
}

// faceDownBody is a manifested card as it enters: a 2/2 creature with no
// text, summoning sick.
func faceDownBody() *protocol.CardView {
	return &protocol.CardView{Power: 2, Toughness: 2, FaceDown: true, SummoningSick: true,
		TypeLine: "Creature"}
}
