package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// EachPlayerDiscardsHandThenDraws is "each player discards their hand, then
// draws N cards": every discard lands before any draw, you first.
func EachPlayerDiscardsHandThenDraws(g *game.Game, item *game.StackItem, n int) error {
	ctx := NewContext(g, item)
	players := TablePlayers(ctx)
	for _, id := range players {
		if _, err := DiscardWholeHand(g, id); err != nil {
			return err
		}
	}
	for _, id := range players {
		if err := (DrawCards{Player: id, N: n}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// NewChampionOfEither is "Champion a <A> or <B>" (CR 702.72a; Unstoppable Ash):
// the same champion, with either creature type naming the permanent to exile.
func NewChampionOfEither(cardName, typeA, typeB, pickKey string, after game.TailRef) *champion {
	c := NewChampion(cardName, typeA, pickKey, after)
	c.orType = typeB
	c.question = cardName + " — exile another " + typeA + " or " + typeB + " you control (or sacrifice " + cardName + ")"
	return c
}

// AttachThisToAnEnteringSoldier is "Whenever a Soldier creature enters, you may
// attach this Equipment to it" (Veteran's Armaments): any player's Soldier, so
// the Equipment may land on a creature its controller does not control. Attached
// only if both are still on the battlefield as the trigger resolves.
func AttachThisToAnEnteringSoldier(name string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventETB},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			if ev.Kind != game.EventETB || ev.CardID == uuid.Nil || ev.CardID == source.InstanceID {
				return false
			}
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Soldier"))
		},
		Key: name + " — you may attach this Equipment to the Soldier that entered",
		Effect: func(g *game.Game, item *game.StackItem) error {
			return attachSourceToEntered(g, item.SourceCardID, item.Trigger.Event.CardID)
		},
		OptionalPrompt: &game.TriggerOptionalPrompt{
			Question: name + " — attach this Equipment to the Soldier that entered?",
		},
	}
}

// AttackingCreatureCount is the number of attacking creatures, whoever controls
// them, counted as an effect resolves (CR 608.2h).
//
// `viewer` is the controller of the counting ability: at an Emperor table
// it sees only the attackers within its range of influence (CR 801.11,
// #9490).
func AttackingCreatureCount(g *game.Game, viewer uuid.UUID) int {
	return CountSeenOnBattlefield(g, viewer, func(c game.Card) bool {
		return c.IsCreature() && c.AttackingTarget != uuid.Nil
	})
}

// ElementalCardsInGraveyard is the number of Elemental cards in a player's
// graveyard (Sunflare Shaman's X); `word` is the type as the source's text reads
// it (CR 612.2).
func ElementalCardsInGraveyard(g *game.Game, player uuid.UUID, word string) int {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return 0
	}
	n := 0
	for i := range p.Graveyard.Cards {
		if p.Graveyard.Cards[i].HasSubtype(word) {
			n++
		}
	}
	return n
}
