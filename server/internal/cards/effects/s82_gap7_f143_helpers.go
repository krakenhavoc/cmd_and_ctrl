package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f143_helpers.go — shared pieces for GAP7 batch f143, the Wyll cards
// of Alchemy Horizons: Baldur's Gate (S82, #6479, seam S7-07). The five
// specialized Wylls each open with "When this creature specializes, you may
// sacrifice another creature or an artifact."

// WyllMaySacrificeAnother is the first sentence every specialized Wyll
// prints: "you may sacrifice another creature or an artifact", asked as the
// ability resolves (a trigger's "you may" is its controller's, CR 603.5). What
// "If you do" and "When you do" mean is `then`, told which permanent went.
func WyllMaySacrificeAnother(question string, then SacrificedOne) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return MaySacrificeOne(g, item, question, Or(Creature(), Artifact()), true, then)
	}
}

// WyllBladeSacrificed is "If you do, untap this creature. After this main
// phase, there is an additional combat phase followed by an additional main
// phase." The untap needs it to still be the permanent; the phases do not.
var WyllBladeSacrificed = RegisterSacrificedOne("s82-gap7-f143/wyll-blade-sacrificed", func(ctx *Context, _ uuid.UUID) error {
	if SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		if err := (UntapTarget{Target: ctx.Source()}).Apply(ctx); err != nil {
			return err
		}
	}
	return AddPhases{
		Anchor: game.PhaseAnchor{Kind: game.AnchorThisMainPhase},
		Kinds:  []game.PhaseKind{game.PhaseKindCombat, game.PhaseKindMain},
	}.Apply(ctx)
})

// WyllFeySacrificed is "If you do, this creature perpetually gets +3/+3 and
// gains trample" (S7-04), on the card itself while it is still the object
// that specialized.
var WyllFeySacrificed = RegisterSacrificedOne("s82-gap7-f143/wyll-fey-sacrificed", func(ctx *Context, _ uuid.UUID) error {
	if ctx.Item == nil || ctx.Game.AbilitySourceGoneForEffect(ctx.Item) {
		return nil
	}
	if err := PerpetuallyModifyCard(ctx, ctx.Source(), game.ModifyPTMod(3, 3)); err != nil {
		return err
	}
	return ctx.Game.GainKeywordPerpetuallyForEffect(ctx.Source(), "trample")
})

// WyllCelestialSacrificed, WyllElderSacrificed and WyllFiendSacrificed are
// the three "When you do" Wylls: the sacrifice happened, so the reflexive
// trigger (CR 603.12) goes on the stack and chooses its target there.
var (
	WyllCelestialSacrificed = RegisterSacrificedOne("s82-gap7-f143/wyll-celestial-sacrificed", func(ctx *Context, _ uuid.UUID) error {
		return ReflexiveTrigger{Label: "Wyll of the Celestial Pact — return target creature card from your graveyard to the battlefield; it gains haste; if its mana value is 4 or greater, sacrifice it at the beginning of your next end step", Body: WyllCelestialBody}.Apply(ctx)
	})
	WyllElderSacrificed = RegisterSacrificedOne("s82-gap7-f143/wyll-elder-sacrificed", func(ctx *Context, _ uuid.UUID) error {
		return ReflexiveTrigger{Label: "Wyll of the Elder Pact — return target instant or sorcery card from your graveyard to your hand", Body: WyllElderBody}.Apply(ctx)
	})
	WyllFiendSacrificed = RegisterSacrificedOne("s82-gap7-f143/wyll-fiend-sacrificed", func(ctx *Context, _ uuid.UUID) error {
		return ReflexiveTrigger{Label: "Wyll of the Fiend Pact — draw three cards unless target opponent pays 5 life", Body: WyllFiendBody}.Apply(ctx)
	})
)

// WyllCelestialBody is "return target creature card from your graveyard to
// the battlefield. It gains haste. If its mana value is 4 or greater,
// sacrifice it at the beginning of your next end step."
var WyllCelestialBody = game.ReflexiveBody("s82-gap7-f143/wyll-celestial-return",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		ctx := NewContext(g, item)
		t, ok := FirstLegalTarget(ctx)
		if !ok || t.Kind != game.TargetCard {
			return nil
		}
		return ReturnFromGraveyardTogether{
			Targets: []uuid.UUID{t.ID}, Controller: ctx.Controller(), ThenTail: wyllCelestialReturned,
		}.Apply(ctx)
	},
	ConstTargets(func() *game.TargetSpec {
		return TargetCardInGraveyard("target creature card from your graveyard", Creature(), YouOwn())
	}))

// wyllCelestialReturned is the card that came back: it gains haste, with no
// duration stated (CR 611.2a), and a mana value of 4 or more sets up the
// sacrifice. An on-disk key.
var wyllCelestialReturned = TogetherTail("then/s82-gap7-f143/wyll-celestial-returned", func(ctx *Context, entered []uuid.UUID, _ int) error {
	var doomed []uuid.UUID
	for _, id := range entered {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || !OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (ScopedEffectFor{
			Target: id, Mods: []game.Mod{game.AddKeywordsMod("haste")},
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
			Label:    "Wyll of the Celestial Pact — gains haste",
		}).Apply(ctx); err != nil {
			return err
		}
		if c.ManaValue() >= 4 {
			doomed = append(doomed, id)
		}
	}
	if len(doomed) == 0 {
		return nil
	}
	return ScheduleDelayedTrigger{
		Label:              "Wyll of the Celestial Pact — sacrifice the returned creature",
		Cards:              doomed,
		Body:               SacrificeListedCardsBody,
		ControllerTurnOnly: true,
	}.Apply(ctx)
})

// WyllElderBody is "return target instant or sorcery card from your
// graveyard to your hand."
var WyllElderBody = game.ReflexiveBody("s82-gap7-f143/wyll-elder-return",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		ctx := NewContext(g, item)
		t, ok := FirstLegalTarget(ctx)
		if !ok || t.Kind != game.TargetCard {
			return nil
		}
		return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}.Apply(ctx)
	},
	ConstTargets(func() *game.TargetSpec {
		return TargetCardInGraveyard("target instant or sorcery card from your graveyard", Or(Instant(), Sorcery()), YouOwn())
	}))

// WyllFiendBody is "draw three cards unless target opponent pays 5 life."
var WyllFiendBody = game.ReflexiveBody("s82-gap7-f143/wyll-fiend-draw",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		ctx := NewContext(g, item)
		t, ok := FirstLegalTarget(ctx)
		if !ok || t.Kind != game.TargetPlayer {
			return nil
		}
		return B23PayLifeUnless{
			Chooser:  t.ID,
			Life:     5,
			Question: "Wyll of the Fiend Pact — pay 5 life? If you don't, its controller draws three cards.",
			Else:     wyllFiendDraw,
		}.Apply(ctx)
	},
	ConstTargets(func() *game.TargetSpec {
		return TargetPlayer("target opponent", Opponent())
	}))

// wyllFiendDraw is the decline: the controller draws three cards. An on-disk key.
var wyllFiendDraw = PayUnlessElse("pay-unless/s82-gap7-f143-wyll-fiend-draw", func(ctx *Context, _ game.PayUnlessAnswer) error {
	return DrawCards{N: 3}.Apply(ctx)
})

// WyllEnterControlStealer is Wyll, Pact-Bound Duelist's "gain control of
// target artifact or creature an opponent controls with mana value 4 or less
// until the end of your next turn."
func WyllEnterControlStealer(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	t, ok := FirstLegalTarget(ctx)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	return GainControl{
		Target:   t.ID,
		Duration: g.UntilEndOfYourNextTurnDuration(ctx.Controller()),
		Label:    "Wyll, Pact-Bound Duelist — gain control until the end of your next turn",
	}.Apply(ctx)
}
