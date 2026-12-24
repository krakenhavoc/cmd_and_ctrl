package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Town-Razer Tyrant — Creature — Dragon {2}{R}{R}, 4/4 (Alchemy:
// Innistrad, S82 GAP8 g056, S8-32, #6479):
//
//	"Flying
//	 When this creature enters the battlefield, target nonbasic land you
//	 don't control loses all abilities except mana abilities and gains
//	 'At the beginning of your upkeep, this permanent deals 2 damage to
//	 you unless you sacrifice it.'"
//
// One indefinite scoped record pinned to the land (CR 611.2a, CR 400.7),
// as Vraska, Betrayal's Sting's: layer 6 removes every ability but its
// mana abilities (game.LoseAllAbilitiesExceptManaMod, Blood Sun's
// narrowing, CR 613.1f and CR 605.1a), then grants the upkeep trigger, the
// removal first so the grant survives it (CR 613.6). The granted trigger
// is the land's, so "your" and "you" are its controller's (Withercrown's
// shape): sacrifice it, or it deals 2 damage to them. A land that has
// already left cannot be sacrificed, so it deals the damage as it last
// existed (CR 608.2h).
//
// No simplification.
const townRazerTyrantGrant = "town-razer-tyrant/upkeep-damage-unless-sacrifice"

func init() {
	const name = "Town-Razer Tyrant"
	effects.Register(effects.Spec{
		OracleID:        "9696bb23-06f5-47d6-bc67-bff5f483379b",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Grants: []effects.AbilityGrant{{
			Key: townRazerTyrantGrant,
			Triggered: []game.TriggeredAbility{
				effects.AtYourUpkeep("Town-Razer Tyrant — this permanent deals 2 damage to you unless you sacrifice it", townRazerTyrantUpkeep),
			},
			Text: "At the beginning of your upkeep, this permanent deals 2 damage to you unless you sacrifice it.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters(name+" — target nonbasic land loses all abilities except mana abilities", townRazerTyrantBlight),
				effects.TargetPermanent("target nonbasic land you don't control", effects.And(effects.NonbasicLand(), effects.OpponentControls()))),
		},
	})
}

func townRazerTyrantBlight(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		return effects.ScopedEffectFor{
			Target: t.ID,
			Mods: []game.Mod{
				game.LoseAllAbilitiesExceptManaMod(),
				game.GrantAbilitiesMod(townRazerTyrantGrant),
			},
			Duration: g.PinnedTo(game.IndefiniteDuration(), t.ID),
			Label:    "Town-Razer Tyrant — loses all abilities except mana abilities",
		}.Apply(ctx)
	}
	return nil
}

const (
	townRazerSacrifice = "Sacrifice this permanent"
	townRazerDamage    = "Take 2 damage"
)

func townRazerTyrantUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
		return townRazerTyrantDamage(ctx)
	}
	return effects.PickOption{
		Question: "Town-Razer Tyrant — sacrifice this permanent, or it deals 2 damage to you",
		Options:  []game.ChoiceOption{{Label: townRazerSacrifice, Harm: effects.SacrificeHarm(g, []uuid.UUID{item.SourceCardID}, 1)}, {Label: townRazerDamage, LifeCost: 2}},
		ThenKey:  townRazerTyrantChose,
		WithItem: true,
	}.Apply(ctx)
}

var townRazerTyrantChose = effects.OptionPickThen("option-pick/town-razer-tyrant-sacrifice-or-damage", func(ctx *effects.Context, r game.OptionPicked) error {
	item := ctx.Item
	if r.Option != nil && r.Option.Label == townRazerSacrifice &&
		effects.OnBattlefield(ctx.Game, item.SourceCardID) && !effects.SourceIsNewObject(ctx.Game, item) {
		return effects.SacrificePermanent{Target: item.SourceCardID}.Apply(ctx)
	}
	return townRazerTyrantDamage(ctx)
})

func townRazerTyrantDamage(ctx *effects.Context) error {
	return ctx.Game.DealDamageToPlayerForEffect(ctx.Item.SourceCardID, ctx.Item.Controller, 2)
}
