package testsa

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap125_krrik_strike_random_test.go — tap125, #9283. Random K'rrik
// boards for the catalog's costs with two {B}-bearing hybrid symbols neither
// narrower than the other. For each claim, a brute-force count says whether
// some choice of struck symbols leaves a cost the untapped lands pay; when
// it does, the auto-tapped cast at that claim must succeed, and the move
// list must offer it. On develop before tap86's fix the printed-order strike
// was refused on such boards.

// tap125Land is a land the probe deals: its name, type line, oracle and the
// colours it taps for.
type tap125Land struct {
	name, typeLine, oracle, makes string
}

var tap125Lands = []tap125Land{
	{"Island", "Basic Land — Island", "", "U"},
	{"Mountain", "Basic Land — Mountain", "", "R"},
	{"Plains", "Basic Land — Plains", "", "W"},
	{"Swamp", "Basic Land — Swamp", "", "B"},
	{"Forest", "Basic Land — Forest", "", "G"},
	{"Tropical Island", "Land — Forest Island", tap86TropicalOracle, "GU"},
	{"Taiga", "Land — Mountain Forest", tap86TaigaOracle, "RG"},
	{"Scrubland", "Land — Plains Swamp", tap84ScrublandOracle, "WB"},
	{"Karplusan Forest", "Land", tap86KarplusanOracle, "RG"},
}

// tap125Costs are catalog costs with incomparable hybrid symbols (#9283's
// rows), and their symbols as the colours each admits ("*" is generic).
var tap125Costs = []struct {
	cost    string
	symbols []string
}{
	{"{B/R}{W/B}", []string{"BR", "WB"}},
	{"{2}{U/B}{B}{B/R}", []string{"*", "*", "UB", "B", "BR"}},
	{"{W/U}{U/B}{B/R}{R/G}{G/W}", []string{"WU", "UB", "BR", "RG", "GW"}},
	{"{4}{B/R}{B/R}", []string{"*", "*", "*", "*", "BR", "BR"}},
	{"{1}{U/B}{B/G}", []string{"*", "UB", "BG"}},
}

// tap125Payable reports whether striking some `n` of the {B}-bearing symbols
// leaves the rest payable by `lands`, one land a symbol.
func tap125Payable(symbols []string, lands []tap125Land, n int) bool {
	var life []int
	for i, s := range symbols {
		if strings.Contains(s, "B") {
			life = append(life, i)
		}
	}
	for mask := 0; mask < 1<<len(life); mask++ {
		struck := map[int]bool{}
		for k, i := range life {
			if mask&(1<<k) != 0 {
				struck[i] = true
			}
		}
		if len(struck) != n {
			continue
		}
		var rest []string
		for i, s := range symbols {
			if !struck[i] {
				rest = append(rest, s)
			}
		}
		if tap125Match(rest, lands, make([]bool, len(lands))) {
			return true
		}
	}
	return false
}

// tap125Match is a backtracking match of `rest`'s symbols to unused lands.
func tap125Match(rest []string, lands []tap125Land, used []bool) bool {
	if len(rest) == 0 {
		return true
	}
	for j, l := range lands {
		if used[j] {
			continue
		}
		if rest[0] != "*" && !strings.ContainsAny(l.makes, rest[0]) {
			continue
		}
		used[j] = true
		if tap125Match(rest[1:], lands, used) {
			return true
		}
		used[j] = false
	}
	return false
}

func TestKrrikRandomIncomparableStrikesPayWhenTheLandsCan(t *testing.T) {
	// CMDCTRL_TAP125_BOARDS and CMDCTRL_TAP125_SEED widen the deal for a
	// measurement; the test itself plays 150 boards of seed 125.
	boards, seed := 150, uint64(125)
	if n, err := strconv.Atoi(os.Getenv("CMDCTRL_TAP125_BOARDS")); err == nil && n > 0 {
		boards = n
	}
	if n, err := strconv.ParseUint(os.Getenv("CMDCTRL_TAP125_SEED"), 10, 64); err == nil {
		seed = n
	}
	r := rand.New(rand.NewPCG(9283, seed))
	payable, refused, unoffered := 0, 0, 0
	for b := 0; b < boards; b++ {
		c := tap125Costs[r.IntN(len(tap125Costs))]
		var lands []tap125Land
		for range 2 + r.IntN(len(c.symbols)) {
			lands = append(lands, tap125Lands[r.IntN(len(tap125Lands))])
		}
		lifeSymbols := 0
		for _, s := range c.symbols {
			if strings.Contains(s, "B") {
				lifeSymbols++
			}
		}
		n := 1 + r.IntN(lifeSymbols-1)
		if !tap125Payable(c.symbols, lands, n) {
			continue
		}
		payable++
		names := make([]string, 0, len(lands))
		for _, l := range lands {
			names = append(names, l.name)
		}
		label := fmt.Sprintf("board %d: %s claiming %d with %s", b, c.cost, n, strings.Join(names, ", "))

		g, me, _ := tap84Board(t, true)
		for _, l := range lands {
			effectstest.PushCatalogPermanent(g, me.ID, l.name, l.typeLine, l.oracle, false)
		}
		card := effectstest.HandCardOf(g, me, "Probe Creature", "Creature — Horror", c.cost, "")
		var offered []int
		for _, m := range legal.EnumerateFor(g, me.ID) {
			if m.Type == "cast_spell" && m.Source == card && m.Cost != nil {
				offered = append(offered, m.Cost.PhyrexianLife)
			}
		}
		if !slices.ContainsFunc(offered, func(life int) bool { return life <= n*game.PhyrexianLifePerSymbol }) {
			unoffered++
			t.Errorf("%s: payable, but the move list offers life %v", label, offered)
		}
		if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, AutoTap: true, PhyrexianLife: n}); err != nil {
			refused++
			t.Errorf("%s: payable, but the cast was refused: %v", label, err)
		}
	}
	t.Logf("%d boards, %d payable at the claim, %d refused, %d not offered", boards, payable, refused, unoffered)
	if payable < boards/4 {
		t.Fatalf("only %d payable boards; the probe deals too few to test", payable)
	}
}
