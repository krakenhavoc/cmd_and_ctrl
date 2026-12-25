package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// sAnS mERcY — pLAnE — sECreT LaIR (Secret Lair planes, GAP7 seam S7-02,
// #6479):
//
//	"wHeN YoU pLAnESWalK tO tHIs pLAnE, eACh pLAyER cHoOSeS a nOnBlACk
//	 cREaTuRE tHEy cONtrOl. dEsTRoy tHOsE cREatUReS.
//	 wHeNEveR cHoAS EnSUEs, pERfoRm tHe foLLowiNG pROceSs X tiMEs, wHErE X
//	 iS tHe nUmBEr oF tImeS yOU'vE roLLeD tHe PlaNAr diE tHIs tuRN. eAcH
//	 oPPonENt LOseS 3 LiFE uNLeSs tHAt pLAyEr sAcRiFicEs A nOnLaND
//	 pErManENt OR diSCaRds a cArD."
//
// A plane (ADR 0216 slice 4); its type line's case is the card's own (the
// planar readers ignore case, seam S7-02). The planeswalk ability is
// "each player chooses one, then destroy the chosen" at once. The chaos
// ability is Torment of Hailfire's punisher, repeated X times, X the
// planar controller's rolls of the planar die this turn read as it
// resolves (special action and effect rolls alike); chaos from an effect
// on a turn with no roll does nothing.
//
// No simplification.
func init() {
	effects.RegisterPunisher(sansMercyPunisher, "sans-mercy")
	effects.Register(effects.Spec{
		OracleID:     "acda5786-0a30-4fc4-accb-dd3485d11336",
		Name:         "sAnS mERcY",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithSweep(effects.WhenYouPlaneswalkToThis("sAnS mERcY — each player chooses a nonblack creature they control; destroy those creatures",
				func(g *game.Game, item *game.StackItem) error {
					return effects.EachPlayerChoosesOneThenDestroy(g, item, effects.And(effects.Creature(), effects.NonBlack()),
						"sAnS mERcY — choose a nonblack creature you control to destroy")
				}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}),
			effects.WheneverChaosEnsues("sAnS mERcY — X times: each opponent loses 3 life unless they sacrifice a nonland permanent or discard a card",
				func(g *game.Game, item *game.StackItem) error {
					x := g.PlanarDieRolledThisTurnByForEffect(item.Controller)
					if x <= 0 {
						return nil
					}
					return sansMercyPunisher.Start(effects.NewContext(g, item), x)
				}),
		},
	})
}

var sansMercyPunisher = effects.PunisherRepeat{Name: "sAnS mERcY", Life: 3}
