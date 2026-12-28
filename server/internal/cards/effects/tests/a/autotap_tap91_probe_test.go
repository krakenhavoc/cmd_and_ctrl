package testsa

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap91_probe_test.go — tap91 (#9599): the two-spell probe tap83,
// tap86 and tap88 ran uncommitted, committed so the next lane runs the same
// one. Each board is 3–4 sources from tap91ProbeSources, a spell A and a
// held B. A board is kept when the move list offers one card costing A + B
// on it; A is then auto-paid and resolved, and B is stranded when the move
// list no longer offers it. Off unless CMDCTRL_TAP91_PROBE is set, to
// "seeds x boards" (3x6000); CMDCTRL_TAP91_PROBE_OUT names a file for the
// stranded boards, one per line, to compare two branches.
// CMDCTRL_TAP91_PROBE_SOURCES ("4-5") and CMDCTRL_TAP91_PROBE_FIRST (the
// first seed, 1) deal other boards for an audit.

var tap91ProbeSources = []tap74Source{
	tap78Plains, tap86Island, tap82Swamp, tap74Mountain, tap74Forest,
	tap78Aqueduct, tap78Chancery, tap78Garrison, tap78Sanctuary, tap80Basilica,
	tap80Boilerworks, tap80Turf, tap74RotFarm, tap74Chamber,
	tap78Heath, tap80Mossfire,
	tap80DimirSignet, tap76Simic, tap76Orzhov, tap76Boros, tap74MindStone, tap74SolRing,
}

type tap91Cost struct {
	generic int
	pips    string
}

func (c tap91Cost) String() string {
	var b strings.Builder
	if c.generic > 0 || c.pips == "" {
		fmt.Fprintf(&b, "{%d}", c.generic)
	}
	for _, p := range c.pips {
		fmt.Fprintf(&b, "{%c}", p)
	}
	return b.String()
}

func tap91RandCost(r *rand.Rand, maxGeneric, maxPips int) tap91Cost {
	c := tap91Cost{generic: r.Intn(maxGeneric + 1)}
	for n := 1 + r.Intn(maxPips); n > 0; n-- {
		c.pips += string("WUBRG"[r.Intn(5)])
	}
	return c
}

func tap91ProbeBoard(t *testing.T, sources []tap74Source, hand ...string) (*game.Game, *game.Player, []string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	for _, s := range sources {
		effectstest.PushCatalogPermanent(g, me.ID, s.name, s.typeLine, s.oracle, false)
	}
	return g, me, hand
}

func TestTap91TwoSpellProbe(t *testing.T) {
	spec := os.Getenv("CMDCTRL_TAP91_PROBE")
	if spec == "" {
		t.Skip("set CMDCTRL_TAP91_PROBE=seedsxboards to run the two-spell probe")
	}
	parts := strings.SplitN(spec, "x", 2)
	seeds, _ := strconv.Atoi(parts[0])
	boards := 6000
	if len(parts) == 2 {
		boards, _ = strconv.Atoi(parts[1])
	}
	lo, hi := 3, 4
	if sz := strings.SplitN(os.Getenv("CMDCTRL_TAP91_PROBE_SOURCES"), "-", 2); len(sz) == 2 {
		lo, _ = strconv.Atoi(sz[0])
		hi, _ = strconv.Atoi(sz[1])
	}
	first := 1
	if f, err := strconv.Atoi(os.Getenv("CMDCTRL_TAP91_PROBE_FIRST")); err == nil {
		first = f
	}
	var out []string
	kept, stranded, refused := 0, 0, 0
	for seed := first; seed < first+seeds; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		for board := 0; board < boards; board++ {
			n := lo + r.Intn(hi-lo+1)
			srcs := make([]tap74Source, n)
			names := make([]string, n)
			for i := range srcs {
				srcs[i] = tap91ProbeSources[r.Intn(len(tap91ProbeSources))]
				names[i] = srcs[i].name
			}
			a := tap91RandCost(r, 2, 2)
			b := tap91RandCost(r, 1, 2)
			both := tap91Cost{generic: a.generic + b.generic, pips: a.pips + b.pips}

			g, me, _ := tap91ProbeBoard(t, srcs)
			ab := effectstest.HandCardOf(g, me, "Test AB", "Sorcery", both.String(), "")
			if !tap74Offered(g, me, ab) {
				continue
			}
			kept++
			g, me, _ = tap91ProbeBoard(t, srcs)
			ac := effectstest.HandCardOf(g, me, "Test A", "Sorcery", a.String(), "")
			bc := effectstest.HandCardOf(g, me, "Test B", "Sorcery", b.String(), "")
			if err := g.CastSpell(me.ID, ac, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
				refused++
				out = append(out, fmt.Sprintf("refused %d,%d %s %s %s", seed, board, a, b, strings.Join(names, " / ")))
				continue
			}
			effectstest.ResolveTopOfStack(t, g)
			if !tap74Offered(g, me, bc) {
				stranded++
				out = append(out, fmt.Sprintf("stranded %d,%d %s %s %s", seed, board, a, b, strings.Join(names, " / ")))
			}
		}
	}
	t.Logf("two-spell probe %s: kept %d, stranded %d, refused %d", spec, kept, stranded, refused)
	if path := os.Getenv("CMDCTRL_TAP91_PROBE_OUT"); path != "" {
		if err := os.WriteFile(path, []byte(strings.Join(out, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
