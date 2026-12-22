package lobby

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
)

// #7349: a pasted constructed deck is named after its first card that
// is not a basic land. A snow basic ("Basic Snow Land — Forest") and
// Wastes ("Basic Land") are basic lands; a nonbasic snow land is not.
func TestConstructedFallbackNameSkipsSnowBasicsAndWastes(t *testing.T) {
	list := &deck.List{Mainboard: []cards.Card{
		{Name: "Snow-Covered Forest", TypeLine: "Basic Snow Land — Forest"},
		{Name: "Wastes", TypeLine: "Basic Land"},
		{Name: "Forest", TypeLine: "Basic Land — Forest"},
		{Name: "Ice Tunnel", TypeLine: "Snow Land"},
	}}
	if got, want := constructedFallbackName(list), "Ice Tunnel deck"; got != want {
		t.Errorf("constructedFallbackName = %q, want %q", got, want)
	}
}
