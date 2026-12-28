package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gitrog, Horror of Zhava — Legendary Creature — Frog Horror {2}{B}{G}, 6/6
// (Alchemy: Innistrad, S82 gap8 g004, #6479):
//
//	"Menace
//	 At the beginning of each combat, if Gitrog, Horror of Zhava is untapped,
//	 any opponent may sacrifice a nontoken creature. If they do, tap Gitrog,
//	 Horror of Zhava, then seek a land card and put it onto the battlefield
//	 tapped.
//	 Whenever a land enters under your control, it perpetually gains "{B}{G},
//	 {T}, Sacrifice this land: Draw a card.""
//
// The first ability is Innocent Traveler's any-opponent offer (ADR 0150): each
// opponent in turn order from the active player is asked until one sacrifices a
// nontoken creature (PermanentQuery.Nontoken), and the "if" is intervening
// (CR 603.4), so Gitrog must be untapped as the combat begins and as the
// ability resolves. If a player does, Gitrog is tapped (only while it is still
// that permanent, CR 400.7) and its controller seeks a land, put onto the
// battlefield tapped; the seek happens whether or not Gitrog is still around.
// The land's perpetual grant is a bundle this card registers (ADR 0093): a
// land that enters later gets it from the trigger, and it stays with the card
// in every zone.
//
// No simplification.
var gitrogTaken = effects.AnyPlayerConsequences("any-player/gap8-g004-gitrog-tap-seek-land",
	func(ctx *effects.Context, _ game.AnyPlayerAnswer) error {
		if effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
			if err := (effects.TapTarget{Target: ctx.Item.SourceCardID}).Apply(ctx); err != nil {
				return err
			}
		}
		return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsLand() }, Dest: game.ZoneBattlefield, Tapped: true}.Apply(ctx)
	}, nil, nil)

func init() {
	const key = "gitrog-horror-of-zhava/draw-from-land"
	const text = "{B}{G}, {T}, Sacrifice this land: Draw a card."
	effects.Register(effects.Spec{
		OracleID:        "04ea8ccf-e565-4f4e-b842-56e7fac5679f",
		Name:            "Gitrog, Horror of Zhava",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Purpose:         game.Purpose{Tutors: 1},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{B}{G}"), effects.TapCost(), effects.SacrificeThis()),
				Effect:  effects.Do(effects.DrawCards{N: 1}),
			}},
			Text: text,
		}},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "Gitrog, Horror of Zhava is untapped", Test: func(ctx *effects.Context) bool {
				self, ok := ctx.SourcePermanent()
				return ok && !self.Tapped
			}}, effects.AtBeginningOfEachCombat("Gitrog, Horror of Zhava — any opponent may sacrifice a nontoken creature; if they do, tap it and seek a land card onto the battlefield tapped",
				func(g *game.Game, item *game.StackItem) error {
					return effects.AnyPlayerPays{
						Pay: effects.SacrificePayment(1, "nontoken creature", "nontoken creatures",
							game.PermanentQuery{Types: []string{"creature"}, Nontoken: true}),
						Opponents:    true,
						Question:     "Gitrog, Horror of Zhava — sacrifice a nontoken creature? (if you do, Gitrog is tapped and its controller seeks a land)",
						AcceptLabel:  "Sacrifice a nontoken creature",
						DeclineLabel: "Don't",
						Then:         gitrogTaken,
					}.Apply(effects.NewContext(g, item))
				})),
			effects.Landfall("Gitrog, Horror of Zhava — the land perpetually gains \""+text+"\"",
				func(g *game.Game, item *game.StackItem) error {
					id := item.Trigger.Event.CardID
					ctx := effects.NewContext(g, item)
					if ctx.IsNewTriggerSubject(id) {
						return nil
					}
					return effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
