package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Maelstrom Archangel Avatar — Vanguard (MTGO Vanguard; S82 GAP10 batch
// j001, #6479):
//
//	"At end of combat, for each creature you controlled at the time it
//	 dealt combat damage to a player this turn, copy a random card with the
//	 same mana cost as that creature. You may pay {3}. If you do, choose one
//	 of those copies. If a copy of a permanent card is chosen, you may create
//	 a token that's a copy of that card. If a copy of an instant or sorcery
//	 card is chosen, you may cast the copy without paying its mana cost."
//
// A vanguard's trigger works from its owner's command zone (ADR 0232). "Each
// creature you controlled at the time it dealt combat damage to a player
// this turn" is the turn tally's record of combat damage dealers, kept with
// the dealer's controller and mana cost as the damage was dealt
// (CombatDamageToPlayersByCreaturesYouControlledForEffect), once per object.
// For each, a random catalog card with an identical mana cost is drawn from
// the keyed pick stream (S8-03, CatalogCardFilter.ManaCost; a face-down
// dealer had no mana cost, so a card with none). The copies are cards
// outside the game (CR 707.13); their names are on the {3} prompt. If paid,
// the controller chooses one: a permanent card's copy may become a token
// copy of that card, an instant or sorcery card's copy is offered for a free
// cast while the ability resolves (CR 707.12). The copies not used cease to
// exist (CR 707.10a), so nothing else is kept of them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "92350bb2-0ea2-43cf-bb74-08f2f8e28c13",
		Name:         "Maelstrom Archangel Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtEachStep(game.StepEndCombat, "Maelstrom Archangel Avatar — copy a random card with the same mana cost as each creature that dealt you combat damage to a player; you may pay {3} to use one", maelstromAvatarCopy),
		},
	})
}

func maelstromAvatarCopy(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var picked []uuid.UUID
	names := ""
	for _, r := range g.CombatDamageToPlayersByCreaturesYouControlledForEffect(ctx.Controller()) {
		f := game.CatalogCardFilter{ManaCost: r.ManaCost, HasManaCost: true}
		for _, t := range g.RandomCatalogCardsForEffect(effects.RandomDraw(ctx), f, 1) {
			id, err := uuid.Parse(t.OracleID)
			if err != nil {
				continue
			}
			picked = append(picked, id)
			if names != "" {
				names += ", "
			}
			names += t.PublicName()
		}
	}
	if len(picked) == 0 {
		return nil
	}
	return effects.MayPay{
		Chooser:  ctx.Controller(),
		Cost:     "{3}",
		Question: "Maelstrom Archangel Avatar copied " + names + ". Pay {3} to choose one of those copies?",
		Then:     maelstromAvatarPaid,
		Carry:    picked,
	}.Apply(ctx)
}

// maelstromAvatarPaid is "If you do, choose one of those copies." The copied
// cards' oracle IDs ride the prompt as its Carry. An on-disk key.
var maelstromAvatarPaid = effects.PayUnlessBranches("pay-unless/maelstrom-archangel-avatar", func(ctx *effects.Context, r game.PayUnlessAnswer) error {
	if len(r.Carry) == 1 {
		return maelstromAvatarUse(ctx, r.Carry[0])
	}
	opts := make([]game.ChoiceOption, 0, len(r.Carry))
	for _, id := range r.Carry {
		label := id.String()
		if t, ok := game.CatalogTemplateForEffect(id.String()); ok {
			label = t.Name
		}
		opts = append(opts, game.ChoiceOption{Label: label})
	}
	return effects.PickOption{
		Question: "Maelstrom Archangel Avatar — choose one of the copies",
		Options:  opts,
		ThenKey:  maelstromAvatarChosen,
		Carry:    r.Carry,
		WithItem: true,
	}.Apply(ctx)
}, nil)

// maelstromAvatarChosen is the copy chosen. An on-disk key.
var maelstromAvatarChosen = effects.OptionPickThen("option-pick/maelstrom-archangel-avatar-copy", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index < 0 || r.Index >= len(r.Carry) {
		return nil
	}
	return maelstromAvatarUse(ctx, r.Carry[r.Index])
})

// maelstromAvatarUse is what the chosen copy does: an instant or sorcery
// card's copy is offered for a free cast; any other (a permanent card's) may
// become a token copy of that card.
func maelstromAvatarUse(ctx *effects.Context, oracle uuid.UUID) error {
	t, ok := game.CatalogTemplateForEffect(oracle.String())
	if !ok {
		return nil
	}
	if t.IsInstant() || t.IsSorcery() {
		effects.CopyCatalogCardsAndOfferCast(ctx, []game.Card{t}, true, 0)
		return nil
	}
	return effects.PickOption{
		Question: "Maelstrom Archangel Avatar — create a token that's a copy of " + t.PublicName() + "?",
		Options:  []game.ChoiceOption{{Label: "Don't create a token"}, {Label: "Create a token that's a copy of " + t.PublicName()}},
		ThenKey:  maelstromAvatarToken,
		Carry:    []uuid.UUID{oracle},
		WithItem: true,
	}.Apply(ctx)
}

// maelstromAvatarToken is "you may create a token that's a copy of that
// card" (CR 707.2, the card's printed values from the catalog). An on-disk
// key.
var maelstromAvatarToken = effects.OptionPickThen("option-pick/maelstrom-archangel-avatar-token", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index != 1 || len(r.Carry) == 0 {
		return nil
	}
	t, ok := game.CatalogTemplateForEffect(r.Carry[0].String())
	if !ok {
		return nil
	}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups:     []game.TokenGroup{{Template: effects.CopiedToken(effects.TokenCopyTemplateFromCard(t)), Count: 1}},
	}, game.KeyedTail{})
})
