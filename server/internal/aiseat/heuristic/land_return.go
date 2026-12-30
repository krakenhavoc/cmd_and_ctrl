package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_return.go is Config.LandReturnPayoffs (#7150): what Aftermath
// Analyst's "Sacrifice this creature: Return all land cards from your
// graveyard to the battlefield tapped" pays besides the lands.
//
// graveyard_lands.go (#6809) counts the lands and charges the whole
// source. In judged-a633f804-1159-s3 that was -0.14 for a Forest and two
// Swamps, with Titania, Nature's Force and Pitiless Plunderer out: the
// bot played Tainted Wood and never returned them. With the switch:
//
//   - the lands are known, so a landfall row that pays only for a land
//     subtype (Titania's Forest) pays in full for each land that has it,
//     and nothing for the others. landfallValue spreads it over the share
//     of the bot's lands that have it;
//   - the source is a creature the bot sacrifices, so its other
//     permanents' death payoffs pay for it, as sacrificeCost counts them;
//   - the source is charged without its triggered and activated rows: the
//     activated one is what the bot is using, and an enters trigger has
//     been had (sacrifice_dies.go reads a dying creature the same way);
//   - the return goes before the turn's land drop. A land played from the
//     graveyard is one fewer to return, and a land from the hand is still
//     there to play afterwards.

// landReturnPayoffs is what the switch adds to the price of row, a return
// of the bot's own graveyard lands from src. Zero for any other row.
func (p *Policy) landReturnPayoffs(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) float64 {
	if !p.cfg.LandReturnPayoffs || src == nil || st.seat == nil {
		return 0
	}
	if n, ok := p.graveyardLands(st, row); !ok || n == 0 {
		return 0
	}
	v := 0.0
	average := st.subtypeLandfallShare(p.cfg)
	for i := range st.seat.Graveyard.Cards {
		if c := &st.seat.Graveyard.Cards[i]; isLand(c) {
			v += st.searchSubtypePayoff(p.cfg, c) - average
		}
	}
	if !row.SacrificeSelf || !isCreature(src) {
		return v
	}
	v += p.cfg.DeathPayoff * float64(st.deathPayoffRows([]string{src.InstanceID}))
	used := *src
	used.AbilityRows = nil
	for i := range src.AbilityRows {
		if src.AbilityRows[i].Kind == "static" {
			used.AbilityRows = append(used.AbilityRows, src.AbilityRows[i])
		}
	}
	return v + p.selfSacrificeCost(st, src) - min(p.selfSacrificeCost(st, src), p.selfSacrificeCost(st, &used))
}

// subtypeLandfallShare is the part of landfallPayoff that comes from the
// rows that pay only for a land subtype, each at the share of the bot's
// lands that have it.
func (st *state) subtypeLandfallShare(cfg Config) float64 {
	if !cfg.PriceLandfallPayoffs || !cfg.LandfallPayoffKinds {
		return 0
	}
	var v float64
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LandfallPayoff != nil && r.Purpose.LandfallPayoff.LandSubtype != "" {
				v += st.landfallRowValue(cfg, r.Purpose.LandfallPayoff)
			}
		}
	}
	return v * float64(st.landfallTriggers(cfg))
}

// landReturnFirst makes a graveyard land return before the land drop d
// plays, when the return is the best other move on offer and the mana
// left after it, the land's among it, still pays for the best cast.
func (p *Policy) landReturnFirst(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandReturnPayoffs || !st.sorcerySpeed || !st.myTurn || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindLand || len(st.generalVals) != len(moves) {
		return d, false
	}
	land := st.castSource(decode[castParams](moves[d.Index].Params).InstanceID)
	if land == nil {
		return d, false
	}
	best, cast := -1, -1
	for i := range moves {
		v := st.generalVals[i]
		if v <= p.cfg.PassThreshold || moves[i].Kind == legal.KindLand {
			continue
		}
		if best < 0 || v > st.generalVals[best] {
			best = i
		}
		if moves[i].Kind == legal.KindCast && (cast < 0 || v > st.generalVals[cast]) {
			cast = i
		}
	}
	if best < 0 || moves[best].Kind != legal.KindActivate {
		return d, false
	}
	cp := decode[activateParams](moves[best].Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return d, false
	}
	if _, ok := p.graveyardLands(st, rowAt(src, cp.AbilityIndex)); !ok {
		return d, false
	}
	left := st.myMana - st.moveManaCost(moves[best])
	if p.landEntersUntapped(st, land) {
		left++
	}
	if cast >= 0 && left < st.moveManaCost(moves[cast]) {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("graveyard lands back before the land drop (+%.2f)", st.generalVals[best])}, true
}
