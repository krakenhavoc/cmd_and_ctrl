package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Multifaceted Phyrexian — Legendary Creature — Phyrexian Ninja 2/4
// {2}{B}{B} (Unknown Event playtest, S82 GAP8 batch g030, seam S8-15,
// #6479):
//
//	"Protection from Elk
//	 Pay 1 life, Sacrifice another creature: Target creature an opponent
//	 controls becomes a 3/3 green Elk creature. (This effect lasts
//	 indefinitely.)
//	 Fixed commander ninjutsu — {B}{B}, Discard a card (It's like
//	 commander ninjutsu, but the commander tax applies. Sorry, but I
//	 learned from Yuriko.)"
//
// The Elk ability sets the target's card type to creature, its creature
// type to Elk, its colour to green and its base power and toughness to
// 3/3, for the rest of the game; it keeps its abilities (no "loses all
// abilities" is printed). Fixed commander ninjutsu is commander ninjutsu
// (CR 702.49d) whose cost, activated from the command zone, also carries
// the commander tax (CR 903.8): {2} more for each previous time you've
// cast it from the command zone, and the activation counts as one of
// those times for the next (FixedCommanderNinjutsu).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2e2b4009-30f5-48d9-8fa3-534c10f7ab7a",
		Name:            "The Multifaceted Phyrexian",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from Elk"},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Pay 1 life, Sacrifice another creature: Target creature an opponent controls becomes a 3/3 green Elk creature.",
				Cost:    effects.Plus(effects.PayLife(1), effects.SacrificeAnotherN(1, "another creature", effects.Creature())),
				Targets: effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
				Effect:  multifacetedPhyrexianElk,
			},
			effects.FixedCommanderNinjutsu("{B}{B}, Discard a card", effects.Plus(effects.ManaCost("{B}{B}"), effects.DiscardACard())),
		},
	})
}

func multifacetedPhyrexianElk(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	mods := []game.Mod{
		game.SetTypesMod([]string{"Creature"}, ctx.TextSubtypes("Elk")),
		game.SetColorsMod(ctx.TextColors("G")...),
	}
	mods = append(mods, game.SetBasePTMods(3, 3)...)
	return effects.ScopedEffectFor{
		Target:   id,
		Mods:     mods,
		Duration: game.IndefiniteDuration(),
		Label:    "The Multifaceted Phyrexian — becomes a 3/3 green Elk creature",
	}.Apply(ctx)
}
