package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Herigast, Erupting Nullkite — Legendary Creature — Eldrazi Dragon {9},
// 6/6:
//
//	"Emerge {6}{R}{R} (You may cast this spell by sacrificing a creature
//	 and paying the emerge cost reduced by that creature's mana value.)
//	 When you cast this spell, you may exile your hand. If you do, draw
//	 three cards.
//	 Flying
//	 Each creature spell you cast has emerge. The emerge cost is equal to
//	 its mana cost."
//
// Its own emerge is the shared alternative cost (ADR 0135 §4). The cast
// trigger resolves above Herigast, so it happens even if Herigast is
// countered; the "you may" is asked as it resolves (CR 608.2), and a Yes
// exiles every card in the hand, none included (the ruling: "You may
// choose to exile your hand even if you have no cards in hand. If you do,
// you'll still draw three cards."), then draws three once the exile has
// finished. The last ability is a granted alternative cost (ADR 0118 §3,
// ADR 0135 PR 6): every creature spell its controller casts may be cast
// by sacrificing a creature and paying that spell's own mana cost
// reduced by the creature's mana value, beside any emerge the spell
// prints. Herigast itself may be the creature sacrificed (the ruling:
// losing control of it once the cast has begun doesn't matter).
//
// A creature with {X} in its mana cost keeps the {X} in its emerge
// cost, and X is chosen as usual (CR 107.3a). The sacrificed creature's
// mana value is a generic reduction of the total cost (CR 702.119a,
// 601.2f), which counts X at its announced value, so it comes off the
// mana announced for X once the printed generic is gone (#2701); X
// itself stays what was announced.
func init() {
	effects.Register(effects.Spec{
		OracleID:                "76243b38-cab1-465f-aa7d-5bc617541753",
		Name:                    "Herigast, Erupting Nullkite",
		Completeness:            effects.CompletenessFull,
		PrintedKeywords:         []string{"flying"},
		AlternativeCosts:        []game.AlternativeCost{effects.Emerge("{6}{R}{R}")},
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.EmergeForCreatureSpellsYouCast()},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouCastThisSpell("Herigast, Erupting Nullkite — you may exile your hand and draw three cards", herigastAsk),
		},
	})
}

// herigastAsk is the cast trigger: the controller decides as it
// resolves.
func herigastAsk(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return effects.MayChoice{
		Question: "Herigast, Erupting Nullkite — exile your hand and draw three cards?",
		YesLabel: "Exile my hand, draw three",
		NoLabel:  "Keep my hand",
		Then:     herigastAnswer,
		// #7530: a yes trades the whole hand for three cards.
		ExilesHand: true,
		HandDraws:  3,
	}.Apply(ctx)
}

// herigastExileHandThenDraw exiles the controller's hand as one event
// and draws three when it has finished, however many cards it held.
func herigastExileHandThenDraw(ctx *effects.Context) error {
	controller := ctx.Controller()
	return ctx.Game.ExileCardsKeyedForEffect(effects.AllHandCardIDs(ctx.Game, controller), ctx.ItemTail(herigastDrawThree))
}

// herigastAnswer is the "yes": exile the hand and draw three. Keyed (#4291).
var herigastAnswer = effects.MayYes("confirm/herigast-exile-hand-draw", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	return herigastExileHandThenDraw(ctx)
})

// herigastDrawThree is "then draw three cards" after the hand's exile (#4253 slice 9).
var herigastDrawThree = effects.CardTail("herigast-erupting-nullkite/draw-three", func(ctx *effects.Context, o game.TailOutcome) error {
	g, item, controller := ctx.Game, ctx.Item, ctx.Controller()

	return effects.DrawCards{Player: controller, N: 3}.Apply(effects.NewContext(g, item))
})
