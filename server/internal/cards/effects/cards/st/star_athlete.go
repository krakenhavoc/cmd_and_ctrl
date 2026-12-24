package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Star Athlete — Creature — Human Warrior {1}{R}{R}, 3/2:
//
//	"Menace
//	 Whenever this creature attacks, choose up to one target nonland
//	 permanent. Its controller may sacrifice it. If they don't, this
//	 creature deals 5 damage to that player.
//	 Blitz {3}{R}"
//
// Blitz (CR 702.152, #3772). The punisher choice belongs to the target's
// controller as the trigger resolves, asked through MayChoice. "If they
// don't" is read off what actually happened: a permanent that can't be
// sacrificed (or left in the meantime) was not sacrificed, so the 5
// damage is dealt. The damage's source is this creature, from last-known
// information if it has left (CR 608.2h). With no target chosen, nothing
// happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "fb03befb-b4e4-4ae9-908d-a16d5b03b054",
		Name:             "Star Athlete",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"menace"},
		AlternativeCosts: []game.AlternativeCost{effects.Blitz("{3}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerDamagingUntargetedPlayer(effects.Targeting(effects.WheneverThisAttacks("Star Athlete — sacrifice it, or take 5 damage", starAthletePunish),
				effects.TargetPermanent("up to one target nonland permanent", effects.Nonland()).WithCount(0, 1))),
		},
	})
}

// starAthletePunish asks the target's controller whether to sacrifice
// it.
func starAthletePunish(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		c, ok := g.LookupCardForEffect(t.ID)
		if !ok {
			return nil
		}
		return effects.MayChoice{
			Player:   c.Controller,
			Question: "Star Athlete — sacrifice " + c.PublicName() + "? If you don't, Star Athlete deals 5 damage to you.",
			YesLabel: "Sacrifice it",
			NoLabel:  "Take 5 damage",
			Then:     starAthleteAnswer,
			Carry:    []uuid.UUID{t.ID},
		}.Apply(ctx)
	}
	return nil
}

// starAthleteSacrifice is the yes branch: sacrifice it if it is still
// theirs, and deal the damage if it did not go.
func starAthleteSacrifice(target, player uuid.UUID) func(ctx *effects.Context) error {
	return func(ctx *effects.Context) error {
		c, ok := ctx.Game.LookupCardForEffect(target)
		if !ok || c.Controller != player || !ctx.Game.Battlefield.Contains(target) {
			return starAthleteDamage(player)(ctx)
		}
		return ctx.Game.SacrificeAllKeyedForEffect(ctx.Item.SourceCardID, []uuid.UUID{target},
			effects.WithCarry(ctx.ItemTail(starAthleteUnlessSacrificed), player))
	}
}

// starAthleteUnlessSacrificed deals the damage when the permanent did not
// go, keyed (#4253 slice 10a): the player is Carry[0].
var starAthleteUnlessSacrificed = effects.CardTail("then/star-athlete-damage-unless-sacrificed", func(ctx *effects.Context, o game.TailOutcome) error {
	if effects.OneWentThisWay(o) {
		return nil
	}
	return starAthleteDamage(effects.TailCarry0(o))(ctx)
})

// starAthleteDamage is "this creature deals 5 damage to that player".
func starAthleteDamage(player uuid.UUID) func(ctx *effects.Context) error {
	return func(ctx *effects.Context) error {
		return effects.DealDamage{Source: ctx.Item.SourceCardID, Target: player, Amount: 5}.Apply(ctx)
	}
}

// starAthleteAnswer is the target's controller's answer: sacrifice it (the
// carried ID), or take 5 damage. Keyed (#4291).
var starAthleteAnswer = effects.MayYesNo("confirm/star-athlete-sacrifice-or-damage",
	func(ctx *effects.Context, r game.ConfirmAnswer) error {
		return starAthleteSacrifice(effects.CarryAt(r, 0), r.Chooser)(ctx)
	},
	func(ctx *effects.Context, r game.ConfirmAnswer) error { return starAthleteDamage(r.Chooser)(ctx) })
