package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tasha, Unholy Archmage — Legendary Planeswalker — Tasha {2}{U}{B}, loyalty 4
// (Alchemy Horizons: Baldur's Gate, S82 gap8 g053, S8-32):
//
//	"+1: Until your next turn, whenever a creature attacks you or Tasha,
//	     Unholy Archmage, put a -1/-1 counter on that creature.
//	 −2: Target opponent puts a creature card of their choice from their
//	     graveyard onto the battlefield under your control. That creature
//	     gains ward {2}.
//	 −6: Target opponent reveals cards from the top of their library until
//	     they reveal three creature cards. Put those cards onto the
//	     battlefield under your control. That player puts the rest into
//	     their graveyard."
//
// +1 is a delayed trigger until your next turn (CR 603.7b, Jace, Reality
// Sculptor's shape) on an attack whose defender is you or this Tasha, the
// object she was as the ability resolved (CR 400.7: a Tasha that left and
// came back is a new one). −2 is Visions of Dread's opponent's pick; the
// ward is a granted bundle (ADR 0093) with no duration, pinned to the
// creature as it entered, so it lasts as long as that object does and
// outlives Tasha. −6 reveals until the third creature card (fewer when the
// library runs out) and puts every hit onto the battlefield under your
// control; the rest go to their owner's graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "33ad9da4-35d0-467f-be3b-abb77c00c3d3",
		Name:            "Tasha, Unholy Archmage",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Grants: []effects.AbilityGrant{{
			Key:       tashaUnholyArchmageWard,
			Triggered: []game.TriggeredAbility{effects.Ward(effects.WardMana("{2}"), "ward {2}")},
			Text:      "Ward {2}",
		}},
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: Until your next turn, whenever a creature attacks you or Tasha, Unholy Archmage, put a -1/-1 counter on that creature.",
				Cost:   effects.LoyaltyCost(1),
				Effect: tashaUnholyArchmagePlusOne,
			},
			{
				Label:   "−2: Target opponent puts a creature card of their choice from their graveyard onto the battlefield under your control. That creature gains ward {2}.",
				Cost:    effects.LoyaltyCost(-2),
				Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
				Effect:  tashaUnholyArchmageMinusTwo,
			},
			{
				Label:   "−6: Target opponent reveals cards from the top of their library until they reveal three creature cards. Put those cards onto the battlefield under your control. That player puts the rest into their graveyard.",
				Cost:    effects.LoyaltyCost(-6),
				Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
				Effect:  tashaUnholyArchmageMinusSix,
			},
		},
	})
}

// tashaUnholyArchmageWard is the granted ward's bundle key. An on-disk key.
const tashaUnholyArchmageWard = "tasha-unholy-archmage/ward"

func tashaUnholyArchmagePlusOne(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	controller := ctx.Controller()
	until := effects.DurationUntilYourNextTurn(ctx, controller)
	self, _ := g.PermanentRefForEffect(ctx.Source())
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   controller,
		SourceCardID: ctx.Source(),
		Label:        "Tasha, Unholy Archmage — put a -1/-1 counter on the attacking creature",
		On:           []game.EventKind{game.EventAttack},
		Condition:    tashaAttacksYouOrTasha,
		CondParams:   game.EffectParams{Object: self},
		Body:         tashaUnholyArchmageCounterBody,
		Repeats:      true,
		Duration:     &until,
	})
	return nil
}

// tashaAttacksYouOrTasha is "a creature attacks you or Tasha": the
// declared defender is the trigger's controller, or the Tasha object
// named in its parameters, still that object.
var tashaAttacksYouOrTasha = game.DelayedCondition("attack/attacks-you-or-tasha-unholy-archmage",
	func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, p game.EffectParams) bool {
		if ev.Kind != game.EventAttack || ev.Target == uuid.Nil {
			return false
		}
		if ev.Target == dt.Controller {
			return true
		}
		if p.Object.ID == uuid.Nil || ev.Target != p.Object.ID {
			return false
		}
		ref, ok := g.PermanentRefForEffect(ev.Target)
		return ok && ref == p.Object
	})

// tashaUnholyArchmageCounterBody puts a -1/-1 counter on the attacking
// creature, if it is still on the battlefield.
var tashaUnholyArchmageCounterBody = game.SimpleDelayedBody("tasha-unholy-archmage/minus-one-counter-on-attacker", func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, id := range ctx.PayloadCards() {
		if _, ok := g.PermanentRefForEffect(id); !ok {
			continue
		}
		if err := (effects.AddCounter{Target: id, Kind: game.CounterMinusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

func tashaUnholyArchmageMinusTwo(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	legal := ctx.LegalTargets()
	if len(legal) == 0 || legal[0].Kind != game.TargetPlayer {
		return nil
	}
	opp := legal[0].ID
	p := g.PlayerByIDForEffect(opp)
	if p == nil || p.Graveyard == nil {
		return nil
	}
	var cards []uuid.UUID
	for _, c := range p.Graveyard.Cards {
		if c.IsCreature() {
			cards = append(cards, c.InstanceID)
		}
	}
	if len(cards) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    opp,
		FromPlayer: opp,
		Source:     item.SourceCardID,
		Question:   "Tasha, Unholy Archmage — choose a creature card in your graveyard; it enters the battlefield under their control and gains ward {2}",
		Cards:      cards,
		Min:        1,
		Max:        1,
		Zone:       game.ZoneGraveyard,
		ThenKey:    tashaUnholyArchmagePicked,
		Asked:      game.NewAskedItem(item),
		LiveZone:   game.ZoneGraveyard,
	})
	return nil
}

var tashaUnholyArchmagePicked = game.RegisterChooseCardsThen("choose-cards/tasha-unholy-archmage", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || r.Asked == nil {
		return nil
	}
	z := g.FindCardZoneForEffect(r.Picked[0])
	if z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return g.ReturnFromGraveyardWithCountersKeyedForEffect(r.Picked[0], r.Asked.Controller, false, nil,
		game.KeyedTail{Ref: tashaUnholyArchmageGainsWard, Source: r.Asked.SourceCardID, Carry: []uuid.UUID{r.Picked[0]}})
})

// tashaUnholyArchmageGainsWard is "That creature gains ward {2}": the
// bundle granted with no duration to the creature as it entered.
var tashaUnholyArchmageGainsWard = game.RegisterTail("tasha-unholy-archmage/gains-ward", func(g *game.Game, o game.TailOutcome) error {
	for _, id := range o.Tail.Carry {
		affected := g.PinnedObjectsLocked(id)
		if len(affected) == 0 {
			continue
		}
		g.RegisterScopedEffectForEffect(o.Tail.Source, affected, []game.Mod{game.GrantAbilitiesMod(tashaUnholyArchmageWard)},
			g.PinnedTo(game.IndefiniteDuration(), affected[0].ID), "Tasha, Unholy Archmage — that creature gains ward {2}")
	}
	return nil
})

func tashaUnholyArchmageMinusSix(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	legal := ctx.LegalTargets()
	if len(legal) == 0 || legal[0].Kind != game.TargetPlayer {
		return nil
	}
	opp := legal[0].ID
	run, hits := effects.RevealUntilCount(ctx, opp, game.Card.IsCreature, 3,
		"Tasha, Unholy Archmage — reveal until three creature cards")
	if len(run) == 0 {
		return nil
	}
	hit := map[uuid.UUID]bool{}
	for _, id := range hits {
		hit[id] = true
	}
	return effects.PutFromLibraryOntoBattlefield{
		Player:       ctx.Controller(),
		LibraryOwner: opp,
		Cards:        run,
		Match:        func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return hit[c.InstanceID] },
		All:          true,
		ThenTail:     effects.PutRestIntoGraveyardTail,
	}.Apply(ctx)
}
