package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// face_purpose.go is Config.FaceCastReadsPurpose (#8034): a cast of a
// card's other face is priced by what that face declares.
//
// castFaceOf builds the face being cast and drops the card's purpose,
// rows and abilities, which are the front face's. Nothing took their
// place, so every second face was priced at the flat cast rate. In
// judged-506f1cd3-1633-s3 (judged68) the bot was on 2 life, heads-up
// against Hideous Taskmaster 7/2 and Eldrazi Displacer 3/3, neither
// flying. Earth for X=3 from its graveyard was priced +3.00 "cast spell",
// it cast Genesis Hydra for X=3 (+3.70) instead, and it died to the board
// Earth wipes. The view now stamps each castable face's own purpose
// (CardFaceView.Purpose: Earth's `Sweep{creatures, damage, X}`), and the
// face cast reads it.
//
// Off (the baseline and the arena's `heuristic-without:FaceCastReadsPurpose`)
// a face cast carries no purpose, as before.

// withFacePurpose is face, the card c as its face i, with that face's own
// declared purpose where castFaceOf left it none.
func (st *state) withFacePurpose(c, face *protocol.CardView, i int) *protocol.CardView {
	if !st.faceCastPurpose || c == nil || face == nil || face == c || face.Purpose != nil || i <= 0 || i >= len(c.Faces) || c.Faces[i].Purpose == nil {
		return face
	}
	out := *face
	out.Purpose = c.Faces[i].Purpose
	return &out
}
