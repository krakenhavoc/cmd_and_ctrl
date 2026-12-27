package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f217_helpers.go — shared shapes of the GAP7 scheme batches f217 to
// f220 (Archenemy, ADR 0231, seam S7-19, #6479).

// EachOpponentSacrificesNNonlandPermanents is "each opponent sacrifices N
// nonland permanents of their choice": every other living player, in APNAP
// order, chooses their own N (or all they have, when fewer) and the choices
// are sacrificed together (CR 701.21a, ADR 0175's ordered collector). A player
// with none is not asked; the choice is not a target.
func EachOpponentSacrificesNNonlandPermanents(n int, question string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		var legs []game.ChooseCardsPrompt
		source := item.SourceCardID
		spec := SacrificeSpec("a nonland permanent", Nonland())
		for _, seat := range ApnapLivingSeats(g) {
			if !g.IsOpponent(item.Controller, seat) || !g.CanEffectCauseSacrificeForEffect(seat) {
				continue
			}
			candidates := g.EffectSacrificeCandidatesForEffect(seat, spec)
			if len(candidates) == 0 {
				continue
			}
			k := min(n, len(candidates))
			legs = append(legs, game.ChooseCardsPrompt{
				Chooser: seat, FromPlayer: seat, Source: source,
				Question: question,
				Cards:    candidates, Min: k, Max: k, Zone: game.ZoneBattlefield,
				Destination: game.ChooseSacrifice,
			})
		}
		return g.ChoosePermanentsInOrderSacrificeForEffect(source, legs)
	}
}

// F217ControlsSixOrMoreLands is "you control six or more lands".
func F217ControlsSixOrMoreLands(g *game.Game, player uuid.UUID) bool {
	return CountControlled(g, player, func(c game.Card) bool { return c.IsLand() }) >= 6
}

// F217AllDifferentManaValues is the set rule "creatures with different mana
// values": no two picked cards share a mana value.
func F217AllDifferentManaValues(picked []game.Card) bool {
	seen := make(map[int]bool, len(picked))
	for _, c := range picked {
		mv := c.ManaValue()
		if seen[mv] {
			return false
		}
		seen[mv] = true
	}
	return true
}

// F217OpponentsCreaturesBecomeVanilla1x1 is "base power and toughness 1/1 and lose all
// abilities" applied until the archenemy's next turn to every creature the
// controller's opponents control now (CR 611.2c: the set is fixed as the
// effect begins).
func F217OpponentsCreaturesBecomeVanilla1x1(ctx *Context, label string) error {
	g := ctx.Game
	for _, c := range g.BattlefieldCardsForEffect() {
		if !c.IsCreature() || !g.IsOpponent(ctx.Controller(), c.Controller) {
			continue
		}
		mods := append([]game.Mod{game.LoseAllAbilitiesMod()}, game.SetBasePTMods(1, 1)...)
		if err := (ScopedEffectFor{
			Target:   c.InstanceID,
			Mods:     mods,
			Duration: DurationUntilYourNextTurn(ctx, ctx.Controller()),
			Label:    label,
		}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// F217PlayerBelowHalfStartingLife is "that player has less than half their
// starting life total": the player's life against the player's own starting total (StartingLifeFor),
// compared as life*2 < starting so an odd total has no rounding.
func F217PlayerBelowHalfStartingLife(g *game.Game, player uuid.UUID) bool {
	p := g.PlayerByIDForEffect(player)
	return p != nil && !p.Eliminated && p.Life*2 < StartingLifeOfPlayer(g, p)
}

// F217DamageEachAsOneEvent is "it deals N damage to each of these": the
// resolving item's source deals `amount` to every id in `ids`, the set fixed
// by the caller before any is dealt, all as one damage instance (CR 120.2).
func F217DamageEachAsOneEvent(ctx *Context, ids []uuid.UUID, amount int) error {
	source := ctx.Source()
	deal := func(id uuid.UUID) error {
		return DealDamage{Source: source, Target: id, Amount: amount}.Apply(ctx)
	}
	return ctx.Game.DamageInstanceForEffect(func() error {
		for _, id := range ids {
			if err := deal(id); err != nil {
				return err
			}
		}
		return nil
	})
}
