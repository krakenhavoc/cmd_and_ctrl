package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Topdeck the Halls — {3}{R}{W} Enchantment (Happy Holidays; S82 gap9,
// owner answer Q26 a, #6479):
//
//	"Decorated cards in your hand have miracle {S}. (Decorated cards
//	 include premiums, promos, and cards with alternate frames or art.)
//	 At the beginning of your upkeep, if you control twelve or more
//	 decorated permanents, you win the game."
//
// "Decorated" is the printed fact game.PrintedFacts.Decorated, read the
// owner's way (Q26 a): a premium is the deck entry's foil mark (S8-39), a
// promo is Scryfall's promo flag, an alternate frame is a showcase,
// extended-art or inverted frame effect, a borderless border, full art or a
// frame older than its set's usual frame, and an alternate art is an
// illustration other than the card's first printing's. The importer stamps
// it (cards/decorated.go); a token and a copy have no printing and are
// never decorated.
//
// The miracle is Lorehold, the Historian's granted miracle (CR 702.94a,
// game/miracle.go) over decorated cards at {S}: one mana from a snow source
// (CR 107.4h). A land is never offered the reveal. The win is Mortal
// Combat's upkeep win with an intervening "if" (CR 603.4), checked as the
// upkeep begins and again as the trigger resolves.
//
// The one caveat is the reading of "decorated" itself, for the player: an
// owner-adopted reading (docs/rulings/un-readings.md, Q26), so the card is
// filed Full with CaveatIsReading (S82 GAP11 k021).
const TopdeckTheHallsOracleID = "ea8ed790-bd4e-403e-9f50-10c068db00c6"

const topdeckTheHallsWinLabel = "Topdeck the Halls — if you control twelve or more decorated permanents, you win the game"

// topdeckTheHallsDecorated is a decorated permanent.
func topdeckTheHallsDecorated(c game.Card) bool { return c.PrintedDecorated() }

func init() {
	twelve := effects.YouControlAtLeast(12, topdeckTheHallsDecorated)
	effects.Register(effects.Spec{
		OracleID:        TopdeckTheHallsOracleID,
		Name:            "Topdeck the Halls",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats: []string{
			"Decorated cards are those marked foil in your deck list, promo printings, printings with a showcase, extended-art, inverted, borderless, full-art or older-than-the-set frame, and printings whose art differs from the card's first printing.",
		},
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.MiracleForDecoratedCardsInYourHand("{S}")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && twelve(g, source.Controller)
			}, topdeckTheHallsWinLabel,
				func(g *game.Game, item *game.StackItem) error {
					if !twelve(g, item.Controller) {
						return nil
					}
					return effects.WinTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
