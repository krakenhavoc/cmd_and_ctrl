package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hologram Stalker — {4}{G}{G} Creature — Hirogen Warrior, 2/2 (Star
// Trek, #4973):
//
//	"When this creature enters, return target permanent card from your
//	 graveyard to your hand.
//	 Whenever a card leaves your graveyard, create a 3/3 colorless
//	 Illusion artifact creature token. This ability triggers only once
//	 each turn."
//
// The enters trigger is Evolution Witness's return; the target is chosen
// as it goes on the stack (CR 603.3d), so with no permanent card in the
// graveyard it is removed. The second ability watches every route a card
// leaves its controller's graveyard by (leftGraveyardEvents: an exile, a
// return, a cast from it), and "only once each turn" is the per-turn
// trigger tally of this object (b11TriggeredThisTurn); OncePerBatch keeps
// cards leaving together from getting past the tally twice. The enters
// trigger's own return is a card leaving, so it makes the first Illusion.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8f91e7aa-a2d4-42ed-a959-3acd621679a5",
		Name:         "Hologram Stalker",
		Completeness: effects.CompletenessFull,
		// #6655: its enters trigger returns nothing with none in the graveyard.
		Purpose: game.Purpose{EntersReturnsToHand: "permanent"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Hologram Stalker — return target permanent card from your graveyard to your hand",
				effects.ReturnTargetGraveyardCardToHand),
				effects.TargetCardInGraveyard("target permanent card from your graveyard", effects.Permanent(), effects.YouOwn())),
			effects.GraveyardMovesOnly(effects.OncePerBatch(effects.OnAny(effects.LeftGraveyardEvents, hologramStalkerCardLeft, hologramStalkerIllusionLabel,
				effects.Do(effects.CreateToken{Template: effects.TokenCard("3/3 colorless Illusion artifact"), N: 1})))),
		},
	})
}

const hologramStalkerIllusionLabel = "Hologram Stalker — create a 3/3 colorless Illusion artifact creature token"

// hologramStalkerCardLeft is "a card leaves your graveyard", while this
// ability has not been put on the stack yet this turn.
func hologramStalkerCardLeft(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return effects.CardLeftYourGraveyard(ev, source, g) && !effects.B11TriggeredThisTurn(g, source.InstanceID, hologramStalkerIllusionLabel)
}
