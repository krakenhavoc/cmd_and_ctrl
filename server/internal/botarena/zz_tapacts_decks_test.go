package botarena

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"
)

func TestZZTapActsDeckScore(t *testing.T) {
	dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if dump == "" {
		t.Skip()
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(dump); err != nil {
		t.Fatal(err)
	}
	ids := decks.IDs()
	for _, d := range WideDecks() {
		ids = append(ids, d.ID)
	}
	for _, d := range PreconDecks() {
		ids = append(ids, d.ID)
	}
	for _, id := range ids {
		cs, err := CuratedDeck(idx, id)
		if err != nil {
			fmt.Println("ERR", id, err)
			continue
		}
		var names []string
		for _, c := range cs {
			names = append(names, c.Name)
		}
		fmt.Printf("DECK\t%s\t%s\n", id, strings.Join(names, "|"))
	}
}
