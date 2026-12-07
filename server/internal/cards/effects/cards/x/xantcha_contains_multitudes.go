package cardsx

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Xantcha, Contains Multitudes — Legendary Creature — Phyrexian
// {2}{B}{R}, 4/4 (Unknown Event playtest):
//
//	"As Xantcha enters, choose a creature type and a name. She is the
//	 chosen type and has the chosen name.
//	 {B/R}{B/R}: Choose a name. Creatures you control with the chosen name
//	 get +1/+1 and gain your choice of deathtouch, menace, or haste until
//	 end of turn."
//
// S82 seam S8-35 (#6479, Q17 (a)). The name is free text (the card-name
// prompt, which takes any name). Psychic Paper's two statics on herself:
// her name is the chosen one (layer 3, CR 612.8: only that name) and her
// creature type is the chosen one, replacing Phyrexian (layer 4, CR
// 205.1b: no "in addition"); she stays a legendary creature. Before an
// answer she keeps her own name and type. The activated ability chooses a
// name and then the keyword as it resolves, and the creatures are the
// ones she controls with that name then (CR 611.2c), read as the layers
// leave their names.
//
// No simplification.
func init() {
	const name = "Xantcha, Contains Multitudes"
	effects.Register(effects.Spec{
		OracleID:     "0e3ddeea-2cb4-4b58-abdd-a95ec9608a96",
		Name:         name,
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			ctx.Game.QueueCreatureTypeChoiceForEffect(card.Controller, card.InstanceID, "Xantcha — choose a creature type")
			ctx.Game.QueueCardNameChoiceForEffect(card.Controller, card.InstanceID, "Xantcha — choose a name")
			return nil
		},
		Static: []game.StaticAbility{
			{
				Label:     "She has the chosen name.",
				Layer:     game.Layer3Text,
				AppliesTo: effects.ThisPermanent,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					if source == nil || source.ChosenName == "" {
						return
					}
					c.Name = source.ChosenName
					c.AllNonlegendaryCreatureNames = false
				},
			},
			{
				Label:     "She is the chosen type.",
				Layer:     game.Layer4Type,
				AppliesTo: effects.ThisPermanent,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					if source == nil || source.NamedTribe == "" {
						return
					}
					c.SetCreatureTypes([]string{source.NamedTribe})
				},
			},
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B/R}{B/R}: Choose a name. Creatures you control with the chosen name get +1/+1 and gain your choice of deathtouch, menace, or haste until end of turn.",
			Cost:    effects.ManaCost("{B/R}{B/R}"),
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(), "Xantcha — choose a name", ctx.ItemTail(xantchaNameChosen))
				return nil
			},
		}},
	})
}

// xantchaKeywords are the three the ability offers, in printed order.
var xantchaKeywords = []string{"deathtouch", "menace", "haste"}

// xantchaNameChosen asks for the keyword. An on-disk key: never renamed,
// never reused.
var xantchaNameChosen = effects.CardTail("then/xantcha-name-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	if strings.TrimSpace(o.Tail.Word) == "" {
		return nil
	}
	opts := make([]game.ChoiceOption, len(xantchaKeywords))
	for i, kw := range xantchaKeywords {
		opts[i] = game.ChoiceOption{Label: kw}
	}
	return effects.PickOption{
		Question: "Xantcha — creatures named " + o.Tail.Word + " gain deathtouch, menace, or haste",
		Options:  opts,
		ThenKey:  xantchaKeywordChosen,
		Words:    []string{o.Tail.Word},
	}.Apply(ctx)
})

// xantchaKeywordChosen pumps the creatures. An on-disk key.
var xantchaKeywordChosen = effects.OptionPickThen("option-pick/xantcha-keyword", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index < 0 || r.Index >= len(xantchaKeywords) || len(r.Words) == 0 {
		return nil
	}
	named := r.Words[0]
	var ids []uuid.UUID
	for i := range ctx.Game.Battlefield.Cards {
		c := &ctx.Game.Battlefield.Cards[i]
		if c.Controller == ctx.Controller() && c.IsCreature() && xantchaHasName(c, named) {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (effects.BoostUntilEOT{Target: id, Power: 1, Toughness: 1, Label: "Xantcha — +1/+1"}).Apply(ctx); err != nil {
			return err
		}
		if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{xantchaKeywords[r.Index]}, Label: "Xantcha — " + xantchaKeywords[r.Index]}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// xantchaHasName reports whether the permanent c has the name `named`: its
// name as the layers leave it when an effect changed it, else its own (any
// face's, CR 201.2b).
func xantchaHasName(c *game.Card, named string) bool {
	if eff := c.Effective().Name; eff != c.Name {
		return strings.EqualFold(strings.TrimSpace(eff), strings.TrimSpace(named))
	}
	return game.CardNameMatches(*c, named)
}
