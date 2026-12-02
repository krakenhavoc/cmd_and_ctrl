package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Singing Towers of Darillium — Plane — Darillium (Doctor Who, S82 #5473):
//
//	"Each nonland card in your hand without foretell has foretell. Its
//	 foretell cost is equal to its mana cost reduced by {2}. (During your
//	 turn, you may pay {2} and exile it from your hand face down. Cast it
//	 on a later turn for its foretell cost.)
//	 Whenever chaos ensues, you may cast a foretold card you own from exile
//	 without paying its mana cost this turn."
//
// A plane (ADR 0216 §6). The static is Dream Devourer's special-action
// grant (ForetellFromYourHand(2)), read from the face-up plane for the
// planar controller (CR 901.6, 901.7): a card foretold under it keeps the
// foretell cost it was given, as Dream Devourer's does, after the plane is
// planeswalked away from. The chaos ability is a stored rule for the rest
// of the turn, not a set locked as it resolves: one cast, free, of any
// foretold card its controller owns in exile, including one foretold later
// that turn (a CastPermission over exile filtered to foretold cards the
// holder owns, CastsLeft 1, cost {0}).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "99fb2128-61fc-45a6-a3f8-b116c3eb2c3d",
		Name:                "Singing Towers of Darillium",
		Completeness:        effects.CompletenessFull,
		SpecialActionGrants: []game.SpecialActionGrant{effects.ForetellFromYourHand(2)},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Singing Towers of Darillium — you may cast a foretold card you own from exile without paying its mana cost this turn",
				singingTowersOfDarilliumChaos),
		},
	})
}

func singingTowersOfDarilliumChaos(g *game.Game, item *game.StackItem) error {
	g.GrantCastPermissionForEffect(game.CastPermission{
		Player:     item.Controller,
		Zone:       game.ZoneExile,
		Scope:      game.ScopeStanding,
		Filter:     game.PermissionFilter{ForetoldOnly: true, OwnedByHolder: true},
		Duration:   g.UntilEndOfTurnDuration(),
		Cost:       "{0}",
		CastOnly:   true,
		CastsLeft:  1,
		Source:     item.SourceCardID,
		SourceName: "Singing Towers of Darillium",
		Label:      "Singing Towers of Darillium — cast a foretold card without paying its mana cost",
	})
	return nil
}
