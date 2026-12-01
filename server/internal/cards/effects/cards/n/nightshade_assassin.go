package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nightshade Assassin — Creature — Human Assassin {2}{B}{B} 2/1 (Commander 2019, S82 older-set gap c007, #5517):
//
//	"First strike
//	 When this creature enters, you may reveal X black cards in your hand. If
//	 you do, target creature gets -X/-X until end of turn.
//	 Madness {1}{B}"
//
// The target is chosen as the trigger goes on the stack (CR 603.3d). On resolution
// the controller picks any number of the black cards in their hand (the choice is X;
// choosing none is declining, CR 608.2c) and they are revealed, then the target gets
// -X/-X until end of turn if it is still legal. With no black card in hand nothing
// is asked. Madness is the engine's keyword (CR 702.35).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "370c5e5f-709b-415b-9b65-3f224d6ef1c7",
		Name:            "Nightshade Assassin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Madness:         "{1}{B}",
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Nightshade Assassin — you may reveal X black cards in your hand; target creature gets -X/-X until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						if len(ctx.LegalTargets()) == 0 {
							return nil
						}
						var black []uuid.UUID
						for _, id := range effects.AllHandCardIDs(g, item.Controller) {
							if c, ok := g.LookupCardForEffect(id); ok && c.HasColor(ctx.TextColor("B")) {
								black = append(black, id)
							}
						}
						if len(black) == 0 {
							return nil
						}
						g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
							Chooser:    item.Controller,
							FromPlayer: item.Controller,
							Source:     item.SourceCardID,
							Question:   "Nightshade Assassin — reveal X black cards in your hand (X = the number you reveal)",
							Cards:      black,
							Min:        0,
							Max:        len(black),
							ThenKey:    nightshadeAssassinReveal,
							LiveZone:   game.ZoneHand,
							Asked:      game.NewAskedItem(item),
						})
						return nil
					}),
				effects.TargetCreature("target creature")),
		},
	})
}

// nightshadeAssassinReveal is the answer: the picked black cards are revealed and
// the target gets -X/-X. An on-disk key: never renamed, never reused.
var nightshadeAssassinReveal = effects.AskedPickRule("choose-cards/old-c007-nightshade-assassin-reveal", nil,
	func(ctx *effects.Context, r game.CardsChosen) error {
		x := len(r.Picked)
		if !r.Answered || x == 0 {
			return nil
		}
		if err := (effects.RevealCards{Player: r.Chooser, Cards: r.Picked, Reason: "Nightshade Assassin — reveal X black cards"}).Apply(ctx); err != nil {
			return err
		}
		legal := ctx.LegalTargets()
		if len(legal) == 0 {
			return nil
		}
		return effects.BoostUntilEOT{Target: legal[0].ID, Power: -x, Toughness: -x, Label: "Nightshade Assassin — -X/-X until end of turn"}.Apply(ctx)
	})
