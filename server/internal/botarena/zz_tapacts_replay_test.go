package botarena_test

import (
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestZZTapActsReplay(t *testing.T) {
	path := os.Getenv("TAPACTS_REPLAY")
	if path == "" {
		t.Skip("probe")
	}
	if dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP"); dump != "" {
		idx := cards.NewIndex()
		if _, err := idx.Load(dump); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var locks []string
	if l := os.Getenv("TAPACTS_LOCK"); l != "" {
		locks = strings.Split(l, ",")
	}
	t.Log(game.ActsReplay(raw, locks))
}
