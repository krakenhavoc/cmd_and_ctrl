package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arcanum Things — Artifact — Equipment {1}{W} (Mystery Booster 2, S82 gap batch
// d131, #5465):
//
//	"Equipped creature has flying.
//	 Equip {2}
//	 Equipment swap {2}{W} ({2}{W}: Exchange this Equipment with an Equipment
//	 card in your hand. If this Equipment was attached to a creature, attach the
//	 new Equipment to that creature.)"
//
// Equipment swap is an ordinary activated ability. As it resolves it records
// the creature this Equipment is attached to, then asks its controller for an
// Equipment card in their hand (nothing happens without one, or if this
// Equipment has left the battlefield). The answer returns this Equipment to its
// owner's hand and puts the chosen card onto the battlefield, attached to the
// recorded creature if it is still a creature on the battlefield (CR 303.4j,
// 301.5), unattached otherwise.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91b316ed-c7c2-495a-b160-7f6cb1a78943",
		Name:         "Arcanum Things",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.GrantToAttached("flying")},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{2}"),
			{
				Label:   "Equipment swap {2}{W}",
				Cost:    effects.ManaCost("{2}{W}"),
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Effect:  arcanumThingsSwap,
			},
		},
	})
}

// arcanumThingsPick is the Equipment card chosen from the hand. An on-disk key:
// never renamed, never reused. The return to hand is keyed, so the new
// Equipment enters only once this one has really reached a hand (CR 614, 903.9).
var arcanumThingsPick = effects.AskedPick("choose-cards/arcanum-things-swap", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) != 1 || len(r.Carry) < 2 {
		return nil
	}
	g := ctx.Game
	self, host := r.Carry[0], r.Carry[1]
	if !effects.OnBattlefield(g, self) {
		return nil
	}
	if z := g.FindCardZoneForEffect(r.Picked[0]); z == nil || z.Kind != game.ZoneHand {
		return nil
	}
	return effects.BounceToHand{
		Target: self,
		ThenTail: game.KeyedTail{
			Ref:    arcanumThingsEnter,
			Player: r.Chooser,
			Source: self,
			Carry:  []uuid.UUID{r.Picked[0], host},
		},
	}.Apply(ctx)
})

// arcanumThingsEnter is the second half of the exchange: the chosen Equipment
// card enters, attached to the creature this one was attached to if that is
// still a creature on the battlefield (CR 303.4j, 301.5). An on-disk key.
var arcanumThingsEnter = effects.CardTail("tail/arcanum-things-enter", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) != 1 || len(o.Tail.Carry) < 2 {
		return nil
	}
	g := ctx.Game
	card, host := o.Tail.Carry[0], o.Tail.Carry[1]
	if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneHand {
		return nil
	}
	opts := game.ZoneEntryOptions{Controller: o.Tail.Player}
	if host != uuid.Nil && effects.OnBattlefield(g, host) {
		if hostCard, ok := g.LookupCardForEffect(host); ok && hostCard.IsCreature() {
			opts.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
		}
	}
	return g.PutFromHandOntoBattlefieldKeyedForEffect(card, opts, game.KeyedTail{})
})

// arcanumThingsSwap queues the pick as the ability resolves.
func arcanumThingsSwap(g *game.Game, item *game.StackItem) error {
	self := item.SourceCardID
	if !effects.OnBattlefield(g, self) {
		return nil
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Hand.Cards {
		if c.HasSubtype("Equipment") {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	host := uuid.Nil
	if h := effects.AttachedHostFor(g, self); h != nil {
		host = h.InstanceID
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   self,
		Question: "Arcanum Things — exchange with an Equipment card in your hand",
		Cards:    ids,
		Min:      1,
		Max:      1,
		Zone:     game.ZoneHand,
		ThenKey:  arcanumThingsPick,
		Carry:    []uuid.UUID{self, host},
		Asked:    game.NewAskedItem(item),
	})
	return nil
}
