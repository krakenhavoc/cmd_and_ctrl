package game

import "github.com/google/uuid"

// autotap_held_faces.go — tap53 (#8345). A held card is castable as any
// face its layout lets it be cast as (CR 709.3 split halves, CR 715.3
// adventures, CR 712.11 modal DFCs, CR 718.3 prototypes), and the
// held-cards judge used to weigh only its front: Mind Stone's {1} tapped
// the only Island beside a held Fire // Ice, an adventure's blue half or
// a modal DFC's blue back face, where a Mountain pays the same and keeps
// every face castable.

// heldOtherFacesLocked is what each of `c`'s faces other than its front
// costs, for each one it may be cast as from `zone` now or before its
// player's permanents untap (heldCastableLocked), priced as the cast
// would be (priceCastLocked with that face), and whether any of them
// could be cast in the current step (heldNowLocked). A land face is
// played, not cast, and a fused cast (CR 702.102) is both halves at once,
// so neither is weighed. Nil for a single-faced card.
//
// xs is the X symbols each of them prints before X is taken as zero
// (tap119, #10165, heldCard.xs).
//
// Caller must hold g.mu.
func (g *Game) heldOtherFacesLocked(controller uuid.UUID, c *Card, zone ZoneKind) (alts []ParsedCost, xs []int, now bool) {
	faces := c.CastableFaces()
	if len(faces) < 2 {
		return nil, nil, false
	}
	for _, i := range faces {
		if i == 0 {
			continue
		}
		face := *c
		face.SetFace(i)
		if face.IsLand() || !g.heldCastableLocked(controller, &face, zone) {
			continue
		}
		price, err := g.priceCastLocked(controller, *c, CastSpellParams{FromZone: string(zone), Face: i})
		if err != nil {
			continue
		}
		cost := price.Total.unfolded()
		xs = append(xs, cost.XSlots)
		cost.XSlots = 0
		alts = append(alts, cost)
		now = now || g.heldNowLocked(controller, &face, zone)
	}
	return alts, xs, now
}

// heldColorPips is colorPips for a held card over every face it may be
// cast as: each colour at the most pips any one face prints of it. Fire
// // Ice asks for a red source and a blue one, so the demand tie-break
// keeps both, where its front alone asked only for red.
func heldColorPips(h heldCard) [5]int {
	pips := colorPips(h.cost)
	for _, alt := range h.alts {
		for k, n := range colorPips(alt) {
			pips[k] = max(pips[k], n)
		}
	}
	return pips
}

// heldHasFaces reports whether any held card has a face besides the one
// it is weighed at, so a payment beside none spends no solve on faces.
func heldHasFaces(held []heldCard) bool {
	for _, h := range held {
		if len(h.alts) > 0 {
			return true
		}
	}
	return false
}

// facesPayable is heldScore.faces: each face of each held card that has
// more than one, payable on its own from the sources not in `out`.
func (j *heldJudge) facesPayable(out map[uuid.UUID]bool) int {
	n := 0
	for _, h := range j.held {
		if len(h.alts) == 0 {
			continue
		}
		for _, cost := range append([]ParsedCost{h.cost}, h.alts...) {
			face := h
			face.cost, face.alts = cost, nil
			if j.payable(face, out) {
				n++
			}
		}
	}
	return n
}

// boardFaces is facesPayable with nothing tapped: what a plan that keeps
// every face it can keeps.
func (j *heldJudge) boardFaces(sources []tapSource) (int, heldThrift) {
	sc, th := j.judge(nil, sources)
	return sc.faces, th
}
