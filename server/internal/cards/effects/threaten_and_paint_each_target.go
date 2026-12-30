package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// ThreatenAndPaintEachTarget is Msc13ThreatenAndPaint for each of the
// item's card targets still legal as it resolves (CR 608.2b): "gain control
// of target creature until end of turn. Untap that creature. It gains haste
// until end of turn and becomes a <Subtype> in addition to its other types"
// (Coercive Recruiter, Loki's Scepter, Worf, #8680). Subtype is the printed
// word, read through text-changing effects as it resolves.
//
// Its footprint is ThreatenEachTarget's three steps: the control change,
// the untap, and a layer record on the target (haste and the subtype).
type ThreatenAndPaintEachTarget struct {
	Name    string
	Subtype string
}

func (s ThreatenAndPaintEachTarget) Apply(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := Msc13ThreatenAndPaint(ctx, t.ID, s.Name, ctx.TextSubtype(s.Subtype)); err != nil {
			return err
		}
	}
	return nil
}

func (s ThreatenAndPaintEachTarget) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintGainControlTargets},
		{Kind: game.FootprintUntapTargets},
		{Kind: game.FootprintAlterTargets, PlainKeywords: game.PlainDamageKeywords([]string{"haste"})},
	}, s.Name != "" && s.Subtype != ""
}
