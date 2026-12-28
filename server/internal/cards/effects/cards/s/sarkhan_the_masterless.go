package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sarkhan the Masterless — Legendary Planeswalker — Sarkhan {3}{R}{R},
// loyalty 5:
//
//	"Whenever a creature attacks you or a planeswalker you control, each
//	 Dragon you control deals 1 damage to that creature.
//	 +1: Until end of turn, each planeswalker you control becomes a 4/4
//	     red Dragon creature and gains flying.
//	 −3: Create a 4/4 red Dragon creature token with flying."
//
// The static trigger fires once per attacking creature whose attack
// names Sarkhan's controller or a planeswalker they control (a battle
// they protect is neither). On resolution each Dragon its controller
// controls THEN deals 1 damage to that creature, each Dragon its own
// source (so deathtouch, lifelink and source prevention see each), all
// in one damage instance. A creature that left combat or the
// battlefield is skipped.
//
// +1 locks the planeswalkers it changes as it resolves (CR 611.2c): a
// walker that arrives later stays a walker. Each becomes a creature
// instead of its other types (CR 205.1a; the card doesn't say "still a
// planeswalker"), is red (replacing its colours, layer 5) and has base 4/4
// with flying. It is no longer a planeswalker, so damage dealt to it
// removes no loyalty, and it keeps its counters and its loyalty abilities
// (the 2019-05-03 rulings). A Sarkhan animated on its own
// turn is a Dragon too, so its trigger counts it.
//
// No simplification. Guffster's Party deck request (#4184).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "67dbc5dd-6d05-43e7-83f7-70e10eb54807",
		Name:         "Sarkhan the Masterless",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, sarkhanAttacksYouOrYourPlaneswalker,
				"Sarkhan the Masterless — each Dragon you control deals 1 damage to the attacking creature",
				sarkhanDragonsPing),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: Until end of turn, each planeswalker you control becomes a 4/4 red Dragon creature and gains flying.",
				Cost:   effects.LoyaltyCost(1),
				Effect: sarkhanAnimateWalkers,
			},
			{
				Label:   "−3: Create a 4/4 red Dragon creature token with flying.",
				Cost:    effects.LoyaltyCost(-3),
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 4, CreatureTokenToughness: 4, CreatureTokenKeywords: "flying"},
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("4/4 red Dragon with flying"), N: 1}),
			},
		},
	})
}

// sarkhanAttacksYouOrYourPlaneswalker is "a creature attacks you or a
// planeswalker you control".
func sarkhanAttacksYouOrYourPlaneswalker(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventAttack || ev.Target == uuid.Nil || ev.CardID == uuid.Nil {
		return false
	}
	if ev.Target == source.Controller {
		return true
	}
	pw, ok := g.LookupCardForEffect(ev.Target)
	return ok && pw.IsPlaneswalker() && pw.Controller == source.Controller && g.Battlefield.Contains(ev.Target)
}

// sarkhanDragonsPing is the trigger's resolution: every Dragon its
// controller controls deals 1 damage to the attacker.
func sarkhanDragonsPing(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	info, ok := ctx.TriggeringPermanent()
	if !ok || info.Left {
		return nil
	}
	attacker := ctx.Trigger().Event.CardID
	dragon := ctx.TextSubtype("Dragon")
	dragons := effects.MatchingBattlefield(ctx, effects.And(effects.YouControl(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.HasSubtype(dragon)
	}))
	if len(dragons) == 0 {
		return nil
	}
	return g.DamageInstanceForEffect(func() error {
		for _, d := range dragons {
			if err := (effects.DealDamage{Source: d.InstanceID, Target: attacker, Amount: 1}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// sarkhanAnimateWalkers is +1: the planeswalkers its controller controls
// now become 4/4 red Dragon creatures with flying until end of turn.
func sarkhanAnimateWalkers(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return effects.ScopedEffectFor{
		Match: effects.And(effects.Planeswalker(), effects.YouControl()),
		Mods: []game.Mod{
			game.SetTypesMod([]string{"Creature"}, ctx.TextSubtypes("Dragon")),
			game.SetColorsMod(ctx.TextColors("R")...),
			game.SetBasePowerMod(4),
			game.SetBaseToughnessMod(4),
			game.AddKeywordsMod("flying"),
		},
		Duration: effects.DurationUntilEndOfTurn(ctx),
		Label:    "Sarkhan the Masterless — a 4/4 red Dragon creature with flying until end of turn",
	}.Apply(ctx)
}
