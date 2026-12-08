package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// NeonGraveyardOracle is Neon Graveyard's oracle ID.
const NeonGraveyardOracle = "6c427bd7-c40d-4185-ad6b-5fce372128de"

// Neon Graveyard — Plane — Las Vegas (Unknown Event playtest, S82 GAP9
// seam S9-16, #6479):
//
//	"During your turn, for each color, you may cast a spell of that color
//	 from your graveyard. If a spell cast this way would be put into a
//	 graveyard, exile it instead. If you cast a permanent spell this way,
//	 it enters with a finality counter on it.
//	 When chaos ensues, add {W}{U}{B}{R}{G}. Spend this mana only to cast
//	 spells from your graveyard."
//
// A plane (ADR 0216 §6): its static functions from the command zone and
// "you" is the planar controller (CR 901.6, 901.7). The first ability is
// Muldrotha's derived permission over the graveyard with a per-COLOUR
// budget (game.ColorPermissionTypes): each cast spends one colour the
// spell has, the caster's choice for a multicoloured spell, so a
// colourless spell is never opened. The budget is kept per granting
// object and empties as each turn begins. The cast pays the spell's mana
// cost, under the granted-cost key that carries the permission's riders
// onto the spell (Mission Briefing's shape). The spell is exiled instead of
// going to a graveyard however it gets there (ExileInsteadOfGraveyard),
// and a permanent spell enters with a finality counter
// (EntersWithCountersPermanent). The chaos ability's mana carries the
// graveyard-cast tag (ManaRestrictCastFromGraveyard), so it pays for a
// spell cast from a graveyard and nothing else.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     NeonGraveyardOracle,
		Name:         "Neon Graveyard",
		Completeness: effects.CompletenessFull,
		CastPermissions: []game.CastPermission{{
			Zone:                        game.ZoneGraveyard,
			AltCostKey:                  game.AltCostKeyGrantedCost,
			Filter:                      game.PermissionFilter{NonLandOnly: true},
			PerType:                     game.ColorPermissionTypes,
			Timing:                      game.TimingYourTurnOnly,
			CastOnly:                    true,
			ExileInsteadOfGraveyard:     true,
			EntersWithCounterKind:       game.CounterFinality,
			EntersWithCounters:          1,
			EntersWithCountersPermanent: true,
			Label:                       "Cast a spell of each color from your graveyard (Neon Graveyard)",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Neon Graveyard — add {W}{U}{B}{R}{G}; spend this mana only to cast spells from your graveyard",
				effects.Do(effects.AddMana{Produced: "{W}{U}{B}{R}{G}", Restrictions: []string{effects.ManaRestrictCastFromGraveyard}})),
		},
	})
}
