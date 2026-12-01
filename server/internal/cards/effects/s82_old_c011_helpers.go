package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c011_helpers.go — shared bodies of the S82 older-set gap batch c011.

// EmbodimentAnimateLand is the Embodiments' landfall body: "target land you
// control becomes a 3/3 Elemental creature with haste until end of turn. It's
// still a land." (Oath of the Gatewatch). The land gains the Creature type and
// the Elemental subtype, base power and toughness 3/3 and haste, keeping its
// land type and abilities; a target that is no longer legal gets nothing (CR
// 608.2b).
func EmbodimentAnimateLand(g *game.Game, item *game.StackItem, name string) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return ScopedEffectFor{
		Target: id,
		Mods: []game.Mod{
			game.AddTypesMod("Creature"),
			game.AddSubtypesMod(g.TextReaderForEffect(item).TextSubtypes("Elemental")...),
			game.SetBasePowerMod(3),
			game.SetBaseToughnessMod(3),
			game.AddKeywordsMod("haste"),
		},
		Duration: DurationUntilEndOfTurn(ctx),
		Label:    name + " — a 3/3 Elemental creature with haste until end of turn",
	}.Apply(ctx)
}
