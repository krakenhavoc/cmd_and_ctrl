package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gale, Storm Conduit — Legendary Creature — Human Wizard {3}{U}{R}, 4/5
// (Alchemy: Baldur's Gate, S82 GAP7 f113, #6479):
//
//	"Whenever you cast an instant or sorcery spell, Gale, Storm Conduit
//	 perpetually gains "Creatures you control get +1/+0.""
//
// Each cast adds one perpetual grant of the anthem bundle (S7-04), so the
// bonuses stack (two casts, +2/+0) and stay on the card through every zone;
// the anthem itself works only while Gale is on the battlefield, as any
// static does.
//
// No simplification.
const galeGrant = "gale-storm-conduit/anthem"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "e4fa7661-d027-43fa-b8f7-41853306dea1",
		Name:         "Gale, Storm Conduit",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:    galeGrant,
			Static: []game.StaticAbility{effects.B16Anthem(effects.B16CreaturesYouControl, 1, 0)},
			Text:   "Creatures you control get +1/+0.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()),
				"Gale, Storm Conduit — this creature perpetually gains \"Creatures you control get +1/+0.\"",
				effects.Do(effects.PerpetuallyModifySelf{Mods: []game.Mod{game.GrantAbilitiesMod(galeGrant)}})),
		},
	})
}
