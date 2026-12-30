package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ramp_rock_hold.go is Config.RampRockBeforeHold (#8009): rockBeforeHold
// (hold_keeps_colours.go, #7061) casts a mana rock before a hold's pass
// when the rock's own mana keeps the held card payable, but only an idle
// rock (rocknow.go's isIdleRock), one with no ramp premium. A rock the
// bot needs, with its mana deficit open, was the one left in hand.
//
// bot77's seed 7700401: wubrg-dragons is stuck on two lands in rounds 2
// to 4 with Fellwar Stone in hand and Swords to Plowshares held. holdUp
// keeps one mana for the Swords "over cast mana source (+0.80)", as if
// the rock tapped the bot out. Fellwar Stone costs two and taps at once
// for the white an opponent's Plains could make, so the Swords stays
// payable. The Swords was never cast in those turns, and the rock stayed
// in hand while the seat missed its land drops.
//
// With the switch on, a hold's pass (heldPass) also casts first a rock
// with a ramp premium, under the same checks: its own mana leaves the
// hold's reserve (rockLeaves) and keeps every held card's colours
// payable (rockKeepsHoldColours).

// holdRock reports whether m is a rock rockBeforeHold may cast before
// the hold: an idle rock, or with the switch on and the pass a hold's,
// a rock with a ramp premium.
func (p *Policy) holdRock(st *state, m legal.Move, anyHold bool) bool {
	if p.isIdleRock(st, m) {
		return true
	}
	if !p.cfg.RampRockBeforeHold || !anyHold || m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	c := st.castSource(cp.InstanceID)
	if c == nil || isLand(c) || !isPermanentSpell(c) || p.castMana(c, cp) <= 0 || p.idleRockDies(st, c, cp) {
		return false
	}
	return p.rampPremiumCast(st, c, cp) > 0 && p.leftoverEligible(st, m)
}

// rockWithOpponentColours is rock card c as rockKeepsHoldColours reads
// it: with the switch on, a row that makes "one mana of any color an
// opponent's land could produce" (Fellwar Stone, CR 106.7) makes the
// colours the living opponents' lands make. The engine computes that row's
// colours only on the battlefield, so a rock in hand carries none, and
// the colour model read Fellwar Stone's mana as colourless: its white
// could not pay the held Swords. landDropColours (land_text.go) reads
// Exotic Orchard in hand the same way.
func (p *Policy) rockWithOpponentColours(st *state, c *protocol.CardView) *protocol.CardView {
	if !p.cfg.RampRockBeforeHold || c == nil {
		return c
	}
	var rows []int
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if ab.TapCost && !ab.AddsNoMana && ab.ProducesNow == "" && len(ab.ColorOptions) == 0 && opponentLandColoursRow(ab) {
			rows = append(rows, i)
		}
	}
	if len(rows) == 0 {
		return c
	}
	have := map[string]bool{}
	for _, o := range st.bfCards() {
		if o.Controller == st.me || o.Controller == "" || !isLand(o) || !st.liveOpponent(o.Controller) {
			continue
		}
		for k := range producedColors(o) {
			have[k] = true
		}
	}
	var cols []string
	for _, k := range []string{"W", "U", "B", "R", "G"} {
		if have[k] {
			cols = append(cols, k)
		}
	}
	if len(cols) == 0 {
		return c
	}
	out := *c
	out.ManaAbilities = append([]protocol.ManaAbilityView(nil), c.ManaAbilities...)
	for _, i := range rows {
		out.ManaAbilities[i].ColorOptions = [][]string{cols}
	}
	return &out
}
