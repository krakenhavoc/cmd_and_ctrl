package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mandatory_free_cast.go — "If it's a land card, the player puts it onto the
// battlefield. Otherwise, the player casts it without paying its mana cost if
// able." (Omen Machine, Wild Evocation; S82 #5458).
//
// The cast is an instruction, not an option: the resolution_cast prompt is
// raised with ResolutionCastOffer.Must, so the player may not decline while
// a legal cast of the card exists (CR 608.2g), and declines only when there
// is none ("if able": no legal target, a prohibition, an unpayable
// additional cost). A card not cast stays where it is: in exile for Omen
// Machine, in the hand for Wild Evocation.

// LandOntoBattlefieldOrMustCastFree is the shared rest of both cards for the
// card `id` that `player` exiled or revealed: a land card is put onto the
// battlefield under that player's control; any other card is offered to them
// as a cast without paying its mana cost that they must make if able.
func LandOntoBattlefieldOrMustCastFree(g *game.Game, player, source uuid.UUID, name string, id uuid.UUID) error {
	c, ok := g.LookupCardForEffect(id)
	z := g.FindCardZoneForEffect(id)
	if !ok || z == nil {
		return nil
	}
	if c.IsLand() {
		switch z.Kind {
		case game.ZoneExile:
			_, err := g.ReturnFromExileToBattlefieldForEffect(id, player, false)
			return err
		case game.ZoneHand:
			_, err := g.PutFromHandOntoBattlefieldForEffect(id, game.HandEntryOptions{Controller: player})
			return err
		}
		return nil
	}
	keyword, decline := game.MayCastKeywordFreeCast, DeclineLeaveInExile
	if z.Kind == game.ZoneHand {
		keyword, decline = game.MayCastKeywordHandCast, "Keep it in your hand"
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser: player,
		Source:  source,
		Reason:  name,
		Cards:   []uuid.UUID{id},
		Permission: &game.CastPermission{
			Player:   player,
			Zone:     z.Kind,
			Duration: g.UntilEndOfTurnDuration(),
			Cost:     "{0}",
			CastOnly: true,
			// Cast during the resolution, as part of it (CR 608.2g): the
			// card's own timing does not apply.
			Timing:     game.TimingFlash,
			Source:     source,
			SourceName: name,
			Label:      name + " — cast it without paying its mana cost",
		},
		Keyword:      keyword,
		AcceptLabel:  "Cast it free",
		DeclineLabel: decline,
		Must:         true,
	})
	return nil
}

// ExiledTopThenLandOrMustCast is the tail of Omen Machine's exile, told the
// card that landed in exile: Player is the player whose draw step it is,
// Source the Machine and Word its name. An on-disk key.
var ExiledTopThenLandOrMustCast = game.RegisterTail("mandatory-free-cast/exiled-top", func(g *game.Game, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := LandOntoBattlefieldOrMustCastFree(g, o.Tail.Player, o.Tail.Source, o.Tail.Word, id); err != nil {
			return err
		}
	}
	return nil
})
