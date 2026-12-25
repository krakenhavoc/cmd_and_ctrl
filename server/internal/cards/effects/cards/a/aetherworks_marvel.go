package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aetherworks Marvel — Legendary Artifact {4}:
//
//	"Whenever a permanent you control is put into a graveyard, you get
//	 {E} (an energy counter).
//	 {T}, Pay six {E}: Look at the top six cards of your library. You may
//	 cast a spell from among them without paying its mana cost. Put the
//	 rest on the bottom of your library in a random order."
//
// The trigger is an EventLTB bound for a graveyard, asked of the
// permanent as it last stood under its controller
// (APermanentYouControlWasPutIntoAGraveyard, CR 603.10a): a creature you stole and sacrificed died under YOUR
// control, a bounce or an exile is not "put into a graveyard", and the
// Marvel's own death counts, because a leaves-the-battlefield ability
// looks back. A token counts too: it is put into a graveyard on its way
// out (CR 111.7). A board wipe that takes five of your permanents
// triggers it five times, as printed.
//
// The activated ability pays six energy as a cost (ADR 0129 §2) and runs
// lookAtTopAndOfferFreeCast: a PRIVATE look (only the looker knows the
// cards), a choose-up-to-one over the nonland cards, the rest to the
// bottom in a random order, and a pass-closed free cast of the pick from
// the library (free_library_cast.go). A land is not a spell, so it is
// never offered. An uncast pick goes to the bottom with the rest.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "470ec98e-120c-446d-ade6-7d80aa836b55",
		Name:         "Aetherworks Marvel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, effects.APermanentYouControlWasPutIntoAGraveyard,
				"Aetherworks Marvel — you get {E}", effects.Do(effects.GetEnergy{N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{T}, Pay six {E}: Look at the top six cards of your library. You may cast a spell from among them without paying its mana cost. Put the rest on the bottom of your library in a random order.",
			Cost:  effects.Plus(effects.TapCost(), effects.PayEnergy(6)),
			// #7941: the free cast off the top six, no mana-value cap.
			Purpose: game.Purpose{FreeCastTopCount: 6, Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.LookAtTopAndOfferFreeCast(g, ctx.Controller(), ctx.Source(), aetherworksMarvelFreeCast, 6, effects.AnySpell)
			},
		}},
	})
}

// aetherworksMarvelFreeCast is the look-and-cast pick's keyed
// continuation (#4246), so a table waiting on it is a restore point.
var aetherworksMarvelFreeCast = effects.RegisterFreeLibraryCastOffer("choose-cards/aetherworks-marvel-cast", "Aetherworks Marvel")
