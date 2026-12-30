package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// DestroyTargetGainItsToughness is "destroy target creature. If a creature
// is destroyed this way, you gain life equal to its toughness" (Noxious
// Gearhulk, #9881): the item's first card target, other than its own
// source, has its toughness read through the layers, is destroyed, and
// only if it then left the battlefield does the item's controller gain
// that much life. An indestructible creature stays and pays nothing.
//
// Its footprint is game.FootprintDestroyTargets, then a
// game.FootprintGainLife whose amount is the target's toughness
// (AmountFromTarget), as if the destroy happens. The row needs a
// declared target clause.
type DestroyTargetGainItsToughness struct{}

func (DestroyTargetGainItsToughness) Apply(ctx *Context) error {
	g, item := ctx.Game, ctx.Item
	if item == nil || len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	target := item.Targets[0].ID
	if target == item.SourceCardID {
		return nil
	}
	victim, ok := g.LookupCardForEffect(target)
	if !ok {
		return nil
	}
	toughness := victim.CurrentToughness()
	if err := (DestroyTarget{Target: target}).Apply(ctx); err != nil {
		return err
	}
	if z := g.FindCardZoneForEffect(target); z != nil && z.Kind == game.ZoneBattlefield {
		return nil // indestructible: not destroyed this way
	}
	return GainLife{Player: item.Controller, Amount: toughness}.Apply(ctx)
}

func (DestroyTargetGainItsToughness) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintDestroyTargets},
		{Kind: game.FootprintGainLife, AmountFromTarget: true},
	}, true
}
