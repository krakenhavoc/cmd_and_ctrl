package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shade's Breath — Instant {1}{B} (Onslaught, S82, #5610):
//
//	"Until end of turn, each creature you control becomes a black Shade and
//	 gains "{B}: This creature gets +1/+1 until end of turn.""
//
// One effect, one timestamp (GrantAbilitiesFor.Also): the creatures you
// control as it resolves (CR 611.2c) are set to black (CR 105.3) and to the
// creature type Shade (CR 205.1a, the card types stay), and gain Dread
// Shade's pump as a layer-6 bundle whose "this creature" is each recipient.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6b4a4de7-ec26-45ab-a460-e6c005000bf0",
		Name:         "Shade's Breath",
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       shadesBreathGrant,
			Activated: []effects.ActivatedAbility{effects.SelfPumpRow("This creature", "{B}", 1, 1)},
			Text:      "{B}: This creature gets +1/+1 until end of turn.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.GrantAbilitiesFor{
				Match: effects.And(effects.Creature(), effects.YouControl()),
				Keys:  []string{shadesBreathGrant},
				Also:  []game.Mod{game.SetColorsMod(ctx.TextColor("B")), game.SetCreatureTypesMod(ctx.TextSubtype("Shade"))},
				Label: "Shade's Breath — each creature you control becomes a black Shade with the pump",
			}.Apply(ctx)
		},
	})
}

const shadesBreathGrant = "shades-breath/pump"
