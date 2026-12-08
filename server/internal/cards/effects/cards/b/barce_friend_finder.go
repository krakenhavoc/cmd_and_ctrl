package cardsb

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Barce, Friend Finder — {2}{U} Legendary Creature — Human Wizard, 2/3
// (Unknown Event playtest, S82 GAP10 seam S10-03, #6479):
//
//	"You may play Barce and any other legend with one color identity or
//	 less as your commanders as though they each had partner.
//	 Whenever another legendary creature you control dies, you may put it
//	 into your command zone. It replaces one of your commanders."
//
// The first sentence is deck construction (deck.variantGrants: the other
// commander is any legendary card whose colour identity has at most one
// colour). The trigger is built on the owner's Q27 reading
// (docs/rulings/un-readings.md): the dead creature goes to your command
// zone and becomes your commander even if another player owns it
// (ownership does not change, game.Card.CommanderOf); the commander it
// replaces, chosen when you have more than one, stops being a commander
// and, if it is in the command zone, goes to its owner's graveyard; its
// commander tax and commander damage start at zero. "It" is the card that
// died, still in the graveyard it went to (CR 400.7); a token that died
// cannot move there (CR 111.8), so it replaces nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2991efc4-1ee5-4b9d-a006-e8ebb3d6768a",
		Name:         "Barce, Friend Finder",
		Completeness: effects.CompletenessFull,
		Caveats:      []string{barceReading},
		// The owner's Q27 reading, not a gap in the card (docs/rulings/un-readings.md).
		CaveatIsReading: true,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, barceAnotherLegendYouControlDied,
				"Barce, Friend Finder — you may put it into your command zone; it replaces one of your commanders",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					dead := item.Trigger.Event.CardID
					if !effects.DiedCardStillInGraveyard(ctx, dead) {
						return nil
					}
					c, ok := g.LookupCardForEffect(dead)
					if !ok || c.IsToken() {
						return nil
					}
					return effects.MayChoice{
						Question: "Barce, Friend Finder — put " + c.Name + " into your command zone? It replaces one of your commanders.",
						Then:     barcePutIntoCommandZone,
						Carry:    []uuid.UUID{dead},
						Word:     strconv.Itoa(c.ObjectEpoch),
					}.Apply(ctx)
				}),
		},
	})
}

// barceReading is the owner's Q27 reading, as the card's caveat.
const barceReading = "Read as: the creature becomes your commander even if another player owns it, and the commander it replaces stops being one and, if it is in the command zone, goes to its owner's graveyard."

// barceAnotherLegendYouControlDied is the trigger's condition: another
// creature that was legendary and under the trigger's controller's control
// as it last existed on the battlefield went to a graveyard.
func barceAnotherLegendYouControlDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard || ev.CardID == uuid.Nil || ev.CardID == source.InstanceID {
		return false
	}
	dead, ok := g.LookupCardForEffect(ev.CardID)
	return ok && effects.LeftAsType(ev, dead, "Creature") && effects.LeftAsSupertype(ev, dead, "Legendary") &&
		effects.LeftUnderControlOf(ev, dead) == source.Controller
}

// barcePutIntoCommandZone is the "yes": with one commander or none there is
// nothing to choose; with more, the controller chooses the one it replaces.
// An on-disk key: never renamed, never reused.
var barcePutIntoCommandZone = effects.MayYes("may/barce-friend-finder-command-zone", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	dead := r.Carry[0]
	epoch, err := strconv.Atoi(r.Word)
	if err != nil {
		return nil
	}
	g, you := ctx.Game, ctx.Controller()
	var mine []uuid.UUID
	for _, id := range g.CommandersOfForEffect(you) {
		if id != dead {
			mine = append(mine, id)
		}
	}
	if len(mine) > 1 {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:   you,
			Source:    ctx.Source(),
			Question:  "Barce, Friend Finder — choose the commander it replaces",
			Cards:     mine,
			Min:       1,
			Max:       1,
			ThenKey:   barceReplacedPick,
			Carry:     []uuid.UUID{dead},
			CarryNums: []int{epoch},
		})
		return nil
	}
	replaced := uuid.Nil
	if len(mine) == 1 {
		replaced = mine[0]
	}
	_, err = g.SwapCommanderForEffect(you, dead, epoch, replaced)
	return err
})

// barceReplacedPick swaps in the creature for the chosen commander. An
// on-disk key: never renamed, never reused.
var barceReplacedPick = game.RegisterChooseCardsThen("choose-cards/barce-friend-finder-replaced", func(g *game.Game, r game.CardsChosen) error {
	if !r.Answered || len(r.Picked) == 0 || len(r.Carry) == 0 || len(r.Nums) == 0 {
		return nil
	}
	_, err := g.SwapCommanderForEffect(r.Chooser, r.Carry[0], r.Nums[0], r.Picked[0])
	return err
})
