package cardsgr

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Greater Morphling — Creature — Shapeshifter {6}{U}{U}, 5/5 (Unhinged, S82
// gap11 k004, #6479):
//
//	"{2}: This creature gains your choice of banding, bushido 1, double
//	 strike, fear, flying, first strike, haste, landwalk of your choice,
//	 protection from a color of your choice, provoke, rampage 1, shadow, or
//	 trample until end of turn.
//	 {2}: This creature becomes the colors of your choice until end of turn.
//	 {2}: This creature becomes the creature type of your choice until end
//	 of turn.
//	 {2}: This creature's expansion symbol becomes the symbol of your choice
//	 until end of turn.
//	 {2}: This creature's art becomes by the artist of your choice until end
//	 of turn.
//	 {2}: This creature gets +2/-2 or -2/+2 until end of turn.
//	 {2}: Untap this creature."
//
// Every choice is made as its ability resolves (CR 608.2d). The thirteen
// abilities are one option pick: the keywords the engine reads as words are
// granted as keywords (rampage 1 as its "rampage 1" token, CR 702.23), the
// two that are triggered abilities (bushido 1, CR 702.45; provoke, CR
// 702.39) as grant bundles, "landwalk of your choice" asks which landwalk
// next (every landwalk the engine enforces, basic and nonbasic landwalk
// among them, so some choice names any land; CR 702.14a), and "protection
// from a color of your choice" asks the colour. The colours are one or more
// (Swirling Spriggan's prompt), the creature type any type (the Mistform
// ability). The expansion symbol and the art credit are S82 seam S11-04:
// a set from the card database's sets and an artist from its illustrators,
// laid over the printing until end of turn (game.PrintingOverride).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "772bcee1-ab91-4fd6-afb1-1125620c74a8",
		Name:         "Greater Morphling",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			{Key: greaterMorphlingBushido, Triggered: []game.TriggeredAbility{effects.Bushido(1, "Bushido 1")}, Text: "Bushido 1"},
			{Key: greaterMorphlingProvoke, Triggered: []game.TriggeredAbility{effects.Provoke()}, Text: "Provoke"},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}: This creature gains your choice of banding, bushido 1, double strike, fear, flying, first strike, haste, landwalk of your choice, protection from a color of your choice, provoke, rampage 1, shadow, or trample until end of turn.",
				Cost:    effects.ManaCost("{2}"),
				Purpose: effects.GrantsOneOf(game.Purpose{Answers: game.AnswerCombatGrant}, 0, 0, game.KeywordBanding, "double strike", "fear", "flying", "first strike", "haste", "shadow", "trample"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					options := make([]game.ChoiceOption, len(greaterMorphlingGains))
					keywords := make([]string, len(greaterMorphlingGains))
					for i, gain := range greaterMorphlingGains {
						options[i] = game.ChoiceOption{Label: gain.label}
						keywords[i] = gain.keyword
					}
					return effects.PickOption{
						Question: "Greater Morphling gains which until end of turn?",
						Options:  options,
						Grants:   keywords,
						ThenKey:  greaterMorphlingGainChosen,
					}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:   "{2}: This creature becomes the colors of your choice until end of turn.",
				Cost:    effects.ManaCost("{2}"),
				Purpose: game.Purpose{Answers: game.AnswerProtect, SurvivesSourceOnly: true},
				Effect: func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					ctx := effects.NewContext(g, item)
					effects.ChooseColorsTail(game.ColorForBenefit, g, item.Controller, item.SourceCardID,
						"Greater Morphling — choose one or more colors", ctx.ItemTail(greaterMorphlingColorsChosen))
					return nil
				},
			},
			{
				Label:   "{2}: This creature becomes the creature type of your choice until end of turn.",
				Cost:    effects.ManaCost("{2}"),
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Effect:  effects.MistformBecomesAType("Greater Morphling", effects.MistformSelf),
			},
			{
				Label:   "{2}: This creature's expansion symbol becomes the symbol of your choice until end of turn.",
				Cost:    effects.ManaCost("{2}"),
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Effect: func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					effects.SymbolBecomesChosenUntilEOT(effects.NewContext(g, item), item.SourceCardID, "Greater Morphling")
					return nil
				},
			},
			{
				Label:   "{2}: This creature's art becomes by the artist of your choice until end of turn.",
				Cost:    effects.ManaCost("{2}"),
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Effect: func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					effects.ArtistBecomesChosenUntilEOT(effects.NewContext(g, item), item.SourceCardID, "Greater Morphling")
					return nil
				},
			},
			{
				Label:   "{2}: This creature gets +2/-2 or -2/+2 until end of turn.",
				Cost:    effects.ManaCost("{2}"),
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Greater Morphling — +2/-2 or -2/+2 until end of turn?",
						YesLabel: "+2/-2",
						NoLabel:  "-2/+2",
						Then:     greaterMorphlingPump,
					}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:   "{2}: Untap this creature.",
				Cost:    effects.ManaCost("{2}"),
				Purpose: game.Purpose{Answers: game.AnswerSurvive},
				Effect:  effects.B31UntapSelf,
			},
		},
	})
}

// The two grant bundles. On-disk keys: never renamed, never reused.
const (
	greaterMorphlingBushido = "greater-morphling/bushido-1"
	greaterMorphlingProvoke = "greater-morphling/provoke"
)

// greaterMorphlingGain is one of the thirteen: a keyword token, a grant
// bundle, or one of the two that ask a second question.
type greaterMorphlingGain struct {
	label, keyword, grant string
	landwalk, protection  bool
}

// greaterMorphlingGains are the thirteen in printed order. The answer is
// the index into this list.
var greaterMorphlingGains = []greaterMorphlingGain{
	{label: "Banding", keyword: game.KeywordBanding},
	{label: "Bushido 1", grant: greaterMorphlingBushido},
	{label: "Double strike", keyword: "double strike"},
	{label: "Fear", keyword: "fear"},
	{label: "Flying", keyword: "flying"},
	{label: "First strike", keyword: "first strike"},
	{label: "Haste", keyword: "haste"},
	{label: "Landwalk of your choice", landwalk: true},
	{label: "Protection from a color of your choice", protection: true},
	{label: "Provoke", grant: greaterMorphlingProvoke},
	{label: "Rampage 1", keyword: game.KeywordRampage + " 1"},
	{label: "Shadow", keyword: "shadow"},
	{label: "Trample", keyword: "trample"},
}

// greaterMorphlingGainChosen grants the chosen one, or asks the landwalk or
// the colour. An on-disk key.
var greaterMorphlingGainChosen = effects.OptionPickThen("option-pick/greater-morphling-gain", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index < 0 || r.Index >= len(greaterMorphlingGains) {
		return nil
	}
	gain := greaterMorphlingGains[r.Index]
	switch {
	case gain.keyword != "":
		return effects.ThisGainsKeywordUntilEndOfTurn(gain.keyword, "Greater Morphling — "+gain.keyword+" until end of turn")(ctx.Game, ctx.Item)
	case gain.grant != "":
		return effects.GrantAbilitiesFor{
			Target: ctx.Source(),
			Keys:   []string{gain.grant},
			Label:  "Greater Morphling — " + strings.ToLower(gain.label) + " until end of turn",
		}.Apply(ctx)
	case gain.landwalk:
		tokens := game.LandwalkTokens()
		options := make([]game.ChoiceOption, len(tokens))
		for i, t := range tokens {
			options[i] = game.ChoiceOption{Label: t}
		}
		return effects.PickOption{
			Question: "Greater Morphling gains which landwalk until end of turn?",
			Options:  options,
			ThenKey:  greaterMorphlingLandwalkChosen,
		}.Apply(ctx)
	case gain.protection:
		effects.ChooseProtectionColorFor(ctx, ctx.Controller(), ctx.Source(), "Greater Morphling", "Greater Morphling — protection from which color?")
	}
	return nil
})

// greaterMorphlingLandwalkChosen grants the landwalk named by the chosen
// option's label (a landwalk keyword token). An on-disk key.
var greaterMorphlingLandwalkChosen = effects.OptionPickThen("option-pick/greater-morphling-landwalk", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || r.Option.Label == "" {
		return nil
	}
	return effects.ThisGainsKeywordUntilEndOfTurn(r.Option.Label, "Greater Morphling — "+r.Option.Label+" until end of turn")(ctx.Game, ctx.Item)
})

// greaterMorphlingColorsChosen makes it the chosen colours until end of
// turn. An on-disk key.
var greaterMorphlingColorsChosen = effects.CardTail("then/greater-morphling-colors", func(ctx *effects.Context, o game.TailOutcome) error {
	colors := game.ColorSetLetters(o.Tail.Word)
	if len(colors) == 0 {
		return nil
	}
	return effects.ScopedEffectFor{
		Target:   ctx.Source(),
		Mods:     []game.Mod{game.SetColorsMod(colors...)},
		Duration: effects.DurationUntilEndOfTurn(ctx),
		Label:    "Greater Morphling — " + game.ColorSetName(o.Tail.Word) + " until end of turn",
	}.Apply(ctx)
})

// greaterMorphlingPump is +2/-2 on a yes, -2/+2 on a no. An on-disk key.
var greaterMorphlingPump = effects.MayYesNo("confirm/greater-morphling-pump",
	func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return effects.ThisGetsUntilEndOfTurn(2, -2, "Greater Morphling — +2/-2 until end of turn")(ctx.Game, ctx.Item)
	},
	func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return effects.ThisGetsUntilEndOfTurn(-2, 2, "Greater Morphling — -2/+2 until end of turn")(ctx.Game, ctx.Item)
	})
