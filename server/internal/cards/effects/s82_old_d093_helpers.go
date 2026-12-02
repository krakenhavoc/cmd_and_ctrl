package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD093UpkeepMayPayToUntap is "At the beginning of your upkeep, you may pay
// {1}. If you do, untap this creature" (Brass Gnat): Brass Man's body under
// its own on-disk key.
func OldD093UpkeepMayPayToUntap(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return MayPay{
			Chooser:  item.Controller,
			Cost:     "{1}",
			Question: name + " — pay {1} to untap it?",
			Then:     oldD093UpkeepUntapPaid,
		}.Apply(NewContext(g, item))
	}
}

// oldD093UpkeepUntapPaid is the paid half, keyed. An on-disk key: never
// renamed, never reused.
var oldD093UpkeepUntapPaid = PayUnlessBranches("pay-unless/old-d093-upkeep-untap-this",
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		if !OnBattlefield(ctx.Game, ctx.Item.SourceCardID) {
			return nil
		}
		return UntapTarget{Target: ctx.Item.SourceCardID}.Apply(ctx)
	}, nil)

// OldD093CandlesOfLeng is Candles of Leng's effect: reveal the top card of
// your library; if it has the same name as a card in your graveyard, put it
// into your graveyard, otherwise draw a card.
func OldD093CandlesOfLeng(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	player := ctx.Controller()
	revealed := g.RevealTopOfLibraryForEffect(player, ctx.Source(), 1, "Candles of Leng — reveal the top card")
	if len(revealed) == 0 {
		// An empty library reveals nothing and draws (CR 121.4).
		return g.DrawNForEffect(player, 1)
	}
	top, ok := g.LookupCardForEffect(revealed[0])
	if !ok {
		return nil
	}
	if oldD093NameInGraveyard(g, player, top.Name) {
		return g.PutFromLibraryIntoGraveyardForEffect(player, top.InstanceID)
	}
	return g.DrawNForEffect(player, 1)
}

// oldD093NameInGraveyard reports whether `player`'s graveyard holds a card
// with this name.
func oldD093NameInGraveyard(g *game.Game, player uuid.UUID, name string) bool {
	for _, p := range g.Seats {
		if p == nil || p.ID != player || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.Name == name {
				return true
			}
		}
	}
	return false
}
