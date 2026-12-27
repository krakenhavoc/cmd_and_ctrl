package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// OldB351TappedAttackingTokenLikeTheAttacker is "create a <template> token
// that's tapped and attacking" off an attack trigger, shared by Battle Cry
// Goblin's pack tactics and Mardu Ascendancy. The controller chooses what the
// token attacks, what the triggering creature attacked asked about first, and
// it was never declared as an attacker (CR 508.4), so nothing that watches
// attacks sees it.
func OldB351TappedAttackingTokenLikeTheAttacker(name, template string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		return TappedAttackingTokensOfYourChoice(NewContext(g, item), name, TokenCard(template), 1)
	}
}
