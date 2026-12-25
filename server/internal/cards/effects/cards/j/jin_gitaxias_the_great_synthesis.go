package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jin-Gitaxias // The Great Synthesis — a transforming Praetor whose
// back face is a Saga.
//
// Front face, Legendary Creature — Phyrexian Praetor {3}{U}{U}, 5/5:
//
//	"Ward {2}
//	 Whenever you cast a noncreature spell with mana value 3 or greater,
//	 draw a card.
//	 {3}{U}: Exile Jin-Gitaxias, then return it to the battlefield
//	 transformed under its owner's control. Activate only as a sorcery
//	 and only if you have seven or more cards in hand."
//
// Back face, Enchantment — Saga:
//
//	"(As this Saga enters and after your draw step, add a lore counter.)
//	 I — Draw cards equal to the number of cards in your hand. You have
//	     no maximum hand size for as long as you control this Saga.
//	 II — Return all non-Phyrexian creatures to their owners' hands.
//	 III — You may cast any number of spells from your hand without
//	     paying their mana costs. Exile this Saga, then return it to the
//	     battlefield (front face up)."
//
// The flip is ExileAndReturnTransformed (ADR 0079's second verb, as Crystal
// Fragments): two zone changes and a new object, so the Saga enters with its
// first lore counter and chapter I. The back face registers under
// "<oracle_id>#1". The cast trigger reads the spell's mana value with its
// announced X (CR 202.3e), through ManaValueGE.
//
// Chapter I draws as many cards as are in hand when it resolves. Chapter II
// bounces every creature that is not a Phyrexian, yours included, tokens
// ceasing to exist; "Phyrexian" is OfCreatureType, so a changeling is one.
// Chapter III grants each nonland card in hand a free cast ("cast", so a land
// is left out) for as long as the holder keeps priority, the engine's
// standing model for "cast it during the resolution" (ADR 0066), and then
// exiles the Saga and returns it to the battlefield front face up as a new
// object under its owner's control, which is Jin-Gitaxias with no counters.
//
// Chapter I's second sentence is a continuous effect the resolving ability
// CREATES, not a static of the Saga (ADR 0113's amendment of 2026-10-13,
// #3247): game.GrantHandSizeForEffect with the source-bound duration "for as
// long as you control this Saga" (CR 611.2b, DurationWhileYouControlSource).
// So a chapter I that is countered or stifled leaves nothing behind, a Saga
// that left before the chapter resolved starts no effect at all, and the
// effect ends the moment the Saga leaves or changes controller. Chapter III's
// flicker returns the Saga as a new object (CR 400.7), which also ends it.
func init() {
	effects.Register(effects.Spec{
		OracleID:     JinGitaxiasOracleID,
		Name:         "Jin-Gitaxias",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Jin-Gitaxias — ward {2}"),
			effects.WheneverYouCast(effects.And(effects.Noncreature(), effects.ManaValueGE(3)),
				"Jin-Gitaxias — draw a card",
				effects.Do(effects.DrawCards{N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{3}{U}: Exile Jin-Gitaxias, then return it to the battlefield transformed under its owner's control. " +
				"Activate only as a sorcery and only if you have seven or more cards in hand.",
			Cost:         effects.ManaCost("{3}{U}"),
			SorcerySpeed: true,
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				p := g.PlayerByIDForEffect(controller)
				return p != nil && p.Hand != nil && p.Hand.Size() >= 7
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.ExileAndReturnTransformed{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
			},
		}},
	})

	effects.Register(effects.Spec{
		OracleID:     JinGitaxiasOracleID + "#1",
		Name:         "The Great Synthesis",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel("The Great Synthesis", 1, "draw cards equal to the number of cards in your hand"),
				// The hand size waits for a prompt the draws ask (a dredge offer; CR 608.2c, #4155).
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						n := 0
						if p := ctx.Game.PlayerByIDForEffect(ctx.Item.Controller); p != nil && p.Hand != nil {
							n = p.Hand.Size()
						}
						return effects.DrawCards{Player: ctx.Item.Controller, N: n}.Apply(ctx)
					}),
					effects.Instruction(func(ctx *effects.Context) error {
						item := ctx.Item
						// "for as long as you control this Saga": with no
						// duration (the Saga gone, or a new object) the effect
						// never begins (CR 611.2b).
						d, ok := effects.DurationWhileYouControlSource(ctx, item.SourceCardID, item.Controller)
						if !ok {
							return nil
						}
						return ctx.Game.GrantHandSizeForEffect(item.Controller, game.HandSizeNoMaximum, 0,
							"The Great Synthesis — no maximum hand size", item.SourceCardID, d)
					}),
				)),
			effects.TriggerWithPurpose(effects.ChapterTrigger(2, effects.SagaChapterLabel("The Great Synthesis", 2, "return all non-Phyrexian creatures to their owners' hands"),
				func(g *game.Game, item *game.StackItem) error {
					return effects.BounceAllMatching{Match: effects.And(effects.Creature(), effects.Not(effects.OfCreatureType("Phyrexian")))}.Apply(effects.NewContext(g, item))
				}), game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepBounce, SparesSubtype: "Phyrexian"}}),
			effects.ChapterTrigger(3, effects.SagaChapterLabel("The Great Synthesis", 3, "cast any number of spells from your hand free, then exile this Saga and return it front face up"),
				greatSynthesisChapterThree),
		},
	})
}

// greatSynthesisKey is the alternative-cost key the chapter III grant
// synthesises (CastPermission.AlternativeCostFor): an on-disk identity,
// never renamed.
const GreatSynthesisKey = "great-synthesis-free"

const JinGitaxiasOracleID = "b70c3adb-64ba-49ea-bcf6-6406a58cb453"

// greatSynthesisChapterThree grants a free cast over every nonland card in
// the controller's hand, then flickers the Saga. The flicker returns a
// double-faced card front face up (CR 712.14a), so it needs no
// "transformed" flag.
//
// #4250: the casts are made during the chapter's resolution, through the
// resolution_cast prompt over the hand (CR 608.2g), each its own answer
// until the player declines or none is left, and the flicker is the
// prompt's continuation (greatSynthesisFlicker), run once it is answered.
// So the Saga is exiled and returned AFTER the casts, as printed: the
// returned Jin-Gitaxias does not see the free spells cast.
func greatSynthesisChapterThree(g *game.Game, item *game.StackItem) error {
	effects.OfferFreeHandCastsOf(g, item.Controller, item.SourceCardID, "The Great Synthesis",
		effects.FreeCastHandCandidates(g, item.Controller, effects.AnySpell),
		func(id uuid.UUID) bool { return greatSynthesisGrant(g, item, id) }, greatSynthesisFlicker)
	return nil
}

// greatSynthesisFlicker is chapter III's last sentence, "Exile this Saga,
// then return it to the battlefield (front face up)", once the casts are
// made. An on-disk key, never renamed.
var greatSynthesisFlicker = game.RegisterChooseCardsThen("resolution-cast/great-synthesis-flicker",
	func(g *game.Game, r game.CardsChosen) error {
		item := &game.StackItem{Controller: r.Chooser, SourceCardID: r.Source}
		return effects.Flicker{Target: r.Source, Controller: r.Chooser}.Apply(effects.NewContext(g, item))
	})

// greatSynthesisGrant stamps chapter III's free cast over one hand card.
func greatSynthesisGrant(g *game.Game, item *game.StackItem, id uuid.UUID) bool {
	return g.GrantCastPermissionOverCardForEffect(id, game.CastPermission{
		Player:      item.Controller,
		AltCostKey:  GreatSynthesisKey,
		Cost:        "{0}",
		CastOnly:    true,
		Timing:      game.TimingFlash,
		LapseOnPass: game.LapseStaysInHand,
		Source:      item.SourceCardID,
		SourceName:  "The Great Synthesis",
		Label:       "The Great Synthesis — cast it without paying its mana cost",
	})
}
