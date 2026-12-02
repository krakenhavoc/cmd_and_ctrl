package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d017_helpers.go — shapes Odyssey gap batch d017 (#5613) prints
// more than once or that a card file may not declare for itself.

// OldD017NamedInAllGraveyards is "the number of cards named <name> in all
// graveyards" (Muscle Burst, Nantuko Shrine), counted as the spell or trigger
// resolves.
func OldD017NamedInAllGraveyards(ctx *Context, name string) int {
	n := 0
	for _, id := range TablePlayers(ctx) {
		n += S82OldB276NamedInGraveyard(ctx.Game, id, name)
	}
	return n
}

// OldD017SacrificeUnlessDiscardAtRandom is "When this creature enters,
// sacrifice it unless you discard a card at random" (Balduvian Horde, Minotaur
// Explorer): "unless you discard" is "you may discard a card at random; if you
// don't, sacrifice it" (CR 118.12a), and a player with an empty hand cannot.
func OldD017SacrificeUnlessDiscardAtRandom(label string) game.TriggeredAbility {
	return WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
		cost, action := RandomDiscardPayment(1).Prompt()
		return UpkeepPayUnless{
			Chooser:  item.Controller,
			Cost:     cost,
			Action:   action,
			Question: label,
			Else:     oldD017SacrificeIt,
		}.Apply(NewContext(g, item))
	})
}

// oldD017SacrificeIt is the declined branch: the entering permanent is sacrificed.
// An on-disk key: never renamed, never reused.
var oldD017SacrificeIt = PayUnlessBranches("pay-unless/old-d017-sacrifice-it", nil,
	func(ctx *Context, r game.PayUnlessAnswer) error {
		return SacrificePermanent{Target: r.Source}.Apply(ctx)
	})
