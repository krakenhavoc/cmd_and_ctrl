package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Preston's Stage — Plane — Las Vegas (Unknown Event playtest, GAP10 seam
// S10-06 under owner answer Q23; S82 #6479):
//
//	"Whenever a player performs a magic trick, they create a Hat token.
//	 (You perform a magic trick when you cast an instant or spell with
//	 flash, or turn a face-down creature face-up. Hat tokens are artifact
//	 tokens with "{1}, {T}, Sacrifice this artifact: Create a 1/1 white
//	 Rabbit creature token.")
//	 Whenever Chaos ensues, until your next turn, creature cards in your
//	 hand have flash."
//
// A plane (ADR 0216); "you" is the planar controller. The magic trick is
// one triggered ability with two events, whoever performs it: a spell cast
// (EventCast) that is an instant or has flash, and a permanent turned face
// up (EventTurnedFaceUp, CR 708.8; every face-down permanent is a creature,
// CR 708.2a). "They" is the player who performed it, so the Hat is theirs.
// Under the owner's Q23 reading (docs/rulings/un-readings.md) a creature
// spell cast from hand while its caster holds this plane's flash grant
// counts as "a spell with flash". The Hat is the token this text defines in
// full (S9-01, Q18 (a)): an artifact named Hat with the quoted ability, the
// Rabbit its printed 1/1 white token. The chaos grant is a stored timing
// statement on the planar controller (CR 702.8), creature cards cast from
// their hand, until their next turn.
const prestonsStageFlash = "Preston's Stage — creature cards in your hand have flash until your next turn"

func init() {
	const oracle = "804c913e-7dcd-4e83-a8d2-47b26e796c2e"
	hat := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "prestons-stage-hat",
		Card: game.Card{Name: "Hat", TypeLine: "Token Artifact — Hat"},
		Text: "{1}, {T}, Sacrifice this artifact: Create a 1/1 white Rabbit creature token.",
		Activated: effects.ActivatedShapes([]effects.ActivatedAbility{{
			Label:   "{1}, {T}, Sacrifice this artifact: Create a 1/1 white Rabbit creature token.",
			Cost:    game.AbilityCost{Mana: "{1}", Tap: true, SacrificeSelf: true},
			Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 1},
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Rabbit"), N: 1}),
		}}),
	})
	trick := effects.OnAny([]game.EventKind{game.EventCast, game.EventTurnedFaceUp}, prestonsStageMagicTrick,
		"Preston's Stage — they create a Hat token",
		func(g *game.Game, item *game.StackItem) error {
			performer := item.Trigger.Event.Actor
			if g.PlayerByIDForEffect(performer) == nil {
				return nil
			}
			return g.CreateTokenForEffect(performer, effects.NewContext(g, item).TextToken(hat), 1)
		})
	chaos := effects.WheneverChaosEnsues("Preston's Stage — until your next turn, creature cards in your hand have flash",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			g.GrantCastTimingForEffect(item.Controller, game.CastTimingRule{
				Timing:   game.TimingFlash,
				Filter:   game.PermissionFilter{CreatureOnly: true},
				FromZone: game.ZoneHand,
			}, prestonsStageFlash, ctx.Source(), effects.DurationUntilYourNextTurn(ctx, item.Controller))
			return nil
		})
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Preston's Stage",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"A creature spell cast with the flash this plane grants counts as a spell with flash."},
		Triggered:       []game.TriggeredAbility{trick, chaos},
	})
}

// prestonsStageMagicTrick is "a player performs a magic trick": casting an
// instant or a spell with flash (a creature spell cast from hand under this
// plane's grant included, Q23), or turning a face-down permanent face up.
func prestonsStageMagicTrick(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind == game.EventTurnedFaceUp {
		return ev.Actor != uuid.Nil
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	if !ok {
		return false
	}
	if spell.IsInstant() || game.HasKeyword(&spell, "flash") {
		return true
	}
	return spell.IsCreature() && g.PlayedFromOwnHandForEffect(ev) && g.PlayerHasLiveStaticForEffect(ev.Actor, prestonsStageFlash)
}
