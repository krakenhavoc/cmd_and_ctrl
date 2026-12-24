package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_before_search_test.go is #6696's Config.FlashBeforeSearch
// (flash_before_search.go).

// searchTable is seat 1's main phase with `item` on the stack (its card
// `spell` too, when it is a spell) and the bot holding a flash creature
// that gains a life and a card from each opponent's search.
func searchTable(t *testing.T, item protocol.StackItemView, spell *protocol.CardView) aiseat.Input {
	t.Helper()
	archivist := commando(cardID(20))
	archivist.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "opponent_search", LifeGain: 1, Draws: 1})}
	in := flashTable(t, archivist, 1, "precombat_main")
	in.View.StackItems = []protocol.StackItemView{item}
	if spell != nil {
		in.View.Stack.Cards = []protocol.CardView{*spell}
	}
	return in
}

// spellSearch is searchTable with seat `controller`'s ramp spell on the
// stack, which searches the library when `searches` says so.
func spellSearch(t *testing.T, controller int, searches bool) aiseat.Input {
	t.Helper()
	c := protocol.CardView{InstanceID: cardID(30), Name: "Harrow", TypeLine: "Instant", ManaCost: "{2}{G}",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		Purpose: &protocol.PurposeView{Lands: 2, SearchesLibrary: searches}}
	return searchTable(t, protocol.StackItemView{ID: cardID(31), Kind: "spell", Controller: seatID(controller).String(), SourceCardID: c.InstanceID}, &c)
}

func flashSearchOff(c *heuristic.Config) { c.FlashBeforeSearch = false }

const castFlash = "Cast Cathar Commando"

func TestFlashedInBeforeAnOpponentsSearch(t *testing.T) {
	in := spellSearch(t, 1, true)
	if got := moveLabel(in, decideWith(t, in, flashSearchOff)); got != "Pass priority" {
		t.Fatalf("with the switch off the bot chose %q: the test shows nothing", got)
	}
	if d := decideWith(t, in, nil); moveLabel(in, d) != castFlash {
		t.Errorf("the bot chose %q (%s), want the flash creature before the search", moveLabel(in, d), d.Reason)
	}
}

const (
	deltaText = "{T}, Pay 1 life, Sacrifice this land: Search your library for an Island or Swamp card, put it onto the battlefield, then shuffle."
	seekText  = "{T}, Sacrifice this land: Put a land card from among the top four cards of your library onto the battlefield."
	landerRow = "{2}: Create a Lander token. (It has \"Search your library for a basic land card, put it onto the battlefield tapped.\")"
)

// abilitySearch is searchTable with seat `controller`'s activated ability
// on the stack, its source, sacrificed for the cost, in the graveyard.
func abilitySearch(t *testing.T, controller int, text string, p protocol.PurposeView) aiseat.Input {
	t.Helper()
	in := searchTable(t, protocol.StackItemView{ID: cardID(31), Kind: "activated", Controller: seatID(controller).String(),
		SourceCardID: cardID(30), Label: text, AbilityText: text}, nil)
	in.View.Seats[controller].Graveyard.Cards = append(in.View.Seats[controller].Graveyard.Cards, protocol.CardView{
		InstanceID: cardID(30), Name: "Test Land", TypeLine: "Land", Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		AbilityRows: []protocol.AbilityRowView{{Kind: "activated", Label: text, Purpose: &p}}})
	return in
}

func TestFlashedInBeforeAFetch(t *testing.T) {
	in := abilitySearch(t, 1, deltaText, protocol.PurposeView{Lands: 1, LandsUntapped: 1})
	if d := decideWith(t, in, nil); moveLabel(in, d) != castFlash {
		t.Errorf("the bot chose %q (%s), want the flash creature before the fetch", moveLabel(in, d), d.Reason)
	}
}

// Nothing it would see: the card stays held.
func TestFlashStaysHeldWithNoSearchToSee(t *testing.T) {
	for name, in := range map[string]aiseat.Input{
		"lands off the top of the library": spellSearch(t, 1, false),
		"an ability that does not search":  abilitySearch(t, 1, seekText, protocol.PurposeView{Lands: 1}),
		"the bot's own fetch":              abilitySearch(t, 0, deltaText, protocol.PurposeView{Lands: 1}),
		"a token's reminder text":          abilitySearch(t, 1, landerRow, protocol.PurposeView{Tokens: 1}),
	} {
		if d := decideWith(t, in, nil); moveLabel(in, d) == castFlash {
			t.Errorf("%s: the bot cast the flash creature (%s), want it held", name, d.Reason)
		}
	}
}
