package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_e006_helpers.go — shared shapes of S82 GAP6 batch e006 (#6479): the
// Reveler sorceries of the Xenagos boss deck.

// S82OldE006Revelers is the Revelers on the battlefield as they are now (the
// layered view), the word read through the source's text (CR 612.2).
func S82OldE006Revelers(g *game.Game, source *game.Card) []game.Card {
	g.RecomputeLayersIfStaleLocked()
	return S82OldE006RevelersNow(g, source)
}

// S82OldE006RevelersNow is S82OldE006Revelers without the layer recompute, for a
// static ability's own AppliesTo (which runs inside the layer pass).
func S82OldE006RevelersNow(g *game.Game, source *game.Card) []game.Card {
	word := source.TextSubtype("Reveler")
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && c.HasSubtype(word) {
			out = append(out, c)
		}
	}
	return out
}

var (
	// S82OldE006RipToPieces is Rip to Pieces's delayed trigger: each Reveler
	// deals 1 damage to each player and each creature those players control,
	// all as one simultaneous event. The Revelers and the creatures are fixed
	// as the trigger resolves, before any damage is dealt.
	S82OldE006RipToPieces = game.SimpleDelayedBody("s82-old-e006/rip-to-pieces", func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		src, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok {
			return nil
		}
		revelers := S82OldE006Revelers(g, &src)
		var creatures []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.IsCreature() {
				creatures = append(creatures, c.InstanceID)
			}
		}
		return g.DamageInstanceForEffect(func() error {
			for _, r := range revelers {
				for _, p := range g.Seats {
					if p == nil || p.Eliminated {
						continue
					}
					if err := (DealDamage{Source: r.InstanceID, Target: p.ID, Amount: 1}).Apply(ctx); err != nil {
						return err
					}
				}
				for _, id := range creatures {
					if err := (DealDamage{Source: r.InstanceID, Target: id, Amount: 1}).Apply(ctx); err != nil {
						return err
					}
				}
			}
			return nil
		})
	})

	// S82OldE006ImpulsiveCharge is Impulsive Charge's delayed trigger: each
	// Reveler gains haste until end of turn and attacks this combat if able.
	S82OldE006ImpulsiveCharge = game.SimpleDelayedBody("s82-old-e006/impulsive-charge", func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		src, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok {
			return nil
		}
		combat, inCombat := g.UntilEndOfCombatDuration()
		for _, r := range S82OldE006Revelers(g, &src) {
			if err := (GrantKeywordUntilEOT{Target: r.InstanceID, Keywords: []string{"haste"}, Label: "Impulsive Charge — haste"}).Apply(ctx); err != nil {
				return err
			}
			if !inCombat {
				continue
			}
			if err := (ScopedEffectFor{
				Target:   r.InstanceID,
				Mods:     []game.Mod{game.AddAttackRequirementMod(uuid.Nil)},
				Duration: combat,
				Label:    "Impulsive Charge — attacks this combat if able",
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
)
