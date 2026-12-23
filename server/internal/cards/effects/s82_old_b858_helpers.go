package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b858_helpers.go — S82 OLD batch 858 (The Dark, activated abilities, #5638).

// OldB858RevealHandDiscardRandomCreature is Rag Man's "Target opponent reveals
// their hand and discards a creature card at random": the hand is revealed
// (CR 701.20), then one creature card in it is chosen at random (CR 701.9b)
// and discarded. No creature card, nothing discarded; a target that is no
// longer legal is not revealed from (CR 608.2b).
func OldB858RevealHandDiscardRandomCreature(ctx *Context) error {
	var victim uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			victim = t.ID
		}
	}
	p := ctx.Game.PlayerByIDForEffect(victim)
	if p == nil {
		return nil
	}
	ctx.Game.RevealHandForEffect(victim)
	var ids []uuid.UUID
	if p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if c.IsCreature() {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	pick := ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), ids, 1)
	if len(pick) == 0 {
		return nil
	}
	return ctx.Game.DiscardCardsKeyedForEffect(victim, pick, ctx.Source(), game.KeyedTail{})
}

// oldB858DestroyUncounterableBody destroys the permanent its Params name, if it
// is still that object on the battlefield (CR 603.7c); the destruction can't be
// regenerated (War Barge). An on-disk key: never renamed, never reused.
var oldB858DestroyUncounterableBody = game.DelayedBody("destroy/old-b858-war-barge-creature", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	c, ok := g.LookupCardForEffect(p.Object.ID)
	if !ok || c.ObjectEpoch != p.Object.Epoch || !OnBattlefield(g, p.Object.ID) {
		return nil
	}
	return DestroyTarget{Target: p.Object.ID, CantBeRegenerated: true}.Apply(NewContext(g, item))
})

// OldB858WarBarge is War Barge's whole ability: the target creature gains
// islandwalk until end of turn, and a delayed trigger watches this artifact for
// the rest of the turn: when it leaves the battlefield, that creature is
// destroyed and can't be regenerated. The artifact must still be the object that
// activated (CR 400.7); the creature is destroyed only if it is still the same
// object.
func OldB858WarBarge(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	if err := (GrantKeywordUntilEOT{Target: id, Keywords: []string{"islandwalk"}, Label: "War Barge — islandwalk until end of turn"}).Apply(ctx); err != nil {
		return err
	}
	if g.AbilitySourceGoneForEffect(item) {
		return nil
	}
	d := g.PinnedTo(g.UntilEndOfTurnDuration(), item.SourceCardID)
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   ctx.Controller(),
		SourceCardID: ctx.Source(),
		Label:        "War Barge — destroy " + c.PublicName(),
		On:           []game.EventKind{game.EventLTB},
		Condition:    theListedObjectLeftCondition,
		Cards:        []uuid.UUID{item.SourceCardID},
		Duration:     &d,
		Body:         oldB858DestroyUncounterableBody,
		Params:       game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}},
	})
	return nil
}
