package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Praetorhoof Behemoth — Creature — Phyrexian Praetor Beast {4}{G}{G}, 4/4
// (Unknown Event playtest card; S82 GAP9 S9-13, batch h023, #6479):
//
//	"Haste
//	 When Praetorhoof Behemoth enters the battlefield, you may search your
//	 library and reveal any number of Praetors from among cards in your
//	 library and hand. Creatures you control gain trample and get +X/+X
//	 until end of turn, where X is the number of Praetors you have showing
//	 from among your hand, library, battlefield, and graveyard. Then
//	 shuffle."
//
// One reveal pick across library and hand is the engine's search of the
// hand and library together (SearchLibrarySpec AlsoHand + BothZones: both
// zones named, no zone question), "any number" (Unbounded) of Praetor
// cards (Card.HasSubtype, so a changeling is a Praetor, CR 702.73a), held
// where they were found and revealed (HoldFound + Reveal, CR 701.20a; the
// search reveals the library ones and the trigger reveals the hand ones).
// "You may search" is Optional: declining searches nothing, reveals
// nothing and does not shuffle, and X then counts only the battlefield and
// the graveyard.
//
// "Praetors you have showing" is the record of the reveal (the found IDs,
// carried to the tail) plus the Praetor permanents you control and the
// Praetor cards in your graveyard, read as the trigger resolves; this
// Behemoth counts itself while it is on the battlefield. The pump and the
// trample reach the creatures you control at that moment (CR 611.2c) and
// last until end of turn. The shuffle is the search's own, after the
// reveal; nothing between it and the pump reads the library's order.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8eab7cb4-888e-47da-8b6d-932312e47977",
		Name:            "Praetorhoof Behemoth",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Praetorhoof Behemoth — reveal any number of Praetors from your library and hand; creatures you control gain trample and get +X/+X until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					// "Praetors" is a word of this card's text (CR 612.2).
					praetor := ctx.TextSubtype("Praetor")
					return g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
						Player:    ctx.Controller(),
						Source:    ctx.Source(),
						Pred:      func(c game.Card) bool { return c.HasSubtype(praetor) },
						Dest:      game.ZoneLibrary,
						HoldFound: true,
						AlsoHand:  true,
						BothZones: true,
						Unbounded: true,
						Optional:  true,
						Reveal:    true,
						Shuffle:   true,
						Reason:    "Praetorhoof Behemoth — reveal any number of Praetors from among cards in your library and hand",
						ThenTail:  ctx.ItemTail(praetorhoofBehemothShowing),
					})
				}),
		},
	})
}

// praetorhoofBehemothShowing reveals the hand Praetors found, counts every
// Praetor showing, and pumps the team. An on-disk key.
var praetorhoofBehemothShowing = effects.CardTail("praetorhoof-behemoth/showing", func(ctx *effects.Context, o game.TailOutcome) error {
	me := ctx.Controller()
	p := ctx.Game.PlayerByIDForEffect(me)
	if p == nil {
		return nil
	}
	var fromHand []uuid.UUID
	for _, id := range o.IDs {
		if p.Hand.Contains(id) {
			fromHand = append(fromHand, id)
		}
	}
	ctx.Game.RevealForEffect(game.RevealSpec{
		Player: me,
		Source: ctx.Source(),
		Cards:  fromHand,
		Reason: "Praetorhoof Behemoth — reveal Praetors from your hand",
	})
	x := PraetorhoofBehemothShowing(ctx.Game, me, o.IDs, ctx.TextSubtype("Praetor"))
	yours := effects.And(effects.Creature(), effects.YouControl())
	if err := (effects.GrantKeywordUntilEOT{
		Match:    yours,
		Keywords: []string{"trample"},
		Label:    "Praetorhoof Behemoth — trample",
	}).Apply(ctx); err != nil {
		return err
	}
	return effects.BoostUntilEOT{
		Match:     yours,
		Power:     x,
		Toughness: x,
		Label:     "Praetorhoof Behemoth — +X/+X",
	}.Apply(ctx)
})

// PraetorhoofBehemothShowing is X: the revealed cards still in `me`'s hand
// or library, the `praetor` permanents `me` controls, and the `praetor`
// cards in `me`'s graveyard (`praetor` is the card's text word, "Praetor").
func PraetorhoofBehemothShowing(g *game.Game, me uuid.UUID, revealed []uuid.UUID, praetor string) int {
	p := g.PlayerByIDForEffect(me)
	if p == nil {
		return 0
	}
	n := 0
	for _, id := range revealed {
		if p.Hand.Contains(id) || p.Library.Contains(id) {
			n++
		}
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me && c.HasSubtype(praetor) {
			n++
		}
	}
	for _, c := range p.Graveyard.Cards {
		if c.HasSubtype(praetor) {
			n++
		}
	}
	return n
}
