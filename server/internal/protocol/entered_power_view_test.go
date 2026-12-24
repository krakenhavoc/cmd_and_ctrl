package protocol

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestPurposeViewCarriesEnteredPowerDamage: DamageIsEnteredPower (#6719)
// rides the wire as damage_is_entered_power.
func TestPurposeViewCarriesEnteredPowerDamage(t *testing.T) {
	raw, err := json.Marshal(viewOfPurpose(game.Purpose{Targets: game.ForTargets(game.TargetPurpose{DamageIsEnteredPower: true})}))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"targets":[{"slot":0,"damage_is_entered_power":true}]}`; string(raw) != want {
		t.Fatalf("marshals as %s, want %s", raw, want)
	}
}
