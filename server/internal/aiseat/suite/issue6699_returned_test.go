package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestReturnedCardPositions pins #6699 (Config.PriceReturnedCards): Sun
// Titan, Metamorphosis Fanatic, Meren, Myr Retriever, Diluvian Primordial
// and Dire Fleet Daredevil each pick the graveyard card that does the most
// where it goes. Off, each takes the body or the first card listed.
//
// Three pass with the switch off too (false below), on what the wire and
// the catalog now say alone: Intangible Virtue on its two static rows,
// Titania on the declared reanimation (PriceReanimation), Master of
// Etherium on the declared return to hand (PriceGraveyardToHand).
func TestReturnedCardPositions(t *testing.T) {
	switched := map[string]bool{
		"judged-0ee25883-993-s0":  false, // Intangible Virtue, not Esper Sentinel
		"judged-50d1e18c-2395-s0": true,  // Gray Merchant, not Massacre Wurm
		"judged-4b0d0181-2537-s0": true,  // Lumra, not Six
		"judged-6bd493b4-1940-s3": false, // Titania, not Umbral Collar Zealot
		"judged-28f751c7-627-s0":  true,  // Metamorphosis Fanatic to hand, not Ghalta
		"judged-e650f24c-1411-s3": true,  // Lumra to hand, not Carrion Feeder
		"judged-a633373f-1468-s2": false, // Master of Etherium, not Commander's Sphere
		"judged-26f227cd-1585-s2": true,  // Fact or Fiction, not Preordain
		"judged-5f384b17-1019-s0": true,  // Day of Judgment, not Absorb
		"judged-cd4b4f5e-1422-s3": true,  // Infernal Grasp, not Arc Trail
	}
	var positions []Position
	for _, p := range loadStrength(t) {
		if _, ok := switched[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(switched) {
		t.Fatalf("found %d of the %d #6699 positions in %s", len(positions), len(switched), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceReturnedCards = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if switched[r.ID] && r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with PriceReturnedCards off; the switch is not what fixes it", r.ID)
		}
	}
}
