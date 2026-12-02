package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d107_helpers.go — shapes the Kamigawa batches d107 and d108 share
// (S82 #5603): the Deceiver cycle, the damaged-creature destruction a granted
// trigger carries, and Cranial Extraction's name search.

// DeceiverLookAtTheTop is "{1}: Look at the top card of your library", the
// first ability of the four Spirit Deceivers: its controller sees the top
// card (the engine records who knows it), and nothing moves.
func DeceiverLookAtTheTop(g *game.Game, item *game.StackItem) error {
	g.LookAtTopOfLibraryForEffect(item.Controller, 1)
	return nil
}

// DeceiverLookAbility is the "{1}: Look at the top card of your library."
// row, identical on every Deceiver.
func DeceiverLookAbility() ActivatedAbility {
	return ActivatedAbility{
		Label:   "{1}: Look at the top card of your library.",
		Purpose: game.Purpose{Answers: game.AnswerValue},
		Cost:    ManaCost("{1}"),
		Effect:  DeceiverLookAtTheTop,
	}
}

// DeceiverRevealAbility is the second row of a Deceiver, "{2}: Reveal the top
// card of your library. If it's a land card, <boon> until end of turn.
// Activate only once each turn." The reveal puts nothing anywhere; the boon is
// the card's own, applied to this creature only when the revealed card is a
// land card as it is revealed (CR 608.2c).
func DeceiverRevealAbility(name, boonText string, pump *game.Pump, boon func(ctx *Context) error) ActivatedAbility {
	label := "{2}: Reveal the top card of your library. If it's a land card, " + boonText + " until end of turn. Activate only once each turn."
	return ActivatedAbility{
		Label:     label,
		Purpose:   game.Purpose{Answers: game.AnswerPump, Pump: pump},
		Cost:      ManaCost("{2}"),
		Condition: OncePerTurnActivation(label),
		Effect: func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			var revealed []uuid.UUID
			if err := (RevealTopOfLibrary{N: 1, Reason: name + " — reveal the top card of your library", Revealed: &revealed}).Apply(ctx); err != nil {
				return err
			}
			if len(revealed) == 0 {
				return nil
			}
			top, ok := g.LookupCardForEffect(revealed[0])
			if !ok || !top.IsLand() {
				return nil
			}
			return boon(ctx)
		},
	}
}

// DestroyTheDamagedCreature is "destroy that creature" for a trigger on a
// source that dealt damage to a creature (Cruel Deceiver's granted ability):
// the creature recorded as the object it was as the trigger went on the
// stack (DamagedCreatureRef, CR 400.7) is destroyed if it is still that
// object on the battlefield.
func DestroyTheDamagedCreature(g *game.Game, item *game.StackItem) error {
	ref := item.Params.Object
	c, ok := g.LookupCardForEffect(ref.ID)
	if !ok || c.ObjectEpoch != ref.Epoch || !OnBattlefield(g, ref.ID) {
		return nil
	}
	return DestroyTarget{Target: ref.ID}.Apply(NewContext(g, item))
}

// WheneverThisDealsDamageToACreatureDestroyIt is "Whenever this creature
// deals damage to a creature, destroy that creature." (any damage, combat or
// not): the damaged creature is recorded as the trigger goes on the stack and
// destroyed as it resolves.
func WheneverThisDealsDamageToACreatureDestroyIt(label string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches:   []game.EventKind{game.EventDealDamage},
		AppliesTo: ThisDealtDamageToACreature,
		Key:       label,
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Object = DamagedCreatureRef(g, ev.Target)
			return item
		},
		Effect: DestroyTheDamagedCreature,
	}
}

// CranialExtraction is "Choose a nonland card name. Search target player's
// graveyard, hand, and library for all cards with that name and exile them.
// Then that player shuffles." Slaughter Games' search, over any player and
// every card: the name is typed as the spell resolves and a target gone by
// then makes the spell do nothing, so no name is asked (CR 608.2b).
func CranialExtraction(label string) func(*game.StackItem, *Context) error {
	return func(_ *game.StackItem, ctx *Context) error {
		victim := TargetedPlayerOf(ctx)
		if victim == uuid.Nil {
			return nil
		}
		ctx.Game.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
			label+" — choose a nonland card name", WithCarry(ctx.ItemTail(cranialExtractionNamed), victim))
		return nil
	}
}

// cranialExtractionNamed is the search once the name (the tail's Word) is
// known. An on-disk key: never renamed, never reused.
var cranialExtractionNamed = CardTail("card-name/s82-old-d107-cranial-extraction", func(ctx *Context, o game.TailOutcome) error {
	name := strings.TrimSpace(o.Tail.Word)
	victim := TailCarry0(o)
	if victim == uuid.Nil {
		return nil
	}
	return SearchLibrary{
		Player:       ctx.Controller(),
		LibraryOwner: victim,
		Predicate: func(c game.Card) bool {
			return name != "" && !c.FaceDown && !c.IsLand() && game.CardNameMatches(c, name)
		},
		Dest:                 game.ZoneExile,
		Unbounded:            true,
		AlsoGraveyardAndHand: true,
		Shuffle:              true,
		Reason:               "Cranial Extraction — search their graveyard, hand and library for nonland cards named " + name,
	}.Apply(ctx)
})
