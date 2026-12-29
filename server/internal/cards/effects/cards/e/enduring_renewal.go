package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Enduring Renewal — Enchantment {2}{W}{W} (Ice Age, #5636):
//
//	"Play with your hand revealed.
//	 If you would draw a card, reveal the top card of your library
//	 instead. If it's a creature card, put it into your graveyard.
//	 Otherwise, draw a card.
//	 Whenever a creature is put into your graveyard from the battlefield,
//	 return it to your hand."
//
// "Play with your hand revealed" is the controller's own hand
// (game.HandRevealYou, ADR 0199), derived per frame, so cards drawn later
// are shown and the hand is hidden again when the Renewal leaves.
//
// The draw replacement is a body that may itself draw (the S82 seam,
// game/draw_modified.go): the top card is revealed (CR 701.20a); a
// creature card is put into the graveyard, which is not a draw (no
// "whenever you draw" trigger sees it); anything else is drawn as the
// modified event (DrawDone.DrawModified, CR 614.5), so this Renewal does
// not apply to that draw again and every other draw replacement still
// may. With an empty library nothing is revealed, so "otherwise, draw a
// card" draws from the empty library, and its player loses (CR 704.5b).
// The rest of a multi-card draw waits for each card (CR 121.6b).
//
// The last ability is Mortuary's trigger with "return it to your hand":
// a creature card that died while its owner controlled this, returned if
// it is still in the graveyard as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "47a080c4-ff04-4f52-aca0-2b8e4f4d931e",
		Name:          "Enduring Renewal",
		Completeness:  effects.CompletenessFull,
		HandsRevealed: game.HandRevealYou,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDraw && ev.DrawCount > 0 && src != nil && ev.DrawPlayer == src.Controller
			},
			DrawInstead: game.RegisterDrawInstead("enduring-renewal", enduringRenewalInstead),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Enduring Renewal: reveal the top card of your library instead of drawing",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				dead, ok := effects.DiedCreature(ev, g)
				return ok && !dead.IsToken() && dead.Owner == source.Controller
			}, "Enduring Renewal — return that creature card to your hand", effects.OldB595ReturnThatCardToItsOwnersHand)),
		},
	})
}

// enduringRenewalInstead reveals the top card, then puts a creature card
// into the graveyard or draws anything else as the modified draw.
func enduringRenewalInstead(g *game.Game, drawer, source uuid.UUID, done game.DrawDone) error {
	revealed := g.RevealTopOfLibraryForEffect(drawer, source, 1, "Enduring Renewal — reveal the top card instead of drawing")
	if len(revealed) == 1 {
		if c, ok := g.LookupCardForEffect(revealed[0]); ok && c.IsCreature() {
			return g.PutCardsIntoGraveyardKeyedForEffect(revealed,
				game.KeyedTail{Ref: enduringRenewalMilled, Player: drawer, Carry: []uuid.UUID{done.Park(g)}})
		}
	}
	return done.DrawModified(g, game.DrawAfterRef{}, source)
}

// enduringRenewalMilled pays the rest of the draw once the creature card
// has reached the graveyard. An on-disk key.
var enduringRenewalMilled = game.RegisterTail("enduring-renewal/creature-to-graveyard", func(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	return game.DrawDoneByID(o.Tail.Carry[0]).Run(g)
})
