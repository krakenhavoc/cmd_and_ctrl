package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oglor, Devoted Assistant — {1}{U} Legendary Creature — Homunculus 1/1
// (Alchemy: Innistrad, S82 GAP10, #6479):
//
//	"At the beginning of your upkeep, look at the top two cards of your
//	 library, then put one of them into your graveyard.
//	 Whenever a creature card is put into your graveyard from your library
//	 or hand, it perpetually gains 'When this card leaves your graveyard,
//	 create a tapped 2/2 black Zombie creature token.'"
//
// The upkeep look is Soulcipher Board's: with two cards its controller
// picks the one that goes to the graveyard, and the other stays on top.
//
// The second trigger watches a creature card its controller owns arriving
// in their graveyard from a library or a hand (a mill, a discard, a card
// put there by an effect; GraveyardArrivals). As it resolves the card, if
// it is still in that graveyard (CR 400.7), perpetually gains this card's
// bundle (S7-04, ADR 0093).
//
// The granted ability is a leaves-a-graveyard trigger, which looks back in
// time (CR 603.10a): it fires however the card leaves (an exile, a return
// to hand, a reanimation, a cast from the graveyard, a shuffle into a
// library), asked of the card where it went
// (TriggeredAbility.LeavesGraveyardLookBack, left_graveyard_look_back.go).
// Its controller is the card's owner, the "you" of a card in a graveyard
// (CR 108.4). The perpetual grant stays with the card, so it fires again
// each later time the card leaves a graveyard.
//
// No simplification.
func init() {
	const name = "Oglor, Devoted Assistant"
	effects.Register(effects.Spec{
		OracleID:     "8a8213c6-c8b1-40b6-8290-7f2e33c10fc1",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:  oglorZombieGrant,
			Zone: game.ZoneGraveyard,
			Triggered: []game.TriggeredAbility{
				oglorLeavesGraveyard(effects.InGraveyard(effects.OnAny(effects.LeftGraveyardEvents, oglorThisCardLeftAGraveyard,
					"Oglor's gift — this card left your graveyard: create a tapped 2/2 black Zombie creature token",
					oglorTappedZombie))),
			},
			Text: "When this card leaves your graveyard, create a tapped 2/2 black Zombie creature token.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(name+" — look at the top two cards of your library, then put one of them into your graveyard", oglorUpkeep),
			effects.GraveyardMovesOnly(effects.OnAny(effects.GraveyardArrivalKinds, effects.GraveyardArrivals{
				From:  []game.ZoneKind{game.ZoneLibrary, game.ZoneHand},
				Match: effects.IsCreatureCard,
			}.When(), name+" — that creature card perpetually gains \"When this card leaves your graveyard, create a tapped 2/2 black Zombie creature token.\"",
				oglorGrant)),
		},
	})
}

// oglorZombieGrant is the bundle a creature card gains. An on-disk key:
// never renamed, never reused.
const oglorZombieGrant = "oglor-devoted-assistant/zombie-when-leaves-graveyard"

// oglorLeavesGraveyard marks the granted row a CR 603.10a look-back.
func oglorLeavesGraveyard(t game.TriggeredAbility) game.TriggeredAbility {
	t.LeavesGraveyardLookBack = true
	return t
}

// oglorThisCardLeftAGraveyard is "this card leaves your graveyard": the
// event takes the source card itself out of a graveyard. A graveyard is
// always its owner's.
func oglorThisCardLeftAGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return source != nil && ev.CardID == source.InstanceID &&
		ev.OldZone == game.ZoneGraveyard && ev.NewZone != game.ZoneGraveyard
}

// oglorTappedZombie creates the tapped 2/2 black Zombie for the ability's
// controller.
func oglorTappedZombie(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	_, err := g.CreateTokensForEffect(ctx.Controller(), ctx.TextToken(effects.BlackZombieToken()), 1, game.TokenEntryOptions{Tapped: true})
	return err
}

// oglorGrant gives the creature card that arrived its bundle, while it is
// still in its owner's graveyard.
func oglorGrant(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id := ctx.Trigger().Event.CardID
	if id == uuid.Nil {
		return nil
	}
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(oglorZombieGrant))
}

// oglorUpkeep looks at the top two cards; one goes to the graveyard.
func oglorUpkeep(g *game.Game, item *game.StackItem) error {
	player := item.Controller
	look := g.LookAtTopOfLibraryForEffect(player, 2)
	switch len(look) {
	case 0:
		return nil
	case 1:
		return effects.RestIntoGraveyard(g, look)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  player,
		Source:   item.SourceCardID,
		Question: "Oglor, Devoted Assistant — put one of them into your graveyard",
		Cards:    look,
		Min:      1,
		Max:      1,
		ThenKey:  oglorUpkeepPicked,
		LiveZone: game.ZoneLibrary,
	})
	return nil
}

// oglorUpkeepPicked puts the chosen card into the graveyard; the other
// stays on top. An on-disk key: never renamed, never reused.
var oglorUpkeepPicked = game.RegisterChooseCardsThen("choose-cards/oglor-devoted-assistant-put-one-into-graveyard", func(g *game.Game, r game.CardsChosen) error {
	return effects.RestIntoGraveyard(g, r.Picked)
})
