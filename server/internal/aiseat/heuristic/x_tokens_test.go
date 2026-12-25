package heuristic_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// x_tokens_test.go covers Config.PriceXTokens (#8015): a spell that makes
// X creature tokens declares TokensCounted "x" and each token's body, and
// the cast is priced at the X its move names.

// marchOfTheCanonized is "When this enchantment enters, create X 1/1
// white Vampire creature tokens with lifelink." as the catalog declares
// it.
func marchOfTheCanonized(id string) protocol.CardView {
	c := spell(id, 0, "March of the Canonized", "{X}{W}{W}")
	c.TypeLine = "Enchantment"
	c.Purpose = &protocol.PurposeView{TokensCounted: "x", CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "lifelink"}
	return c
}

func castXTokensMove(t *testing.T, name, id string, x int) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: fmt.Sprintf("Cast %s (X=%d)", name, x), Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x}),
	}
}

// rankXTokens is the price of casting c for `x` in the bot's main phase
// with ten lands.
func rankXTokens(t *testing.T, cfg heuristic.Config, c protocol.CardView, x int) float64 {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(60), withHand(c)), newSeat(1)},
		withTurn(6, 0, "precombat_main"), withBattlefield(lands(10)...))
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), input(0, v, passMove(0), castXTokensMove(t, c.Name, c.InstanceID, x))) {
		if r.Index == 1 {
			return r.Value
		}
	}
	t.Fatal("cast not ranked")
	return 0
}

// Today March of the Canonized is +0.00 at every X, below passing, and
// never cast. With its tokens priced it clears passing, and more tokens
// are worth more.
func TestMarchOfTheCanonizedIsPricedByItsX(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.PriceXTokens = false
	march := marchOfTheCanonized(cardID(1))
	one, three, six := rankXTokens(t, on, march, 1), rankXTokens(t, on, march, 3), rankXTokens(t, on, march, 6)
	if one <= on.PassThreshold || !(three > one) || !(six > three) {
		t.Errorf("priced %.2f / %.2f / %.2f at X = 1 / 3 / 6, want above passing (%.2f) and rising with X", one, three, six, on.PassThreshold)
	}
	for _, x := range []int{1, 6} {
		if got := rankXTokens(t, off, march, x); got > off.PassThreshold {
			t.Errorf("switch off, X=%d: priced %.2f, want the undeclared price (not above passing)", x, got)
		}
	}
}

// An Angel is worth more than a Warrior: Entreat the Angels' 4/4 fliers
// over Secure the Wastes' 1/1s at the same X.
func TestXTokensArePricedByTheirBody(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.HoldFlashCreatures = false // both are priced in the bot's own main phase
	warriors := spell(cardID(1), 0, "Secure the Wastes", "{X}{W}")
	warriors.TypeLine = "Sorcery"
	warriors.Purpose = &protocol.PurposeView{TokensCounted: "x", CreatureTokenPower: 1, CreatureTokenToughness: 1}
	angels := spell(cardID(1), 0, "Entreat the Angels", "{X}{X}{W}{W}{W}")
	angels.TypeLine = "Sorcery"
	angels.Purpose = &protocol.PurposeView{TokensCounted: "x", CreatureTokenPower: 4, CreatureTokenToughness: 4, CreatureTokenKeywords: "flying"}
	w, a := rankXTokens(t, cfg, warriors, 3), rankXTokens(t, cfg, angels, 3)
	if !(a > w) {
		t.Errorf("three 4/4 fliers priced %.2f, three 1/1s %.2f: want the fliers higher", a, w)
	}
}

func TestPriceXTokensIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceXTokens {
		t.Error("DefaultConfig: PriceXTokens off")
	}
	if heuristic.BaselineConfig().PriceXTokens {
		t.Error("BaselineConfig: PriceXTokens on")
	}
}
