package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f142_helpers.go — shared pieces for GAP7 batch f142, the Vhal and
// Sarevok cards of Alchemy Horizons: Baldur's Gate (S82, #6479, seams S7-03,
// S7-07, S7-13).

// VhalStudyCounter is the kind of counter Vhal, Eager Scholar collects.
const VhalStudyCounter = "study"

// VhalLootAbility is "{T}: Draw a card, then discard a card." of the
// specialized Vhals, and with counter set Vhal, Eager Scholar's "…Put a study
// counter on Vhal, Eager Scholar." The counter is put on after the loot's
// prompts are answered (CR 608.2c).
func VhalLootAbility(counter bool) ActivatedAbility {
	ab := ActivatedAbility{
		Label:   "{T}: Draw a card, then discard a card.",
		Purpose: game.Purpose{Answers: game.AnswerValue},
		Cost:    TapCost(),
		Effect: func(g *game.Game, item *game.StackItem) error {
			return LootOne(g, item, 1)
		},
	}
	if counter {
		ab.Label = "{T}: Draw a card, then discard a card. Put a study counter on Vhal, Eager Scholar."
		ab.Effect = Do(
			Instruction(func(ctx *Context) error { return LootOne(ctx.Game, ctx.Item, 1) }),
			Instruction(func(ctx *Context) error {
				return AddCounter{Target: ctx.Source(), Kind: VhalStudyCounter, N: 1}.Apply(ctx)
			}),
		)
	}
	return ab
}

// vhalRemoveStudyCounters is "remove all study counters from it": how many
// were removed. A Vhal that has left the battlefield has none to remove.
func vhalRemoveStudyCounters(ctx *Context) int {
	if ctx.Item == nil || ctx.Game.AbilitySourceGoneForEffect(ctx.Item) {
		return 0
	}
	c, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	if !ok || c.Counters[VhalStudyCounter] <= 0 {
		return 0
	}
	n := c.Counters[VhalStudyCounter]
	if err := (AddCounter{Target: ctx.Source(), Kind: VhalStudyCounter, N: -n}).Apply(ctx); err != nil {
		return 0
	}
	return n
}

// VhalCreationSeek is Vhal, Scholar of Creation's "remove all study counters
// from it. Seek two creature cards with mana value less than or equal to the
// number of study counters removed this way. Put one of them onto the
// battlefield and shuffle the other into your library."
func VhalCreationSeek(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	n := vhalRemoveStudyCounters(ctx)
	ids := SeekPick(ctx, ctx.Controller(), func(c game.Card) bool {
		return c.HasCardType("creature") && c.ManaValue() <= n
	}, 2)
	if len(ids) == 0 {
		return nil
	}
	return g.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, ctx.Tail(vhalCreationSought))
}

var vhalCreationSought = CardTail("then/s82-gap7-f142-vhal-creation-sought", func(ctx *Context, o game.TailOutcome) error {
	var inHand []uuid.UUID
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneHand {
			inHand = append(inHand, id)
		}
	}
	switch len(inHand) {
	case 0:
		return nil
	case 1:
		return PutCardsFromZoneTogether(ctx, game.ZoneHand, inHand, ctx.Controller(), false)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Vhal, Scholar of Creation — choose one of the sought creature cards to put onto the battlefield; the other is shuffled into your library",
		Cards:    inHand,
		Min:      1,
		Max:      1,
		Zone:     game.ZoneHand,
		ThenKey:  vhalCreationPick,
		Carry:    inHand,
	})
	return nil
})

var vhalCreationPick = game.RegisterChooseCardsThen("choose-cards/s82-gap7-f142-vhal-creation-pick", func(g *game.Game, r game.CardsChosen) error {
	ctx := KeyedContext(g, r.Chooser, r.Source)
	var keep []uuid.UUID
	var rest []uuid.UUID
	for _, id := range r.Carry {
		z := g.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneHand {
			continue
		}
		if len(r.Picked) > 0 && id == r.Picked[0] {
			keep = append(keep, id)
		} else {
			rest = append(rest, id)
		}
	}
	if len(keep) > 0 {
		if err := PutCardsFromZoneTogether(ctx, game.ZoneHand, keep, r.Chooser, false); err != nil {
			return err
		}
	}
	if len(rest) == 0 {
		return nil
	}
	return g.TuckCardsToLibraryKeyedForEffect(rest, game.TuckOptions{}, game.KeyedTail{
		Ref: vhalCreationShuffle, Player: r.Chooser, Source: r.Source,
	})
})

var vhalCreationShuffle = CardTail("then/s82-gap7-f142-vhal-creation-shuffle", func(ctx *Context, _ game.TailOutcome) error {
	return ctx.Game.ShuffleLibraryForEffect(ctx.Controller())
})

// VhalWhenYouDo is the shape of the three Vhals that remove their counters and
// then "when you do" something with that many: the removal runs as the ability
// resolves and, if any counter was removed, the reflexive trigger (CR 603.12)
// goes on the stack with the number as its Amount.
func VhalWhenYouDo(label string, body game.BodyRef) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		n := vhalRemoveStudyCounters(ctx)
		if n <= 0 {
			return nil
		}
		return ReflexiveTrigger{Label: label, Body: body, Params: game.EffectParams{Amount: n}}.Apply(ctx)
	}
}

// VhalElementsBody is "Vhal, Scholar of Elements deals that much damage to
// target creature or planeswalker an opponent controls."
var VhalElementsBody = game.ReflexiveBody("s82-gap7-f142/vhal-elements-damage",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		ctx := NewContext(g, item)
		t, ok := FirstLegalTarget(ctx)
		if !ok {
			return nil
		}
		return DealDamage{Source: ctx.Source(), Target: t.ID, Amount: p.Amount}.Apply(ctx)
	},
	ConstTargets(func() *game.TargetSpec {
		return TargetPermanent("target creature or planeswalker an opponent controls",
			And(Or(Creature(), Planeswalker()), OpponentControls()))
	}))

// VhalMortalityBody is "put target creature card with mana value less than or
// equal to the number of study counters removed this way from a graveyard onto
// the battlefield under your control."
var VhalMortalityBody = game.ReflexiveBody("s82-gap7-f142/vhal-mortality-reanimate",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		ctx := NewContext(g, item)
		t, ok := FirstLegalTarget(ctx)
		if !ok || t.Kind != game.TargetCard {
			return nil
		}
		return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield, Controller: ctx.Controller()}.Apply(ctx)
	},
	func(_ uuid.UUID, p game.EffectParams) *game.TargetSpec {
		return TargetCardInGraveyard("target creature card with mana value "+strconv.Itoa(p.Amount)+" or less from a graveyard",
			Creature(), ManaValueLE(p.Amount))
	})

// VhalTacticsBody is "distribute that many +1/+1 counters among any number of
// target creatures."
var VhalTacticsBody = game.ReflexiveBody("s82-gap7-f142/vhal-tactics-counters",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		return PutDividedCounters(NewContext(g, item), game.CounterPlusOne)
	},
	func(_ uuid.UUID, p game.EffectParams) *game.TargetSpec {
		return TargetCreature("any number of target creatures").WithCount(1, p.Amount).Dividing(Divide(p.Amount))
	})

// VhalProphecyLook is Vhal, Scholar of Prophecy's "remove all study counters
// from it. Look at that many cards from the top of your library. Put one of
// those cards into your hand and the rest on the bottom of your library in a
// random order."
func VhalProphecyLook(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	n := vhalRemoveStudyCounters(ctx)
	if n <= 0 {
		return nil
	}
	player := ctx.Controller()
	return TakeFromLibraryToHand{
		Player: player,
		Cards:  g.LookAtTopOfLibraryForEffect(player, n),
		Max:    1,
		Label:  "Vhal, Scholar of Prophecy — put one of those cards into your hand and the rest on the bottom of your library in a random order",
		Key:    TakeRestBottomRandom,
	}.Apply(ctx)
}

// SarevokDeadlySeekAndConjure is "seek a creature card and put it into your
// graveyard, then conjure two duplicates of it into your graveyard."
func SarevokDeadlySeekAndConjure(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	player := ctx.Controller()
	ids := SeekPick(ctx, player, func(c game.Card) bool { return c.HasCardType("creature") }, 1)
	if len(ids) == 0 {
		return nil
	}
	if err := g.PutFromLibraryIntoGraveyardForEffect(player, ids[0]); err != nil {
		return err
	}
	_, err := ConjureDuplicates(ctx, player, game.ZoneGraveyard, game.KeyedTail{}, ids[0], ids[0])
	return err
}

// SarevokCombatPump is "At the beginning of combat on your turn, target
// creature you control gets +X/+0 until end of turn, where X is the number of
// creature cards in your graveyard."
func SarevokCombatPump(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	t, ok := FirstLegalTarget(ctx)
	if !ok {
		return nil
	}
	x := GapGraveyardCardsMatching(g, ctx.Controller(), func(c game.Card) bool { return c.HasCardType("creature") })
	if x <= 0 {
		return nil
	}
	return UntilEndOfTurn(ctx, t.ID, nil, "Sarevok — +X/+0", game.ModifyPTMod(x, 0))
}
