package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Helm of the Host — Legendary Artifact — Equipment {4}:
//
//	"At the beginning of combat on your turn, create a token that's a
//	 copy of equipped creature, except the token isn't legendary. That
//	 token gains haste.
//	 Equip {5}"
//
// The token carries the copied creature's oracle ID — its own ETB
// triggers, statics and activated abilities all come along, exactly
// as printed. "Except the token isn't legendary" is an edit to the
// copied values (removeLegendaryFromTypeLine), so a copy of the token
// isn't legendary either. "That token gains haste" is an effect on the
// token, not part of the copy, so a copy of it has none (the rulings).
//
// With nothing equipped the trigger fires and does nothing. A Helm that
// has left the battlefield still copies the creature it last equipped
// (the ruling).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "83b43aba-bf9c-4da2-967d-9daa632e97d2",
		Name:         "Helm of the Host",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat(
				"Helm of the Host — create a token that's a copy of equipped creature, except it isn't legendary and has haste",
				helmOfTheHostCopyEquippedCreature),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{5}"),
		},
	})
}

// helmOfTheHostCopyEquippedCreature reads the current host off the
// Helm itself (not captured from Build — the equipped creature can
// change between turns), or the one it last equipped, and mints the
// nonlegendary copy, which then gains haste.
func helmOfTheHostCopyEquippedCreature(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	tmpl, ok := effects.LastAttachedHostTokenTemplate(g, item)
	if !ok {
		return nil
	}
	tmpl.TypeLine = effects.RemoveLegendaryFromTypeLine(tmpl.TypeLine)
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: item.Controller,
		Source:     item.SourceCardID,
		Groups:     []game.TokenGroup{{Template: effects.CopiedToken(tmpl), Count: 1}},
	}, effects.WithWord(ctx.ItemTail(effects.ThenTokensGainHaste), "Helm of the Host"))
}
