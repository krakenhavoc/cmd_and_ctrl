package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Temporal Aperture — Artifact {2} (Urza's Saga, #5624):
//
//	"{5}, {T}: Shuffle your library, then reveal the top card. Until end
//	 of turn, for as long as that card remains on top of your library,
//	 play with the top card of your library revealed and you may play
//	 that card without paying its mana cost. (If it has X in its mana
//	 cost, X is 0.)"
//
// The ability shuffles, reveals the new top card, and grants a STORED
// permission naming that card object (ADR 0066 ScopeCards,
// TopOfLibraryOnly), so it is the player's once the ability has resolved
// and outlasts the Aperture. Its two durations are both on it:
//
//   - "Until end of turn" is the grant's zero Duration.
//   - "For as long as that card remains on top of your library" is
//     EndsOffLibraryTop (ADR 0066's 2026-11-30 amendment): the permission
//     ends for good the first time the card is not the top card (CR
//     611.2b), whether it was drawn, cast or milled (a new object, CR
//     400.7), covered by another card, sent down by a scry, or shuffled.
//
// "Play with the top card of your library revealed" is RevealsLibraryTop:
// while the permission lives the top card (which is that card) is public
// (CR 401.5). "Play that card without paying its mana cost" is the "{0}"
// price, an alternative cost that locks X at 0 (CR 107.3b); a land is
// played instead, using a land play and a land's own timing (CR 305.1).
// The card's own timing applies to a spell. With an empty library the
// ability shuffles nothing, reveals nothing and grants nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "549fe3ff-70aa-4543-b427-40b814b29894",
		Name:         "Temporal Aperture",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}, {T}: Shuffle your library, then reveal the top card. Until end of turn, for as long as that card remains on top of your library, play with the top card of your library revealed and you may play that card without paying its mana cost.",
			Cost:    effects.Plus(effects.ManaCost("{5}"), effects.TapCost()),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  temporalApertureActivate,
		}},
	})
}

// temporalApertureActivate shuffles, reveals the top card and grants the
// free play of that card object.
func temporalApertureActivate(g *game.Game, item *game.StackItem) error {
	controller := item.Controller
	if err := g.ShuffleLibraryForEffect(controller); err != nil {
		return err
	}
	revealed := g.RevealTopOfLibraryForEffect(controller, item.SourceCardID, 1, "Temporal Aperture")
	if len(revealed) == 0 {
		return nil
	}
	top, ok := g.LookupCardForEffect(revealed[0])
	if !ok {
		return nil
	}
	g.GrantCastPermissionForEffect(game.CastPermission{
		Player:            controller,
		Zone:              game.ZoneLibrary,
		Cards:             []game.PermissionCardRef{{ID: top.InstanceID, Epoch: top.ObjectEpoch}},
		TopOfLibraryOnly:  true,
		EndsOffLibraryTop: true,
		RevealsLibraryTop: true,
		Cost:              "{0}",
		Source:            item.SourceCardID,
		SourceName:        "Temporal Aperture",
		Label:             "Temporal Aperture — play the top card of your library without paying its mana cost",
	})
	return nil
}
