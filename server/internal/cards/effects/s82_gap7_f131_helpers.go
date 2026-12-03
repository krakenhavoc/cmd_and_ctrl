package effects

import (
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f131_helpers.go — S82 GAP7 batches f131 to f133 (#6479): the
// shared vocabulary of the perpetual-change cards that give a card
// "This spell costs {N} less / more to cast" and that return a card
// when it dies.

// Gap7SpellCostGrant is the ability bundle of "It perpetually gains 'This
// spell costs {N} less to cast.'" (or "more"): an AbilityGrant a card
// declares in Spec.Grants and gives with game.GrantAbilitiesMod(key). The
// bundle carries one self cost modifier (game.SelfCostModifiersFor reads
// it off the card's perpetual changes, wherever the card is cast from).
// `key` is the bundle's name, an on-disk identity: never renamed.
func Gap7SpellCostGrant(key string, n int, less bool) AbilityGrant {
	text := "This spell costs {" + itoa(n) + "} more to cast."
	mod := CostsMore(n, text)
	if less {
		text = "This spell costs {" + itoa(n) + "} less to cast."
		mod = CostsLess(n, text)
	}
	return AbilityGrant{Key: key, SelfCostModifiers: []game.CostModifier{mod}, Text: text}
}

func itoa(n int) string { return strconv.Itoa(n) }

// Gap7TargetsACreature passes when one of the targets the priced spell was
// announced with (CR 601.2c, read at 601.2f) is a creature on the
// battlefield. A target-reading predicate: the modifier that uses it sets
// ReadsTargets.
func Gap7TargetsACreature() CostPredicate {
	return func(q game.CostQuery) bool {
		if q.Game == nil {
			return false
		}
		for _, t := range q.Targets {
			if t.Kind != game.TargetCard || !OnBattlefield(q.Game, t.ID) {
				continue
			}
			if c, ok := q.Game.LookupCardForEffect(t.ID); ok && c.IsCreature() {
				return true
			}
		}
		return false
	}
}

// Gap7FirstCreatureTargetingSpellOnYourTurn is "the first spell you cast
// during each of your turns that targets a creature" (Head of the Class):
// it is the source's controller's turn, the spell targets a creature and
// none of the spells they cast this turn did (the tally is bumped after a
// spell is priced, so none so far means this one is the first). A
// target-reading predicate.
func Gap7FirstCreatureTargetingSpellOnYourTurn() CostPredicate {
	targets := Gap7TargetsACreature()
	return func(q game.CostQuery) bool {
		return q.Game != nil && IsYourTurn(q.Game, q.Controller) && targets(q) &&
			q.Game.CastTallyFor(q.Controller).TargetingCreature == 0
	}
}

// Gap7ReturnListedToBattlefieldTappedBody is the body of "When that creature dies
// this turn, return it to the battlefield tapped under its owner's
// control": each listed card still in a graveyard comes back tapped under
// its owner's control (CR 603.7c).
var Gap7ReturnListedToBattlefieldTappedBody = game.SimpleDelayedBody("graveyard/gap7-return-listed-to-battlefield-tapped",
	func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, t := range item.Targets {
			if t.Kind != game.TargetCard {
				continue
			}
			if z := g.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneGraveyard {
				continue
			}
			if err := (ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield, Tapped: true}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})

// Gap7ReturnTappedWhenItDiesThisTurn schedules "When <id> dies this turn,
// return it to the battlefield tapped under its owner's control": an
// event-delayed trigger on the object, controlled by the resolving
// spell's controller, until cleanup and pinned to the object so a flicker
// ends it (CR 400.7).
func Gap7ReturnTappedWhenItDiesThisTurn(ctx *Context, id uuid.UUID, label string) {
	d := ctx.Game.PinnedTo(ctx.Game.UntilEndOfTurnDuration(), id)
	ctx.Game.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   ctx.Controller(),
		SourceCardID: ctx.Source(),
		Label:        label,
		On:           []game.EventKind{game.EventLTB},
		Condition:    TheListedObjectDiedCondition,
		Cards:        []uuid.UUID{id},
		Duration:     &d,
		Body:         Gap7ReturnListedToBattlefieldTappedBody,
	})
}

// Gap7CardsYouOwnWithXInCost is "each card you own with {X} in its mana
// cost": every such card `owner` owns, in every zone (the card's printed
// mana cost, CR 107.3).
func Gap7CardsYouOwnWithXInCost(g *game.Game, owner uuid.UUID) []uuid.UUID {
	return g.OwnedCardsMatchingForEffect(owner, func(c game.Card) bool {
		return strings.Contains(strings.ToUpper(c.ManaCost), "{X}")
	})
}
