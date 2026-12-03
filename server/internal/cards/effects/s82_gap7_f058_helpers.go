package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f058_helpers.go — shared shapes for the S82 gap7 batch f058 (#6479).

// F058MillFourReturnCreatureOrPlaneswalker is Hey, Has Anyone Seen Garruk?:
// "Mill the top four cards of your library. Return a creature or planeswalker
// card milled this way to your hand." Midnight Tilling's mill-then-take, with a
// creature-or-planeswalker filter and a pick that is not optional when a card
// is eligible (the text says "return", not "you may").
func F058MillFourReturnCreatureOrPlaneswalker(ctx *Context) error {
	return ctx.Game.MillToZoneKeyedForEffect(ctx.Controller(), 4, game.ZoneGraveyard, game.MillUntil{},
		WithWord(ctx.ItemTail(f058GarrukMilled), "Hey, Has Anyone Seen Garruk? — return a creature or planeswalker card milled this way to your hand"))
}

// f058GarrukPick returns the chosen milled card to its owner's hand. An on-disk
// key: never renamed, never reused.
var f058GarrukPick = AskedPick("choose-cards/gap7-f058-hey-has-anyone-seen-garruk-pick", func(ctx *Context, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// f058GarrukMilled is the mill's tail: it offers the creature and planeswalker
// cards that reached the graveyard. An on-disk key.
var f058GarrukMilled = CardTail("mill-then-take/gap7-f058-hey-has-anyone-seen-garruk", func(ctx *Context, o game.TailOutcome) error {
	var eligible []uuid.UUID
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		if c, ok := ctx.Game.LookupCardForEffect(id); ok && (c.IsCreature() || c.IsPlaneswalker()) {
			eligible = append(eligible, id)
		}
	}
	if len(eligible) == 0 {
		return nil
	}
	item := ctx.Item
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: o.Tail.Word,
		Cards:    eligible,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneGraveyard,
		ThenKey:  f058GarrukPick,
		Asked:    game.NewAskedItem(item),
	})
	return nil
})

// F058ExileTopMayPlayIfGoblinOrArtifact is Goblin Savant's "Exile the top card of
// your library. If that card is a Goblin or an artifact card, you may play it this
// turn." The top card is exiled with no permission; once it has landed in exile,
// a Goblin or artifact card is given the window (the controller may play it, land
// or spell, this turn).
func F058ExileTopMayPlayIfGoblinOrArtifact(ctx *Context) error {
	return ctx.Game.ExileTopKeyedForEffect(ctx.Controller(), ctx.Controller(), 1, ctx.ItemTail(f058GoblinSavantExiled))
}

// f058GoblinSavantExiled grants the play window to an exiled Goblin or artifact
// card. An on-disk key.
var f058GoblinSavantExiled = CardTail("gap7-f058-goblin-savant/exiled", func(ctx *Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		z := ctx.Game.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneExile {
			continue
		}
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || !(c.HasSubtype(ctx.TextSubtype("Goblin")) || c.IsArtifact()) {
			continue
		}
		ctx.Game.GrantCastPermissionOverCardForEffect(id, game.CastPermission{
			Player: ctx.Controller(),
			Label:  "Goblin Savant — you may play that card this turn",
		})
	}
	return nil
})
