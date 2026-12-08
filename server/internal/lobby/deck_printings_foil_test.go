package lobby

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
)

// S8-39: a row's foil mark survives the lobby's rewrite of a stored list
// (the printing picker and a deck update), and ParseText reads it back.
func TestEntryLineKeepsTheFoilMark(t *testing.T) {
	for _, tc := range []struct {
		e    deck.Entry
		want string
	}{
		{deck.Entry{Name: "Sol Ring", Count: 1, SetCode: "c21", CollectorNo: "263", Foil: true}, "1 Sol Ring (C21) 263 *F*"},
		{deck.Entry{Name: "Island", Count: 2, Foil: true}, "2 Island *F*"},
		{deck.Entry{Name: "Island", Count: 3}, "3 Island"},
	} {
		got := entryLine(Config{}, tc.e)
		if got != tc.want {
			t.Errorf("entryLine = %q, want %q", got, tc.want)
		}
		back, err := deck.ParseText(got)
		if err != nil || len(back) != 1 || back[0].Foil != tc.e.Foil || back[0].Name != tc.e.Name {
			t.Errorf("%q parsed back to %+v (%v)", got, back, err)
		}
	}
}
