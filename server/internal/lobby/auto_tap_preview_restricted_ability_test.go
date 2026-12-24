package lobby

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_tap_preview_restricted_ability_test.go — #7847. The ?ability=
// preview plans restricted mana for an activation its restriction admits,
// and its plan is what the activation taps. A restriction that refuses the
// activation is planned by neither. The fixture is previewFixture.
func TestAutoTapPreviewAbilityPlansTheRestrictedManaItAdmits(t *testing.T) {
	for _, tc := range []struct {
		source game.Card
		ok     bool
	}{
		{effects.PowerstoneToken(), true},
		{game.Card{Name: "Ancient Ziggurat", TypeLine: "Land", OracleID: "0baabe39-72ae-47bd-a095-cbf7eb8a6361"}, false},
	} {
		t.Run(tc.source.Name, func(t *testing.T) {
			f := newPreviewFixture(t)
			f.mainPhaseForAlice()
			ballista := f.spawn(f.alice, game.ZoneBattlefield, game.Card{
				Name: "Walking Ballista", TypeLine: "Artifact Creature — Construct", ManaCost: "{X}{X}",
				OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Counters: map[string]int{"+1/+1": 1},
			}, 1)[0]
			all := append(f.spawn(f.alice, game.ZoneBattlefield, tc.source, 2), f.lands("Island", 2)...)
			resp := f.previewAbility(ballista, "")
			if resp.OK != tc.ok {
				t.Fatalf("preview ok = %v (plan %v, missing %v), want %v", resp.OK, resp.Plan, resp.Missing, tc.ok)
			}
			if err := f.activate(ballista, nil); (err == nil) != tc.ok {
				t.Fatalf("activate: %v, want success %v", err, tc.ok)
			}
			if got, want := f.tappedAmong(all), sortedCopy(resp.Plan); !slices.Equal(got, want) {
				t.Errorf("the activation tapped %v, the preview planned %v", got, want)
			}
		})
	}
}
