package cardsd

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Davriel, Soul Broker — Legendary Planeswalker — Davriel {2}{B}{B}, loyalty 4
// (Jumpstart: Historic Horizons, digital; S82 GAP11 batch k014, seam S11-15,
// #6479):
//
//	"+1: Until your next turn, whenever an opponent attacks you and/or
//	 planeswalkers you control, they discard a card. If they can't, they
//	 sacrifice an attacking creature.
//	 −2: Accept one of Davriel's offers, then accept one of Davriel's
//	 conditions.
//	 −3: Target creature an opponent controls perpetually gets -3/-3."
//
// The offers and conditions are Wizards' published lists (owner answer Q16,
// s82/data/q16_digital_definitions.json on work/s82-cards): as the −2
// resolves, three of the eight offers are drawn at random and you choose one,
// which is carried out; then three of the eight conditions are drawn at
// random and you choose one, which is carried out too. Each pick is a keyed
// option prompt (the draw is the keyed pick stream, so an undo rewinds it),
// and the three it shows are carried on the prompt as numbers. The eight
// emblems among them are the card's first emblem and its seven more
// (Spec.MoreEmblems), numbered in list order: offers 5–8 are variants 1–4,
// conditions 5–8 variants 5–8.
//
//   - "Exile two cards from your hand. If fewer than two cards were exiled
//     this way, each opponent draws cards equal to the difference." With more
//     than two cards in hand you choose two; with two or fewer the whole hand
//     goes, and each opponent draws the shortfall.
//   - "Sacrifice two permanents" is your choice of two (one or none when you
//     have fewer).
//   - "Davriel planeswalkers you control have '+2: Draw a card.'" is a granted
//     loyalty ability (ADR 0093, 0140) over planeswalkers with the Davriel
//     subtype.
//
// The +1 is a delayed trigger until your next turn, once for each
// declaration of attackers whose defenders include you or a planeswalker you
// control (CR 603.2c); the attacking player discards a card of their choice,
// or, with an empty hand, sacrifices an attacking creature of their choice.
// The −3 is a perpetual -3/-3 (S7-04).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "22b5721d-c187-4e0f-b752-52c2a26f3505",
		Name:            davrielName,
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Grants: []effects.AbilityGrant{{
			Key: davrielDrawGrant,
			Activated: []effects.ActivatedAbility{{
				Label:  "+2: Draw a card.",
				Cost:   effects.LoyaltyCost(2),
				Effect: effects.Do(effects.DrawCards{N: 1}),
			}},
			Text: "[+2]: Draw a card.",
		}},
		Emblem: &effects.EmblemSpec{
			Label:  davrielName + " emblem (creatures +2/+0)",
			Text:   "Creatures you control get +2/+0.",
			Static: []game.StaticAbility{davrielCreaturePower("Creatures you control get +2/+0.", 2)},
		},
		MoreEmblems: []effects.EmblemSpec{
			{
				Label:         davrielName + " emblem (spells cost {B} less)",
				Text:          "Spells you cast cost {B} less to cast.",
				CostModifiers: []game.CostModifier{effects.CostsLessColored("{B}", "Spells you cast cost {B} less to cast.", effects.YourSpell())},
			},
			{
				Label:  davrielName + " emblem (Davriel planeswalkers)",
				Text:   "Davriel planeswalkers you control have \"[+2]: Draw a card.\"",
				Static: []game.StaticAbility{effects.GrantAbilities(davrielPlaneswalkersYouControl, davrielDrawGrant)},
			},
			{
				Label:     davrielName + " emblem (draw, gain 2 life)",
				Text:      "Whenever you draw a card, you gain 2 life.",
				Triggered: []game.TriggeredAbility{effects.WheneverYouDraw(davrielName+" emblem — you gain 2 life", effects.Do(effects.GainLife{Amount: 2}))},
			},
			{
				Label:  davrielName + " emblem (creatures -1/-0)",
				Text:   "Creatures you control get -1/-0.",
				Static: []game.StaticAbility{davrielCreaturePower("Creatures you control get -1/-0.", -1)},
			},
			{
				Label:         davrielName + " emblem (spells cost {B} more)",
				Text:          "Spells you cast cost {B} more to cast.",
				CostModifiers: []game.CostModifier{effects.CostsMoreColored("{B}", "Spells you cast cost {B} more to cast.", effects.YourSpell())},
			},
			{
				Label: davrielName + " emblem (draw, exile two)",
				Text:  "Whenever you draw a card, exile the top two cards of your library.",
				Triggered: []game.TriggeredAbility{effects.WheneverYouDraw(davrielName+" emblem — exile the top two cards of your library",
					func(g *game.Game, item *game.StackItem) error {
						_, err := g.MillToZoneForEffect(item.Controller, 2, game.ZoneExile)
						return err
					})},
			},
			{
				Label: davrielName + " emblem (upkeep life loss)",
				Text:  "At the beginning of your upkeep, you lose 1 life for each creature you control.",
				Triggered: []game.TriggeredAbility{effects.AtYourUpkeep(davrielName+" emblem — you lose 1 life for each creature you control",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						n := effects.CountControlled(g, item.Controller, func(c game.Card) bool { return c.IsCreature() })
						if n == 0 {
							return nil
						}
						return g.ChangePlayerLifeForEffect(ctx.Source(), item.Controller, -n)
					})},
			},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: Until your next turn, whenever an opponent attacks you and/or planeswalkers you control, they discard a card. If they can't, they sacrifice an attacking creature.",
				Cost:   effects.LoyaltyCost(1),
				Effect: davrielPlusOne,
			},
			{
				Label:  "−2: Accept one of Davriel's offers, then accept one of Davriel's conditions.",
				Cost:   effects.LoyaltyCost(-2),
				Effect: davrielMinusTwo,
			},
			{
				Label:   "−3: Target creature an opponent controls perpetually gets -3/-3.",
				Cost:    effects.LoyaltyCost(-3),
				Targets: effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
				Effect:  effects.Do(effects.PerpetuallyModify{Target: 0, Mods: []game.Mod{game.ModifyPTMod(-3, -3)}}),
			},
		},
	})
	effects.CheckConjure(davrielName, davrielConjure)
}

const (
	davrielName      = "Davriel, Soul Broker"
	davrielDrawGrant = "s82-gap11-k014/davriel-planeswalkers-draw"
)

var davrielConjure = effects.Conjure{Names: []string{"Manor Guardian"}, Zone: game.ZoneHand}

// davrielOffers and davrielConditions are Wizards' lists, in their order.
var davrielOffers = []string{
	"Draw three cards.",
	"Conjure a Manor Guardian card into your hand.",
	"Return two random creature cards from your graveyard to your hand. They perpetually gain +1/+1.",
	"Return a random creature card with the highest mana value from among cards in your graveyard to the battlefield.",
	"You get an emblem with \"Creatures you control get +2/+0.\"",
	"You get an emblem with \"Spells you cast cost {B} less to cast.\"",
	"You get an emblem with \"Davriel planeswalkers you control have \"+2: Draw a card.\"\"",
	"You get an emblem with \"Whenever you draw a card, you gain 2 life.\"",
}

var davrielConditions = []string{
	"You lose 6 life.",
	"Exile two cards from your hand. If fewer than two cards were exiled this way, each opponent draws cards equal to the difference.",
	"Sacrifice two permanents.",
	"Each creature you don't control perpetually gains +1/+1.",
	"You get an emblem with \"Creatures you control get -1/-0.\"",
	"You get an emblem with \"Spells you cast cost {B} more to cast.\"",
	"You get an emblem with \"Whenever you draw a card, exile the top two cards of your library.\"",
	"You get an emblem with \"At the beginning of your upkeep, you lose 1 life for each creature you control.\"",
}

func davrielCreaturePower(label string, n int) game.StaticAbility {
	return game.StaticAbility{
		Label:    label,
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.IsCreature() && target.Controller == source.Controller
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.Power += n },
	}
}

func davrielPlaneswalkersYouControl(target *game.Card, g *game.Game, source *game.Card) bool {
	return effects.PlaneswalkersYouControl(target, g, source) && target.HasSubtype("Davriel")
}

// --- +1 ----------------------------------------------------------------

func davrielPlusOne(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	you := ctx.Controller()
	until := effects.DurationUntilYourNextTurn(ctx, you)
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   you,
		SourceCardID: ctx.Source(),
		Label:        davrielName + " — they discard a card; if they can't, they sacrifice an attacking creature",
		On:           []game.EventKind{game.EventAttack},
		Condition:    davrielOpponentAttacksYou,
		Body:         davrielAttackedBody,
		Repeats:      true,
		OncePerBatch: true,
		Duration:     &until,
	})
	return nil
}

// davrielOpponentAttacksYou is "an opponent attacks you and/or planeswalkers
// you control": the attacking player is an opponent and the declared
// defender is the trigger's controller or a planeswalker they control. An
// on-disk key: never renamed, never reused.
var davrielOpponentAttacksYou = game.DelayedCondition("attack/s82-gap11-k014-davriel-opponent-attacks-you",
	func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, _ game.EffectParams) bool {
		if ev.Kind != game.EventAttack || ev.Actor == uuid.Nil || ev.Actor == dt.Controller ||
			g.PlayerByIDForEffect(ev.Actor) == nil || ev.Target == uuid.Nil {
			return false
		}
		if ev.Target == dt.Controller {
			return true
		}
		pw, ok := g.LookupCardForEffect(ev.Target)
		return ok && pw.IsPlaneswalker() && pw.Controller == dt.Controller && g.Battlefield.Contains(ev.Target)
	})

// davrielAttackedBody makes the attacking player discard a card of their
// choice, or sacrifice an attacking creature of their choice when their hand
// is empty. An on-disk key: never renamed, never reused.
var davrielAttackedBody = game.SimpleDelayedBody("s82-gap11-k014/davriel-attacker-discards", func(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	who := item.Trigger.Event.Actor
	p := g.PlayerByIDForEffect(who)
	if p == nil || p.Eliminated {
		return nil
	}
	if p.Hand != nil && p.Hand.Size() > 0 {
		g.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: who, Source: item.SourceCardID, N: 1})
		return nil
	}
	g.PlayerSacrificesForEffect(item.SourceCardID, who,
		effects.SacrificeSpec("an attacking creature", effects.And(effects.Creature(), effects.IsAttackingCreature())),
		davrielName+" — sacrifice an attacking creature")
	return nil
})

// --- −2 ----------------------------------------------------------------

// davrielDrawThree draws three of eight list positions at random, without
// repeats, from the keyed pick stream, in list order.
func davrielDrawThree(ctx *effects.Context) []int {
	pool := []int{0, 1, 2, 3, 4, 5, 6, 7}
	var out []int
	for range 3 {
		j := ctx.Game.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), len(pool))
		if j < 0 {
			break
		}
		out = append(out, pool[j])
		pool = slices.Delete(pool, j, j+1)
	}
	slices.Sort(out)
	return out
}

func davrielAsk(ctx *effects.Context, question string, list []string, then game.OptionPickThen) error {
	shown := davrielDrawThree(ctx)
	var opts []game.ChoiceOption
	for _, i := range shown {
		opts = append(opts, game.ChoiceOption{Label: list[i]})
	}
	return effects.PickOption{Question: question, Options: opts, ThenKey: then, Nums: shown}.Apply(ctx)
}

func davrielMinusTwo(g *game.Game, item *game.StackItem) error {
	return davrielAsk(effects.NewContext(g, item), davrielName+" — accept one of Davriel's offers", davrielOffers, davrielOfferPicked)
}

// davrielPicked is the list position the answer names, or -1.
func davrielPicked(r game.OptionPicked) int {
	if r.Index < 0 || r.Index >= len(r.Nums) {
		return -1
	}
	return r.Nums[r.Index]
}

// davrielOfferPicked carries out the offer, then asks for a condition. An
// on-disk key: never renamed, never reused.
var davrielOfferPicked = effects.OptionPickThen("option-pick/s82-gap11-k014-davriel-offer", func(ctx *effects.Context, r game.OptionPicked) error {
	if err := davrielOffer(ctx, davrielPicked(r)); err != nil {
		return err
	}
	return davrielAsk(ctx, davrielName+" — accept one of Davriel's conditions", davrielConditions, davrielConditionPicked)
})

// davrielConditionPicked carries out the condition. An on-disk key: never
// renamed, never reused.
var davrielConditionPicked = effects.OptionPickThen("option-pick/s82-gap11-k014-davriel-condition", func(ctx *effects.Context, r game.OptionPicked) error {
	return davrielCondition(ctx, davrielPicked(r))
})

func davrielGraveyardCreatures(ctx *effects.Context) []game.Card {
	p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Graveyard == nil {
		return nil
	}
	var out []game.Card
	for _, c := range p.Graveyard.Cards {
		if c.IsCreature() {
			out = append(out, c)
		}
	}
	return out
}

func davrielOffer(ctx *effects.Context, i int) error {
	g, you := ctx.Game, ctx.Controller()
	switch i {
	case 0:
		return effects.DrawCards{N: 3}.Apply(ctx)
	case 1:
		return davrielConjure.Apply(ctx)
	case 2:
		var ids []uuid.UUID
		for _, c := range davrielGraveyardCreatures(ctx) {
			ids = append(ids, c.InstanceID)
		}
		for _, id := range g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 2) {
			if err := g.ReturnFromGraveyardForEffect(id, game.ZoneHand); err != nil {
				return err
			}
			if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
				return err
			}
		}
	case 3:
		cs := davrielGraveyardCreatures(ctx)
		best := -1
		for _, c := range cs {
			best = max(best, c.ManaValue())
		}
		var ids []uuid.UUID
		for _, c := range cs {
			if c.ManaValue() == best {
				ids = append(ids, c.InstanceID)
			}
		}
		if pick := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 1); len(pick) == 1 {
			_, err := g.ReturnToBattlefieldForEffect(pick[0], you, false)
			return err
		}
	case 4, 5, 6, 7:
		return effects.CreateEmblem{Variant: i - 3}.Apply(ctx)
	}
	return nil
}

func davrielCondition(ctx *effects.Context, i int) error {
	g, you := ctx.Game, ctx.Controller()
	switch i {
	case 0:
		return g.ChangePlayerLifeForEffect(ctx.Source(), you, -6)
	case 1:
		return davrielExileTwo(ctx)
	case 2:
		g.PlayerSacrificesNForEffect(ctx.Source(), you, effects.SacrificeSpec("a permanent", effects.Permanent()),
			davrielName+" — sacrifice two permanents", 2)
	case 3:
		g.RecomputeLayersIfStaleLocked()
		var ids []uuid.UUID
		for _, c := range g.Battlefield.Cards {
			if c.IsCreature() && c.Controller != you {
				ids = append(ids, c.InstanceID)
			}
		}
		for _, id := range ids {
			if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
				return err
			}
		}
	case 4, 5, 6, 7:
		return effects.CreateEmblem{Variant: i + 1}.Apply(ctx)
	}
	return nil
}

// davrielExileTwo is "Exile two cards from your hand. If fewer than two
// cards were exiled this way, each opponent draws cards equal to the
// difference." With more than two cards you choose two; otherwise every card
// goes and nothing is chosen.
func davrielExileTwo(ctx *effects.Context) error {
	p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Hand == nil {
		return nil
	}
	var hand []uuid.UUID
	for _, c := range p.Hand.Cards {
		hand = append(hand, c.InstanceID)
	}
	if len(hand) > 2 {
		ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  ctx.Controller(),
			Source:   ctx.Source(),
			Question: davrielName + " — exile two cards from your hand",
			Cards:    hand,
			Min:      2,
			Max:      2,
			LiveZone: game.ZoneHand,
			ThenKey:  davrielExiled,
			Carry:    []uuid.UUID{ctx.Controller()},
		})
		return nil
	}
	return davrielShortfall(ctx.Game, ctx.Controller(), ctx.Source(), ctx.Game.ExileCardsForEffect(hand))
}

// davrielExiled exiles the two chosen cards, then each opponent draws the
// shortfall, if any. An on-disk key: never renamed, never reused.
var davrielExiled = game.RegisterChooseCardsThen("choose-cards/s82-gap11-k014-davriel-exile-two", func(g *game.Game, r game.CardsChosen) error {
	you := r.Chooser
	if len(r.Carry) > 0 {
		you = r.Carry[0]
	}
	return davrielShortfall(g, you, r.Source, g.ExileCardsForEffect(r.Picked))
})

func davrielShortfall(g *game.Game, you, source uuid.UUID, exiled int) error {
	short := 2 - exiled
	if short <= 0 {
		return nil
	}
	ctx := effects.NewContext(g, &game.StackItem{Kind: game.StackItemSpell, Controller: you, Owner: you, SourceCardID: source})
	for _, opp := range ctx.Opponents() {
		if err := (effects.DrawCards{Player: opp, N: short}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
