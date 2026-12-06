package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nature Demands an Offering — Scheme (Archenemy: Nicol Bolas, GAP7 batch f220,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, target opponent chooses a creature you
//	 don't control and puts it on top of its owner's library, then repeats this
//	 process for an artifact, an enchantment, and a land. Then the owner of each
//	 permanent chosen this way shuffles."
//
// The opponent is targeted as the ability goes on the stack (CR 603.3d). As it
// resolves that opponent makes four choices in turn, each after the last
// permanent has moved: a creature, an artifact, an enchantment and a land, each
// one the archenemy does not control (the target's own and the other opponents'
// are all eligible); a type with no candidate is skipped. The chosen permanent
// goes on top of its owner's library (CR 400.7). Once all four are done the
// owner of each permanent chosen this way shuffles their library, once each.
//
// No simplification.
func init() {
	trigger := effects.WhenYouSetThisSchemeInMotion(natureDemandsName+" — target opponent chooses a creature, an artifact, an enchantment and a land you don't control; each goes on top of its owner's library; the owners shuffle",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			target := effects.TargetedPlayerOf(ctx)
			if target == uuid.Nil {
				return nil
			}
			return natureDemandsAsk(g, item, target, 0, nil)
		})
	trigger.Targets = effects.TargetPlayer("target opponent", effects.Opponent())
	effects.Register(effects.Spec{
		OracleID:     "041edb3a-e7f3-4118-9974-99b622d18b09",
		Name:         natureDemandsName,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered:    []game.TriggeredAbility{trigger},
	})
	// Registered here, not in a var block: each answer asks the next choice,
	// which names the pick's key (an initialization cycle otherwise).
	natureDemandsChosen = game.RegisterChooseCardsThen("choose-cards/nature-demands-an-offering-chosen", natureDemandsAnswered)
	natureDemandsTucked = game.RegisterTail("then/nature-demands-an-offering-tucked", func(g *game.Game, o game.TailOutcome) error {
		if len(o.Tail.Carry) == 0 {
			return nil
		}
		target, owners := o.Tail.Carry[0], o.Tail.Carry[1:]
		return natureDemandsAsk(g, natureDemandsItem(o.Tail.Player, o.Tail.Source), target, o.Tail.N, owners)
	})
}

const natureDemandsName = "Nature Demands an Offering"

// natureDemandsKinds are the four choices, in printed order.
var natureDemandsKinds = []struct {
	noun  string
	match effects.CardPredicate
}{
	{"creature", effects.Creature()},
	{"artifact", effects.Artifact()},
	{"enchantment", effects.Enchantment()},
	{"land", effects.Land()},
}

// natureDemandsItem is the asking ability as a stand-in item: its controller
// and source scheme, which is all the later steps read.
func natureDemandsItem(controller, source uuid.UUID) *game.StackItem {
	return &game.StackItem{Kind: game.StackItemTriggered, Controller: controller, Owner: controller, SourceCardID: source}
}

// natureDemandsAsk asks `target` for the next kind's permanent, or, with all
// four done, shuffles the owners'. `owners` are the owners of what was chosen so
// far.
func natureDemandsAsk(g *game.Game, item *game.StackItem, target uuid.UUID, idx int, owners []uuid.UUID) error {
	for ; idx < len(natureDemandsKinds); idx++ {
		kind := natureDemandsKinds[idx]
		var candidates []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller != item.Controller && kind.match(g, item.Controller, c) {
				candidates = append(candidates, c.InstanceID)
			}
		}
		if len(candidates) == 0 {
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:   target,
			Source:    item.SourceCardID,
			Question:  natureDemandsName + " — choose a " + kind.noun + " the archenemy doesn't control to put on top of its owner's library",
			Cards:     candidates,
			Min:       1,
			Max:       1,
			Zone:      game.ZoneBattlefield,
			LiveZone:  game.ZoneBattlefield,
			AnyOwner:  true,
			ThenKey:   natureDemandsChosen,
			Carry:     append([]uuid.UUID{item.Controller, target}, owners...),
			CarryNums: []int{idx},
		})
		return nil
	}
	seen := map[uuid.UUID]bool{}
	for _, owner := range owners {
		if seen[owner] {
			continue
		}
		seen[owner] = true
		if err := g.ShuffleLibraryForEffect(owner); err != nil {
			return err
		}
	}
	return nil
}

// natureDemandsTucked is the tuck's tail: the next choice. Set in init.
var natureDemandsTucked game.TailRef

// natureDemandsChosen is one choice answered: the permanent goes on top of its
// owner's library, and the next choice follows. An on-disk key: never renamed,
// never reused.
var natureDemandsChosen game.ChooseCardsThen

func natureDemandsAnswered(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) < 2 || len(r.Nums) == 0 {
		return nil
	}
	controller, target, owners := r.Carry[0], r.Carry[1], append([]uuid.UUID(nil), r.Carry[2:]...)
	next := r.Nums[0] + 1
	if len(r.Picked) == 0 {
		return natureDemandsAsk(g, natureDemandsItem(controller, r.Source), target, next, owners)
	}
	id := r.Picked[0]
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return natureDemandsAsk(g, natureDemandsItem(controller, r.Source), target, next, owners)
	}
	carry := append([]uuid.UUID{target}, owners...)
	carry = append(carry, c.Owner)
	return g.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{id}, game.TuckOptions{},
		game.KeyedTail{Ref: natureDemandsTucked, Player: controller, Source: r.Source, Carry: carry, N: next})
}
