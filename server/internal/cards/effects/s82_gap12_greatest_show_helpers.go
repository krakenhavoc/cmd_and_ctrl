package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap12_greatest_show_helpers.go — S82 GAP12 (#6479): the pieces
// Greatest Show in the Multiverse shares.

// ExileFromOutsideCost is "As an additional cost to cast this spell, exile
// <n> <kind> cards you own [with the same artist and different names] from
// outside the game" (Greatest Show in the Multiverse): the exile-N-cards
// clause read against the caster's own outside-the-game container
// (game.ExileCost with From ZoneOutside), with its set rule as data. The
// caster names the cards on cast_spell's exile_ids; they are exiled while
// the spell is cast (CR 601.2h) and, with LinkToSource, linked to the spell
// object and then to the permanent it becomes (CR 607.2a, 607.2q), which is
// what "the exiled cards" on a permanent reads. `label` is the clause
// without the verb. Charged under every alternative cost and every "without
// paying its mana cost", as every additional cost is.
func ExileFromOutsideCost(n int, label string, match func(game.Card) bool, sameArtist, distinctNames bool) *game.AdditionalCost {
	return &game.AdditionalCost{
		ExileCards: &game.ExileCost{
			N:             n,
			Label:         label,
			From:          game.ZoneOutside,
			Match:         match,
			LinkToSource:  true,
			SameArtist:    sameArtist,
			DistinctNames: distinctNames,
		},
		Label: "Exile " + label,
	}
}

// CastRandomExiledWithThisFree is "choose one of the cards exiled with this
// at random. You may cast it without paying its mana cost." (River Song's
// Diary's upkeep trigger; Greatest Show in the Multiverse's chapters): one
// of the cards linked to the resolving ability's source object (CR 607.2a)
// is drawn from the game's keyed random stream, and its controller may cast
// it for free during the resolution (CR 608.2g). Declining leaves it in
// exile, still linked. Nothing happens when none is left.
func CastRandomExiledWithThisFree(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	pick := g.ChooseAtRandomForEffect(RandomDraw(ctx), ids, 1)
	if len(pick) == 0 {
		return nil
	}
	return g.CastExiledFreeKeepingForEffect(ctx.Controller(), ctx.Source(), pick[0])
}
