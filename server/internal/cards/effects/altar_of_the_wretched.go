package effects

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Altar of the Wretched // Wretched Bonemass — a transforming artifact
// (#2709, ADR 0137 and its 2026-10-10 amendment):
//
//	Altar of the Wretched — Artifact {2}{B}
//	  "When this artifact enters, you may sacrifice a nontoken
//	   creature. If you do, draw X cards, then mill X cards, where X is
//	   that creature's power.
//	   Craft with one or more creatures {2}{B}{B}
//	   {2}{B}: Return this card from your graveyard to your hand."
//	Wretched Bonemass — Creature — Skeleton Horror, */*
//	  "Wretched Bonemass's power and toughness are each equal to the
//	   total power of the exiled cards used to craft it.
//	   This creature has flying as long as an exiled card used to craft
//	   it has flying. The same is true for first strike, double strike,
//	   deathtouch, haste, hexproof, indestructible, lifelink, menace,
//	   protection, reach, trample, and vigilance."
//
// The enters trigger is a "you may" and then the sacrifice prompt, and
// the draw and mill are its continuation, so they happen only once a
// creature has really gone. X is the creature's power as it last
// existed on the battlefield (CR 608.2h), counters included. The
// graveyard ability is Blessed Ghoul's.
//
// The craft is an open count of creatures, mixed from both zones. The
// Bonemass reads CR 702.167c's link twice: a characteristic-defining
// ability for its power and toughness (the materials' total power,
// each at its power in exile with its own characteristic-defining
// ability applied, per the ruling), and a layer-6 static that gives it
// each listed keyword some material still in exile has. "Protection"
// is every protection ability a material has, with its quality.
//
// No simplification.
const AltarOfTheWretchedOracleID = "c551f007-9740-4a2a-8ef5-7be1a7afe14b"

func init() {
	Register(Spec{
		OracleID:     AltarOfTheWretchedOracleID,
		Name:         "Altar of the Wretched",
		Completeness: CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #7804: X is the sacrificed creature's power, which the
			// bot's sacrifice pick reads.
			WithSacrificePayoff(
				WhenThisEnters("Altar of the Wretched — you may sacrifice a nontoken creature, then draw and mill X", altarOfTheWretchedEnters),
				game.SacrificePayoff{DrawsAtPower: true, MillsAtPower: true}),
		},
		Activated: []ActivatedAbility{
			Craft("Craft with one or more creatures {2}{B}{B}", "{2}{B}{B}", CraftWithOneOrMore("creature")),
			{
				Label:   "{2}{B}: Return this card from your graveyard to your hand.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    ManaCost("{2}{B}"),
				Zones:   []game.ZoneKind{game.ZoneGraveyard},
				Effect:  ReturnThisCardFromYourGraveyardToYourHand,
			},
		},
	})

	Register(Spec{
		OracleID:     AltarOfTheWretchedOracleID + "#1",
		Name:         "Wretched Bonemass",
		Completeness: CompletenessFull,
		Static: []game.StaticAbility{
			{
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7A_CDA,
				AppliesTo: SelfOnly,
				Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
					n := CraftMaterialsTotalPower(g, source)
					c.Power, c.Toughness = n, n
				},
			},
			{
				Layer:     game.Layer6Ability,
				AppliesTo: SelfOnly,
				Label:     "Has each listed keyword an exiled card used to craft it has",
				Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
					for _, kw := range WretchedBonemassKeywords(CraftMaterialsOf(g, source)) {
						c.Abilities = game.AppendKeywordAbility(c.Abilities, kw)
					}
				},
			},
		},
	})
}

// wretchedBonemassSharedKeywords is the Bonemass's printed list, in
// its order.
var wretchedBonemassSharedKeywords = []string{
	"flying", "first strike", "double strike", "deathtouch", "haste", "hexproof",
	"indestructible", "lifelink", "menace", "reach", "trample", "vigilance",
}

// wretchedBonemassKeywords is the keywords of the list the materials
// have, each once, plus every protection ability any of them has.
func WretchedBonemassKeywords(materials []game.Card) []string {
	have := map[string]bool{}
	var protections []string
	for _, m := range materials {
		for _, a := range m.Effective().Abilities {
			have[a] = true
			if strings.HasPrefix(a, game.KeywordProtection+" from ") && !KeywordSliceContains(protections, a) {
				protections = append(protections, a)
			}
		}
	}
	var out []string
	for _, kw := range wretchedBonemassSharedKeywords {
		if have[kw] {
			out = append(out, kw)
		}
	}
	return append(out, protections...)
}

// altarOfTheWretchedRecord files the sacrificed creature's power.
const altarOfTheWretchedRecord = "altar-of-the-wretched/power"

// altarOfTheWretchedDrawMill is the draw and then the mill: the mill waits for
// a prompt the draws ask (a dredge offer; CR 608.2c, #4155).
var altarOfTheWretchedDrawMill = RegisterThenSteps("then-steps/altar-of-the-wretched-draw-mill",
	Instruction(func(ctx *Context) error {
		return DrawCards{Player: ctx.Controller(), N: ctx.StepRecord(altarOfTheWretchedRecord).N()}.Apply(ctx)
	}),
	Instruction(func(ctx *Context) error {
		return MillCards{Player: ctx.Controller(), N: ctx.StepRecord(altarOfTheWretchedRecord).N()}.Apply(ctx)
	}),
)

// altarOfTheWretchedEnters is the enters trigger: the optional
// sacrifice, then draw X and mill X for that creature's power.
func altarOfTheWretchedEnters(g *game.Game, item *game.StackItem) error {
	if CountControlled(g, item.Controller, func(c game.Card) bool { return c.IsCreature() && !IsToken(c) }) == 0 {
		return nil
	}
	return MayChoice{
		Question: "Altar of the Wretched — sacrifice a nontoken creature to draw and mill cards equal to its power?",
		YesLabel: "Sacrifice a creature",
		NoLabel:  "Don't",
		Then:     altarOfTheWretchedSacrifice,
	}.Apply(NewContext(g, item))
}

// altarOfTheWretchedSacrifice is the "yes": sacrifice a nontoken creature,
// then draw and mill for its power. Keyed (#4291).
var altarOfTheWretchedSacrifice = MayYes("confirm/altar-of-the-wretched-sacrifice", func(ctx *Context, _ game.ConfirmAnswer) error {
	return ctx.SacrificeThen(ctx.Controller(),
		SacrificeSpec("a nontoken creature", And(Creature(), Not(IsTokenPredicate()))),
		"Altar of the Wretched — sacrifice a nontoken creature",
		1, altarOfTheWretchedPayout)
})

// altarOfTheWretchedPayout files the sacrificed creature's power as the
// step record and runs the draw and the mill, keyed (#4290): the item
// rides the run as data, so the record is filed under the same item.
var altarOfTheWretchedPayout = RunThen("prompt-run/altar-of-the-wretched-payout", func(ctx *Context, r game.RunDone) error {
	ids := r.Sacrifices().Cards()
	if len(ids) == 0 {
		return nil
	}
	info, ok := ctx.Game.LastKnownPermanentForEffect(ids[0])
	if !ok || info.Power <= 0 {
		return nil
	}
	ctx.RecordStep(altarOfTheWretchedRecord, nil, info.Power)
	return altarOfTheWretchedDrawMill.Run(ctx)
})
