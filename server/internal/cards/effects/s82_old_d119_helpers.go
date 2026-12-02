package effects

import (
	"regexp"
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD119CounterActivatedAbilityThenDraw is "Counter target activated ability.
// Draw a card." (Bind, Squelch): the counter does nothing when the ability has
// gone, and the draw happens only if the target was still legal as the spell
// resolved (CR 608.2b).
func OldD119CounterActivatedAbilityThenDraw(item *game.StackItem, ctx *Context) error {
	if _, ok := ctx.ClauseTarget(0); !ok {
		return nil
	}
	if err := CounterTheTargetSpell(item, ctx); err != nil {
		return err
	}
	return DrawCards{N: 1}.Apply(ctx)
}

var oldD119BushidoLabel = regexp.MustCompile(` — bushido (\d+)$`)

// OldD119BushidoPoints is the number of points of bushido `c` has: the sum
// over its Bushido abilities, printed or granted (CR 702.45b, each instance
// counts), read off the abilities it has now.
func OldD119BushidoPoints(c game.Card) int {
	n := 0
	for _, t := range game.TriggersForCard(c) {
		if m := oldD119BushidoLabel.FindStringSubmatch(t.Key); m != nil {
			v, _ := strconv.Atoi(m[1])
			n += v
		}
	}
	return n
}

// OldD119LandsYouControl counts the lands `player` controls.
func OldD119LandsYouControl(g *game.Game, item *game.StackItem) int {
	return CountControlled(g, item.Controller, func(c game.Card) bool { return c.IsLand() })
}
