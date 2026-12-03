package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Otaria — Plane — Dominaria (Planechase Anthology):
//
//	"Instant and sorcery cards in graveyards have flashback. The
//	 flashback cost is equal to the card's mana cost. (Its owner may cast
//	 the card from their graveyard for its mana cost. Then they exile it.)
//	 Whenever chaos ensues, take an extra turn after this one."
//
// The first ability is a standing cast permission over graveyards given to
// EACH player (CastPermission.EachPlayer, #5904), not only the planar
// controller: "Its owner may cast the card". The card in the graveyard is
// judged, not the spell (CardInZone), and the flashback exile rider is the
// permission's ExileOnResolution (CR 702.34a), as Lier, Disciple of the
// Drowned's. The chaos ability's "you" is the planar controller (CR 901.6).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "29e3371d-aa41-46a9-921a-96565be47eff",
		Name:         "Otaria",
		Completeness: effects.CompletenessFull,
		CastPermissions: []game.CastPermission{{
			Zone:              game.ZoneGraveyard,
			Filter:            game.PermissionFilter{CardInZone: true, InstantOrSorceryOnly: true},
			AltCostKey:        "flashback",
			ExileOnResolution: true,
			EachPlayer:        true,
			Label:             "Flashback — its mana cost (Otaria)",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Otaria — take an extra turn after this one", effects.YouTakeAnExtraTurnEffect),
		},
	})
}
