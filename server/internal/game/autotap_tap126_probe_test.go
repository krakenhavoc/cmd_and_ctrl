package game

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// autotap_tap126_probe_test.go — the tap126 audit's two-spell probe
// (#10282, #10283). On random boards it casts one spell beside one held
// card, keeping the boards where one spell of the two costs together
// pays, and logs each board where the cast is refused (REFUSED) or the
// held card can't be paid after it (STRANDED). It reports and never
// fails: what is left is #9539's costed chains and ADR 0136's rule that no
// life is spent now to keep a held card.
//
//	TAP126_PROBE=1 TAP126_SEED=126 TAP126_KIND=snow go test -run 'TestTap126Probe$' -v ./internal/game

var tap126Mana = map[string][]string{
	"Forest": {"{G}"}, "Mountain": {"{R}"}, "Plains": {"{W}"}, "Island": {"{U}"}, "Swamp": {"{B}"},
	"Snow-Covered Forest": {"{G}"}, "Snow-Covered Island": {"{U}"}, "Snow-Covered Plains": {"{W}"},
	"Snow-Covered Swamp": {"{B}"}, "Snow-Covered Mountain": {"{R}"}, "Snow-Covered Wastes": {"{C}"},
	"Tundra": {"{W|U}"}, "Bayou": {"{B|G}"}, "Taiga": {"{R|G}"}, "Volcanic Island": {"{U|R}"}, "Scrubland": {"{W|B}"},
	"Command Tower": {"{W|U|B|R|G}"}, "Sol Ring": {"{C}{C}"}, "Wastes": {"{C}"},
	"Arctic Treeline": {"{G|W}"}, "Glacial Floodplain": {"{W|U}"}, "Ice Tunnel": {"{U|B}"}, "Rimewood Falls": {"{G|U}"}, "Snowfield Sinkhole": {"{W|B}"},
	"Talisman of Dominance": {"{C}", "!{U|B}"}, "Talisman of Impulse": {"{C}", "!{R|G}"},
	"Golgari Rot Farm": {"{B}{G}"}, "Simic Growth Chamber": {"{G}{U}"},
	"Rakdos Signet": {"{1}:{B}{R}"}, "Azorius Signet": {"{1}:{W}{U}"},
	"Flooded Grove": {"{C}", "{G/U}:{G|U}{G|U}"}, "Rugged Prairie": {"{C}", "{R/W}:{R|W}{R|W}"},
	"Coldsteel Heart": {"{G}"}, "Mind Stone": {"{C}"},
}

func tap126Board(t *testing.T, board []string) (*Game, *Player) {
	t.Helper()
	rider := func(g *Game, controller, _ uuid.UUID) error {
		g.playerByIDLocked(controller).Life--
		return nil
	}
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		name, ok := strings.CutPrefix(oracleID, "test-tap126-")
		if !ok {
			return nil
		}
		var out []ManaAbilityShape
		for _, m := range tap126Mana[name] {
			a := ManaAbilityShape{TapCost: true, Label: "Add " + m}
			if cost, made, owes := strings.Cut(m, ":"); owes {
				a.ManaCost, m = cost, made
			}
			if made, pain := strings.CutPrefix(m, "!"); pain {
				a.Rider, a.RiderSelfDamage, m = rider, 1, made
			}
			a.Produced = m
			out = append(out, a)
		}
		return out
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	for _, name := range board {
		typeLine := "Land"
		switch {
		case strings.Contains(name, "Signet") || strings.Contains(name, "Talisman") || name == "Sol Ring" || name == "Mind Stone":
			typeLine = "Artifact"
		case name == "Coldsteel Heart":
			typeLine = "Snow Artifact"
		case strings.HasPrefix(name, "Snow-Covered"), name == "Arctic Treeline", name == "Glacial Floodplain", name == "Ice Tunnel", name == "Rimewood Falls", name == "Snowfield Sinkhole":
			typeLine = "Snow Land"
		}
		pushBattlefieldForTest(g, p.ID, name, typeLine, "test-tap126-"+name)
	}
	return g, p
}

func tap126Cast(g *Game, p *Player, id uuid.UUID, x int) error {
	return g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true, XValue: x})
}

func TestTap126Probe(t *testing.T) {
	if os.Getenv("TAP126_PROBE") == "" {
		t.Skip("the tap126 audit probe: set TAP126_PROBE=1")
	}
	var sources []string
	for k := range tap126Mana {
		sources = append(sources, k)
	}
	slices.Sort(sources)
	kind := os.Getenv("TAP126_KIND")
	costs := map[string][]string{
		"hybrid":  {"{W/U}", "{W/U}{W/U}", "{1}{B/G}", "{R/G}{R/G}{1}", "{U/R}{G}", "{W/B}{W/B}"},
		"twobrid": {"{2/G}", "{2/W}{2/W}", "{2/U}{U}", "{2/R}{1}"},
		"snow":    {"{S}", "{S}{S}", "{1}{S}", "{S}{G}", "{S}{U}{1}", "{S}{S}{W}"},
		"x":       {"{X}{R}", "{X}{G}", "{X}{U}{U}", "{X}{X}{W}", "{X}{B/G}", "{X}{S}"},
		"phyx":    {"{G/P}", "{1}{U/P}", "{B/P}{B/P}", "{R/P}{1}{R}"},
		"c":       {"{C}", "{C}{C}", "{1}{C}", "{C}{G}"},
	}
	helds := []string{"{W}", "{U}", "{B}", "{R}", "{G}", "{1}{G}", "{U}{U}", "{W}{B}", "{R}{G}", "{C}", "{S}", "{2}", "{1}{U}", "{W/U}", "{B/G}", "{2/R}", "{G/P}"}
	seed := uint64(126)
	if s := os.Getenv("TAP126_SEED"); s != "" {
		fmt.Sscan(s, &seed)
	}
	r := rand.New(rand.NewPCG(seed, 126))
	n := 3000
	tried, stranded := 0, 0
	for i := range n {
		var cs []string
		if kind == "" {
			for _, v := range costs {
				cs = append(cs, v...)
			}
			slices.Sort(cs)
		} else {
			cs = costs[kind]
		}
		nb := 3 + r.IntN(5)
		board := make([]string, nb)
		for j := range board {
			board[j] = sources[r.IntN(len(sources))]
		}
		cost := cs[r.IntN(len(cs))]
		x := 0
		if strings.Contains(cost, "{X}") {
			x = 1 + r.IntN(3)
		}
		held := helds[r.IntN(len(helds))]
		xs := strings.Count(cost, "{X}") * x
		combined := strings.ReplaceAll(cost, "{X}", "") + held
		if xs > 0 {
			combined = fmt.Sprintf("{%d}", xs) + combined
		}
		// Oracle: one spell of the combined cost.
		g, p := tap126Board(t, board)
		cid := pushTypedCardToHandWithCost(p, "Both", "Instant", combined)
		if tap126Cast(g, p, cid, 0) != nil {
			continue
		}
		tried++
		g, p = tap126Board(t, board)
		hid := pushHandSpell(p, "Held", "Instant", held)
		aid := pushTypedCardToHandWithCost(p, "Spell", "Instant", cost)
		if err := tap126Cast(g, p, aid, x); err != nil {
			t.Logf("[%d] REFUSED %v paying %s (X=%d) holding %s: %v", i, board, cost, x, held, err)
			stranded++
			continue
		}
		if err := tap126Cast(g, p, hid, 0); err != nil {
			stranded++
			var tapped []string
			for _, c := range g.Battlefield.Cards {
				if c.Controller == p.ID && c.Tapped {
					tapped = append(tapped, c.Name)
				}
			}
			t.Logf("[%d] STRANDED %v paying %s (X=%d) holding %s: tapped %v pool %v life %d: %v", i, board, cost, x, held, tapped, p.ManaPool, p.Life, err)
		}
	}
	t.Logf("kind=%q tried=%d stranded=%d", kind, tried, stranded)
}
