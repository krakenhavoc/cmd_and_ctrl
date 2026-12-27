package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// return_by_experience.go — Meren of Clan Nel Toth's end step (#8581).

// ReturnChosenCardByExperience is "if that card's mana value is less
// than or equal to the number of experience counters you have, return it
// to the battlefield. Otherwise, put it into your hand": the item's
// chosen card in a graveyard goes to the battlefield when its mana value
// is within its controller's experience counters as the item resolves,
// and to hand otherwise.
//
// Its footprint is game.FootprintReturnTargetByExperience.
type ReturnChosenCardByExperience struct{}

func (ReturnChosenCardByExperience) Apply(ctx *Context) error {
	g, item := ctx.Game, ctx.Item
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		c, ok := g.LookupCardForEffect(t.ID)
		if !ok {
			return nil
		}
		dest := game.ZoneHand
		if c.ManaValue() <= ExperienceCounters(g, item.Controller) {
			dest = game.ZoneBattlefield
		}
		return ReturnFromGraveyard{Target: t.ID, Dest: dest}.Apply(ctx)
	}
	return nil
}

func (ReturnChosenCardByExperience) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnTargetByExperience}, true
}
