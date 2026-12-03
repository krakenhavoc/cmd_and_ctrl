package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f138_helpers.go — shared bodies for S82 GAP7 batch f138 (#6479):
// the Gut, Fanatical Priestess specialize family (S7-07).

// GutPriestessFight is Gut, Fanatical Priestess's enters trigger: "up to
// one target creature you control fights target creature you don't
// control. If the creature you don't control would die this turn, exile
// it instead." The replacement is linked to Gut (CR 607.2a), so the card
// it exiles is "exiled with this creature" for the specialized Guts. It
// is registered on the second target whether or not there is a fight.
func GutPriestessFight(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	theirs, ok := ctx.ClauseTarget(1)
	if !ok {
		return nil
	}
	const label = "Gut, Fanatical Priestess — exile it if it would die this turn"
	if ref, ok := ctx.SourceRef(); ok {
		g.ExileIfItWouldDieThisTurnLinkedForEffect(ref, theirs.ID, item.Controller, label)
	}
	mine, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return B10Fight(ctx, mine.ID, theirs.ID)
}

// gutTokenCopyExceptions are the specialized Guts' "except …" clauses,
// by the word each card's trigger carries, and how many tokens each
// makes.
var gutTokenCopyExceptions = map[string]struct {
	n                int
	power, toughness int
	keywords         []string
}{
	"bestial": {1, 5, 5, []string{"trample", "haste"}},
	"brutal":  {1, 4, 4, []string{"menace", "haste"}},
	"devious": {1, 3, 3, []string{"flying", "haste"}},
	"furious": {1, 0, 0, []string{"double strike", "haste"}},
	"zealous": {2, 2, 2, []string{"haste"}},
}

// GutSpecializedTokenCopies is the specialized Guts' "When this creature
// specializes, create a token that's a copy of a creature card exiled
// with this creature, except <exception>. Sacrifice it at the beginning
// of your next end step." `variant` names the card's exception
// (gutTokenCopyExceptions). The cards are those linked to this object
// (CR 607.2a), which specializing does not change; with more than one,
// the controller chooses.
func GutSpecializedTokenCopies(variant string) func(*game.Game, *game.StackItem) error {
	if _, ok := gutTokenCopyExceptions[variant]; !ok {
		panic("effects: no Gut exception " + variant)
	}
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		ref, ok := ctx.SourceRef()
		if !ok {
			return nil
		}
		var ids []uuid.UUID
		for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
			if c.IsCreature() {
				ids = append(ids, c.InstanceID)
			}
		}
		switch len(ids) {
		case 0:
			return nil
		case 1:
			return gutTokenCopiesOf(ctx, ids[0], variant)
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:   item.Controller,
			Source:    item.SourceCardID,
			Question:  "Gut — choose a creature card exiled with it to copy",
			Cards:     ids,
			Min:       1,
			Max:       1,
			ThenKey:   gutCopyChosenCard,
			LiveZone:  game.ZoneExile,
			AnyOwner:  true,
			CarryWord: variant,
			Asked:     game.NewAskedItem(item),
		})
		return nil
	}
}

// gutCopyChosenCard is the chosen exiled creature card copied. An on-disk
// key.
var gutCopyChosenCard = AskedPick("choose-cards/gut-copy-exiled-creature", func(ctx *Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return gutTokenCopiesOf(ctx, r.Picked[0], r.Word)
})

// gutTokenCopiesOf makes the variant's token copies of `card` and
// schedules their sacrifice at the beginning of the controller's next
// end step.
func gutTokenCopiesOf(ctx *Context, card uuid.UUID, variant string) error {
	ex, ok := gutTokenCopyExceptions[variant]
	if !ok {
		return nil
	}
	tmpl, ok := TokenCopyTemplate(ctx.Game, card)
	if !ok {
		return nil
	}
	if ex.power > 0 {
		tmpl.Power, tmpl.Toughness = ex.power, ex.toughness
		tmpl.VariableToughness = false
		tmpl.PrintedPTKnown = true
	}
	for _, kw := range ex.keywords {
		if !slices.Contains(tmpl.Keywords, kw) {
			tmpl.Keywords = append(tmpl.Keywords, kw)
		}
	}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups:     []game.TokenGroup{{Template: CopiedToken(tmpl), Count: ex.n}},
	}, ctx.ItemTail(gutSacrificeAtYourNextEndStep))
}

// gutSacrificeAtYourNextEndStep is "Sacrifice it (them) at the beginning
// of your next end step" for the tokens the creation made. An on-disk key.
var gutSacrificeAtYourNextEndStep = CardTail("then/gut-sacrifice-at-your-next-end-step", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return ScheduleDelayedTrigger{
		Label:              "Gut — sacrifice the token copy",
		Cards:              o.IDs,
		Body:               SacrificeListedCardsBody,
		ControllerTurnOnly: true,
	}.Apply(ctx)
})

// ImoenSpecialize is Imoen, Trickster Friend's "Specialize {5}. This
// ability costs {3} less to activate if there are two or more instant
// and/or sorcery cards in your graveyard."
func ImoenSpecialize() ActivatedAbility {
	ab := Specialize("{5}")
	ab.CostModifiers = []game.CostModifier{
		CostsLess(3, "This ability costs {3} less to activate if there are two or more instant and/or sorcery cards in your graveyard.",
			func(q game.CostQuery) bool {
				return q.Game != nil && GapGraveyardCardsMatching(q.Game, q.Controller, isInstantOrSorceryCard) >= 2
			}),
	}
	return ab
}

func isInstantOrSorceryCard(c game.Card) bool { return c.IsInstant() || c.IsSorcery() }

// imoenExilePayment is "exile an instant or sorcery card from your
// graveyard" as a payment: one prompt whose two branches are an instant
// card and a sorcery card, either one offered only when it can be paid
// (CR 118.3).
func imoenExilePayment() UpkeepPayment {
	exile := func(cardType, words string) UpkeepPayment {
		return UpkeepPayment{
			Action: &game.PayAction{Kind: game.PayActionExileFromGraveyard, Count: 1, CardType: cardType},
			Words:  words,
		}
	}
	return EitherPayment(exile("instant", "Exile an instant card from your graveyard"),
		exile("sorcery", "Exile a sorcery card from your graveyard"))
}

// ImoenCombatDamage is the specialized Imoens' "Whenever Imoen deals
// combat damage to a player, you may exile an instant or sorcery card
// from your graveyard. If you do, <then>." `then` is the card's
// registered paid branch.
func ImoenCombatDamage(name, rider string, then game.PayUnlessElse) game.TriggeredAbility {
	return WheneverThisDealsCombatDamageToAPlayer(name+" — you may exile an instant or sorcery card from your graveyard; if you do, "+rider,
		func(g *game.Game, item *game.StackItem) error {
			return MayPay{
				Chooser:  item.Controller,
				Question: name + " — exile an instant or sorcery card from your graveyard? If you do, " + rider + ".",
				Pay:      imoenExilePayment(),
				Then:     then,
			}.Apply(NewContext(g, item))
		})
}

// The specialized Imoens' paid branches. On-disk keys.
var (
	ImoenOccultZombie = PayUnlessBranches("pay-unless/imoen-occult-trickster-zombie", func(ctx *Context, _ game.PayUnlessAnswer) error {
		return CreateToken{Template: TokenCard("2/2 black Zombie"), N: 1}.Apply(ctx)
	}, nil)
	ImoenWiseDrawAndLand = PayUnlessBranches("pay-unless/imoen-wise-trickster-draw-land", func(ctx *Context, _ game.PayUnlessAnswer) error {
		if err := (DrawCards{N: 1}).Apply(ctx); err != nil {
			return err
		}
		ctx.Game.GrantAdditionalLandPlayForEffect(ctx.Controller(), 1)
		return nil
	}, nil)
	ImoenChaoticDamage = PayUnlessBranches("pay-unless/imoen-chaotic-trickster-damage", func(ctx *Context, _ game.PayUnlessAnswer) error {
		return DamageEachOpponent{N: 2}.Apply(ctx)
	}, nil)
	ImoenHonorableCounters = PayUnlessBranches("pay-unless/imoen-honorable-trickster-counters", func(ctx *Context, _ game.PayUnlessAnswer) error {
		return PutAPlusOneCounterOnEachCreatureYouControlStep(ctx)
	}, nil)
	ImoenWilyTap = PayUnlessBranches("pay-unless/imoen-wily-trickster-tap", func(ctx *Context, _ game.PayUnlessAnswer) error {
		return ReflexiveTrigger{
			Label: "Imoen, Wily Trickster — tap target creature an opponent controls; it doesn't untap during its controller's next untap step",
			Body:  imoenWilyTapBody,
		}.Apply(ctx)
	}, nil)
)

// imoenWilyTapBody is "When you do, tap target creature an opponent
// controls. That creature doesn't untap during its controller's next
// untap step."
var imoenWilyTapBody = game.ReflexiveBody("imoen-wily-trickster/tap-freeze", SimpleBody(func(g *game.Game, item *game.StackItem) error {
	return B751TapFreezeTargets(NewContext(g, item), uuid.Nil, "Imoen, Wily Trickster — doesn't untap during its controller's next untap step")
}), ConstTargets(func() *game.TargetSpec {
	return TargetCreature("target creature an opponent controls", OpponentControls())
}))
