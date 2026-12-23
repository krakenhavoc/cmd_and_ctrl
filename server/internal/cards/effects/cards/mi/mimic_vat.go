package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mimic Vat — Artifact {3}:
//
//	"Imprint — Whenever a nontoken creature dies, you may exile that
//	 card. If you do, return each other card exiled with this artifact
//	 to its owner's graveyard.
//	 {3}, {T}: Create a token that's a copy of a card exiled with this
//	 artifact. It gains haste. Exile it at the beginning of the next end
//	 step."
//
// The imprint is a "may" on any nontoken creature's death, whoever
// controlled it. The exile is linked to the Vat object (ExileTarget.Linked,
// CR 607.2a) and happens only while the card is still the object that died
// (CR 400.7); once it has landed, the tail returns every OTHER card linked
// to this Vat to its owner's graveyard, so at most one card is ever
// imprinted. The activated ability copies the card where it sits in exile
// (its printed copiable values, CR 707.2); haste is part of the copy's
// values (CR 707.9a) and the exile is a delayed trigger on that token
// alone (CR 603.7). With nothing imprinted it does nothing.
//
// No simplification.
func init() {
	imprint := cmdr2S47VatImprint()
	effects.Register(effects.Spec{
		OracleID:     "6ebdc9f3-6b23-4716-8011-48f00d7e30c8",
		Name:         "Mimic Vat",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{imprint},
		Activated: []effects.ActivatedAbility{{
			Label: "{3}, {T}: Create a token that's a copy of a card exiled with this artifact. It gains haste. Exile it at the beginning of the next end step.",
			Cost:  effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			// A hasty creature token that can block this turn.
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ref, ok := ctx.SourceRef()
				if !ok {
					return nil
				}
				linked := g.ExiledWithForEffect(game.PermissionCardRef(ref))
				if len(linked) == 0 {
					return nil
				}
				return effects.TrekB40CreateCopyExiledAtNextEndStep(ctx, item.Controller,
					linked[len(linked)-1].InstanceID, effects.TokenCopyGainsHaste, "Mimic Vat — exile the token")
			},
		}},
	})
}

// cmdr2S47VatImprint is Mimic Vat's imprint trigger.
func cmdr2S47VatImprint() game.TriggeredAbility {
	tail := effects.CardTail("mimic-vat/return-others", func(ctx *effects.Context, o game.TailOutcome) error {
		if !effects.OneWentThisWay(o) {
			return nil
		}
		ref, ok := ctx.SourceRef()
		if !ok {
			return nil
		}
		var others []uuid.UUID
		for _, c := range ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref)) {
			if c.InstanceID != o.IDs[0] {
				others = append(others, c.InstanceID)
			}
		}
		for _, id := range others {
			if err := ctx.Game.PutIntoGraveyardForEffect(id); err != nil {
				return err
			}
		}
		return nil
	})
	// #7487: the prompt shows the card that died.
	return effects.OptionalAboutIt(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
		dead, ok := effects.DiedCreature(ev, g)
		return ok && !dead.IsToken()
	}, "Mimic Vat — exile that card; if you do, return each other card exiled with this artifact to its owner's graveyard",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			dead := item.Trigger.Event.CardID
			if !effects.DiedCardStillInGraveyard(ctx, dead) {
				return nil
			}
			return effects.ExileTarget{Target: dead, Linked: true, ThenTail: ctx.ItemTail(tail)}.Apply(ctx)
		}), "Mimic Vat — exile that card?")
}
