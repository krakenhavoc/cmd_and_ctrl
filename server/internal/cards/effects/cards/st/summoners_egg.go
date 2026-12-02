package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Summoner's Egg — Artifact Creature — Egg {4}, 0/4 (Fifth Dawn, #5604):
//
//	"Imprint — When this creature enters, you may exile a card from your
//	 hand face down.
//	 When this creature dies, turn the exiled card face up. If it's a
//	 creature card, put it onto the battlefield under your control."
//
// The imprint is a choice of up to one card from the hand, exiled face down
// (CR 406.3a, nobody may look) and linked to the Egg as the object that
// exiled it (CR 607.2a). The death trigger reads the cards linked to that
// object as last known (CR 603.10a), turns each face up, and puts a creature
// card onto the battlefield under the Egg's controller's control.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2209ebd4-1131-4b8e-b0f5-aa9506dc0057",
		Name:         "Summoner's Egg",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Summoner's Egg — you may exile a card from your hand face down", summonersEggImprint),
			effects.WhenThisDies("Summoner's Egg — turn the exiled card face up; if it's a creature card, put it onto the battlefield under your control", summonersEggDies),
		},
	})
}

func summonersEggImprint(g *game.Game, item *game.StackItem) error {
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Hand == nil || p.Hand.Size() == 0 {
		return nil
	}
	var hand []uuid.UUID
	for _, c := range p.Hand.Cards {
		hand = append(hand, c.InstanceID)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Summoner's Egg — you may exile a card from your hand face down",
		Cards:    hand,
		Min:      0,
		Max:      1,
		LiveZone: game.ZoneHand,
		ThenKey:  summonersEggExiled,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// summonersEggExiled exiles the chosen card face down, linked to the Egg. An
// on-disk key; never renamed, never reused.
var summonersEggExiled = effects.AskedPick("choose-cards/summoners-egg-imprint", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 || effects.SourceIsNewObject(ctx.Game, ctx.Item) {
		return nil
	}
	_, err := ctx.Game.ExileFaceDownLinkedForEffect(ctx.Source(), r.Chooser, r.Picked[0])
	return err
})

func summonersEggDies(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	for _, id := range ids {
		if !g.TurnExiledFaceUpForEffect(item.SourceCardID, id, "Summoner's Egg") {
			continue
		}
		c, found := g.LookupCardForEffect(id)
		if !found || !c.IsCreature() {
			continue
		}
		if err := (effects.ReturnFromExile{Target: id, Controller: item.Controller}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
