package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sisters of Stone Death Avatar — Vanguard (MTGO Vanguard, hand +1, life -5):
//
//	"Each creature you control must be blocked if able.
//	 {4}: Exile target creature that's blocking a creature you control."
//
// A static and an activated ability of a vanguard, working from its owner's
// command zone (CR 902.7, ADR 0232). The static gives each creature its owner
// controls the "must be blocked if able" requirement (CR 509.1c). The
// activation targets a creature that is blocking, as a blocker (CR 506.4),
// any creature its owner controls (CR 509.1a), including a second one an
// additional-block effect has it block. A creature that stopped blocking by
// resolution is an illegal target (CR 608.2b). No simplification.
func init() {
	must := effects.BlockRequirementWhere(game.BlockRequirementMustBeBlocked, effects.CreaturesYouControl)
	must.Label = "Each creature you control must be blocked if able."
	effects.Register(effects.Spec{
		OracleID:     "0415bb62-819c-4c42-bc76-b9cfa9f5bb51",
		Name:         "Sisters of Stone Death Avatar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{must},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}: Exile target creature that's blocking a creature you control.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
			Cost:    effects.ManaCost("{4}"),
			Targets: effects.TargetCreature("target creature that's blocking a creature you control", sistersAvatarBlockingMine),
			Effect:  effects.ExileFirstTarget,
		}},
	})
}

// sistersAvatarBlockingMine is "creature that's blocking a creature you
// control": it blocks an attacker the controller controls.
func sistersAvatarBlockingMine(g *game.Game, you uuid.UUID, c game.Card) bool {
	if !c.IsCreature() {
		return false
	}
	for _, id := range append([]uuid.UUID{c.BlockingTarget}, c.AlsoBlocking...) {
		if id == uuid.Nil {
			continue
		}
		if a, ok := g.LookupCardForEffect(id); ok && a.IsCreature() && a.Controller == you {
			return true
		}
	}
	return false
}
