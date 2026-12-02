package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Muse Vessel — Artifact {4} (Dissension, S82 OLD gap d072, #5598):
//
//	"{3}, {T}: Target player exiles a card from their hand. Activate only as a
//	 sorcery.
//	 {1}: Choose a card exiled with this artifact. You may play that card this
//	 turn."
//
// The first ability is Fiend of the Shadows's pick by the target player (a
// player chooses their own hand's card, CR 701.13a... the card is exiled face
// up and linked to this object: Card.ExiledWith, CR 607.2a), the link being to
// the Vessel as the object it was (a Vessel that left and came back is a new
// object and owns none of them, CR 400.7). The second is Bane Alley Broker's
// "choose a card exiled with this": the controller picks one, and a cast
// permission for just that card lasts until end of turn, so a land may be played
// as well as a spell (CR 305.1: "play"), with the mana cost paid as usual.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f7dcb605-c48e-4e21-86e2-0d0bd4bd2ec7",
		Name:         "Muse Vessel",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:        "{3}, {T}: Target player exiles a card from their hand. Activate only as a sorcery.",
				Cost:         effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
				SorcerySpeed: true,
				Targets:      effects.TargetPlayer("target player"),
				Effect:       museVesselExile,
			},
			{
				Label:   "{1}: Choose a card exiled with this artifact. You may play that card this turn.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{1}"),
				Effect:  museVesselChoose,
			},
		},
	})
}

func museVesselExile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	victim, ok := effects.FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	p := g.PlayerByIDForEffect(victim)
	if p == nil || p.Hand == nil || p.Hand.Size() == 0 {
		return nil
	}
	cards := make([]uuid.UUID, 0, p.Hand.Size())
	for _, c := range p.Hand.Cards {
		cards = append(cards, c.InstanceID)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    victim,
		FromPlayer: victim,
		Source:     item.SourceCardID,
		Question:   "Muse Vessel — exile a card from your hand",
		Cards:      cards,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneHand,
		ThenKey:    museVesselExiled,
		Carry:      []uuid.UUID{ref.ID},
		CarryNums:  []int{ref.Epoch},
		Asked:      game.NewAskedItem(item),
	})
	return nil
}

// museVesselExiled exiles the picked card, linked to the Vessel. An on-disk
// key: never renamed, never reused.
var museVesselExiled = effects.AskedPick("choose-cards/s82-old-d072-muse-vessel-exile", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 || len(r.Carry) == 0 || len(r.Nums) == 0 {
		return nil
	}
	return ctx.Game.ExileLinkedForEffect(game.ObjectRef{ID: r.Carry[0], Epoch: r.Nums[0]}, r.Picked[0])
})

func museVesselChoose(g *game.Game, item *game.StackItem) error {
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
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Muse Vessel — choose a card exiled with this artifact; you may play it this turn",
		Cards:    ids,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneExile,
		ThenKey:  museVesselChosen,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// museVesselChosen grants the controller the right to play the chosen card
// this turn. An on-disk key: never renamed, never reused.
var museVesselChosen = effects.AskedPick("choose-cards/s82-old-d072-muse-vessel-play", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(r.Picked[0])
	if !ok {
		return nil
	}
	ctx.Game.GrantCastPermissionToCardsForEffect(game.CastPermission{
		Player:     ctx.Controller(),
		Zone:       game.ZoneExile,
		Duration:   ctx.Game.UntilEndOfTurnDuration(),
		Source:     r.Source,
		SourceName: "Muse Vessel",
		Label:      "You may play that card this turn",
	}, []game.Card{c})
	return nil
})
