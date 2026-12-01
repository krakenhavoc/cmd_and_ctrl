package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldC004TargetsOnlyASinglePermanentOrPlayer is the spell clause "that targets only a
// single permanent or player" (Radiate): the spell has one target, and it is a permanent
// on the battlefield or a player still in the game.
func OldC004TargetsOnlyASinglePermanentOrPlayer(g *game.Game, _ uuid.UUID, c game.Card) bool {
	sole, ok := g.StackItemSoleTargetForEffect(c.InstanceID)
	if !ok {
		return false
	}
	switch sole.Kind {
	case game.TargetPlayer:
		p := g.PlayerByIDForEffect(sole.ID)
		return p != nil && !p.Eliminated
	case game.TargetCard:
		return OnBattlefield(g, sole.ID)
	}
	return false
}

// OldC004RadiateResolves is Radiate's resolution: one copy instruction of the spell for
// every other permanent and player it could target instead of its one target, each copy
// controlled by Radiate's controller and targeting a different one of them.
func OldC004RadiateResolves(_ *game.StackItem, ctx *Context) error {
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	g := ctx.Game
	sole, ok := g.StackItemSoleTargetForEffect(t.ID)
	if !ok {
		return nil
	}
	controller := ctx.Controller()
	var tos []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.InstanceID != sole.ID && g.SpellCouldTargetInsteadForEffect(t.ID, controller, sole.ID, c.InstanceID) {
			tos = append(tos, c.InstanceID)
		}
	}
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && p.ID != sole.ID && g.SpellCouldTargetInsteadForEffect(t.ID, controller, sole.ID, p.ID) {
			tos = append(tos, p.ID)
		}
	}
	if len(tos) == 0 {
		return nil
	}
	g.CopySpellRetargetedEachForEffect(t.ID, controller, sole.ID, tos)
	return nil
}

// OldC004TrickbindResolves is Trickbind's resolution: counter the targeted ability, then,
// if it came from a permanent that is still that object on the battlefield, lock that
// permanent's activated abilities (mana abilities too) until end of turn.
func OldC004TrickbindResolves(_ *game.StackItem, ctx *Context) error {
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	ref, hasRef := ctx.Game.SourceObjectForEffect(ctx.Game.StackItemForEffect(t.ID))
	if err := (CounterTarget{StackID: t.ID}).Apply(ctx); err != nil {
		return err
	}
	if !hasRef || !OnBattlefield(ctx.Game, ref.ID) || ctx.Game.ObjectEpochForEffect(ref.ID) != ref.Epoch {
		return nil
	}
	return ScopedEffectFor{
		Target:   ref.ID,
		Mods:     []game.Mod{game.AddRestrictionsMod(game.CantActivate | game.CantActivateMana)},
		Duration: DurationUntilEndOfTurn(ctx),
		Label:    "Trickbind — its activated abilities can't be activated this turn",
	}.Apply(ctx)
}
