package game

import (
	"math/rand/v2"
	"testing"
)

// autotap_tap126_test.go — the tap126 audit (round 11). Boards are
// tap126Board's (autotap_tap126_probe_test.go).

// #10282: the held-card recolour matched mana to pips by colour alone, so
// Snowfield Sinkhole's {W}, booked for an {S}, looked free to pay the
// {W}, and Scrubland's {W} was remade as {B} for a held card. The clone
// check then refused a cast the board pays.
func TestSnowCastPaysBesideAHeldCard(t *testing.T) {
	boards := [][]string{
		{"Snowfield Sinkhole", "Scrubland", "Ice Tunnel", "Snow-Covered Forest"},
		{"Command Tower", "Talisman of Dominance", "Snowfield Sinkhole", "Snow-Covered Wastes"},
		{"Rimewood Falls", "Snowfield Sinkhole", "Simic Growth Chamber", "Island", "Scrubland", "Swamp"},
	}
	for _, board := range boards {
		for _, held := range []string{"", "{B}", "{G}", "{B/G}", "{W}{B}"} {
			g, p := tap126Board(t, board)
			if held != "" {
				pushHandSpell(p, "Held", "Instant", held)
			}
			if err := castAutoTapped(g, p, "{S}{S}{W}"); err != nil {
				t.Errorf("%v holding %q: {S}{S}{W} refused: %v", board, held, err)
			}
		}
	}
	for _, c := range []struct {
		board      []string
		cost, held string
	}{
		{[]string{"Command Tower", "Flooded Grove", "Taiga", "Wastes", "Arctic Treeline"}, "{S}{G}", "{R}"},
		{[]string{"Taiga", "Volcanic Island", "Mountain", "Flooded Grove", "Rugged Prairie", "Arctic Treeline", "Mind Stone"}, "{S}{G}", "{2/R}"},
	} {
		g, p := tap126Board(t, c.board)
		pushHandSpell(p, "Held", "Instant", c.held)
		if err := castAutoTapped(g, p, c.cost); err != nil {
			t.Errorf("%v holding %s: %s refused: %v", c.board, c.held, c.cost, err)
		}
	}
}

// The recolour still runs on a snow cost where it is safe: Rugged
// Prairie's second mana, which pays no pip of {S}{S}{W}, is made {W} for a
// held {W}.
func TestSnowCastStillKeepsAFilterLandsSpareColour(t *testing.T) {
	g, p := tap126Board(t, []string{"Ice Tunnel", "Rugged Prairie", "Snow-Covered Mountain", "Talisman of Impulse"})
	held := pushHandSpell(p, "Held", "Instant", "{W}")
	if err := castAutoTapped(g, p, "{S}{S}{W}"); err != nil {
		t.Fatalf("{S}{S}{W}: %v", err)
	}
	if err := tap126Cast(g, p, held, 0); err != nil {
		t.Errorf("the held {W} is stranded: %v (pool %v)", err, p.ManaPool)
	}
}

func TestPlanColourNeededReadsSourceKinds(t *testing.T) {
	cost, err := ParseCost("{S}{S}{W}")
	if err != nil {
		t.Fatal(err)
	}
	ledger := cost.unfolded().Required
	// The Snow-Covered Forest's {G} books nothing; the Sinkhole's {W} is
	// snow, Scrubland's isn't.
	plan := tapPlan{{}, {Slots: []plannedSlot{{Color: "W"}}}, {Slots: []plannedSlot{{Color: "W"}}}}
	kinds := func(i int) ManaSourceKinds {
		if i < 2 {
			return ManaSourceSnow
		}
		return 0
	}
	if !planColourNeededKinds(plan, ledger, planSlotRef{2, 0}, nil, kinds) {
		t.Error("Scrubland's {W} pays the {W} while the Sinkhole's pays an {S}: needed")
	}
	if planColourNeeded(plan, colourLedger(ledger), planSlotRef{2, 0}, nil) {
		t.Error("by colour alone either {W} pays the {W}: the old answer, not needed")
	}
	plan = append(plan, plannedTap{Slots: []plannedSlot{{Color: "W"}}})
	if planColourNeededKinds(plan, ledger, planSlotRef{3, 0}, nil, kinds) {
		t.Error("a second non-snow {W} pays nothing the first can't: not needed")
	}
}

// #10283: a held two-colour hybrid card keeps its colours.
func TestAHeldHybridCardKeepsItsColours(t *testing.T) {
	for _, c := range []struct {
		board      []string
		cost, held string
		x          int
	}{
		{[]string{"Mountain", "Rugged Prairie"}, "{W/U}", "{W/U}", 0},
		{[]string{"Mountain", "Rugged Prairie"}, "{W}", "{W/U}", 0},
		{[]string{"Mountain", "Simic Growth Chamber"}, "{1}{G}", "{W/U}", 0},
		{[]string{"Mountain", "Talisman of Impulse", "Simic Growth Chamber"}, "{X}{B/G}", "{W/U}", 1},
		{[]string{"Flooded Grove", "Arctic Treeline", "Forest"}, "{S}{G}", "{W/U}", 0},
	} {
		g, p := tap126Board(t, c.board)
		held := pushHandSpell(p, "Held", "Instant", c.held)
		id := pushTypedCardToHandWithCost(p, "Spell", "Instant", c.cost)
		if err := tap126Cast(g, p, id, c.x); err != nil {
			t.Fatalf("%v: %s: %v", c.board, c.cost, err)
		}
		if err := tap126Cast(g, p, held, 0); err != nil {
			t.Errorf("%v: after %s the held %s is stranded: %v (pool %v)", c.board, c.cost, c.held, err, p.ManaPool)
		}
	}
	// A single-colour held card is kept as before, and so is a twobrid's
	// colour.
	var keep = keepFromHeld([]heldCard{{now: true, cost: *mustParse(t, "{W/U}{2/R}{G}")}})
	if keep != [5]int{1, 1, 0, 1, 1} {
		t.Errorf("keep = %v, want W, U, R and G one each", keep)
	}
}

// Holding cards never decides whether a cast can be paid (ADR 0136): on
// random boards with snow sources and costs with {S}, hybrid and X, a cast
// that pays with an empty hand pays beside random held cards too.
func TestHeldCardsNeverRefuseAPayableSnowCast(t *testing.T) {
	sources := []string{
		"Snow-Covered Forest", "Snow-Covered Island", "Snow-Covered Plains", "Snow-Covered Swamp", "Snow-Covered Mountain",
		"Snow-Covered Wastes", "Arctic Treeline", "Glacial Floodplain", "Ice Tunnel", "Rimewood Falls", "Snowfield Sinkhole",
		"Coldsteel Heart", "Plains", "Swamp", "Mountain", "Scrubland", "Taiga", "Command Tower", "Flooded Grove",
		"Rugged Prairie", "Simic Growth Chamber", "Talisman of Impulse", "Sol Ring",
	}
	costs := []string{"{S}{S}{W}", "{S}{G}", "{1}{S}", "{S}{U}{1}", "{S}{S}", "{S}{W/B}", "{S}{X}", "{2}{S}{R}"}
	helds := []string{"{W}", "{B}", "{G}", "{R}", "{U}", "{B/G}", "{W/U}", "{2/R}", "{C}", "{S}", "{W}{B}"}
	r := rand.New(rand.NewPCG(126, 10282))
	tried := 0
	for range 500 {
		board := make([]string, 3+r.IntN(4))
		for i := range board {
			board[i] = sources[r.IntN(len(sources))]
		}
		cost := costs[r.IntN(len(costs))]
		x := r.IntN(2)
		g, p := tap126Board(t, board)
		if tap126Cast(g, p, pushTypedCardToHandWithCost(p, "Spell", "Instant", cost), x) != nil {
			continue
		}
		tried++
		g, p = tap126Board(t, board)
		var held []string
		for range 1 + r.IntN(2) {
			h := helds[r.IntN(len(helds))]
			held = append(held, h)
			pushHandSpell(p, "Held "+h, "Instant", h)
		}
		if err := tap126Cast(g, p, pushTypedCardToHandWithCost(p, "Spell", "Instant", cost), x); err != nil {
			t.Errorf("%v paying %s (X=%d): pays with an empty hand, refused holding %v: %v", board, cost, x, held, err)
		}
	}
	if tried < 100 {
		t.Fatalf("only %d payable boards: the probe is too thin", tried)
	}
}
