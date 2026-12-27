package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// firing_face_down.go is #8965's Config.PriceFiringFaceDownBodies.
//
// Purpose.FaceDown (#7916) was read only for an activation
// (face_down_body.go, through purposeSet), and Purpose.Manifests only on
// a `you_cast` row (cast_engines.go). A `your_upkeep` or `your_end_step`
// row that puts a face-down 2/2 down each turn yielded nothing over the
// engine window: Veiled Ascension ("At the beginning of your upkeep, you
// may cloak the top card of your library") was a flat +2.50 enchantment
// in judged72, offered 32 times and never cast.
//
// Each declared face-down body is now priced as face_down_body.go prices
// an activation's: faceDownBody()'s tokenBodyValue, and nothing for one
// the bot's own entering damage kills (#7183). The caller multiplies it
// over the window, as end_step_tokens.go does for creature tokens.

// firingFaceDownValue is what one firing of pp's face-down bodies is
// worth to the bot. Zero when the Config does not price it.
func (st *state) firingFaceDownValue(cfg Config, pp *protocol.PurposeView) float64 {
	if !cfg.PriceFiringFaceDownBodies || pp.FaceDown <= 0 {
		return 0
	}
	body := faceDownBody()
	if st.doomedTokenBody(cfg, body) {
		return 0
	}
	return float64(pp.FaceDown) * st.tokenBodyValue(cfg, body)
}
