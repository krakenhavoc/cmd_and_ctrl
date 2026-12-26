package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// life_rider_declared_8592_test.go — #8592: an instant or sorcery whose
// resolution takes a fixed amount of life from its caster declares it as
// Purpose.DamagesController (#7056), so the bot's cast is charged for it.

func TestFixedLifeRidersAreDeclared(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		loss         int
	}{
		{"Withering Torment", "ffce81c5-1b58-4882-a4e7-6f8d7cb170de", 2},
		{"Infernal Grasp", "94f0a572-e91c-4b56-a5d1-6cbbeabd210d", 2},
		{"Swift End", "1080c5b5-6651-4c6a-93e6-099fbe389e26#1", 2},
		{"Reckless Spite", "a684df3a-5441-4daa-86d1-c47a91b35e6a", 5},
		{"Wicked Pact", "39e21a5a-b278-478a-854c-17695c0f6246", 5},
		{"Mordor Muster", "492108b7-f831-4739-925f-c3a419859c52", 1},
		{"Hymn of the Faller", "ab1379b7-0016-4d2a-a83b-952666e43b89", 1},
		{"Funeral Rites", "771210f7-0f00-4438-a886-a1f716e3d80e", 2},
		{"Live Fast", "04d02394-e17f-43cd-932f-f58e8cc56629", 2},
		{"Demon's Due", "bf65a5f5-5536-4616-a09e-2416439c7bc6", 2},
		{"Welcome the Dead", "affa0b6c-a9fd-49fc-b9ce-9a3486af8320", 2},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok || spec.Name != c.name {
			t.Errorf("%s: not registered under %s (found %q)", c.name, c.oracle, spec.Name)
			continue
		}
		if got := spec.Purpose.DamagesController; got != c.loss {
			t.Errorf("%s declares DamagesController %d, want its printed %d", c.name, got, c.loss)
		}
	}
	// Wicked Pact, Reckless Spite's text word for word, is removal like it.
	if spec, _ := effects.Lookup("39e21a5a-b278-478a-854c-17695c0f6246"); spec.Purpose.Answers == 0 {
		t.Error("Wicked Pact declares no answer; want AnswerRemove, as Reckless Spite")
	}
}
