package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_lands_test.go covers Config.PriceLandUntaps (#7134): a row whose
// whole text untaps target lands is worth the mana it nets.

func untapper(id, name, label, cost string) protocol.CardView {
	c := creature(id, 0, name, 1, 2)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: label, TapCost: true, ManaCost: cost}}
	return c
}

func landUntapMove(t *testing.T, src string, x int, targets []map[string]string) legal.Move {
	t.Helper()
	params := map[string]any{"source_card_id": src, "ability_index": 0, "targets": targets}
	if x > 0 {
		params["x_value"] = x
	}
	return legal.Move{Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Untap lands", Source: uuid.MustParse(src), Params: mustJSON(t, params)}
}

// untapRank prices the untap move in seat 0's main phase over bf (beside
// the source), with an optional extra move, and returns the untap's
// value and the decision's label.
func untapRank(t *testing.T, cfg heuristic.Config, src protocol.CardView, m legal.Move, hand []protocol.CardView, extra []legal.Move, bf ...protocol.CardView) (float64, string) {
	t.Helper()
	board := append([]protocol.CardView{src}, bf...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(board...), withTurn(7, 0, "precombat_main"))
	moves := append([]legal.Move{passMove(0), m}, extra...)
	in := input(0, v, moves...)
	var val float64
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if r.Index == 1 {
			val = r.Value
		}
	}
	return val, chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func landUntapsOff() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceLandUntaps = false
	return c
}

// Seed 143003, m3c precon table, round 7: Magus of the Candelabra for
// X=6 at six untapped lands, one of the bot's and five of the
// opponents', with Mana Reflection castable. It nets nothing and is not
// made; switched off, the opposing picks are priced as removal and it is.
func TestMagusOfTheCandelabraDoesNotUntapUntappedLands(t *testing.T) {
	magus := untapper(cardID(1), "Magus of the Candelabra", "{X}, {T}: Untap X target lands.", "{X}")
	bf := lands(6)
	targets := []map[string]string{cardTarget(bf[0].InstanceID)}
	for i := range 5 {
		l := land(cardID(200+i), 1+i%3)
		bf = append(bf, l)
		targets = append(targets, cardTarget(l.InstanceID))
	}
	reflection := protocol.CardView{InstanceID: cardID(30), Name: "Mana Reflection", Owner: seatID(0).String(),
		Controller: seatID(0).String(), TypeLine: "Enchantment", ManaCost: "{4}{G}{G}", KnownByYou: true}
	m := landUntapMove(t, magus.InstanceID, 6, targets)
	cast := castMove(t, 0, reflection.InstanceID, "Cast Mana Reflection")
	hand := []protocol.CardView{reflection}

	v, got := untapRank(t, heuristic.DefaultConfig(), magus, m, hand, []legal.Move{cast}, bf...)
	if v >= 0 || got == m.Label {
		t.Errorf("untap of six untapped lands priced %.2f, chose %q; want below passing", v, got)
	}
	if v, got := untapRank(t, landUntapsOff(), magus, m, hand, []legal.Move{cast}, bf...); got != m.Label {
		t.Errorf("switch off: %.2f, chose %q; want the old price to activate it", v, got)
	}
}

// Untapping the bot's own tapped land for no mana nets a mana and keeps
// the flat activation price; an opponent's tapped land is mana for them.
func TestAnUntapOfAnOwnTappedLandNetsMana(t *testing.T) {
	druid := untapper(cardID(1), "Ley Druid", "{T}: Untap target land.", "")
	mine := land(cardID(150), 0, tapped())
	theirs := land(cardID(250), 1, tapped())
	cfg := heuristic.DefaultConfig()

	if v, _ := untapRank(t, cfg, druid, landUntapMove(t, druid.InstanceID, 0, []map[string]string{cardTarget(mine.InstanceID)}), nil, nil, mine, theirs); v <= 0 {
		t.Errorf("own tapped land: %.2f, want the activation's positive price", v)
	}
	if v, _ := untapRank(t, cfg, druid, landUntapMove(t, druid.InstanceID, 0, []map[string]string{cardTarget(theirs.InstanceID)}), nil, nil, mine, theirs); v >= 0 {
		t.Errorf("opponent's tapped land: %.2f, want below passing", v)
	}
	untappedMine := land(cardID(151), 0)
	if v, _ := untapRank(t, cfg, druid, landUntapMove(t, druid.InstanceID, 0, []map[string]string{cardTarget(untappedMine.InstanceID)}), nil, nil, untappedMine); v >= 0 {
		t.Errorf("own untapped land: %.2f, want below passing", v)
	}
}

func TestPriceLandUntapsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceLandUntaps {
		t.Error("DefaultConfig: PriceLandUntaps off")
	}
	if heuristic.BaselineConfig().PriceLandUntaps {
		t.Error("BaselineConfig: PriceLandUntaps on")
	}
}
