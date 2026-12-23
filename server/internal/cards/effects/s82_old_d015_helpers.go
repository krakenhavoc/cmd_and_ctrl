package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d015_helpers.go — shapes the third Odyssey gap batch (d015, #5613)
// shares. Its own file so a concurrent batch never collides here.
//
// Append-only: add a builder, never change what one means.

// OldD015PumpAttachedAtThreshold is "Threshold — Enchanted creature gets
// +P/+T as long as there are seven or more cards in your graveyard" (Kamahl's
// Desire): PumpAttached at layer 7c, applying only while the Aura's controller
// has threshold, read live on every recompute. "Your" is the Aura's controller,
// not the host's.
func OldD015PumpAttachedAtThreshold(power, toughness int) game.StaticAbility {
	return game.StaticAbility{
		Label:    "Enchanted creature gets " + SignedPT(power, toughness) + " while there are seven or more cards in your graveyard.",
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return AttachedToSource(target, g, source) && FraThresholdMet(g, source.Controller)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += power
			c.Toughness += toughness
		},
	}
}

// OldD015ThresholdRow turns an activated ability into its threshold form:
// "Threshold — <label> Activate only if there are seven or more cards in your
// graveyard." The activation condition is checked as the ability is announced
// (CR 602.5b).
func OldD015ThresholdRow(row ActivatedAbility) ActivatedAbility {
	row.Label = "Threshold — " + row.Label + " Activate only if there are seven or more cards in your graveyard."
	row.Condition = GraveyardAtLeast(7, nil)
	return row
}

// OldD015JunkGolemUpkeep is "At the beginning of your upkeep, sacrifice this
// creature unless you remove a +1/+1 counter from it." With no counter to
// remove the Golem is sacrificed at once; otherwise the controller chooses, and
// a "no" sacrifices it. A Golem that has left, or left and come back as a new
// object, is not asked.
func OldD015JunkGolemUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	if c.Counters[game.CounterPlusOne] < 1 {
		return SacrificeThisIfStillHere(ctx)
	}
	return UpkeepPayUnless{
		Chooser:  ctx.Controller(),
		Cost:     "Remove a +1/+1 counter from it",
		Action:   &game.PayAction{Kind: game.PayActionNothing},
		Question: "Junk Golem — remove a +1/+1 counter, or sacrifice Junk Golem?",
		Else:     oldD015JunkGolemBranches,
	}.Apply(ctx)
}

var oldD015JunkGolemBranches = PayUnlessBranches("pay-unless/junk-golem-remove-counter",
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		return AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: -1}.Apply(ctx)
	},
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		return SacrificeThisIfStillHere(ctx)
	})

// OldD015LavaBlister is "Destroy target nonbasic land unless its controller
// has Lava Blister deal 6 damage to them." As the spell resolves its target
// land's controller is asked; "yes" is 6 damage from the spell to that player,
// "no" destroys the land. A land that is no longer a legal target fizzles the
// spell and asks nothing (CR 608.2b).
func OldD015LavaBlister(item *game.StackItem, ctx *Context) error {
	land := FirstLegalBattlefieldTarget(ctx)
	if land == uuid.Nil {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(land)
	if !ok {
		return nil
	}
	return MayChoice{
		Player:   c.Controller,
		Question: "Lava Blister — have it deal 6 damage to you? If you don't, " + c.PublicName() + " is destroyed",
		YesLabel: "Take 6 damage",
		NoLabel:  "Destroy the land",
		Then:     oldD015LavaBlisterAnswer,
		Carry:    []uuid.UUID{land},
	}.Apply(ctx)
}

var oldD015LavaBlisterAnswer = MayYesNo("confirm/lava-blister-damage-or-destroy",
	func(ctx *Context, r game.ConfirmAnswer) error {
		return DealDamage{Source: ctx.Source(), Target: r.Chooser, Amount: 6}.Apply(ctx)
	},
	func(ctx *Context, r game.ConfirmAnswer) error {
		if len(r.Carry) == 0 || !OnBattlefield(ctx.Game, r.Carry[0]) {
			return nil
		}
		return DestroyTarget{Target: r.Carry[0]}.Apply(ctx)
	})
