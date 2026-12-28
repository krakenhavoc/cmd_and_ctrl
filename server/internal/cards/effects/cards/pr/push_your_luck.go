package cardspr

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Push Your Luck — Artifact — Attraction (Unfinity):
//
//	"Visit — Reveal cards from the top of your library until you decide
//	 to stop. If the total mana value of the cards revealed this way is 7
//	 or less, create a 2/2 pink Teddy Bear creature token. If the total
//	 is exactly 7, claim the prize! Shuffle the revealed cards into your
//	 library.
//	 Prize — Put five +1/+1 counters on a Teddy Bear you control. It
//	 gains haste. Sacrifice this Attraction and open an Attraction."
//
// (Scryfall's text drops the "!" after "claim the prize".)
//
// One reveal per pass, each a real reveal of the next card down (the
// revealed cards stay on the library until the shuffle): after each the
// player is asked whether to go on, and a yes runs the next pass. The
// cards revealed so far ride the prompt as data (Carry), and the total is
// read off them, so a table waiting on the question is a restore point.
// Revealing the whole library ends the reveals (nothing more to reveal).
// Then, in printed order: the Teddy Bear on a total of 7 or less, the
// prize on exactly 7, and the shuffle.
//
// A Teddy Bear is a creature with both the Teddy and the Bear types (the
// printed token's "Teddy Bear" line is those two words).
//
// The prize's Teddy Bear is chosen from those the player controls (asked
// only when there are several); the haste has no stated duration, so it
// lasts indefinitely, pinned to that creature (CR 611.2a, 400.7). With no
// Teddy Bear (the token was removed in response to nothing: it is made by
// this very ability, so only a replacement could stop it) the counters
// and haste do nothing and the Attraction is still sacrificed.
//
// No simplification.
func init() {
	pushYourLuckAgain = effects.MayYesNo("confirm/s82-old-f017-push-your-luck-again",
		func(ctx *effects.Context, r game.ConfirmAnswer) error { return pushYourLuckReveal(ctx, r.Carry) },
		func(ctx *effects.Context, r game.ConfirmAnswer) error { return pushYourLuckFinish(ctx, r.Carry) })
	effects.Register(effects.Spec{
		OracleID:     "04b0d194-4263-44e5-979d-40f793cc1ba0",
		Name:         "Push Your Luck",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Push Your Luck", func(g *game.Game, item *game.StackItem) error {
				return pushYourLuckReveal(effects.NewContext(g, item), nil)
			}),
		},
	})
}

// pushYourLuckAgain is the "reveal another card?" answer, registered in
// init (the answer names the pass that names it). An on-disk key.
var pushYourLuckAgain game.ConfirmThen

// pushYourLuckTotal is the total mana value of the cards revealed so far.
func pushYourLuckTotal(g *game.Game, revealed []uuid.UUID) int {
	total := 0
	for _, id := range revealed {
		if c, ok := g.LookupCardForEffect(id); ok {
			total += c.ManaValue()
		}
	}
	return total
}

// pushYourLuckReveal reveals the next card down and asks whether to go on.
func pushYourLuckReveal(ctx *effects.Context, revealed []uuid.UUID) error {
	g := ctx.Game
	p := g.PlayerByIDForEffect(ctx.Controller())
	k := len(revealed)
	if p == nil || p.Library == nil || k >= p.Library.Size() {
		return pushYourLuckFinish(ctx, revealed)
	}
	// The library's top is the last element; the k-th card down is the
	// next one to reveal.
	next := p.Library.Cards[p.Library.Size()-1-k].InstanceID
	g.RevealForEffect(game.RevealSpec{
		Player: ctx.Controller(),
		Source: ctx.Source(),
		Reason: "Push Your Luck — reveal cards from the top of your library",
		Cards:  []uuid.UUID{next},
	})
	revealed = append(append([]uuid.UUID(nil), revealed...), next)
	if len(revealed) >= p.Library.Size() {
		return pushYourLuckFinish(ctx, revealed)
	}
	return effects.MayChoice{
		Question: "Push Your Luck — reveal another card? (total mana value so far " + strconv.Itoa(pushYourLuckTotal(g, revealed)) + ")",
		YesLabel: "Reveal another card",
		NoLabel:  "Stop",
		Then:     pushYourLuckAgain,
		Carry:    revealed,
	}.Apply(ctx)
}

// pushYourLuckFinish is the rest of the visit once the player has stopped.
func pushYourLuckFinish(ctx *effects.Context, revealed []uuid.UUID) error {
	total := pushYourLuckTotal(ctx.Game, revealed)
	rest := effects.WithN(ctx.ItemTail(pushYourLuckAfterBear), total)
	if total > 7 {
		return rest.Run(ctx.Game, nil)
	}
	return effects.CreateToken{Template: effects.TokenCard("2/2 pink Teddy Bear"), N: 1, Then: rest}.Apply(ctx)
}

// pushYourLuckAfterBear is the rest once the Teddy Bear has entered, so the
// prize can go to it; N is the total. An on-disk key: never renamed, never
// reused.
var pushYourLuckAfterBear = effects.CardTail("then/push-your-luck-after-the-bear", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.N == 7 {
		// The claim, the sacrifice and the open wait on the Teddy Bear
		// pick when there is one to ask; the shuffle goes last either way.
		return pushYourLuckPrize(ctx)
	}
	return effects.ShuffleLibrary{}.Apply(ctx)
})

// pushYourLuckPrize is "claim the prize!": the Teddy Bear pick first.
func pushYourLuckPrize(ctx *effects.Context) error {
	g := ctx.Game
	var bears []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.IsCreature() && c.HasSubtype(ctx.TextSubtype("Teddy")) && c.HasSubtype(ctx.TextSubtype("Bear")) {
			bears = append(bears, c.InstanceID)
		}
	}
	if len(bears) > 1 {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  ctx.Controller(),
			Source:   ctx.Source(),
			Question: "Push Your Luck — put five +1/+1 counters on a Teddy Bear you control",
			Cards:    bears,
			Min:      1,
			Max:      1,
			ThenKey:  pushYourLuckBearPick,
			LiveZone: game.ZoneBattlefield,
			Asked:    game.NewAskedItem(ctx.Item),
		})
		return nil
	}
	var bear uuid.UUID
	if len(bears) == 1 {
		bear = bears[0]
	}
	return pushYourLuckPrizeRest(ctx, bear)
}

// pushYourLuckBearPick is the chosen Teddy Bear, then the rest of the prize.
var pushYourLuckBearPick = game.RegisterChooseCardsThen("choose-cards/s82-old-f017-push-your-luck-bear", func(g *game.Game, r game.CardsChosen) error {
	if r.Asked == nil {
		return nil
	}
	var bear uuid.UUID
	if len(r.Picked) > 0 {
		bear = r.Picked[0]
	}
	return pushYourLuckPrizeRest(effects.NewContext(g, r.Asked), bear)
})

// pushYourLuckPrizeRest is the prize once the Teddy Bear is known: the
// counters and haste, the sacrifice and the open, the claim announced, and
// then the shuffle.
func pushYourLuckPrizeRest(ctx *effects.Context, bear uuid.UUID) error {
	prize := func(g *game.Game, item *game.StackItem) error {
		c := effects.NewContext(g, item)
		if bear != uuid.Nil && effects.OnBattlefield(g, bear) {
			if err := (effects.AddCounter{Target: bear, Kind: game.CounterPlusOne, N: 5}).Apply(c); err != nil {
				return err
			}
			if err := (effects.ScopedEffectFor{
				Target:   bear,
				Mods:     []game.Mod{game.AddKeywordsMod("haste")},
				Duration: g.PinnedTo(game.IndefiniteDuration(), bear),
				Label:    "Push Your Luck — the Teddy Bear gains haste",
			}).Apply(c); err != nil {
				return err
			}
		}
		if err := effects.SacrificeThisIfStillOnBattlefield(g, item); err != nil {
			return err
		}
		return effects.OpenAttractions{N: 1}.Apply(c)
	}
	if err := effects.ClaimThePrize(ctx.Game, ctx.Item, prize); err != nil {
		return err
	}
	return effects.ShuffleLibrary{}.Apply(ctx)
}
