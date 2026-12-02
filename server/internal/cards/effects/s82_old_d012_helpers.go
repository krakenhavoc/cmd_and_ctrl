package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d012_helpers.go — Odyssey, gap batch d012 (#5613).

// OldD012InstantCardsInAllGraveyards counts the instant cards in every
// graveyard (Cognivore's characteristic-defining ability).
func OldD012InstantCardsInAllGraveyards(g *game.Game) int {
	n := 0
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.IsInstant() {
				n++
			}
		}
	}
	return n
}

// OldD012GainControlOfTargetCreatureUntilEOT is "Gain control of target creature
// until end of turn" (Chamber of Manipulation's granted ability).
func OldD012GainControlOfTargetCreatureUntilEOT(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return GainControl{Target: id, Duration: DurationUntilEndOfTurn(ctx), Label: "Chamber of Manipulation — gain control until end of turn"}.Apply(ctx)
}

// OldD012ThresholdSelfGrant is a threshold line "As long as there are seven or
// more cards in your graveyard, this <permanent> has \"<text>\"": the layer 6
// static that gives the grant `key` to the source itself while its controller
// is at threshold. The grant bundle (the triggered ability) is declared on the
// card.
func OldD012ThresholdSelfGrant(key, text, noun string) game.StaticAbility {
	return Labelled(GrantAbilities(func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.InstanceID == source.InstanceID && FraThresholdMet(g, source.Controller)
	}, key), "Threshold — As long as there are seven or more cards in your graveyard, this "+noun+" has \""+text+"\"")
}

// OldD012ExileFromYourGraveyard is "exile <n> card(s) from your graveyard" as an
// effect: its controller chooses which (all of them when they have no more than
// n).
func OldD012ExileFromYourGraveyard(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		p := g.PlayerByIDForEffect(item.Controller)
		if p == nil || p.Graveyard == nil || p.Graveyard.Size() == 0 {
			return nil
		}
		var ids []uuid.UUID
		for _, c := range p.Graveyard.Cards {
			ids = append(ids, c.InstanceID)
		}
		if len(ids) <= n {
			return g.ExileCardsKeyedForEffect(ids, game.KeyedTail{})
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  item.Controller,
			Source:   item.SourceCardID,
			Question: "Exile " + NumberWord(n) + " from your graveyard",
			Cards:    ids,
			Min:      n,
			Max:      n,
			ThenKey:  oldD012ExilePicked,
			LiveZone: game.ZoneGraveyard,
		})
		return nil
	}
}

// oldD012ExilePicked exiles the picked cards. An on-disk key.
var oldD012ExilePicked = game.RegisterChooseCardsThen("choose-cards/old-d012-exile-picked", func(g *game.Game, r game.CardsChosen) error {
	return g.ExileCardsKeyedForEffect(r.Picked, game.KeyedTail{})
})

// OldD012DecayingSoilReturn is the granted trigger's body: "you may pay {1}. If
// you do, return that card to your hand."
func OldD012DecayingSoilReturn(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	return MayPay{
		Chooser:  item.Controller,
		Cost:     "{1}",
		Question: "Decaying Soil — pay {1} to return that card to your hand?",
		Then:     oldD012DecayingSoilPaid,
		Carry:    []uuid.UUID{item.Trigger.Event.CardID},
	}.Apply(NewContext(g, item))
}

var oldD012DecayingSoilPaid = PayUnlessBranches("pay-unless/old-d012-decaying-soil-return", func(ctx *Context, r game.PayUnlessAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	if z := ctx.Game.FindCardZoneForEffect(r.Carry[0]); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return ReturnFromGraveyard{Target: r.Carry[0], Dest: game.ZoneHand}.Apply(ctx)
}, nil)

// OldD012YourNontokenCreatureDied is "a nontoken creature is put into your
// graveyard from the battlefield": a creature card it owned went from the
// battlefield to a graveyard.
func OldD012YourNontokenCreatureDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && !dead.IsToken() && dead.Owner == source.Controller
}

// OldD012DelayingShieldReplacement is "If damage would be dealt to you, put that
// many delay counters on this enchantment instead."
func OldD012DelayingShieldReplacement() game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return src != nil && ev.Kind == game.RepEventDamage && ev.DamageAmount > 0 && ev.DamageTarget == src.Controller
		},
		Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
			n := ev.DamageAmount
			ev.Cancel()
			return g.AddCounterForEffect(src.InstanceID, "delay", n)
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: "Delaying Shield — put that many delay counters on it instead",
		// CR 615.1a: "instead" with no "prevent" is a replacement, not a prevention.
		Prevention: false,
	}
}

// oldD012ShieldPayment is the {1}{W} of Delaying Shield's upkeep clause, one
// payment per delay counter, asked in turn. It is set once by
// OldD012RegisterDelayingShield (a branch that asks again names itself).
var oldD012ShieldPayment game.PayUnlessElse

// OldD012RegisterDelayingShield registers the pay-unless branches of Delaying
// Shield: either way the next counter's payment is asked; declining first costs
// 1 life. Called from the card's init.
func OldD012RegisterDelayingShield() {
	oldD012ShieldPayment = PayUnlessBranches("pay-unless/old-d012-delaying-shield",
		func(ctx *Context, r game.PayUnlessAnswer) error { return oldD012ShieldAsk(ctx, len(r.Carry)) },
		func(ctx *Context, r game.PayUnlessAnswer) error {
			if err := YouLoseLife(1)(ctx); err != nil {
				return err
			}
			return oldD012ShieldAsk(ctx, len(r.Carry))
		})
}

// oldD012ShieldAsk asks the payment for the next of n owed counters; the owed
// remainder rides the carry as n-1 placeholder IDs.
func oldD012ShieldAsk(ctx *Context, n int) error {
	if n <= 0 {
		return nil
	}
	return UpkeepPayUnless{
		Chooser:  ctx.Controller(),
		Cost:     "{1}{W}",
		Question: "Delaying Shield — pay {1}{W}, or lose 1 life for this delay counter?",
		Else:     oldD012ShieldPayment,
		Carry:    make([]uuid.UUID, n-1),
	}.Apply(ctx)
}

// OldD012DelayingShieldUpkeep is "remove all delay counters from this
// enchantment. For each delay counter removed this way, you lose 1 life unless
// you pay {1}{W}."
func OldD012DelayingShieldUpkeep(g *game.Game, item *game.StackItem) error {
	src, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok || !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	n := src.Counters["delay"]
	if n <= 0 {
		return nil
	}
	if err := RemoveAllCountersFromThisEffect("delay")(g, item); err != nil {
		return err
	}
	return oldD012ShieldAsk(NewContext(g, item), n)
}

// OldD012CursedMonstrosity is "sacrifice it unless you discard a land card".
func OldD012CursedMonstrosity(g *game.Game, item *game.StackItem) error {
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	a := game.PayAction{Kind: game.PayActionDiscard, Count: 1, CardType: "land"}
	return UpkeepPayUnless{
		Chooser:  item.Controller,
		Cost:     "Discard a land card",
		Action:   &a,
		Question: "Cursed Monstrosity — discard a land card, or sacrifice it?",
		Else:     UpkeepSacrificeSource,
	}.Apply(NewContext(g, item))
}

// OldD012TapAllCreaturesWithoutFlying is "Tap all creatures without flying."
// (Deluge). Gap batch d009 has the same body as OldD009TapAllCreaturesWithoutFlying:
// when both branches are merged, keep one.
func OldD012TapAllCreaturesWithoutFlying(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range MatchingBattlefield(ctx, And(Creature(), WithoutKeyword("flying"))) {
		ids = append(ids, c.InstanceID)
	}
	return TapEach(ctx, ids)
}
