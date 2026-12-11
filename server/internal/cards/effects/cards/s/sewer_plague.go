package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sewer Plague — Instant {2}{B} (Alchemy: Baldur's Gate, S82 GAP7 f114,
// #6479):
//
//	"Target creature an opponent controls perpetually gets -2/-2 and gains
//	 "At the beginning of each upkeep, this creature perpetually gets
//	 -1/-1.""
//
// One perpetual change of two parts at one timestamp (S7-04,
// game/perpetual.go): a layer 7c -2/-2 and a layer-6 grant of the quoted
// trigger, a bundle this card registers (ADR 0093). The card keeps both
// in every zone, so if it returns to the battlefield it is still shrunk
// and still shrinks each upkeep (every player's, AtEachUpkeep). Each
// upkeep's -1/-1 is itself perpetual; the trigger does nothing if the
// creature left the battlefield in response (CR 400.7). A later
// "loses all abilities" takes the trigger and keeps the -2/-2.
//
// No simplification.
const sewerPlagueGrant = "sewer-plague/upkeep-shrink"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "cae126bf-2664-46be-a636-eadb7376503b",
		Name:         "Sewer Plague",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		Grants: []effects.AbilityGrant{{
			Key: sewerPlagueGrant,
			Triggered: []game.TriggeredAbility{
				effects.AtEachUpkeep("Sewer Plague — this creature perpetually gets -1/-1",
					effects.Do(effects.PerpetuallyModifySelf{Mods: []game.Mod{game.ModifyPTMod(-1, -1)}})),
			},
			Text: "At the beginning of each upkeep, this creature perpetually gets -1/-1.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PerpetuallyModify{Target: 0, Mods: []game.Mod{
				game.ModifyPTMod(-2, -2),
				game.GrantAbilitiesMod(sewerPlagueGrant),
			}}.Apply(ctx)
		},
	})
}
