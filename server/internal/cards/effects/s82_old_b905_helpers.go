package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b905_helpers.go — shared pieces of the Limited Edition Alpha cards
// of batch 905 (S82 OLD, #5642). A file of its own so concurrent batches
// never collide.

// OldB905CorpseCounter is the corpse counter of Scavenging Ghoul.
const OldB905CorpseCounter = "corpse"

// OldB905ClockworkBeastCounter is the +1/+0 counter of Clockwork Beast
// (CR 122.1a), read by the engine as that much power.
const OldB905ClockworkBeastCounter = "+1/+0"

// oldB905ClockworkBeastMax is the most +1/+0 counters Clockwork Beast may hold.
const oldB905ClockworkBeastMax = 7

// OldB905ClockworkBeastSpec is Clockwork Beast: Clockwork Steed's shape
// (OldB822ClockworkSpec) with seven counters and no blocking bar.
//
//	"This creature enters with seven +1/+0 counters on it.
//	At end of combat, if this creature attacked or blocked this combat, remove
//	a +1/+0 counter from it.
//	{X}, {T}: Put up to X +1/+0 counters on this creature. This ability can't
//	cause the total number of +1/+0 counters on this creature to be greater
//	than seven. Activate only during your upkeep."
//
// The end-of-combat trigger is one registered row with its intervening "if"
// (CR 603.4) judged as it triggers and again as it resolves. "Up to X" is a
// number the controller picks, from zero to the most that fits under seven.
func OldB905ClockworkBeastSpec(oracleID, name string) Spec {
	const label = " — remove a +1/+0 counter from it"
	cond := CondBoard{Name: "this creature attacked or blocked this combat", Test: func(ctx *Context) bool {
		c, ok := ctx.Game.LookupCardForEffect(ctx.Source())
		return ok && OldB822AttackedOrBlockedThisCombat(ctx.Game, &c)
	}}
	end := AtEachStep(game.StepEndCombat, name+label, RemoveACounterFromThis(OldB905ClockworkBeastCounter))
	steps := end.AppliesTo
	end.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return steps(ev, source, lki, g) && OldB822AttackedOrBlockedThisCombat(g, source)
	}
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		XMatters:     true,
		Replacements: []game.ReplacementEffect{
			B10EntersWithCounters(OldB905ClockworkBeastCounter, oldB905ClockworkBeastMax, name+": enters with seven +1/+0 counters on it"),
		},
		Triggered: []game.TriggeredAbility{InterveningIf(cond, end)},
		Activated: []ActivatedAbility{{
			Label:     "{X}, {T}: Put up to X +1/+0 counters on this creature. This ability can't cause the total number of +1/+0 counters on this creature to be greater than seven. Activate only during your upkeep.",
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Cost:      Plus(ManaCost("{X}"), TapCost()),
			Condition: DuringYourUpkeep(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := NewContext(g, item)
				c, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok || !OnBattlefield(g, item.SourceCardID) {
					return nil
				}
				most := min(ctx.X(), oldB905ClockworkBeastMax-c.Counters[OldB905ClockworkBeastCounter])
				if most <= 0 {
					return nil
				}
				return ChooseNumber{
					Min:      0,
					Max:      most,
					Question: name + " — how many +1/+0 counters to put on it? (up to " + strconv.Itoa(most) + ")",
					Unit:     game.PayAmountCounters,
					Then:     oldB905ClockworkBeastPut,
				}.Apply(ctx)
			},
		}},
	}
}

// oldB905ClockworkBeastPut puts the chosen number of +1/+0 counters on the
// source if it is still there.
var oldB905ClockworkBeastPut = NumberThen("number/s82-old-b905-clockwork-beast-put-counters",
	func(ctx *Context, r game.NumberAnswer) error {
		if r.Number <= 0 || !OnBattlefield(ctx.Game, ctx.Source()) {
			return nil
		}
		return AddCounter{Target: ctx.Source(), Kind: OldB905ClockworkBeastCounter, N: r.Number}.Apply(ctx)
	})

// OldB905DemonicHordesUpkeep is Demonic Hordes's "At the beginning of your
// upkeep, unless you pay {B}{B}{B}, tap this creature and sacrifice a land of
// an opponent's choice." The controller is asked to pay as the trigger
// resolves; declining, or a "yes" they cannot fund, taps the Hordes and then
// has the controller choose an opponent (CR 101.4: "an opponent" is the
// controller's pick), who names which of the controller's lands is
// sacrificed. No land, or no opponent left, sacrifices nothing.
func OldB905DemonicHordesUpkeep() game.TriggeredAbility {
	return AtYourUpkeep("Demonic Hordes — unless you pay {B}{B}{B}, tap it and sacrifice a land of an opponent's choice",
		func(g *game.Game, item *game.StackItem) error {
			return UpkeepPayUnless{
				Chooser:  item.Controller,
				Cost:     "{B}{B}{B}",
				Question: "Demonic Hordes — pay {B}{B}{B} or tap it and sacrifice a land of an opponent's choice?",
				Else:     oldB905DemonicHordesElse,
			}.Apply(NewContext(g, item))
		})
}

// oldB905DemonicHordesElse taps the Hordes, then asks the controller to choose
// the opponent who picks the land. An on-disk key: never renamed, never reused.
var oldB905DemonicHordesElse = PayUnlessElse("pay-unless/s82-old-b905-demonic-hordes-else",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if err := (TapTarget{Target: r.Source}).Apply(ctx); err != nil {
			return err
		}
		return ChoosePlayer{
			Chooser:  r.Chooser,
			Among:    Opponents,
			Question: "Demonic Hordes — choose the opponent who picks the land you sacrifice",
			ThenKey:  oldB905DemonicHordesOpponent,
		}.Apply(ctx)
	})

// oldB905DemonicHordesOpponent has the chosen opponent pick one of the
// controller's lands. An on-disk key: never renamed, never reused.
var oldB905DemonicHordesOpponent = ChoosePlayerThen("option-pick/s82-old-b905-demonic-hordes-opponent",
	func(ctx *Context, chosen uuid.UUID, _ []uuid.UUID) error {
		if chosen == uuid.Nil {
			return nil
		}
		controller := ctx.Controller()
		var lands []uuid.UUID
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.Controller == controller && c.IsLand() {
				lands = append(lands, c.InstanceID)
			}
		}
		if len(lands) == 0 {
			return nil
		}
		ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    chosen,
			FromPlayer: controller,
			Source:     ctx.Source(),
			Question:   "Demonic Hordes — choose a land the controller sacrifices",
			Cards:      lands,
			Min:        1,
			Max:        1,
			Zone:       game.ZoneBattlefield,
			LiveZone:   game.ZoneBattlefield,
			ThenKey:    oldB905DemonicHordesLand,
			Asked:      game.NewAskedItem(ctx.Item),
		})
		return nil
	})

// oldB905DemonicHordesLand sacrifices the land the opponent named. An on-disk
// key: never renamed, never reused.
var oldB905DemonicHordesLand = game.RegisterChooseCardsThen("choose-cards/s82-old-b905-demonic-hordes-land",
	func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) != 1 {
			return nil
		}
		ctx, _ := AskedContext(g, r.Asked, r.Chooser, r.Source, nil)
		return SacrificePermanent{Target: r.Picked[0]}.Apply(ctx)
	})

// OldB905RagingRiverDivide is Raging River's body: it notes the turn's pile
// tally when a defending player has creatures without flying to divide (CR 700.3,
// #6175), then queues the division (DivideIntoLeftAndRightPiles).
func OldB905RagingRiverDivide() Effect {
	divide := DivideIntoLeftAndRightPiles()
	return func(g *game.Game, item *game.StackItem) error {
		if g.LeftRightPilesAreMadeForEffect() {
			NotePileOrGuess(NewContext(g, item))
		}
		return divide(g, item)
	}
}

// OldB905CounterSpellOrDestroyPermanent is the body of the Elemental Blasts:
// mode 0 counters the targeted spell, mode 1 destroys the targeted permanent.
func OldB905CounterSpellOrDestroyPermanent(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 {
		return nil
	}
	switch {
	case ctx.HasMode(0):
		return CounterTarget{StackID: item.Targets[0].ID}.Apply(ctx)
	case ctx.HasMode(1):
		if item.Targets[0].Kind != game.TargetCard {
			return nil
		}
		return DestroyTarget{Target: item.Targets[0].ID}.Apply(ctx)
	}
	return nil
}
