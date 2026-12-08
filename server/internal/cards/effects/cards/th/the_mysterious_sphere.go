package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Mysterious Sphere — {5} Legendary Artifact (Unknown Event, S82 GAP10,
// #6479):
//
//	"Advertising — {T}: Exile the top card of your library. You gain 1 life.
//	 Show — At the beginning of combat on your turn, if there are three or
//	 more cards exiled with The Mysterious Sphere, you may put them into
//	 your graveyard. If you do, create copies of each nonland card among
//	 them. You may cast the copies without paying their mana costs. If you
//	 cast a creature spell this way, it gains haste and 'Sacrifice this
//	 creature at the beginning of your end step.'"
//
// Advertising and Show are ability words (CR 207.2c): no rules meaning.
//
// Advertising exiles the top card of its controller's library linked to
// this object (CR 607.2a, ExileLinkedKeyedForEffect), then gains 1 life.
//
// Show is an intervening-if trigger (CR 603.4): it triggers only with three
// or more cards exiled with this object, and checks again as it resolves.
// Its "you may" is the trigger's (CR 603.5). "Them" is every card exiled
// with this object; they go to their owner's graveyard as one move, and
// the copies are made only of the nonland cards that really reached it
// ("if you do"). Each copy is made in the graveyard and offered for a free
// cast during the resolution (CR 707.12, CR 608.2g; CopyAndCast); a copy
// not cast ceases to exist (CR 704.5e). A copy cast as a creature spell
// gains haste and the bundle "At the beginning of your end step, sacrifice
// this creature." on the stack, which the permanent it becomes keeps
// (CR 400.7a; spell_keywords.go, spell_grants.go). A copy of a permanent
// spell becomes a token (CR 707.10f).
//
// No simplification.
func init() {
	const name = "The Mysterious Sphere"
	effects.Register(effects.Spec{
		OracleID:     "a59bcd65-6b89-4232-b0f8-38c518111891",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: theMysteriousSphereEndStepSacrificeGrant,
			Triggered: []game.TriggeredAbility{
				effects.AtYourEndStep(name+" — sacrifice this creature", effects.SacrificeThisPermanentAtYourEndStep),
			},
			Text: "Sacrifice this creature at the beginning of your end step.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Advertising — {T}: Exile the top card of your library. You gain 1 life.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect:  theMysteriousSphereAdvertise,
		}},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(theMysteriousSphereThreeOrMore{},
				effects.Optional(effects.On(game.EventStepBegan, effects.AllOf(effects.StepBegan(game.StepBeginCombat, true), theMysteriousSphereThreeOrMoreWhen),
					name+" — Show: you may put the cards exiled with it into your graveyard; copy each nonland card among them and cast the copies for free",
					theMysteriousSphereShow),
					name+" — put the cards exiled with it into your graveyard and cast copies of the nonland ones for free?")),
		},
	})
}

// theMysteriousSphereEndStepSacrificeGrant is the bundle a creature spell
// cast this way gains. An on-disk key: never renamed, never reused.
const theMysteriousSphereEndStepSacrificeGrant = "the-mysterious-sphere/end-step-sacrifice"

// theMysteriousSphereAdvertise exiles the top card of the controller's
// library linked to this object, then gains 1 life.
func theMysteriousSphereAdvertise(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if p := g.PlayerByIDForEffect(ctx.Controller()); p != nil && p.Library != nil && len(p.Library.Cards) > 0 {
		top := p.Library.Cards[len(p.Library.Cards)-1].InstanceID
		if ref, ok := ctx.SourceRef(); ok {
			if err := g.ExileLinkedKeyedForEffect(ref, []uuid.UUID{top}, game.KeyedTail{}); err != nil {
				return err
			}
		}
	}
	return effects.GainLife{Player: ctx.Controller(), Amount: 1}.Apply(ctx)
}

// theMysteriousSphereThreeOrMoreWhen is the trigger-time half of the
// intervening "if": three or more cards exiled with this object.
func theMysteriousSphereThreeOrMoreWhen(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return len(effects.Cmdr2S36CardsExiledWithThis(g, source)) >= 3
}

// theMysteriousSphereThreeOrMore is the same "if", checked as the ability
// resolves, read off the source object (FootprintCondSource).
type theMysteriousSphereThreeOrMore struct{}

func (theMysteriousSphereThreeOrMore) Holds(ctx *effects.Context) bool {
	ref, ok := ctx.SourceRef()
	return ok && len(ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref))) >= 3
}

func (theMysteriousSphereThreeOrMore) Condition() (game.FootprintStep, bool) {
	return effects.CondStep(game.FootprintCondSource, 0), true
}

// theMysteriousSphereShow puts every card exiled with this object into its
// owner's graveyard; the tail copies the nonland ones that arrived.
func theMysteriousSphereShow(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	if len(ids) == 0 {
		return nil
	}
	return g.PutCardsIntoGraveyardKeyedForEffect(ids, ctx.ItemTail(theMysteriousSphereCopies))
}

// theMysteriousSphereCopies is "if you do, create copies of each nonland
// card among them. You may cast the copies without paying their mana
// costs". An on-disk key: never renamed, never reused.
var theMysteriousSphereCopies = effects.CardTail("then/the-mysterious-sphere-copies", func(ctx *effects.Context, o game.TailOutcome) error {
	var nonland []uuid.UUID
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		if c, ok := ctx.Game.LookupCardForEffect(id); ok && !c.IsLand() {
			nonland = append(nonland, id)
		}
	}
	if len(nonland) == 0 {
		return nil
	}
	return effects.CopyAndCast{Cards: nonland, Free: true, FollowUp: theMysteriousSphereCreatureCast}.Apply(ctx)
})

// theMysteriousSphereCreatureCast is "if you cast a creature spell this
// way, it gains haste and 'Sacrifice this creature at the beginning of
// your end step.'", for as long as it is that spell and then the permanent
// it becomes (CR 400.7a). An on-disk key: never renamed, never reused.
var theMysteriousSphereCreatureCast = game.RegisterCastFollowUp("the-mysterious-sphere/creature-gains-haste-and-sacrifice",
	func(g *game.Game, f game.CastFollowUp) error {
		c, ok := g.LookupCardForEffect(f.Spell)
		if !ok || !c.IsCreature() {
			return nil
		}
		const label = "The Mysterious Sphere — it gains haste and \"Sacrifice this creature at the beginning of your end step.\""
		g.GrantKeywordsToSpellForEffect(f.Source, f.Spell, []string{"haste"}, game.IndefiniteDuration(), label)
		g.GrantAbilitiesToPermanentSpellForEffect(f.Source, f.Spell, []string{theMysteriousSphereEndStepSacrificeGrant}, game.IndefiniteDuration(), label)
		return nil
	})
