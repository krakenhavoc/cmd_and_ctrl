package cardsth

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Zabulous Cosplayer — Legendary Creature — Human Shapeshifter {2}{U}{R},
// 0/0 (Unknown Event playtest, S82 GAP11 k003, seam S11-03, #6479):
//
//	"As The Zabulous Cosplayer enters and at the beginning of your upkeep,
//	 choose a tournament-legal non-Aura permanent card at random. The Zabulous
//	 Cosplayer becomes a copy of that card, except it has this ability. (Use
//	 the "random card" feature on a Magic card search engine until you hit a
//	 permanent card.)"
//
// The random card is a catalog card (the owner's Q2 (a) rule for random cards
// from outside the game, S7-17) that is a permanent card, not an Aura, and
// legal in a format sanctioned for paper tournaments (effects.TournamentLegal,
// The Wizardly Barge's), drawn from the source's keyed pick stream. Its
// copiable values are the catalog card's (CR 707.13), single-faced as a copy
// takes them.
//
// "As ... enters" is a replacement effect (CR 614.1c): the permanent enters
// as the copy (EnterAsCopyOfValuesForEffect, The Inspector Inspector's), so
// it never exists as a 0/0 and every enters trigger sees the copy. The upkeep
// half is Cryptoplasm's indefinite copy (CR 611.2a, layer 1). "Except it has
// this ability" (CR 707.9a) is a grant bundle carrying both halves, the
// replacement in AbilityGrant.Replacements and the trigger in Triggered, so
// the copy can do it again, and anything that copies the Cosplayer copies the
// exception (CR 707.9b): a Clone copying it enters as a copy of it and then,
// as that copy's own "as enters" ability says (CR 614.12), as a copy of a new
// random card with this ability. A permanent already entering as a copy
// this ability made (a catalog copy with the grant and no object copied) is
// not asked again, so the one entry draws once.
//
// No simplification.
const zabulousCosplayerGrant = "the-zabulous-cosplayer/random-copy"

var zabulousCosplayerFilter = game.CatalogCardFilter{
	AnyCardType: []string{"artifact", "creature", "enchantment", "land", "planeswalker", "battle"},
	NotSubtype:  "Aura",
	LegalIn:     effects.TournamentLegal,
}

// zabulousCosplayerValues is a random tournament-legal non-Aura permanent
// card's copiable values with this ability, or false with no catalog pool.
func zabulousCosplayerValues(g *game.Game, player, source uuid.UUID) (game.PrintedValues, bool) {
	picks := g.RandomCatalogCardsForEffect(game.RandomDraw{Player: player, Source: source}, zabulousCosplayerFilter, 1)
	if len(picks) == 0 {
		return game.PrintedValues{}, false
	}
	v := game.SingleFacedCopiableValuesOf(picks[0])
	v.GrantAbility(zabulousCosplayerGrant)
	return v, true
}

func zabulousCosplayerEntry() game.ReplacementEffect {
	return game.ReplacementEffect{
		RowLabel:        "As this enters, it becomes a copy of a random tournament-legal non-Aura permanent card, except it has this ability.",
		EntryOnly:       true,
		Watches:         []game.EventKind{game.EventZoneMove},
		SelfReplacement: true,
		EntersAsCopy:    true, // CR 616.1c (#8182)
		Label:           "The Zabulous Cosplayer — enters as a copy of a random tournament-legal non-Aura permanent card",
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield || src == nil || ev.CardID != src.InstanceID {
				return false
			}
			v := ev.EntersAsCopyOf
			return v == nil || ev.CopySourceForEffect() != uuid.Nil ||
				!slices.Contains(v.GrantedAbilities, game.GrantKey(zabulousCosplayerGrant))
		},
		Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
			controller, self := effects.CopyChooserAndSelf(ev, src)
			if v, ok := zabulousCosplayerValues(g, controller, self); ok {
				ev.EnterAsCopyOfValuesForEffect(g, v)
			}
			return nil
		},
		Controller: effects.EnteringPermanentChooser,
	}
}

func zabulousCosplayerUpkeep() game.TriggeredAbility {
	return effects.AtYourUpkeep("The Zabulous Cosplayer — becomes a copy of a random tournament-legal non-Aura permanent card, except it has this ability",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			v, ok := zabulousCosplayerValues(g, item.Controller, item.SourceCardID)
			if !ok {
				return nil
			}
			return effects.BecomeCopy{
				Targets:  []uuid.UUID{item.SourceCardID},
				Values:   &v,
				Duration: effects.CopyIndefinite,
				Label:    "The Zabulous Cosplayer — becomes a copy",
			}.Apply(ctx)
		})
}

func init() {
	const text = "As The Zabulous Cosplayer enters and at the beginning of your upkeep, choose a tournament-legal non-Aura permanent card at random. The Zabulous Cosplayer becomes a copy of that card, except it has this ability."
	effects.Register(effects.Spec{
		OracleID:     "87b644f5-904b-4917-bb8c-c2c19aa576aa",
		Name:         "The Zabulous Cosplayer",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{zabulousCosplayerEntry()},
		Triggered:    []game.TriggeredAbility{zabulousCosplayerUpkeep()},
		Grants: []effects.AbilityGrant{{
			Key:          zabulousCosplayerGrant,
			Replacements: []game.ReplacementEffect{zabulousCosplayerEntry()},
			Triggered:    []game.TriggeredAbility{zabulousCosplayerUpkeep()},
			Text:         text,
		}},
	})
}
