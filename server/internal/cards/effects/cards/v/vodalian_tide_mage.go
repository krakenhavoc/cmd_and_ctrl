package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vodalian Tide Mage — Creature — Merfolk Wizard {1}{G}{U}, 3/3 (Alchemy:
// Dominaria United, set ydmu; S82 GAP7 batch f184, #6479):
//
//	"Whenever one or more other nontoken creatures you control deal combat
//	 damage to a player, choose one of those creatures. Conjure a duplicate
//	 of the chosen creature into your hand."
//
// One trigger for each player damaged in a combat damage step (CR 603.2c,
// OncePerBatchPerPlayer). "Those creatures" are the other nontoken creatures
// you control that dealt combat damage to that player in the same batch, read
// off the turn's event log as the ability resolves; one is chosen when there
// are two or more, and a creature that has since left is still a card whose
// printed characteristics the duplicate takes (S7-13).
//
// No simplification.
func init() {
	const label = "Vodalian Tide Mage — choose one of those creatures and conjure a duplicate of it into your hand"
	t := effects.OncePerBatchPerPlayer(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return vodalianDamager(ev, source, g)
	}, label, vodalianConjure))
	effects.Register(effects.Spec{
		OracleID:     "45c55ddc-0aec-421c-9c72-75f968372b40",
		Name:         "Vodalian Tide Mage",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}

// vodalianDamager is "another nontoken creature you control dealt combat
// damage to a player".
func vodalianDamager(ev game.Event, source *game.Card, g *game.Game) bool {
	if !effects.CombatDamageToPlayerBy(ev, source.Controller, g) || ev.Source == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && !effects.IsToken(c)
}

// vodalianCreatures are those creatures: the damagers in the trigger's batch
// that hit the damaged player, each once, in the order they connected.
func vodalianCreatures(g *game.Game, item *game.StackItem) []uuid.UUID {
	if item.Trigger == nil {
		return nil
	}
	first := item.Trigger.Event
	src, ok := g.LookupCardForEffect(item.SourceCardID)
	var out []uuid.UUID
	for _, ev := range g.EventsThisTurn() {
		if ev.Batch != first.Batch || ev.Target != first.Target || ev.Kind != game.EventDealDamage {
			continue
		}
		if ok && !vodalianDamager(ev, &src, g) {
			continue
		}
		dup := false
		for _, id := range out {
			dup = dup || id == ev.Source
		}
		if !dup {
			out = append(out, ev.Source)
		}
	}
	if len(out) == 0 {
		out = append(out, first.Source)
	}
	return out
}

func vodalianConjure(g *game.Game, item *game.StackItem) error {
	creatures := vodalianCreatures(g, item)
	if len(creatures) == 1 {
		return vodalianDuplicate(g, item.Controller, item.SourceCardID, creatures[0])
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Vodalian Tide Mage — choose one of those creatures",
		Cards:    creatures,
		Min:      1,
		Max:      1,
		ThenKey:  vodalianChosen,
	})
	return nil
}

func vodalianDuplicate(g *game.Game, who, source, of uuid.UUID) error {
	_, err := g.ConjureDuplicateForEffect(game.ConjureSpec{Player: who, Source: source, Zone: game.ZoneHand}, of)
	return err
}

// vodalianChosen conjures the duplicate of the chosen creature. An on-disk
// key: never renamed, never reused.
var vodalianChosen = game.RegisterChooseCardsThen("choose-cards/s82-gap7-f184-vodalian-tide-mage",
	func(g *game.Game, r game.CardsChosen) error {
		if !r.Answered || len(r.Picked) != 1 {
			return nil
		}
		return vodalianDuplicate(g, r.Chooser, r.Source, r.Picked[0])
	})
