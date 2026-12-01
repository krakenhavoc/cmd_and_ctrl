package cardsco

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cyclopean Tomb — Artifact {4} (Limited Edition Alpha, S82 OLD batch 905,
// #5642):
//
//	"{2}, {T}: Put a mire counter on target non-Swamp land. That land is a
//	 Swamp for as long as it has a mire counter on it. Activate only during
//	 your upkeep.
//	 When this artifact is put into a graveyard from the battlefield, at the
//	 beginning of each of your upkeeps for the rest of the game, remove all mire
//	 counters from a land that a mire counter was put onto with this artifact
//	 but that a mire counter has not been removed from with this artifact."
//
// The first ability is Aquitect's Will's counter-and-duration shape
// (CounterThenWhileItHasIt) with the CR 305.7 land-type set: the land is a
// Swamp, losing its other land types, while the counter is on it, and the
// effect outlives the Tomb. The link the second ability needs is a note on the
// LAND naming the Tomb as the object it was (id and epoch, so a Tomb that
// returns is a new object, CR 400.7): "put onto with this artifact" is that
// note, "removed from with this artifact" is a second note, and a land that
// leaves the battlefield is a new object that carries neither. When the Tomb
// goes to a graveyard from the battlefield, a delayed trigger fires at the
// beginning of each of its controller's upkeeps: it reschedules itself while a
// marked land remains, and the controller picks one marked land (a prompt when
// there are several) and every mire counter comes off it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1edee40f-d153-4d67-aee7-ef08e11e4a79",
		Name:         "Cyclopean Tomb",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{2}, {T}: Put a mire counter on target non-Swamp land. That land is a Swamp for as long as it has a mire counter on it. Activate only during your upkeep.",
			Purpose:   game.Purpose{Answers: game.AnswerRestrict},
			Cost:      effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Condition: effects.DuringYourUpkeep(),
			Targets:   effects.TargetPermanent("target non-Swamp land", effects.Land(), effects.Not(effects.HasSubtype("Swamp"))),
			Effect:    cyclopeanTombPutCounter,
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Cyclopean Tomb — at the beginning of each of your upkeeps, remove all mire counters from a land it put a mire counter onto",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ref, ok := ctx.SourceRef()
					if !ok {
						return nil
					}
					return cyclopeanTombSchedule(ctx, ref, false)
				}),
		},
	})
}

const cyclopeanTombCounter = "mire"

// cyclopeanTombMark is the note a land carries once the Tomb `ref` put a mire
// counter on it; the cleared note says the Tomb has removed its counters.
func cyclopeanTombMark(ref game.ObjectRef) string {
	return "mire-put-by " + ref.ID.String() + "/" + strconv.Itoa(ref.Epoch)
}

func cyclopeanTombCleared(ref game.ObjectRef) string {
	return "mire-removed-by " + ref.ID.String() + "/" + strconv.Itoa(ref.Epoch)
}

// cyclopeanTombPutCounter is the activated ability: a mire counter on the
// target land, the Swamp effect while it has one, and the Tomb's mark.
func cyclopeanTombPutCounter(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	land, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := effects.CounterThenWhileItHasIt(ctx, land, cyclopeanTombCounter,
		"Cyclopean Tomb — a Swamp while it has a mire counter", game.SetBasicLandTypesMod(ctx.TextSubtypes("Swamp")...)); err != nil {
		return err
	}
	c, ok := g.LookupCardForEffect(land)
	if !ok || c.Counters[cyclopeanTombCounter] <= 0 {
		return nil
	}
	if ref, ok := ctx.SourceRef(); ok {
		g.AddNoteForEffect(land, cyclopeanTombMark(ref))
	}
	return nil
}

// cyclopeanTombSchedule arms the delayed trigger for the Tomb `ref`: the
// beginning of its controller's next upkeep (after this turn when it is a
// reschedule from an upkeep that has begun).
func cyclopeanTombSchedule(ctx *effects.Context, ref game.ObjectRef, afterThisTurn bool) error {
	return effects.ScheduleDelayedTrigger{
		At:                 game.StepUpkeep,
		ControllerTurnOnly: true,
		AfterThisTurn:      afterThisTurn,
		Label:              "Cyclopean Tomb — remove all mire counters from a land it put a mire counter onto",
		Body:               cyclopeanTombBody,
		Params:             game.EffectParams{Object: ref},
	}.Apply(ctx)
}

var cyclopeanTombBody game.BodyRef

func init() {
	cyclopeanTombBody = game.DelayedBody("delayed/s82-old-b905-cyclopean-tomb-upkeep",
		func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
			ref := p.Object
			var marked []uuid.UUID
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.IsLand() && game.NotedIn(c.Notes, cyclopeanTombMark(ref)) && !game.NotedIn(c.Notes, cyclopeanTombCleared(ref)) {
					marked = append(marked, c.InstanceID)
				}
			}
			if len(marked) == 0 {
				return nil // every land it marked has been cleaned or has gone: nothing can be added
			}
			ctx := effects.NewContext(g, item)
			if err := cyclopeanTombSchedule(ctx, ref, true); err != nil {
				return err
			}
			if len(marked) == 1 {
				return cyclopeanTombClean(g, marked[0], ref)
			}
			g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:   item.Controller,
				Source:    item.SourceCardID,
				Question:  "Cyclopean Tomb — choose a land to remove all mire counters from",
				Cards:     marked,
				Min:       1,
				Max:       1,
				Zone:      game.ZoneBattlefield,
				LiveZone:  game.ZoneBattlefield,
				ThenKey:   cyclopeanTombPick,
				Carry:     []uuid.UUID{ref.ID},
				CarryNums: []int{ref.Epoch},
			})
			return nil
		})
}

// cyclopeanTombPick removes the counters from the land the controller named.
// An on-disk key: never renamed, never reused.
var cyclopeanTombPick = game.RegisterChooseCardsThen("choose-cards/s82-old-b905-cyclopean-tomb-land",
	func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) != 1 || len(r.Carry) != 1 || len(r.Nums) != 1 {
			return nil
		}
		return cyclopeanTombClean(g, r.Picked[0], game.ObjectRef{ID: r.Carry[0], Epoch: r.Nums[0]})
	})

// cyclopeanTombClean removes every mire counter from the land and notes that the
// Tomb has removed them.
func cyclopeanTombClean(g *game.Game, land uuid.UUID, ref game.ObjectRef) error {
	c, ok := g.LookupCardForEffect(land)
	if !ok {
		return nil
	}
	if n := c.Counters[cyclopeanTombCounter]; n > 0 {
		if err := g.AddCounterForEffect(land, cyclopeanTombCounter, -n); err != nil {
			return err
		}
	}
	g.AddNoteForEffect(land, cyclopeanTombCleared(ref))
	return nil
}
