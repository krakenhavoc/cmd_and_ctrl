package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_f072_helpers.go — shared pieces for gap7 batch f072 (#6479).

// BearForcePilotVehicleToken is The Bear Force Pilot's 0/0 colorless artifact
// Vehicle token with flying, "This creature gets +1/+1 for each Bear you
// control." and crew 2.
func BearForcePilotVehicleToken() game.Card {
	return TokenFromCatalog(PrintedBearForcePilotVehicleToken)
}

// PrintedBearForcePilotVehicleToken is that Vehicle as PRINTED. Its slug is an
// on-disk identity and is never renamed.
func PrintedBearForcePilotVehicleToken() TokenTemplate {
	return TokenTemplate{
		Slug: "vehicle-bear-force-pilot",
		Card: game.Card{
			Name:     "Vehicle",
			TypeLine: "Token Artifact — Vehicle",
			Keywords: []string{"flying"},
		},
		Static: []game.StaticAbility{
			PumpSelfCreatureOrAttachedPer(1, 1, func(g *game.Game, source *game.Card) int {
				return CountControlled(g, source.Controller, func(c game.Card) bool { return c.HasSubtypeWord("Bear") })
			}),
		},
		Activated: []game.ActivatedAbilityShape{crewTokenAbility("Vehicle", 2)},
		Text:      "Flying\nThis creature gets +1/+1 for each Bear you control.\nCrew 2",
	}
}
