package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Limited Edition Alpha Auras, S82 OLD batch 895 (#5642): the helpers more than one card of the
// batch reads, or that a card needs registered as an on-disk key.

// S82OldB895EnchantedControllerUpkeepDamage is "At the beginning of the upkeep of enchanted
// <permanent>'s controller, this Aura deals N damage to that player" (Cursed Land, Feedback): the
// upkeep of whoever controls the permanent the Aura is attached to now, the damage dealt by the
// Aura to that player.
func S82OldB895EnchantedControllerUpkeepDamage(name string, n int) game.TriggeredAbility {
	return On(game.EventBeginUpkeep, UpkeepOfEnchantedCreaturesController,
		name+" — "+damageWords(n)+" to that player",
		func(g *game.Game, item *game.StackItem) error {
			return DealDamage{Source: item.SourceCardID, Target: item.Trigger.Event.Actor, Amount: n}.Apply(NewContext(g, item))
		})
}

func damageWords(n int) string {
	if n == 1 {
		return "1 damage"
	}
	return string(rune('0'+n)) + " damage"
}

// S82OldB895AnimateArtifact is Animate Artifact's one layer 4 static: "As long as enchanted artifact
// isn't a creature, it's an artifact creature with power and toughness each equal to its mana
// value." The test is made against the types the effects with an earlier timestamp left (CR 613.1d,
// 613.7), so an artifact another effect already made a creature is left alone, and the base power
// and toughness are written in the same step, which a later layer 7b effect still overrides.
func S82OldB895AnimateArtifact() game.StaticAbility {
	return game.StaticAbility{
		Label:     "As long as enchanted artifact isn't a creature, it's an artifact creature with power and toughness each equal to its mana value.",
		Layer:     game.Layer4Type,
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
			if EotHasType(c.Types, "Creature") {
				return
			}
			c.Types = append(append([]string(nil), c.Types...), "Creature")
			mv := target.ManaValue()
			c.Power, c.Toughness = mv, mv
			c.PTDefined = true
		},
	}
}

// S82OldB895Kudzu is Kudzu's trigger body: "destroy it. That land's controller may attach this Aura
// to a land of their choice." The land's controller is read before it is destroyed. The choice is
// a keyed tail after the destruction (CR 614 may pause or cancel it), so the lands offered are the
// ones on the battlefield once the destruction is settled: a land that survived it is still a land
// of their choice. Any land, or none, may be picked, and the Aura is attached unless it can't be.
func S82OldB895Kudzu(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	land := item.Trigger.Event.CardID
	c, ok := BattlefieldCardForEffect(g, land)
	if !ok {
		return nil
	}
	ctx := NewContext(g, item)
	return g.DestroyPermanentsKeyedForEffect([]uuid.UUID{land}, WithCarry(ctx.ItemTail(s82OldB895KudzuOffer), c.Controller))
}

// s82OldB895KudzuOffer asks the destroyed land's controller where the Aura goes. An on-disk key:
// never renamed, never reused.
var s82OldB895KudzuOffer = CardTail("then/s82-old-b895-kudzu-offer", func(ctx *Context, o game.TailOutcome) error {
	owner := TailCarry0(o)
	g := ctx.Game
	if owner == uuid.Nil || !OnBattlefield(g, ctx.Source()) {
		return nil
	}
	var lands []uuid.UUID
	for _, b := range g.BattlefieldCardsForEffect() {
		if b.IsLand() {
			lands = append(lands, b.InstanceID)
		}
	}
	if len(lands) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  owner,
		Source:   ctx.Source(),
		Question: "Kudzu — attach it to a land of your choice?",
		Cards:    lands,
		Min:      0,
		Max:      1,
		ThenKey:  s82OldB895KudzuChosen,
		LiveZone: game.ZoneBattlefield,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})

var s82OldB895KudzuChosen = AskedPick("choose-cards/s82-old-b895-kudzu-attach", func(ctx *Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 || !OnBattlefield(ctx.Game, r.Source) {
		return nil
	}
	if !ctx.Game.AttachLegalForEffect(r.Source, r.Picked[0]) {
		return nil
	}
	return ctx.Game.AttachForEffect(r.Source, game.TargetRef{Kind: game.TargetCard, ID: r.Picked[0]})
})
