package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c020_helpers.go — shared shapes of the GAP4 batch c020 cards
// (#5578, #5579, #5580). A file of its own, so concurrent batches never
// collide.

// Amplify is "Amplify N" (CR 702.38a): "As this creature enters, you may reveal
// any number of cards from your hand that share a creature type with it. This
// creature enters with N +1/+1 counters on it for each card revealed this
// way." Kilnmouth Dragon's is Amplify 3 over Dragon cards.
//
// It is an entry replacement with a card choice (EntryCardChoice, the shape of
// a reveal-land and of Devour), whose Then puts the counters on the ENTRY
// (ev.AddCounterAtETB), so they are on the creature as it arrives (CR 614.1c,
// 614.12) and Doubling Season and Hardened Scales see them. The cards are only
// revealed (CR 701.20b): they stay in hand. The entering creature is never a
// candidate (CR 614.13a). `matches` reads a card in a hand, where only printed
// characteristics exist, and a changeling card counts for every creature type.
// Declining reveals nothing and the creature enters with no counters.
func Amplify(name string, n int, creatureType string) game.ReplacementEffect {
	r := entersOnlyIf(name,
		fmt.Sprintf("%s — amplify %d: reveal any number of %s cards from your hand as it enters.", name, n, creatureType),
		&game.EntryCardChoice{
			Action:  game.EntryCardReveal,
			Matches: func(c game.Card) bool { return c.HasSubtypeWord(creatureType) },
			Min:     0,
			// "Any number": the engine clamps the ceiling to the cards on offer.
			Max: 1 << 10,
			Then: func(_ *game.Game, ev *game.ReplacementEvent, picked []uuid.UUID) error {
				if len(picked) > 0 {
					ev.AddCounterAtETB(game.CounterPlusOne, n*len(picked))
				}
				return nil
			},
		})
	// Declining is not a graveyard trip: the creature enters either way.
	r.Replace = nil
	r.RowLabel = fmt.Sprintf("Amplify %d: you may reveal any number of %s cards from your hand as it enters; it enters with %d +1/+1 counters on it for each.", n, creatureType, n)
	return r
}

// ACreatureWasReturnedToYourHand is the When of "whenever this creature or
// another creature is returned to your hand from the battlefield" (Stormfront
// Riders): a creature, as it last existed on the battlefield (CR 603.10a), left
// for a hand that is the source controller's. The hand is the owner's (CR 400.3),
// so a creature you control but don't own that goes home does not count, and
// one you own that an opponent controls and is bounced does. The event is the
// leaves-the-battlefield one, so the source itself being returned is seen too.
func ACreatureWasReturnedToYourHand(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneHand {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Owner == source.Controller && LeftAsType(ev, c, "creature")
}

// ReturnTwoCreaturesYouControl is "return two creatures you control to their
// owner's hand" (Stormfront Riders): the controller picks exactly two of their
// creatures as it resolves (CR 608.2c), the source itself included, or all of
// them when they control fewer than two (CR 609.3), and they go back together.
// Nothing happens with no creature.
func ReturnTwoCreaturesYouControl(question string) Effect {
	return Do(Instruction(func(ctx *Context) error {
		return ChoosePermanents{
			Question: question,
			Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
				var out []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == of && c.IsCreature() {
						out = append(out, c.InstanceID)
					}
				}
				n := min(2, len(out))
				return out, n, n
			},
			Keyed: returnedTogetherPick,
		}.Apply(ctx)
	}))
}

// returnedTogetherPick returns every chosen permanent to its owner's hand as
// ONE simultaneous exit (Sunken Hope's), so a leaves-the-battlefield ability
// that is among them sees the others go too (CR 603.10a), where BouncedChosen
// returns them one at a time. An on-disk key: never renamed, never reused.
var returnedTogetherPick = RegisterPermanentsPick("permanents-pick/s82-old-c020-return-together", PermanentsDef{
	Then: func(ctx *Context, picked game.PromptedPicks) error {
		if ids := picked.Cards(); len(ids) > 0 {
			ctx.Game.BounceCardsToHandForEffect(ids)
		}
		return nil
	},
})

// SourceCountersDamageToTarget is "this creature deals damage equal to the
// number of +1/+1 counters on it to any target" (Kilnmouth Dragon): the count
// is read as the ability resolves from the source as it last existed (CR
// 608.2h), so a Dragon that has left still deals it. Nothing happens for none.
func SourceCountersDamageToTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	info, ok := ctx.SourcePermanent()
	if !ok {
		return nil
	}
	n := info.Counters[game.CounterPlusOne]
	if n <= 0 {
		return nil
	}
	for _, t := range ctx.LegalTargets() {
		return DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: n}.Apply(ctx)
	}
	return nil
}
