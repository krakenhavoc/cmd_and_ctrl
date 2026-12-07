package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Razor Demon — Creature — Demon {1}{B}{B}, 7/7 (Alchemy: Duskmourn, Arena;
// S82 gap7 batch f208, #6479):
//
//	"When you cast this spell, target opponent drafts a card from Razor
//	 Demon's spellbook. They may cast that card without paying its mana cost.
//	 Flying
//	 Ward—Discard a card."
//
// The cast trigger (it goes on the stack above the spell, CR 603.3) targets an
// opponent, who is the one that drafts (S7-18, spellbooks.go: DraftFromSpellbook
// with For): they see the three random cards and keep one, conjured into their
// own hand. The free cast is then offered to that opponent as the trigger
// resolves (CR 608.2g, 118.9): the card's own timing is waived, its additional
// costs and targets are not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5bacbb8c-80d2-4127-93fe-e4d71e27a21d",
		Name:            "Razor Demon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouCastThisSpell("Razor Demon — target opponent drafts a card from Razor Demon's spellbook; they may cast it without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.OpponentTarget(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return effects.DraftFromSpellbook{
						Book: effects.CheckSpellbook("Razor Demon"), Player: opp,
						ThenTail: razorDemonCast, Carry: []uuid.UUID{opp},
					}.Apply(ctx)
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
			effects.Ward(effects.WardDiscard(1), "Razor Demon — ward, discard a card"),
		},
	})
}

// razorDemonCast offers the drafting opponent the free cast of the card they
// kept. An on-disk key: never renamed, never reused.
var razorDemonCast = effects.CardTail("spellbook/razor-demon-cast", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	opp := o.Tail.Carry[0]
	perm := ctx.Game.FreeCastFromHandPermission(opp, ctx.Source(), "Razor Demon")
	candidates := effects.FreeCastCandidates(ctx.Game, &perm, o.IDs)
	if len(candidates) == 0 {
		return nil
	}
	ctx.Game.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      opp,
		Source:       ctx.Source(),
		Reason:       "Razor Demon",
		Cards:        candidates,
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Don't cast it",
	})
	return nil
})
