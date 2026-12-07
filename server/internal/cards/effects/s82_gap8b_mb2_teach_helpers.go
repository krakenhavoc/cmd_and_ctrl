package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8b_mb2_teach_helpers.go — the card half of teach (game/teach.go),
// a Mystery Booster 2 playtest keyword (Pyromancy 101):
//
//	"Teach {1}{R} (Then exile this spell taught to a creature you control.
//	 For as long as this card remains exiled, that creature has "{T}: Copy
//	 the exiled card. You may cast the copy for its teach cost.")"
//
// A card declares Spec.TeachCost; the engine exiles the resolving spell
// taught to a creature and grants that creature the bundle declared here,
// with the taught card as its grantor. Every taught creature gains the
// same ability, so it is one shared bundle (TeachGrant), filed once by the
// shard file teach.go, as cipher's is.

// TeachGrant is the taught creature's bundle, game.TeachGrantKey.
func TeachGrant() AbilityGrant {
	return AbilityGrant{
		Key: game.TeachGrantKey,
		Activated: []ActivatedAbility{{
			Label: "Teach — {T}: Copy the exiled card. You may cast the copy for its teach cost.",
			Cost:  game.AbilityCost{Tap: true},
			// What it answers is whatever the taught card does, cast at
			// instant speed during this resolution, so the row declares the
			// union of every answer a spell can give (ADR 0142's ruling for
			// a conditional row, as Isochron Scepter's).
			Purpose: game.Purpose{Answers: game.AnswerProtect | game.AnswerSurvive | game.AnswerPump |
				game.AnswerPrevent | game.AnswerRemove | game.AnswerSacOutlet | game.AnswerRestrict |
				game.AnswerGraveyard | game.AnswerCombatGrant | game.AnswerAnimate | game.AnswerMakesBlocker},
			Effect: TeachCopyTheExiledCard,
		}},
		Text: "{T}: Copy the exiled card. You may cast the copy for its teach cost.",
	}
}

// TeachCopyTheExiledCard is the taught creature's ability as it resolves:
// the card that granted it (Context.Grantor), if it is still in exile, is
// copied, and the copy is offered for the card's teach cost in place of
// its mana cost, cast during this resolution (CR 707.12). A card that has
// left exile since the activation is no longer there to copy.
func TeachCopyTheExiledCard(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	card := ctx.Grantor()
	if card == uuid.Nil {
		return nil
	}
	if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	c, ok := g.LookupCardForEffect(card)
	if !ok {
		return nil
	}
	cost := game.TeachCostOf(c)
	if cost == "" {
		return nil
	}
	return CopyAndCast{Cards: []uuid.UUID{card}, Cost: cost}.Apply(ctx)
}
