package testso

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponent_cast_punisher_8273_test.go — #8273: Kaervek the Merciless's
// trigger says it fires on each spell an opponent casts, beside the
// target that takes that spell's mana value (#7213).
func TestKaervekDeclaresOpponentCast(t *testing.T) {
	spec, ok := effects.Lookup("c7b72d38-0aa0-4e17-9dd5-9276d7cb21ec")
	if !ok {
		t.Fatal("Kaervek the Merciless is not registered")
	}
	if len(spec.Triggered) != 1 {
		t.Fatalf("Kaervek has %d triggered rows, want 1", len(spec.Triggered))
	}
	p := spec.Triggered[0].Purpose
	if p.Fires != game.FiresOpponentCast {
		t.Errorf("Kaervek's row fires %q, want %q", p.Fires, game.FiresOpponentCast)
	}
	if p.Targets == nil || len(*p.Targets) != 1 || !(*p.Targets)[0].DamageIsCastMV {
		t.Errorf("Kaervek's row lost its damage_is_cast_mv target: %+v", p.Targets)
	}
}
