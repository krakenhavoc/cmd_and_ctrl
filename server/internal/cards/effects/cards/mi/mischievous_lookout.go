package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mischievous Lookout — Enchantment Creature — Rat Glimmer {W}{B}, 2/1
// (Alchemy: Duskmourn, S82 GAP7 f121, #6479):
//
//	"Once during each of your turns, you may cast a noncreature, non-Aura
//	 permanent spell from your graveyard. If you do, it perpetually becomes a
//	 2/1 Rat creature in addition to its other types."
//
// A standing cast permission for your own graveyard, once each of your turns
// (one use of the permanent-spell budget, as Lurrus's), narrowed to a
// noncreature permanent card that is not an Aura (game.PermissionFilter.
// NonAuraOnly). When the cast is made the follow-up changes that card for good
// (S7-04): base power and toughness 2/1 (layer 7b), the Creature type and the
// Rat subtype in addition to what it has, so it resolves as a 2/1 Rat creature
// permanent and stays one in every zone.
//
// No simplification.
var mischievousLookoutFollowUp = game.RegisterCastFollowUp("gap7-f121/mischievous-lookout-rat",
	func(g *game.Game, f game.CastFollowUp) error {
		// "Rat" is read through Mischievous Lookout's text (CR 612.2), from
		// the permanent that gave the permission, or its last-known card.
		rat := "Rat"
		if src, ok := g.LookupCardForEffect(f.Source); ok {
			rat = src.TextSubtype(rat)
		}
		mods := append(game.SetBasePTMods(2, 1), game.AddTypesMod("Creature"), game.AddSubtypesMod(rat))
		return g.PerpetuallyModifyForEffect(f.Spell, "Mischievous Lookout", mods...)
	})

func init() {
	effects.Register(effects.Spec{
		OracleID:     "e53dfa22-2afb-4cd7-a604-553c4e257c54",
		Name:         "Mischievous Lookout",
		Completeness: effects.CompletenessFull,
		CastPermissions: []game.CastPermission{{
			Zone:     game.ZoneGraveyard,
			CastOnly: true,
			Filter:   game.PermissionFilter{NonLandPermanentOnly: true, NoncreatureOnly: true, NonAuraOnly: true},
			PerType:  []string{game.PermissionTypePermanent},
			Timing:   game.TimingYourTurnOnly,
			FollowUp: mischievousLookoutFollowUp,
			Label:    "Once during each of your turns, cast a noncreature, non-Aura permanent spell from your graveyard (Mischievous Lookout)",
		}},
	})
}
