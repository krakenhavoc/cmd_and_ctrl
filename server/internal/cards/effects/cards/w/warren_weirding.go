package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Warren Weirding — Kindred Sorcery — Goblin {1}{B} (Morningtide, S82 OLD, #5592):
//
//	"Target player sacrifices a creature of their choice. If a Goblin is
//	 sacrificed this way, that player creates two 1/1 black Goblin Rogue
//	 creature tokens, and those tokens gain haste until end of turn."
//
// The victim answers the sacrifice prompt, and the rest runs once it has landed
// (Doomgape's keyed run). The Goblin is read as the creature last existed on the
// battlefield (CR 608.2h), a changeling included (CR 702.73a); the tokens are the
// victim's, with haste until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9c1c4d5-cc60-4762-9fc1-c768a1f61539",
		Name:         "Warren Weirding",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Tokens: 2, CreatureTokens: 2, Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Sacrifices: "creature"})},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victim, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			return ctx.Game.PlayerSacrificesThenKeyedDataForEffect(ctx.Source(), victim,
				effects.SacrificeSpec("a creature", effects.Creature()),
				"Warren Weirding — sacrifice a creature", 1,
				warrenWeirdingSacrificed, game.RunData{Carry: []uuid.UUID{victim}, Asked: game.NewAskedItem(item)})
		},
	})
}

// warrenWeirdingSacrificed is "If a Goblin is sacrificed this way, that player
// creates two 1/1 black Goblin Rogue creature tokens, and those tokens gain haste
// until end of turn" (carry: the victim). An on-disk key: never renamed, never reused.
var warrenWeirdingSacrificed = effects.RunThen("prompt-run/s82-old-d062-warren-weirding-sacrificed", func(ctx *effects.Context, r game.RunDone) error {
	if len(r.Carry) == 0 {
		return nil
	}
	victim := r.Carry[0]
	goblin := ctx.TextSubtype("Goblin")
	wasGoblin := false
	for _, s := range r.Landed {
		if s.Seat != victim {
			continue
		}
		for _, id := range s.Cards {
			info, ok := ctx.Game.LastKnownPermanentForEffect(id)
			if ok && (info.Characteristic.AllCreatureTypes || effects.KeywordSliceContains(info.Characteristic.Subtypes, goblin)) {
				wasGoblin = true
			}
		}
	}
	if !wasGoblin {
		return nil
	}
	cursor := effects.B25LastEventSeq(ctx.Game)
	if err := (effects.CreateToken{Controller: victim, Template: effects.TokenCard("1/1 black Goblin Rogue"), N: 2}).Apply(ctx); err != nil {
		return err
	}
	for _, id := range effects.B27TokensCreatedByAfter(ctx.Game, victim, cursor) {
		if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"haste"}, Label: "Warren Weirding — haste until end of turn"}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
