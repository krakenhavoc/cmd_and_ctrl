package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap9_h042_helpers.go — S82 GAP9 batch h042 (owner answer Q25 (b),
// #6479): the art questions that reach tokens.

// SlySpy is Sly Spy (Unstable, two printings), a 2/2 Human Spy for {2}{B}:
// "Whenever this creature deals combat damage to a player, you may destroy
// target creature facing <direction> in its art. (Creatures without faces
// don't face anywhere.)" direction is "right" or "left", read as the Scryfall
// Tagger slug facing-<direction> (cards/art_tags.json): a creature whose art
// is not known to face that way, a token with no printed art included, is no
// legal target.
func SlySpy(oracleID, direction string) Spec {
	clause := "target creature facing " + direction + " in its art"
	return Spec{
		OracleID:     oracleID,
		Name:         "Sly Spy",
		Completeness: CompletenessFull,
		Triggered: []game.TriggeredAbility{
			Optional(Targeting(WheneverThisDealsCombatDamageToAPlayer("Sly Spy — you may destroy "+clause, DestroyFirstLegalCardTarget),
				TargetCreature(clause, ArtShows("facing-"+direction))),
				"Sly Spy — destroy the creature facing "+direction+"?"),
		},
	}
}

// DamageSourceArtShowsControlledBy is "a <tag> source <controller>
// controls" for a damage replacement (Don't Try This at Home's "a hot
// source you control"): the source as the damage event snapshotted it
// (DamageSourceCharacteristics: the spell, the permanent, or the permanent
// as it last existed) is controlled by controller and its art is known to
// show tag. A token is judged by the art it is drawn with; an unknown
// artwork is not a match.
func DamageSourceArtShowsControlledBy(ev *game.ReplacementEvent, g *game.Game, controller uuid.UUID, tag string) bool {
	ch, ok := DamageSourceCharacteristics(ev, g)
	if !ok || ch.Controller != controller || !ch.SourceArtTagged {
		return false
	}
	return slices.ContainsFunc(ch.SourceArtTags, func(t string) bool { return strings.EqualFold(t, tag) })
}

// ArtShowsCardsInGraveyard counts the cards in player's graveyard whose
// printed art is known to show tag ("the number of hot cards in your
// graveyard", Don't Try This at Home).
func ArtShowsCardsInGraveyard(g *game.Game, player uuid.UUID, tag string) int {
	return len(GraveyardIDs(g, player, func(c game.Card) bool {
		shows, known := c.PrintedArtShows(tag)
		return known && shows
	}))
}
