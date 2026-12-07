package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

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
