package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sheoldred's Assimilator — Creature — Phyrexian Horror {1}{B}, 3/1
// (Alchemy: Phyrexia: All Will Be One; S82 GAP7 batch f186, #6479):
//
//	"Menace
//	 Whenever Sheoldred's Assimilator enters or attacks, exile up to one
//	 target card from a graveyard. If a card is exiled this way, you may
//	 conjure a duplicate of that card into the top five cards of your
//	 library at random."
//
// "If a card is exiled this way" is the card reaching exile (ExileTarget's
// keyed tail), after which the controller is asked. On a yes the duplicate
// (S7-13) is the exiled card's printed card and perpetual changes, put at
// a random one of the top five positions of the controller's library
// (the keyed pick stream, so a restore replays it).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d4e974a2-492b-40d6-bcb6-1242a5e2eb47",
		Name:            "Sheoldred's Assimilator",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{effects.Targeting(
			effects.WhenThisEntersOrAttacks("Sheoldred's Assimilator — exile up to one target card from a graveyard", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstLegalTarget(ctx)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return effects.ExileTarget{Target: t.ID, ThenTail: ctx.Tail(sheoldredsAssimilatorExiled)}.Apply(ctx)
			}),
			effects.TargetCardInGraveyard("up to one target card from a graveyard").WithCount(0, 1),
		)},
	})
}

// sheoldredsAssimilatorExiled is "If a card is exiled this way, you may
// conjure …": told the exiled card, it asks the controller. An on-disk key.
var sheoldredsAssimilatorExiled = effects.CardTail("s82-gap7-f186/sheoldreds-assimilator-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if !effects.OneWentThisWay(o) {
		return nil
	}
	return effects.MayChoice{
		Question: "Sheoldred's Assimilator — conjure a duplicate of that card into the top five cards of your library at random?",
		Then:     sheoldredsAssimilatorAnswer,
		Carry:    []uuid.UUID{o.IDs[0]},
	}.Apply(ctx)
})

var sheoldredsAssimilatorAnswer = effects.MayYes("confirm/s82-gap7-f186-sheoldreds-assimilator", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	_, err := ctx.Game.ConjureDuplicateForEffect(game.ConjureSpec{
		Player: ctx.Controller(), Source: ctx.Source(), Zone: game.ZoneLibrary, RandomTopN: 5,
	}, r.Carry[0])
	return err
})
