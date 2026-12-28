package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f101_helpers.go — S82 GAP7 batch f101 (#6479): Alchemy: Wilds of
// Eldraine cards that need no engine seam beyond the boon reads below.

// Gap7F101StartingPlayerFirstThreeTurns is the condition of Captivating
// Crossroads' tapped entry: it is one of the controller's first three turns
// of the game and the controller was the starting player. Read as the land
// enters (CR 614.12). A seat that is not the starting seat never enters
// tapped for it.
func Gap7F101StartingPlayerFirstThreeTurns(g *game.Game, controller uuid.UUID) bool {
	if g.StartingSeat < 0 || g.StartingSeat >= len(g.Seats) || g.Seats[g.StartingSeat].ID != controller {
		return false
	}
	return CmdrB1IsYourFirstThreeTurns(g, controller)
}

// CondSourceWasBargained is "if <this creature> was bargained" read as the
// effect resolves, off the permanent's own carried record of what was paid
// (the same read as DiminisherWitchWasBargained).
type CondSourceWasBargained struct{}

func (CondSourceWasBargained) Holds(ctx *Context) bool {
	src, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	if !ok {
		return false
	}
	return DiminisherWitchWasBargained(game.Event{}, &src, game.Characteristic{}, ctx.Game)
}

func (CondSourceWasBargained) Condition() (game.FootprintStep, bool) {
	return game.FootprintStep{}, false
}

// Gap7F101YouHaveABoon is the test of "if you have a boon" (Underbridge
// Warlock): the player has a one-time boon that has not been used yet.
func Gap7F101YouHaveABoon(g *game.Game, you uuid.UUID) bool {
	return g.PlayerHasBoonForEffect(you)
}

// Gap7F101ThreeCreaturesDied is "if three or more creatures died this turn":
// the table-wide tally of creatures that died, tokens included.
func Gap7F101ThreeCreaturesDied(g *game.Game, _ uuid.UUID) bool {
	return g.TurnTally.CreaturesDied >= 3
}

// Gap7F101WarlockBoonEndStep is the boon's ability and the card's own end-step
// ability at once ("At the beginning of your end step, if three or more
// creatures died this turn, each opponent loses 5 life and you gain 5
// life." is the boon's; the card's is the mill, draw and life loss).
func Gap7F101BoonDrain(label string) game.TriggeredAbility {
	return InterveningIfYou("three or more creatures died this turn", Gap7F101ThreeCreaturesDied,
		AtYourEndStep(label, Do(EachOpponentLosesLife{N: 5}, GainLife{Amount: 5})))
}

// Gap7F101WickedRoleBoon is the boon of Dunbarrow Revivalist: "When one or
// more creatures enter under your control, create a Wicked Role token
// attached to one of them." One trigger per batch of entries; the creatures
// of the batch are read as it resolves, and with more than one still on the
// battlefield the controller picks the host.
func Gap7F101WickedRoleBoon(label string) game.TriggeredAbility {
	return OncePerBatch(On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && c.Controller == source.Controller
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		hosts := Gap7F101BatchCreatures(g, item.Trigger.Event, item.Controller)
		switch len(hosts) {
		case 0:
			return nil
		case 1:
			return CreateRoleToken{Role: RoleWicked, Host: hosts[0]}.Apply(ctx)
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    item.Controller,
			FromPlayer: item.Controller,
			Source:     item.SourceCardID,
			Question:   "Dunbarrow Revivalist boon — choose the creature the Wicked Role token is attached to",
			Cards:      hosts,
			Min:        1,
			Max:        1,
			LiveZone:   game.ZoneBattlefield,
			ThenKey:    gap7F101WickedRoleHost,
			Asked:      game.NewAskedItem(item),
		})
		return nil
	}))
}

// gap7F101WickedRoleHost attaches the Wicked Role to the picked creature. An
// on-disk key: never renamed, never reused.
var gap7F101WickedRoleHost = game.RegisterChooseCardsThen("choose-cards/dunbarrow-revivalist-boon-host", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || r.Asked == nil {
		return nil
	}
	return CreateRoleToken{Role: RoleWicked, Host: r.Picked[0], Controller: r.Asked.Controller}.Apply(NewContext(g, r.Asked))
})

// Gap7F101BatchCreatures lists the creatures that entered the battlefield
// under `you`'s control in the same batch of events as ev and are still
// there, in the order they entered.
func Gap7F101BatchCreatures(g *game.Game, ev game.Event, you uuid.UUID) []uuid.UUID {
	var ids []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, e := range g.Events {
		if e.Batch != ev.Batch || e.Kind != game.EventETB || seen[e.CardID] {
			continue
		}
		c, ok := g.LookupCardForEffect(e.CardID)
		if !ok || !c.IsCreature() || c.Controller != you {
			continue
		}
		if z := g.FindCardZoneForEffect(e.CardID); z == nil || z.Kind != game.ZoneBattlefield || MovedSince(g, e.CardID, e.Seq) {
			continue
		}
		seen[e.CardID] = true
		ids = append(ids, e.CardID)
	}
	return ids
}

// Gap7F101StunnedCreatureBoon is the boon of Loch Larent: "When you cast a
// creature spell, that creature enters tapped and with a stun counter on
// it." The marks go on the spell as it waits on the stack, so every entry
// replacement sees them; a spell countered first gets nothing, and the boon
// is spent all the same.
func Gap7F101StunnedCreatureBoon(label string) game.TriggeredAbility {
	t := On(game.EventCast, YouCast(Creature()), label, func(g *game.Game, item *game.StackItem) error {
		g.MarkSpellEntersTappedForEffect(item.Params.Object)
		g.MarkSpellEntersWithCountersForEffect(item.Params.Object, game.PromisedCounter{
			Kind:       game.CounterStun,
			Count:      1,
			Source:     item.SourceCardID,
			SourceName: "Loch Larent",
		})
		return nil
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}
