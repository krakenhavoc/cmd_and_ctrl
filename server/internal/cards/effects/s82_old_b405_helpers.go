package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// "until/four-land-cards" is the stop clause of the mill Mirko Vosk, Mind
// Drinker and Mind Funeral used before ADR 0013's amendment of 2026-12-28. No
// card starts one now; a table saved in the middle of one still names it. An
// on-disk key.
var _ = game.RegisterMillUntil("until/four-land-cards", func(landed []game.Card, _ int) bool {
	return landsAmong(landed) >= 4
})

// S82OldB405EnchantedAttacksOrBlocksLoseLife is "Whenever enchanted creature
// attacks or blocks, its controller loses N life" (Sinister Possession; the
// sibling Contaminated Bond is the same shape for 3). The enchanted creature
// is the event's creature: an attack event names it, and a block event names
// the blocker, once per block declaration (Amount <= 1, so a creature that
// blocks two attackers triggers once). Its controller is read as it is now,
// or as it last existed if it has left (CR 608.2h).
func S82OldB405EnchantedAttacksOrBlocksLoseLife(label string, n int) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, OldB484EnchantedAttacksOrBlocks, label,
		func(g *game.Game, item *game.StackItem) error {
			loser, ok := TriggeringPermanentsController(g, item)
			if !ok {
				return nil
			}
			return g.ChangePlayerLifeForEffect(item.SourceCardID, loser, -n)
		})
}
