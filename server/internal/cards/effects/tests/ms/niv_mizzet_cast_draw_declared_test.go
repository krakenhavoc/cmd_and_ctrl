package testsms

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestNivMizzetParunDeclaresItsCastDraw (#10339): Niv-Mizzet, Parun's
// "whenever a player casts an instant or sorcery spell, you draw a card"
// declares the draw the bot's own casts set off, so the library clock
// counts it (own_cast_draws.go). Seed 19301002: undeclared, the bot cast
// Swan Song at a library of one under Arcane Bombardment and drew four.
func TestNivMizzetParunDeclaresItsCastDraw(t *testing.T) {
	s, ok := effects.Lookup("33666a98-812f-4892-9f8d-33e0cbecc340")
	if !ok {
		t.Fatal("Niv-Mizzet, Parun is not in the catalog")
	}
	n := 0
	for _, r := range s.Triggered {
		if r.Purpose.Fires != game.FiresYouCast {
			continue
		}
		n++
		if r.Purpose.CastSpells != game.CastPayoffInstantOrSorcery || r.Purpose.Draws != 1 {
			t.Errorf("the cast row declares %+v, want instant_or_sorcery and Draws 1", r.Purpose)
		}
	}
	if n != 1 {
		t.Errorf("%d rows declare you_cast, want 1", n)
	}
}
