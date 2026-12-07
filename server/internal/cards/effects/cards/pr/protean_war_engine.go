package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Protean War Engine — Artifact — Vehicle {R}{W}, 0/4 (Alchemy: Dominaria
// United, Arena; S82 gap7 batch f208, #6479):
//
//	"As Protean War Engine enters, draft a card from Protean War Engine's
//	 spellbook and exile it.
//	 Whenever Protean War Engine becomes crewed, until end of turn, it becomes
//	 a copy of the exiled card, except it's a Vehicle artifact in addition to
//	 its other types.
//	 Crew 3"
//
// "As this enters" is the entry slot (AsEnters, CR 614.12): the draft is the
// S7-18 seam (spellbooks.go) asked of the controller as the Engine arrives, the
// pick conjured into the hand and then exiled linked to this object (CR 607.2a,
// Game.ExileLinkedForEffect), so it is "the exiled card" for as long as this is
// the same object (CR 400.7). The crewed trigger (CR 702.122) makes the Engine a
// copy of that card until end of turn (CR 707.2, a layer-1 copy effect), with the
// exception's Artifact type and Vehicle subtype added to the copied values; with
// no exiled card (nothing was drafted) it does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b9e5f1dc-359f-4767-9d71-90766d2420b4",
		Name:         "Protean War Engine",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			return effects.DraftFromSpellbook{
				Book: effects.CheckSpellbook("Protean War Engine"), ThenTail: proteanWarEngineExile,
			}.Apply(effects.KeyedContext(ctx.Game, card.Controller, card.InstanceID))
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 3",
			Cost:    effects.CrewCost(3),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Protean War Engine"),
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenBecomesCrewed("Protean War Engine — until end of turn, it becomes a copy of the exiled card, except it's a Vehicle artifact in addition to its other types", proteanWarEngineCopy),
		},
	})
}

// proteanWarEngineExile is "and exile it": the drafted card, in the hand, is
// exiled linked to this Engine. An on-disk key: never renamed, never reused.
var proteanWarEngineExile = effects.CardTail("spellbook/protean-war-engine-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	self := ctx.Source()
	if _, ok := ctx.Game.LookupCardForEffect(self); !ok {
		return nil
	}
	return ctx.Game.ExileLinkedForEffect(game.ObjectRef{ID: self, Epoch: ctx.Game.ObjectEpochForEffect(self)}, o.IDs[0])
})

// proteanWarEngineCopy is the crewed trigger's body.
func proteanWarEngineCopy(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	src, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	exiled := g.ExiledWithForEffect(game.PermissionCardRef(src))
	if len(exiled) == 0 {
		return nil
	}
	return effects.BecomeCopy{
		Targets:  []uuid.UUID{ctx.Source()},
		Of:       exiled[len(exiled)-1].InstanceID,
		Duration: effects.CopyUntilEndOfTurn,
		Except: func(v *game.PrintedValues) {
			v.AddCardType("Artifact")
			v.AddSubtype("Vehicle")
		},
		Label: "Protean War Engine — a copy of the exiled card",
	}.Apply(ctx)
}
