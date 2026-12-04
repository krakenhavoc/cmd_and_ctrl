package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f146_helpers.go — shared bodies for the Contraptions of S82
// GAP7 batch f146 (#6479).

// GreatestPowerYouControlNow is "the greatest power among creatures you
// control", read now through the layers (CR 608.2h): the effect's
// controller's creatures, 0 with none.
func GreatestPowerYouControlNow(ctx *Context) int {
	best := 0
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.IsCreature() {
			best = max(best, c.CurrentPower())
		}
	}
	return best
}

// PrintedGap7F146FaerieSpy is the 1/1 blue Faerie Spy creature token Faerie
// Aerie makes, with flying, haste and "Whenever this token deals combat
// damage to a player, draw a card." (the printed token of Unstable).
// Its slug is an on-disk identity: never renamed, never reused.
func PrintedGap7F146FaerieSpy() TokenTemplate {
	return TokenTemplate{
		Slug: "faerie-spy",
		Card: game.Card{
			Name:      "Faerie Spy",
			TypeLine:  "Token Creature — Faerie Spy",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"U"},
			Keywords:  []string{"flying", "haste"},
		},
		Triggered: []game.TriggeredAbility{
			WheneverThisDealsCombatDamageToAPlayer("Faerie Spy — draw a card", Do(DrawCards{N: 1})),
		},
		Text: "Whenever this token deals combat damage to a player, draw a card.",
	}
}

// FaerieAerieTokens is Faerie Aerie's body: two Faerie Spy tokens, exiled
// together at the beginning of the next end step (one delayed trigger, CR
// 603.7, over both).
func FaerieAerieTokens(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	made, err := g.CreateTokensForEffect(ctx.Controller(), ctx.TextToken(TokenFromCatalog(PrintedGap7F146FaerieSpy)), 2, game.TokenEntryOptions{})
	if err != nil || len(made) == 0 {
		return err
	}
	return ScheduleDelayedTrigger{
		At:         game.StepEnd,
		Controller: ctx.Controller(),
		Label:      "Faerie Aerie — exile the Faerie Spy tokens",
		Cards:      made,
		Body:       ExileListedCardsBody,
	}.Apply(ctx)
}

// DestroyFirstTargetThenAssemble is "Destroy target <permanent>. Assemble a
// Contraption." (Finders, Keepers, First Pick): the destruction of the
// first legal target, then one assemble that does not depend on it.
func DestroyFirstTargetThenAssemble(item *game.StackItem, ctx *Context) error {
	if err := DestroyFirstLegalCardTarget(ctx.Game, item); err != nil {
		return err
	}
	return Assemble{N: 1}.Apply(ctx)
}
