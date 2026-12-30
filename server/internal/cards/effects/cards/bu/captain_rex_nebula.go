package cardsbu

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// captainRexNebulaVehicle is the bundle the target gains: crew 2 and
// Crash Land. An on-disk identity: never renamed, never reused.
const captainRexNebulaVehicle = "captain-rex-nebula/vehicle"

// Captain Rex Nebula — Legendary Creature — Human Pilot Employee {1}{R}{W},
// 2/2 (Unfinity, S82 S9-20, #6479):
//
//	"At the beginning of combat on your turn, choose target nonland
//	 permanent you control. Until end of turn, it becomes a Vehicle artifact
//	 with base power and toughness each equal to its mana value, and it
//	 gains crew 2 and "Crash Land — Whenever this Vehicle deals damage,
//	 roll a six-sided die. If the result is equal to this Vehicle's mana
//	 value, sacrifice this Vehicle, then it deals that much damage to any
//	 target.""
//
// One record until end of turn, as Sparkshaper Visionary's: "becomes a
// Vehicle artifact" sets the card types to artifact and the artifact
// subtypes to Vehicle (CR 205.1a), so a creature stops being one and its
// creature types go with the creature type, while its supertypes stay; the
// base power and toughness are its mana value as the trigger resolves (CR
// 613.4b), which is what a crewed Vehicle shows; and the bundle gives crew 2
// (Kotori, Pilot Prodigy's crew grant) and Crash Land. Crash Land triggers
// once per damage instance the Vehicle deals (CR 603.2c, one event per
// recipient), takes its target as it goes on the stack (CR 603.3d), and rolls
// as it resolves; on a result equal to the Vehicle's mana value it sacrifices
// the Vehicle if it is still that object, then that Vehicle deals the result
// to the target.
//
// No simplification.
func init() {
	crashLand := game.TriggeredAbility{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.Amount > 0 && ev.Source == source.InstanceID
		},
		OncePerBatch: true,
		BatchKey: func(ev game.Event, _ *game.Card, _ *game.Game) string {
			return "instance-" + strconv.FormatUint(uint64(ev.DamageInstance), 10)
		},
		Key:         "Captain Rex Nebula — Crash Land: roll a six-sided die",
		DamageWatch: game.DamageWatch{BySelf: true},
		Targets:     effects.TargetAny(),
		Effect: func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			if len(ctx.LegalTargets()) == 0 {
				return nil
			}
			mv := 0
			if c, ok := g.LookupCardForEffect(item.SourceCardID); ok {
				mv = c.ManaValue()
			}
			return effects.RollDice{Sides: 6, N: 1, Then: captainRexNebulaCrashLand, TailN: mv}.Apply(ctx)
		},
	}
	effects.Register(effects.Spec{
		OracleID:     "984adc49-421b-488f-b316-ed7323c5735b",
		Name:         "Captain Rex Nebula",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: captainRexNebulaVehicle,
			Activated: []effects.ActivatedAbility{{
				Label:   "Crew 2",
				Cost:    effects.CrewCost(2),
				Purpose: game.Purpose{Answers: game.AnswerAnimate},
				Effect:  effects.CrewEffect("Captain Rex Nebula"),
			}},
			Triggered: []game.TriggeredAbility{crashLand},
			Text:      "Crew 2\nCrash Land — Whenever this Vehicle deals damage, roll a six-sided die. If the result is equal to this Vehicle's mana value, sacrifice this Vehicle, then it deals that much damage to any target.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtBeginningOfYourCombat("Captain Rex Nebula — target nonland permanent you control becomes a Vehicle artifact with crew 2 and Crash Land until end of turn",
				captainRexNebulaBecomes),
				effects.TargetPermanent("target nonland permanent you control", effects.Nonland(), effects.YouControl())),
		},
	})
}

func captainRexNebulaBecomes(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		c, ok := g.LookupCardForEffect(t.ID)
		if !ok {
			return nil
		}
		mv := c.ManaValue()
		return effects.GrantAbilitiesFor{
			Target: t.ID,
			Keys:   []string{captainRexNebulaVehicle},
			Also: []game.Mod{
				game.SetTypesMod([]string{"Artifact"}, []string{"Vehicle"}),
				game.SetBasePowerMod(mv),
				game.SetBaseToughnessMod(mv),
			},
			Duration: effects.DurationUntilEndOfTurn(ctx),
			Label:    "Captain Rex Nebula — a Vehicle artifact with crew 2 and Crash Land",
		}.Apply(ctx)
	}
	return nil
}

// captainRexNebulaCrashLand is Crash Land after the roll: on a result equal
// to the Vehicle's mana value (Tail.N, read as the trigger resolved), the
// Vehicle is sacrificed (effects.SacrificePermanent asks whether it is still that
// object, CR 400.7), and then, whether or not it went ("then", not "if you
// do"), the damage. An on-disk key: never renamed, never reused.
var captainRexNebulaCrashLand = effects.CardTail("dice/captain-rex-nebula-crash-land", func(ctx *effects.Context, o game.TailOutcome) error {
	r := effects.DiceResult(o)
	if r <= 0 || r != o.Tail.N {
		return nil
	}
	return effects.SacrificePermanent{Target: ctx.Source(), ThenTail: effects.WithN(ctx.ItemTail(captainRexNebulaCrashDamage), r)}.Apply(ctx)
})

// captainRexNebulaCrashDamage is "then it deals that much damage to any
// target": the Vehicle (its last-known information once sacrificed, CR
// 608.2h) deals Tail.N to the target, if that is still legal. An on-disk
// key: never renamed, never reused.
var captainRexNebulaCrashDamage = effects.CardTail("sacrifice/captain-rex-nebula-crash-land-damage", func(ctx *effects.Context, o game.TailOutcome) error {
	targets := ctx.LegalTargets()
	if len(targets) == 0 || o.Tail.N <= 0 {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: targets[0].ID, Amount: o.Tail.N}.Apply(ctx)
})
