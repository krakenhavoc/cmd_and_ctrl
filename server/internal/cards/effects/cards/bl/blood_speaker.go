package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blood Speaker — Creature — Ogre Shaman {3}{B}, 3/2 (Champions of Kamigawa,
// S82 #5603):
//
//	"At the beginning of your upkeep, you may sacrifice this creature. If you
//	 do, search your library for a Demon card, reveal that card, put it into
//	 your hand, then shuffle.
//	 Whenever a Demon you control enters, return this card from your graveyard
//	 to your hand."
//
// The upkeep ability is Sanctum of Ugin's shape: the "may" is asked as it
// resolves, and the search happens only if this very object was sacrificed
// ("if you do"). The second ability functions from the graveyard (CR 113.6k):
// a Demon its owner controls entering (itself excluded, being in the graveyard)
// returns the card, if it is still in the graveyard as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2659c0ea-9ae0-4be3-b9f7-5a38230815ad",
		Name:         "Blood Speaker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.AtYourUpkeep("Blood Speaker — sacrifice this creature, then search for a Demon card", bloodSpeakerSacrificeAndSearch),
				"Blood Speaker — sacrifice it to search for a Demon card?"),
			bloodSpeakerReturn(),
		},
	})
}

func bloodSpeakerSacrificeAndSearch(g *game.Game, item *game.StackItem) error {
	if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
		return nil
	}
	ctx := effects.NewContext(g, item)
	if err := (effects.SacrificePermanent{Target: item.SourceCardID}).Apply(ctx); err != nil {
		return err
	}
	demon := ctx.TextSubtype("Demon")
	return effects.SearchLibrary{
		Player:    item.Controller,
		Predicate: func(c game.Card) bool { return c.HasSubtypeWord(demon) },
		Dest:      game.ZoneHand,
		Limit:     1,
		Reveal:    true,
		Shuffle:   true,
		Reason:    "Blood Speaker — a Demon card",
	}.Apply(ctx)
}

func bloodSpeakerReturn() game.TriggeredAbility {
	t := effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && ev.CardID != source.InstanceID && c.Controller == source.Owner && c.HasSubtypeWord(source.TextSubtype("Demon"))
	}, "Blood Speaker — return this card from your graveyard to your hand", func(g *game.Game, item *game.StackItem) error {
		z := g.FindCardZoneForEffect(item.SourceCardID)
		if z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		return effects.ReturnFromGraveyard{Target: item.SourceCardID, Dest: game.ZoneHand}.Apply(effects.NewContext(g, item))
	})
	t.Zones = []game.ZoneKind{game.ZoneGraveyard}
	return t
}
