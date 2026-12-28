package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// RetiredMeleeRow is the hand-written melee trigger Tifa, Martial Artist had
// before #9647, by its row key `label`. Melee is an engine keyword trigger
// (game/melee.go), so the row never triggers. It keeps its key and its place on
// the Triggered list, as RetiredFlankingRow does, because a restore point
// written before may hold that row's trigger on the stack: a missing row would
// leave it to be resolved by hand and flag the card (ADR 0041 P9, #1497). A
// restored one resolves with the keyword's count. Never add it to a new card.
func RetiredMeleeRow(label string) game.TriggeredAbility {
	row := On(game.EventAttack, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool {
		return false
	}, label, func(g *game.Game, item *game.StackItem) error {
		n := g.OpponentsAttackedThisCombat(item.Controller)
		if n == 0 || !OnBattlefield(g, item.SourceCardID) {
			return nil
		}
		return BoostUntilEOT{Target: item.SourceCardID, Power: n, Toughness: n, Label: label}.Apply(NewContext(g, item))
	})
	row.Keyword = game.KeywordMelee
	return row
}
