package lobby

import (
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_tap_preview_matches_cast_test.go — #9765 (tap95). The board's
// tap ring (a hover or a drag over a hand card) and the "Auto-tap &
// cast" sheet both show the preview's plan, and the click that follows
// casts with auto_tap. So the plan has to name exactly the sources the
// cast spends: every one it taps, sacrifices or exiles, and no other.
// These boards are colour-hungry on purpose: duals, a painland, City of
// Brass, fetch lands (which pay nothing), Signets, Talismans and a
// second spell in hand whose colours the planner tries to keep.

type tap95Src struct {
	name, typ, oracle string
}

var tap95Sources = []tap95Src{
	{"Island", "Basic Land — Island", ""},
	{"Mountain", "Basic Land — Mountain", ""},
	{"Swamp", "Basic Land — Swamp", ""},
	{"Forest", "Basic Land — Forest", ""},
	{"Volcanic Island", "Land — Island Mountain", "c718911c-c955-4eb9-9e16-be4bd49a4e4e"},
	{"Steam Vents", "Land — Island Mountain", "17039058-822d-409f-938c-b727a366ba63"},
	{"Underground Sea", "Land — Island Swamp", "4b22be3a-8ce1-47d1-b82e-6c3ccfb0548b"},
	{"Tropical Island", "Land — Forest Island", "74b7fe23-5d3a-4092-8d78-7c0eba8f6f73"},
	{"Shivan Reef", "Land", "0fe16212-66c3-4e45-a641-7391e9b2e304"},
	{"City of Brass", "Land", "f25351e3-539b-4bbc-b92d-6480acf4d722"},
	{"Mana Confluence", "Land", "d0ee5bdc-2b69-4b73-9a20-ffcc18783b29"},
	{"Reflecting Pool", "Land", "67f43ac6-2a58-4b53-b5d7-0330e2a252e2"},
	{"Sulfur Falls", "Land", "6a6c5e17-6465-4a1f-9d63-8a3ce2edc522"},
	{"Evolving Wilds", "Land", "a75445d3-1303-4bb5-89ad-26ea93fecd48"},
	{"Polluted Delta", "Land", "ef86989d-ce80-4e55-aece-7d11710eeffa"},
	{"Prismatic Vista", "Land", "032b8a0d-491a-4a12-ab9f-689010054d5b"},
	{"Sol Ring", "Artifact", "6ad8011d-3471-4369-9d68-b264cc027487"},
	{"Mind Stone", "Artifact", "c97361b5-af16-4a7b-af85-a429dbaf4ad2"},
	{"Izzet Signet", "Artifact", "2fda4fe7-8b0c-489c-a000-6d358e614e34"},
	{"Dimir Signet", "Artifact", "7d881c57-0bd9-4c57-aa4a-b10808b86143"},
	{"Talisman of Dominance", "Artifact", "4c0a0448-b9d6-43a0-8549-64066dac63f0"},
	{"Talisman of Creativity", "Artifact", "14d2979d-5728-42d7-a027-0eb1f754655d"},
	{"Gilded Lotus", "Artifact", "9a02a9a7-39d9-4763-85d3-747a0540b60b"},
	{"Chromatic Lantern", "Artifact", "539f5396-d99a-417d-a84c-dff7930b5900"},
	{"Birds of Paradise", "Creature — Bird", "d3a0b660-358c-41bd-9cd2-41fbf3491b1a"},
	{"Llanowar Elves", "Creature — Elf Druid", "68954295-54e3-4303-a6bc-fc4547a4e3a3"},
}

type tap95Spell struct{ name, cost, oracle string }

var tap95Spells = []tap95Spell{
	{"Blue Pair", "{U}{U}", ""},
	{"Red One", "{R}", ""},
	{"Izzet Three", "{1}{U}{R}", ""},
	{"Opt", "{U}", "713332c1-5bd8-400f-bfff-c1ca0697a043"},
	{"Blue Two", "{2}{U}", ""},
	{"Black Hungry", "{1}{B}{B}", ""},
	{"Grixis Thing", "{U}{B}{R}", ""},
	{"Green Thing", "{2}{G}{G}", ""},
	{"Big Generic", "{5}", ""},
	{"Temur Thing", "{1}{G}{U}{R}", ""},
}

// spentByCast casts `spell` for Alice with strict, auto-tapped payment
// and returns the names of the battlefield sources it spent: newly
// tapped, or gone (a sacrifice). Destructive: the last step of a test.
func (f *previewFixture) spentByCast(spell uuid.UUID, bf []uuid.UUID, names map[string]string) ([]string, error) {
	f.t.Helper()
	g := f.game()
	before := map[uuid.UUID]bool{}
	for _, id := range bf {
		c, _ := g.LookupCardForEffect(id)
		before[id] = c.Tapped
	}
	if err := g.CastSpell(f.alice, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		return nil, err
	}
	var spent []string
	for _, id := range bf {
		c, ok := g.LookupCardForEffect(id)
		if !ok || !g.Battlefield.Contains(id) || (c.Tapped && !before[id]) {
			spent = append(spent, names[id.String()])
		}
	}
	sort.Strings(spent)
	return spent, nil
}

func plannedNames(plan []string, names map[string]string) []string {
	var out []string
	for _, id := range plan {
		out = append(out, names[id])
	}
	sort.Strings(out)
	return out
}

// tap95Board puts `sources` on Alice's battlefield and `spells` in her
// hand, and returns the battlefield ids, the hand ids and a name map.
func (f *previewFixture) tap95Board(sources []tap95Src, spells []tap95Spell) ([]uuid.UUID, []uuid.UUID, map[string]string) {
	f.t.Helper()
	names := map[string]string{}
	var bf, hand []uuid.UUID
	for _, s := range sources {
		id := f.spawn(f.alice, game.ZoneBattlefield, game.Card{Name: s.name, TypeLine: s.typ, OracleID: s.oracle}, 1)[0]
		names[id.String()] = s.name
		bf = append(bf, id)
	}
	for _, s := range spells {
		id := f.spawn(f.alice, game.ZoneHand, game.Card{Name: s.name, TypeLine: "Instant", ManaCost: s.cost, OracleID: s.oracle}, 1)[0]
		names[id.String()] = s.name
		hand = append(hand, id)
	}
	return bf, hand, names
}

func tap95Find(name string) tap95Src {
	for _, s := range tap95Sources {
		if s.name == name {
			return s
		}
	}
	panic("no source " + name)
}

func tap95Spelled(name string) tap95Spell {
	for _, s := range tap95Spells {
		if s.name == name {
			return s
		}
	}
	panic("no spell " + name)
}

// Fixed colour-hungry boards: the preview's plan is the cast's spend.
func TestAutoTapPreviewPlanIsWhatTheCastSpends(t *testing.T) {
	cases := []struct {
		name    string
		sources []string
		hand    []string // the first is cast
	}{
		{"Izzet three beside a blue pair: dual, basics, Signet",
			[]string{"Volcanic Island", "Island", "Mountain", "Izzet Signet"},
			[]string{"Izzet Three", "Blue Pair"}},
		{"{1}{B}{B} off a dual, a fetch land, Sol Ring and a Signet",
			[]string{"Underground Sea", "Swamp", "Polluted Delta", "Sol Ring", "Dimir Signet"},
			[]string{"Black Hungry", "Opt"}},
		{"Temur four off a check land, a dual, a Talisman and City of Brass",
			[]string{"Sulfur Falls", "Tropical Island", "Talisman of Creativity", "City of Brass", "Evolving Wilds"},
			[]string{"Temur Thing", "Red One"}},
		{"Grixis three off a painland, two duals and a Lantern",
			[]string{"Shivan Reef", "Steam Vents", "Underground Sea", "Chromatic Lantern", "Prismatic Vista"},
			[]string{"Grixis Thing", "Blue Pair"}},
		{"a generic five off Gilded Lotus, Mind Stone and lands, a blue card held",
			[]string{"Gilded Lotus", "Mind Stone", "Island", "Reflecting Pool", "Mountain"},
			[]string{"Big Generic", "Blue Two"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newPreviewFixture(t)
			f.mainPhaseForAlice()
			var srcs []tap95Src
			for _, n := range tc.sources {
				srcs = append(srcs, tap95Find(n))
			}
			var spells []tap95Spell
			for _, n := range tc.hand {
				spells = append(spells, tap95Spelled(n))
			}
			bf, hand, names := f.tap95Board(srcs, spells)
			pb := f.previewWith(hand[0], "")
			if !pb.OK {
				t.Fatalf("preview says the board cannot pay: %+v", pb)
			}
			planned := plannedNames(pb.Plan, names)
			spent, err := f.spentByCast(hand[0], bf, names)
			if err != nil {
				t.Fatalf("preview planned %v, but the cast was refused: %v", planned, err)
			}
			if strings.Join(planned, ",") != strings.Join(spent, ",") {
				t.Errorf("preview planned %v, the cast spent %v", planned, spent)
			}
		})
	}
}

// TestAutoTapPreviewMatchesCastProbe is the randomized form, off unless
// CMDCTRL_TAP95_PROBE is set to a trial count (CMDCTRL_TAP95_SEED is the
// first seed). tap95 ran 250 trials from seed 1000: 190 casts, 0
// mismatches.
func TestAutoTapPreviewMatchesCastProbe(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("CMDCTRL_TAP95_PROBE"))
	if n == 0 {
		t.Skip("probe")
	}
	seed, _ := strconv.Atoi(os.Getenv("CMDCTRL_TAP95_SEED"))
	mism, casts := 0, 0
	for trial := 0; trial < n; trial++ {
		rng := rand.New(rand.NewSource(int64(seed + trial)))
		f := newPreviewFixture(t)
		f.mainPhaseForAlice()
		var srcs []tap95Src
		for i, ns := 0, 3+rng.Intn(6); i < ns; i++ {
			srcs = append(srcs, tap95Sources[rng.Intn(len(tap95Sources))])
		}
		var spells []tap95Spell
		for i, nh := 0, 1+rng.Intn(4); i < nh; i++ {
			spells = append(spells, tap95Spells[rng.Intn(len(tap95Spells))])
		}
		bf, hand, names := f.tap95Board(srcs, spells)
		k := rng.Intn(len(hand))
		pb := f.previewWith(hand[k], "")
		if !pb.OK {
			continue
		}
		planned := plannedNames(pb.Plan, names)
		spent, err := f.spentByCast(hand[k], bf, names)
		if err != nil {
			mism++
			t.Logf("seed %d: preview planned %v, cast refused: %v (board %v, hand %v)", seed+trial, planned, err, boardNames(bf, names), boardNames(hand, names))
			continue
		}
		casts++
		if strings.Join(planned, ",") != strings.Join(spent, ",") {
			mism++
			t.Logf("seed %d MISMATCH: board %v hand %v cast %s: preview %v, cast spent %v", seed+trial, boardNames(bf, names), boardNames(hand, names), names[hand[k].String()], planned, spent)
		}
	}
	t.Logf("trials=%d casts=%d mismatches=%d", n, casts, mism)
	if mism > 0 {
		t.Errorf("%d of %d casts spent something other than the preview's plan", mism, casts)
	}
}

func boardNames(ids []uuid.UUID, names map[string]string) []string {
	var out []string
	for _, id := range ids {
		out = append(out, names[id.String()])
	}
	return out
}
