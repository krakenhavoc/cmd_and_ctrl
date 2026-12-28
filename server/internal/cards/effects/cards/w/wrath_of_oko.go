package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wrath of Oko — Sorcery {2}{U}{U} (Unknown Event, S82 gap7 f080, #6479):
//
//	"All creatures lose all abilities and become green Elk creatures with base
//	 power and toughness 3/3. (This effect lasts indefinitely. Just like Oko.
//	 Unfortunately.)"
//
// Oko, Thief of Crowns's +1 for every creature on the battlefield as the spell
// resolves (CR 611.2c: the set is locked then, so a creature that arrives later
// is untouched). Each creature gets one scoped effect with no duration, pinned
// to that object (CR 400.7): layer 4 replaces its card types and creature types
// with "creature — Elk", layer 5 makes it green, layer 6 removes every ability,
// layer 7b sets its base power and toughness to 3/3, so counters and pumps
// still apply on top.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "71372308-5fe1-4e45-a683-f3fae64d9e0a",
		Name:         "Wrath of Oko",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, c := range effects.MatchingBattlefield(ctx, effects.Creature()) {
				mods := []game.Mod{
					game.SetTypesMod([]string{"Creature"}, ctx.TextSubtypes("Elk")),
					game.SetColorsMod(ctx.TextColors("G")...),
					game.LoseAllAbilitiesMod(),
				}
				mods = append(mods, game.SetBasePTMods(3, 3)...)
				if err := (effects.ScopedEffectFor{
					Target:   c.InstanceID,
					Mods:     mods,
					Duration: game.IndefiniteDuration(),
					Label:    "Wrath of Oko — loses all abilities, becomes a green Elk 3/3",
				}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
