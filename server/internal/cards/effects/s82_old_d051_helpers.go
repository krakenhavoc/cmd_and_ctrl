package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d051_helpers.go — shared bodies for the Onslaught cards of GAP5
// batch d051 (#5610).

// TapNUntapped is "Tap <n> untapped <creature type>s you control" as an
// activated cost (Skirk Fire Marshal's five Goblins, Spurred Wolverine's two
// Beasts): TapTwoUntapped with the count the card prints. The cost has no {T}
// symbol, so the source may tap itself as one of them and a creature that
// arrived this turn may pay it (CR 302.6).
func TapNUntapped(n int, label, creatureType string) game.AbilityCost {
	return game.AbilityCost{TapOthers: &game.TapOthersCost{
		Count:  n,
		Filter: TargetPermanent(label, Creature(), OfCreatureType(creatureType)),
		Label:  label,
	}}
}

// PowerGreaterThanSource is the attacker scope of "can't block creatures with
// power greater than this creature's power" (Spitfire Handler): the
// comparison reads both powers live through the layers (CR 208.1).
func PowerGreaterThanSource() BlockScope {
	return func(_ *game.Game, c, source *game.Card) bool {
		return source != nil && c.PowerForComparison() > source.PowerForComparison()
	}
}

// SparksmithDamage is "This creature deals X damage to target creature and X
// damage to you, where X is the number of Goblins on the battlefield": X is
// counted once as the ability resolves (every Goblin, whoever controls it),
// then the damage goes to the target if it is still legal and to the
// ability's controller.
func SparksmithDamage(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	goblin := g.TextReaderForEffect(item).TextSubtype("Goblin")
	x := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if !g.SeesForEffect(item.Controller, &c) {
			continue
		}
		if c.HasSubtype(goblin) {
			x++
		}
	}
	if x == 0 {
		return nil
	}
	return g.DamageInstanceForEffect(func() error {
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetCard {
				if err := (DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: x}).Apply(ctx); err != nil {
					return err
				}
				break
			}
		}
		return DealDamage{Source: item.SourceCardID, Target: ctx.Controller(), Amount: x}.Apply(ctx)
	})
}
