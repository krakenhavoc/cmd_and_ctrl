package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Firecat Blitz — Sorcery {X}{R}{R} (Judgment, #5611):
//
//	"Create X 1/1 red Elemental Cat creature tokens with haste. Exile them
//	 at the beginning of the next end step.
//	 Flashback—{R}{R}, Sacrifice X Mountains."
//
// The tokens that landed are handed to the end-step exile through the
// creation's keyed tail (Elemental Mastery's shape, CR 603.7). The
// flashback cost is an alternative cost that includes X (CR 107.3a), so
// cast that way the caster announces X by sacrificing exactly X Mountains
// they control (#5458, S82, effects.FlashbackSacrificeX); X = 0 sacrifices
// nothing and makes no Cats. Cast from the graveyard it is exiled as it
// leaves the stack (CR 702.34a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "8f262a8b-2553-45c9-b37f-218a5547fcff",
		Name:          "Firecat Blitz",
		Completeness:  effects.CompletenessFull,
		XMatters:      true,
		Purpose:       game.Purpose{Tokens: 1, CreatureTokens: 1},
		CastableZones: []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{
			effects.FlashbackSacrificeX("{R}{R}", "X Mountains", effects.HasSubtype("Mountain")),
		},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
				Controller: ctx.Controller(),
				Source:     ctx.Item.SourceCardID,
				Groups:     []game.TokenGroup{{Template: ctx.TextToken(effects.TokenCard("1/1 red Elemental Cat with haste")), Count: x}},
			}, ctx.ItemTail(firecatBlitzExile))
		},
	})
}

// firecatBlitzExile is "Exile them at the beginning of the next end step".
// An on-disk key.
var firecatBlitzExile = effects.SocB8ExileTokensAtNextEndStep("firecat-blitz/exile-the-cats",
	"Firecat Blitz — exile the Elemental Cats")
