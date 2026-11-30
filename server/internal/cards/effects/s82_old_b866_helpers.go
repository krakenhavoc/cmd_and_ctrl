package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_b866_helpers.go: shared bodies for Legends, batch 866 (#5639).

// OldB866TargetPlayerDiscardsAtRandom is "Target player discards a card at
// random" as an activated ability's body (Gwendlyn Di Corci): the discard is
// random (CR 701.9b), not a choice, and a target that is gone by resolution
// does nothing (CR 608.2b).
func OldB866TargetPlayerDiscardsAtRandom(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	return DiscardCards{Player: t.ID, N: 1}.Apply(ctx)
}

// OldB866SentinelToughness is Sentinel's "{0}: This creature's base
// toughness becomes equal to 1 plus the power of target creature blocking or
// blocked by this creature. (This effect lasts indefinitely.)" as an effect:
// the target's power as it resolves (a target that has left is no longer
// legal, CR 608.2b, and the ability does nothing), set
// as a layer 7b base toughness (CR 613.4b) pinned to the Sentinel itself
// (CR 611.2a, 400.7). A Sentinel that has left the battlefield, or come
// back as a new object, gets nothing.
func OldB866SentinelToughness(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	targets := ctx.LegalTargets()
	if len(targets) == 0 {
		return nil
	}
	c, ok := g.LookupCardForEffect(targets[0].ID)
	if !ok {
		return nil
	}
	power := c.PowerForComparison()
	if power < 0 {
		power = 0
	}
	return ScopedEffectFor{
		Target:   item.SourceCardID,
		Mods:     []game.Mod{game.SetBaseToughnessMod(1 + power)},
		Duration: g.PinnedTo(game.IndefiniteDuration(), item.SourceCardID),
		Label:    "Sentinel: base toughness becomes 1 plus the power of the creature it fights",
	}.Apply(ctx)
}

// OldB866TargetPlainsProducesColorless is Quarum Trench Gnomes' "If target
// Plains is tapped for mana, it produces colorless mana instead of white
// mana. (This effect lasts indefinitely.)": a replacement on the one land
// (game.ModLandManaWhiteToColorless) that ends when it leaves the battlefield.
func OldB866TargetPlainsProducesColorless(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		g.LandProducesColorlessInsteadOfWhiteForEffect(item.SourceCardID, t.ID, ctx.Controller(), "Quarum Trench Gnomes: this Plains produces colorless mana instead of white")
		return nil
	}
	return nil
}
