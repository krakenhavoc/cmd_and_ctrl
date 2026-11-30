package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b863_helpers.go — shared bodies for The Dark cards of S82 set OLD,
// batch 863 (#5638).

// S82OldB863MartyrsCryDraws is "for each creature exiled this way, its
// controller draws a card": the tail is handed the pre-move copies of the
// cards that reached exile, each read as it last stood on the battlefield, and
// every controller draws one card per creature of theirs, in the order they
// first appear. An on-disk key: never renamed, never reused.
var S82OldB863MartyrsCryDraws = MassTail("mass/s82-old-b863-martyrs-cry-draws", func(ctx *Context, swept []game.Card, _ int) error {
	var order []uuid.UUID
	counts := map[uuid.UUID]int{}
	for _, c := range swept {
		if counts[c.Controller] == 0 {
			order = append(order, c.Controller)
		}
		counts[c.Controller]++
	}
	for _, p := range order {
		if err := (DrawCards{Player: p, N: counts[p]}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// S82OldB863RevealHandDiscardAllNonland is Amnesia's body: `victim` reveals
// their hand, then discards every nonland card in it at once (CR 701.9a),
// whether or not they would choose to. Lands are kept. An empty hand, or one of
// only lands, discards nothing.
func S82OldB863RevealHandDiscardAllNonland(ctx *Context, victim uuid.UUID) error {
	p := ctx.Game.PlayerByIDForEffect(victim)
	if p == nil || p.Hand == nil {
		return nil
	}
	ctx.Game.RevealHandForEffect(victim)
	var cards []uuid.UUID
	for _, c := range p.Hand.Cards {
		if !c.IsLand() {
			cards = append(cards, c.InstanceID)
		}
	}
	if len(cards) == 0 {
		return nil
	}
	return ctx.Game.DiscardCardsKeyedForEffect(victim, cards, ctx.Source(), game.KeyedTail{})
}

// S82OldB863DamageYouAndYourCreatures is "it deals N damage to you and each
// creature you control" from the source of the ability (Sorrow's Path): "you"
// is the ability's controller, and the damage is dealt to them and to each
// creature they control at once, the source's own included.
func S82OldB863DamageYouAndYourCreatures(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		you := item.Controller
		var targets []uuid.UUID
		if p := g.PlayerByIDForEffect(you); p != nil && !p.Eliminated {
			targets = append(targets, you)
		}
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == you && c.IsCreature() {
				targets = append(targets, c.InstanceID)
			}
		}
		if len(targets) == 0 {
			return nil
		}
		return g.DealDamageEachKeyedForEffect(ctx.Source(), targets, n, game.KeyedTail{})
	}
}
