package cardsh

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ham Sandwich — Artifact — Food {5} (Unknown Event, S82 GAP11 k005, #6479):
//
//	"{T}: Add one mana of any color. This artifact deals 1 damage to each
//	 opponent. You may remove a counter from a permanent you control.
//	 Whenever you untap another non-Food permanent outside of your untap
//	 step, mill one or more cards, or one or more creatures you control
//	 enter, untap this artifact.
//	 {2}, {T}, Sacrifice this artifact: You gain 3 life."
//
// The mana ability resolves at once (CR 605.3b): the mana, then 1 damage
// to each opponent at once, then the "may". Its rider is not declared to
// the auto-tapper (an opaque rider is never planned), so the ability only
// ever runs when its controller activates it, and the "may" is asked then
// as a keyed pick of a permanent they control with a counter (and of the
// kind, when it has several), as Snowfall's "may add" is asked on a manual
// tap (ADR 0074 amendment, ADR 0239).
//
// The untap clause reads who untapped the permanent (S11-05: UntappedBy on
// EventUntapCard, the payer of a cost, the controller of an effect, the
// permanent's controller in an untap step) and whether it is your untap
// step. One ability with three conditions: each untapped permanent is its
// own occurrence; a mill or an entry batch is one (CR 603.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b4663692-439d-4eb8-9992-9816fd8c03e3",
		Name:         "Ham Sandwich",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "Add one mana of any color. This artifact deals 1 damage to each opponent. You may remove a counter from a permanent you control.",
			Rider:    hamSandwichRider,
		}},
		Triggered: []game.TriggeredAbility{hamSandwichUntap()},
		Activated: []effects.ActivatedAbility{hamSandwichFood()},
	})
}

// hamSandwichFood is the shared Food ability under the card's own printed
// wording ("{2}{T}", no comma).
func hamSandwichFood() effects.ActivatedAbility {
	a := effects.SamiFoodLifeAbility()
	a.Label = "{2}{T}, Sacrifice this artifact: You gain 3 life"
	return a
}

const hamSandwichUntapLabel = "Ham Sandwich — untap this artifact"

func hamSandwichUntap() game.TriggeredAbility {
	t := effects.OncePerBatch(effects.OnAny([]game.EventKind{game.EventUntapCard, game.EventMill, game.EventETB},
		hamSandwichCondition, hamSandwichUntapLabel,
		func(g *game.Game, item *game.StackItem) error {
			if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
				return nil
			}
			return g.UntapTargetForEffectBy(item.SourceCardID, item.Controller)
		}))
	t.BatchKey = func(ev game.Event, _ *game.Card, _ *game.Game) string {
		switch ev.Kind {
		case game.EventUntapCard:
			return "untap|" + ev.CardID.String()
		case game.EventMill:
			return "mill"
		}
		return "enter"
	}
	return t
}

// hamSandwichCondition is the three conditions.
func hamSandwichCondition(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	you := source.Controller
	switch ev.Kind {
	case game.EventUntapCard:
		if ev.UntappedBy != you || ev.CardID == source.InstanceID {
			return false
		}
		if g.Turn.Step == game.StepUntap && effects.IsYourTurn(g, you) {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && !slices.Contains(c.Effective().Subtypes, "Food")
	case game.EventMill:
		return ev.Actor == you
	case game.EventETB:
		c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
		return ok && c.IsCreature()
	}
	return false
}

// hamSandwichRider is everything after "Add one mana of any color": 1
// damage to each opponent, dealt at once, then the "may".
func hamSandwichRider(g *game.Game, controller, source uuid.UUID) error {
	var opps []uuid.UUID
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && g.IsOpponent(controller, p.ID) {
			opps = append(opps, p.ID)
		}
	}
	if len(opps) > 0 {
		if err := g.DealDamageEachKeyedForEffect(source, opps, 1, game.KeyedTail{}); err != nil {
			return err
		}
	}
	var holders []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && len(effects.CounterKindsOn(c)) > 0 {
			holders = append(holders, c.InstanceID)
		}
	}
	if len(holders) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    controller,
		FromPlayer: controller,
		Source:     source,
		Question:   "Ham Sandwich — you may remove a counter from a permanent you control",
		Cards:      holders,
		Min:        0,
		Max:        1,
		LiveZone:   game.ZoneBattlefield,
		ThenKey:    hamSandwichPicked,
	})
	return nil
}

// hamSandwichPicked and hamSandwichKind are the "may"'s answers. On-disk
// keys: never renamed, never reused.
var (
	hamSandwichPicked = game.RegisterChooseCardsThen("choose-cards/s82-gap11-k005-ham-sandwich-remove-counter",
		func(g *game.Game, r game.CardsChosen) error {
			if !r.Answered || len(r.Picked) == 0 {
				return nil
			}
			id := r.Picked[0]
			c, ok := effects.BattlefieldCardForEffect(g, id)
			if !ok || c.Controller != r.Chooser {
				return nil
			}
			kinds := effects.CounterKindsOn(c)
			switch len(kinds) {
			case 0:
				return nil
			case 1:
				return g.AddCounterByForEffect(r.Chooser, id, kinds[0], -1)
			}
			options := make([]game.ChoiceOption, 0, len(kinds))
			for _, k := range kinds {
				options = append(options, game.ChoiceOption{Label: k})
			}
			g.QueueOptionPickForEffect(game.OptionPickPrompt{
				Chooser:  r.Chooser,
				Source:   r.Source,
				Question: "Ham Sandwich — which kind of counter do you remove from " + c.PublicName() + "?",
				Options:  options,
				ThenKey:  hamSandwichKind,
				Carry:    []uuid.UUID{id},
			})
			return nil
		})
	hamSandwichKind = game.RegisterOptionPickThen("option-pick/s82-gap11-k005-ham-sandwich-counter-kind",
		func(g *game.Game, r game.OptionPicked) error {
			if r.Option == nil || len(r.Carry) == 0 {
				return nil
			}
			c, ok := effects.BattlefieldCardForEffect(g, r.Carry[0])
			if !ok || c.Controller != r.Chooser || c.Counters[r.Option.Label] <= 0 {
				return nil
			}
			return g.AddCounterByForEffect(r.Chooser, r.Carry[0], r.Option.Label, -1)
		})
)
