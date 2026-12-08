package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Circus of the Sun — Plane — Las Vegas (Unknown Event playtest, GAP10 seam
// S10-06, owner answer Q27; S82 #6479):
//
//	"Whenever you planeswalk here or at the beginning of your upkeep, create
//	 two 1/1 red performer creature tokens with flying and haste.
//	 Whenever one or more creatures you control with flying deal combat
//	 damage to a player, you may return it to your hand. If you do, draw
//	 cards equal to its power.
//	 Whenever Chaos ensues, put a flying counter on up to one target
//	 creature. It becomes a Performer in addition to its other types."
//
// A plane (ADR 0216); "you" is the planar controller. The Performer is the
// token this text describes in full (S9-01, Q18 (a)). The damage trigger is
// one per player your flyers connect with in a combat damage step (CR
// 603.2c), and "it" is each such creature (the owner's Q27 reading,
// docs/rulings/un-readings.md): one prompt offers every one of them still on
// the battlefield, you return any of them, and you draw cards equal to the
// power each had as it left (CR 608.2h). "Return it to your hand" puts it in
// its owner's hand, and "if you do" is a card that got there. The chaos
// counter is CR 122.1b's flying counter; the Performer type has no duration,
// so it lasts for as long as that object stays on the battlefield.
func init() {
	const oracle = "fb061505-a3d6-45a4-a9ba-2adb1883c77d"
	performer := effects.SelfDefinedTokenRow("1/1 red Performer with flying and haste", oracle)
	upkeep := effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Circus of the Sun — create two 1/1 red Performer creature tokens with flying and haste",
		func(g *game.Game, item *game.StackItem) error {
			return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(performer), 2)
		})
	damage := effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(
		func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return game.HasKeyword(&c, "flying") },
		"Circus of the Sun — you may return each of those creatures to your hand; if you do, draw cards equal to its power",
		circusOfTheSunOffer)
	chaos := effects.Targeting(
		effects.WheneverChaosEnsues("Circus of the Sun — put a flying counter on up to one target creature; it becomes a Performer in addition to its other types",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == uuid.Nil {
					return nil
				}
				if err := (effects.AddCounter{Target: id, Kind: game.CounterFlying, N: 1}).Apply(ctx); err != nil {
					return err
				}
				return effects.ScopedEffectFor{
					Target:   id,
					Mods:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtypes("Performer")...)},
					Duration: g.PinnedTo(game.IndefiniteDuration(), id),
					Label:    "Circus of the Sun — a Performer in addition to its other types",
				}.Apply(ctx)
			}),
		effects.TargetCreature("up to one target creature").WithCount(0, 1))
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Circus of the Sun",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"When several of your flyers deal combat damage to a player, you may return each of them and draw cards equal to each returned one's power."},
		Triggered:       []game.TriggeredAbility{upkeep, damage, chaos},
	})
}

// circusOfTheSunOffer asks, once, which of the flyers that dealt the damage
// to return: any number of those still on the battlefield.
func circusOfTheSunOffer(g *game.Game, item *game.StackItem) error {
	var onBattlefield []uuid.UUID
	for _, id := range effects.FlyingCombatDamageDealersToThatPlayer(g, item.Trigger.Event, item.Controller) {
		if g.Battlefield.Contains(id) {
			onBattlefield = append(onBattlefield, id)
		}
	}
	if len(onBattlefield) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Circus of the Sun — return any of those creatures to your hand and draw cards equal to each one's power",
		Cards:    onBattlefield,
		Min:      0,
		Max:      len(onBattlefield),
		Zone:     game.ZoneBattlefield,
		LiveZone: game.ZoneBattlefield,
		ThenKey:  circusOfTheSunReturned,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// circusOfTheSunReturned returns each chosen creature to its owner's hand and,
// for each that got there, draws cards equal to the power it had as it left.
// An on-disk key: never renamed, never reused.
var circusOfTheSunReturned = effects.AskedPick("choose-cards/circus-of-the-sun-return", func(ctx *effects.Context, r game.CardsChosen) error {
	for _, id := range r.Picked {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || !ctx.Game.Battlefield.Contains(id) {
			continue
		}
		power, owner := c.CurrentPower(), c.Owner
		if err := (effects.BounceToHand{Target: id}).Apply(ctx); err != nil {
			return err
		}
		p := ctx.Game.PlayerByIDForEffect(owner)
		if p == nil || !p.Hand.Contains(id) || power <= 0 {
			continue
		}
		if err := (effects.DrawCards{N: power}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
