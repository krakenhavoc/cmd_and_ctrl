package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wormhole Warp — Instant {2}{R} (Mystery Booster 2 playtest card, S82
// #5465):
//
//	Exile target creature an opponent controls. That player reveals cards
//	from their sideboard at random until they reveal a nonland card. They
//	may cast that card without paying its mana cost.
//
// "Their sideboard" is that player's outside-the-game pool: the seated
// sideboard (ADR 0191), or the card database for a deck without one
// (ADR 0198). game.RevealOutsideAtRandomUntilForEffect reveals from it; the
// cards revealed stay outside the game. "They may cast" is a free cast
// during this resolution (CR 608.2g) offered to that player through the
// resolution_cast prompt, under the free outside-the-game permission;
// declined, the card stays outside the game.
//
// "That player" is the target creature's controller as it last existed on
// the battlefield (CR 608.2h). A target gone by resolution does nothing
// (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0b1d9312-3fef-415b-8615-2ceaf54eb858",
		Name:         "Wormhole Warp",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
		Targets:      effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			c, ok := ctx.Game.LookupCardForEffect(t.ID)
			if !ok {
				return nil
			}
			// The rest follows the exile once it has settled (a CR 903.9
			// commander question may pause it), whether or not the
			// creature was exiled: nothing printed is conditional on it.
			then := ctx.ItemTail(wormholeWarpReveal)
			then.Carry = []uuid.UUID{c.Controller}
			return effects.ExileTarget{Target: t.ID, ThenTail: then}.Apply(ctx)
		},
	})
}

// wormholeWarpReveal is "That player reveals cards from their sideboard at
// random until they reveal a nonland card. They may cast that card without
// paying its mana cost." An on-disk key: never renamed, never reused.
var wormholeWarpReveal = effects.CardTail("wormhole-warp/reveal", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	player := o.Tail.Carry[0]
	hit := ctx.Game.RevealOutsideAtRandomUntilForEffect(player, ctx.Source(),
		"Wormhole Warp — reveal cards from the sideboard at random until a nonland card",
		func(c game.Card) bool { return !c.IsLand() })
	if hit == uuid.Nil {
		return nil
	}
	if !ctx.Game.FreeCastFromOutsideForEffect(player, ctx.Source(), hit, "Wormhole Warp") {
		return nil
	}
	ctx.Game.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      player,
		Source:       ctx.Source(),
		Reason:       "Wormhole Warp",
		Cards:        []uuid.UUID{hit},
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Leave it outside the game",
	})
	return nil
})
