package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Maestros' Totally Safe Hideout — Land (Mystery Booster 2 playtest card,
// S82 #5465):
//
//	Land casualty 2 (As this land enters, you may sacrifice a creature
//	with power 2 or greater. If you do, create a token that's a copy of
//	this land.)
//	Maestros' Totally Safe Hideout enters the battlefield tapped.
//	{T}: Add {U}, {B}, or {R}.
//
// Land casualty is an "as this enters" choice (CR 614.12), so it is the
// AsEnters slot: as the land lands, its controller may choose a creature
// they control with power 2 or greater (read through the layers). If they
// sacrifice it, a token that is a copy of this land is created (CR 707.2,
// its copiable values). The token copy has land casualty too, so its own
// entry asks again, as the printed card would. "If you do" is the
// sacrifice actually happening: a creature that left before the answer,
// or that can't be sacrificed, makes no token.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "98b264d6-897b-49d9-82c4-ce82610fa62e",
		Name:         "Maestros' Totally Safe Hideout",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{U|B|R}",
			Label:    "Add {U}, {B}, or {R}",
		}},
		AsEnters: hideoutLandCasualty,
	})
}

func hideoutLandCasualty(card *game.Card, ctx *effects.Context) error {
	var candidates []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == card.Controller && c.InstanceID != card.InstanceID && c.IsCreature() && c.CurrentPower() >= 2 {
			candidates = append(candidates, c.InstanceID)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  card.Controller,
		Source:   card.InstanceID,
		Question: "Maestros' Totally Safe Hideout — land casualty 2: you may sacrifice a creature with power 2 or greater to create a token copy of this land",
		Cards:    candidates,
		Min:      0,
		Max:      1,
		ThenKey:  hideoutSacrificed,
		LiveZone: game.ZoneBattlefield,
	})
	return nil
}

// hideoutSacrificed is the answer: the chosen creature is sacrificed,
// and the tail is told whether it really was. An on-disk key: never
// renamed, never reused.
var hideoutSacrificed = game.RegisterChooseCardsThen("choose-cards/s82-seam6-h-maestros-hideout-land-casualty", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return g.SacrificeAllKeyedForEffect(r.Source, r.Picked[:1], game.KeyedTail{Ref: hideoutCopied, Player: r.Chooser, Source: r.Source})
})

// hideoutCopied is "If you do, create a token that's a copy of this land":
// only for a creature that was really sacrificed, a token copy of the land
// (its copiable values, or its last-known ones once it has left) for the
// player who chose. An on-disk key: never renamed, never reused.
var hideoutCopied = effects.CardTail("maestros-hideout/sacrificed", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	tmpl, ok := effects.TokenCopyTemplate(ctx.Game, o.Tail.Source)
	if !ok {
		return nil
	}
	return ctx.Game.CreateTokenForEffect(o.Tail.Player, effects.CopiedToken(tmpl), 1)
})
