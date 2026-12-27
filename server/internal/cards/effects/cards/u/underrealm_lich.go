package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Underrealm Lich — Creature — Zombie Elf Shaman {3}{B}{G}, 4/3:
//
//	"If you would draw a card, instead look at the top three cards of
//	 your library, then put one into your hand and the rest into your
//	 graveyard.
//	 Pay 4 life: This creature gains indestructible until end of turn.
//	 Tap it."
//
// The replacement is mandatory and replaces EACH draw of yours, a draw
// step's and an effect's alike (#2168). It cancels the draw (so nothing
// is "drawn": Consecrated Sphinx and Sheoldred stay quiet, which is the
// rule) and its body looks at the top three — only the looker sees
// them — asks which one to take, and puts the rest into the graveyard
// through the CR 614 window, so Rest in Peace sees them. With fewer
// than three cards the player looks at what there is; with an empty
// library nothing is looked at and nobody loses, because nothing was
// drawn (CR 704.5b needs an attempt to DRAW). A "draw three" asks three
// times, one after the other (CR 121.6b).
//
// The second ability is an ordinary CR 602 ability with a life cost.
// "Tap it" is part of the effect, not the cost, so a tapped Lich still
// gains indestructible.
//
// A draw a doubler made into two is two draws, and the replacement runs for
// each.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e1bce9c3-300c-4a9d-abe0-a1f02d3a1105",
		Name:         "Underrealm Lich",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDraw && ev.DrawCount > 0 && src != nil && ev.DrawPlayer == src.Controller
			},
			DrawInstead: game.RegisterDrawInstead("underrealm-lich", underrealmLichLook),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Underrealm Lich: look at the top three, put one into your hand and the rest into your graveyard",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Pay 4 life: This creature gains indestructible until end of turn. Tap it.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.PayLife(4),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.GrantKeywordUntilEOT{
					Target:   item.SourceCardID,
					Keywords: []string{"indestructible"},
					Label:    "Underrealm Lich — indestructible",
				}).Apply(ctx); err != nil {
					return err
				}
				return effects.TapTarget{Target: item.SourceCardID}.Apply(ctx)
			},
		}},
	})
}

const underrealmLichLabel = "Underrealm Lich — put one of the top three cards into your hand (the rest go to your graveyard)"

// underrealmLichLook is the replacement's body: a look at three, a
// mandatory pick for the hand, the rest into the graveyard, and then
// the rest of the draw instruction. The pick is a keyed choose_cards
// (#4253 slice 10c): its Carry is the parked draw's ID, then the cards
// looked at, so the table is a restore point while the player picks.
func underrealmLichLook(g *game.Game, drawer, source uuid.UUID, done game.DrawDone) error {
	take := effects.TakeFromLibraryToHand{
		Player: drawer,
		Cards:  g.LookAtTopOfLibraryForEffect(drawer, 3),
		Max:    1,
		Label:  underrealmLichLabel,
	}
	prompt, answer := take.Ask(g, drawer, source)
	if prompt == nil {
		return underrealmLichTake(g, source, drawer, take.Cards, answer, done)
	}
	prompt.Zone = ""
	prompt.LiveZone = game.ZoneLibrary
	prompt.ThenKey = underrealmLichPick
	prompt.Carry = append([]uuid.UUID{done.Park(g)}, take.Cards...)
	g.QueueChooseCardsForEffect(*prompt)
	return nil
}

// underrealmLichPick is the pick for the hand: the chosen card goes to
// hand, the rest to the graveyard, and the parked draw is paid. An on-disk
// key.
var underrealmLichPick = game.RegisterChooseCardsThen("choose-cards/underrealm-lich-take", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) == 0 {
		return nil
	}
	var picked []uuid.UUID
	if r.Answered {
		picked = r.Picked
	}
	return underrealmLichTake(g, r.Source, r.Chooser, r.Carry[1:], picked, game.DrawDoneByID(r.Carry[0]))
})

// underrealmLichTake moves what was picked to hand, puts the rest of the
// look into the graveyard and then pays the rest of the replaced draw. The
// move's rest is a registered tail (#4253), the parked draw and the look
// riding its Carry, so a prompt the move pauses on is a restore point.
func underrealmLichTake(g *game.Game, source, drawer uuid.UUID, looked, picked []uuid.UUID, done game.DrawDone) error {
	tail := game.KeyedTail{Ref: underrealmLichTaken, Player: drawer, Source: source,
		Carry: append([]uuid.UUID{done.Park(g)}, looked...)}
	return effects.FinishTake(g, source, drawer, false, underrealmLichLabel, tail, picked)
}

// underrealmLichTaken is the rest once the pick has reached the hand: the
// rest of the look (Carry[1:]) into the graveyard, then the parked draw
// (Carry[0]) is paid. An on-disk key.
var underrealmLichTaken = game.RegisterTail("underrealm-lich/taken", func(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	res := effects.TakeResult(g, o.Tail.Source, o.Tail.Player, o.Tail.Carry[1:], o.IDs)
	if err := effects.TakeRestIntoGraveyard(g, res); err != nil {
		return effects.TakeThenErr(err)
	}
	return effects.TakeThenErr(game.DrawDoneByID(o.Tail.Carry[0]).Run(g))
})
