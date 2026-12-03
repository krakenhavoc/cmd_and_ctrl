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
