package legal_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// restricted_activation_autopay_test.go — #7847, ADR 0040 amendment
// 2026-12-24: auto-pay plans restricted mana for an activated ability its
// restriction admits. Each board is read through EnumerateFor and each
// offered move is dispatched, as a player's click is, with the printed
// cards' catalog rows. The engine half is game/autotap_restricted_test.go.

// ra7847Card is a card of these boards by name.
func ra7847Card(t *testing.T, name string) game.Card {
	t.Helper()
	switch name {
	case "Island", "Forest", "Mountain", "Plains", "Swamp":
		return basic(name, name)
	case "Powerstone":
		return effects.PowerstoneToken()
	}
	c, ok := map[string]game.Card{
		"Walking Ballista":     {TypeLine: "Artifact Creature — Construct", ManaCost: "{X}{X}", OracleID: "4b515bb0-f275-4400-8032-3173b799ab40", Counters: map[string]int{"+1/+1": 1}},
		"Hedron Archive":       {TypeLine: "Artifact", ManaCost: "{4}", OracleID: "32263baa-d3f0-463f-92b3-4e9938476add"},
		"Bonesplitter":         {TypeLine: "Artifact — Equipment", ManaCost: "{1}", OracleID: "452e3f5f-ce17-4682-966b-5cc100210aee"},
		"Mind Stone":           {TypeLine: "Artifact", ManaCost: "{2}", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2"},
		"Spawnsire of Ulamog":  {TypeLine: "Creature — Eldrazi", ManaCost: "{10}", OracleID: "b90d2f4d-b4ea-40af-aea0-1ab4234ab80f", Power: 7, Toughness: 11},
		"Grizzly Bears":        {TypeLine: "Creature — Bear", ManaCost: "{1}{G}", OracleID: "14c8f55d-d177-4c25-a931-ebeb9e6062a0", Power: 2, Toughness: 2},
		"Eldrazi Temple":       {TypeLine: "Land", OracleID: "7fab8d65-af51-47d3-8f10-2676bf6e8ba3"},
		"Power Depot":          {TypeLine: "Artifact Land", OracleID: "64687880-03f9-4f38-985b-1027c797e33f"},
		"Pit Automaton":        {TypeLine: "Artifact Creature — Construct", ManaCost: "{2}", OracleID: "49bfecc3-6258-454e-a8fd-fc49098a0898", Toughness: 4},
		"Ancient Ziggurat":     {TypeLine: "Land", OracleID: "0baabe39-72ae-47bd-a095-cbf7eb8a6361"},
		"Herd Heirloom":        {TypeLine: "Artifact", ManaCost: "{1}{G}", OracleID: "78b6dd40-c182-4037-a4d3-9fd012b2c584"},
		"Jegantha":             {TypeLine: "Legendary Creature — Elemental Elk", ManaCost: "{4}{R/G}", OracleID: "f0587c55-06c1-4930-a62e-668f37464ce9", Power: 5, Toughness: 5},
		"Azorius Signet":       {TypeLine: "Artifact", ManaCost: "{2}", OracleID: "e018773f-95b3-49a3-9674-6f04ddef2092"},
		"Karn, Scion of Urza":  {TypeLine: "Legendary Planeswalker — Karn", ManaCost: "{4}", OracleID: "060209fa-4b7d-4e08-bf8b-8759bba5641b", Counters: map[string]int{"loyalty": 5}},
		"Lonely Sandbar":       {TypeLine: "Land", OracleID: "765863c8-1be0-4bb1-9e9c-db7701cffde3"},
		"Boseiju, Who Endures": {TypeLine: "Legendary Land", OracleID: "bf1341dd-41a3-49f6-87ec-63170dde4324"},
		"Glint Hawk Idol":      {TypeLine: "Artifact", ManaCost: "{2}", OracleID: "575f032a-6ae8-4f4f-ab0b-983e7c76ad7f"},
		"Opt":                  {TypeLine: "Instant", ManaCost: "{U}", OracleID: "713332c1-5bd8-400f-bfff-c1ca0697a043"},
	}[name]
	if !ok {
		t.Fatalf("no card %q", name)
	}
	c.Name = name
	return c
}

// ra7847Board is a main phase with `field` out for the active seat and
// `hand` in hand. The IDs are field's, then hand's.
func ra7847Board(t *testing.T, field, hand []string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := newTable(t)
	p := g.Seats[g.Turn.ActiveSeat]
	clearHand(p)
	advanceTo(t, g, game.StepPrecombatMain)
	var ids []uuid.UUID
	for _, n := range field {
		ids = append(ids, battlefieldCard(g, p, ra7847Card(t, n)))
	}
	for _, n := range hand {
		ids = append(ids, handCard(p, ra7847Card(t, n)))
	}
	return g, p, ids
}

// ra7847Moves is the seat's activations of `src` whose label holds `row`.
func ra7847Moves(g *game.Game, seat, src uuid.UUID, row string) []legal.Move {
	var out []legal.Move
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Source == src && (m.Kind == legal.KindActivate || m.Kind == legal.KindMana) && strings.Contains(m.Label, row) {
			out = append(out, m)
		}
	}
	return out
}

func ra7847Dispatch(g *game.Game, m legal.Move) (*game.Game, error) {
	clone := g.Clone()
	return clone, actions.Dispatch(clone, actions.Action{
		Type: actions.Type(m.Type), Player: m.Player, Caller: m.Player, Params: m.Params,
	})
}

// ra7847Tapped is the names of `before`'s untapped permanents that are
// tapped in `after`, less `src`, sorted.
func ra7847Tapped(before, after *game.Game, src uuid.UUID) []string {
	was := map[uuid.UUID]bool{}
	for _, c := range before.Battlefield.Cards {
		was[c.InstanceID] = c.Tapped
	}
	var out []string
	for _, c := range after.Battlefield.Cards {
		if tapped, there := was[c.InstanceID]; there && !tapped && c.Tapped && c.InstanceID != src {
			out = append(out, c.Name)
		}
	}
	slices.Sort(out)
	return out
}

// The issue's boards: the first permanent's ability is offered, and
// auto-pay taps what a player paying by hand would.
func TestAutoPayPlansRestrictedManaForAnActivationItAdmits(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field []string
		hand  []string
		row   string
		taps  []string
	}{
		{"Ballista, two Powerstones", []string{"Walking Ballista", "Powerstone", "Powerstone", "Island", "Island"}, nil, "{4}",
			[]string{"Island", "Island", "Powerstone", "Powerstone"}},
		{"Hedron Archive, two Powerstones", []string{"Hedron Archive", "Powerstone", "Powerstone", "Island"}, nil, "{2}",
			[]string{"Powerstone", "Powerstone"}},
		{"equip, Opt held", []string{"Bonesplitter", "Grizzly Bears", "Powerstone", "Island"}, []string{"Opt"}, "quip",
			[]string{"Powerstone"}},
		{"Mind Stone, Opt held", []string{"Mind Stone", "Powerstone", "Island"}, []string{"Opt"}, "{1}",
			[]string{"Powerstone"}},
		{"Spawnsire, Temple and two Islands", []string{"Spawnsire of Ulamog", "Eldrazi Temple", "Island", "Island"}, nil, "{4}",
			[]string{"Eldrazi Temple", "Island", "Island"}},
		{"Spawnsire, Temple and three Islands", []string{"Spawnsire of Ulamog", "Eldrazi Temple", "Island", "Island", "Island"}, nil, "{4}",
			[]string{"Eldrazi Temple", "Island", "Island"}},
		// The issue's board has no Powerstone, and its Depot and two Islands
		// make three mana for a {4}: see the next test. A coloured cost is
		// what the Depot's restricted row alone pays.
		{"Glint Hawk Idol, Power Depot", []string{"Glint Hawk Idol", "Power Depot", "Island"}, nil, "{W}",
			[]string{"Power Depot"}},
		{"Ballista, Power Depot and a Powerstone", []string{"Walking Ballista", "Power Depot", "Powerstone", "Island", "Island"}, nil, "{4}",
			[]string{"Island", "Island", "Power Depot", "Powerstone"}},
		{"Ballista, Pit Automaton", []string{"Walking Ballista", "Pit Automaton", "Island", "Island"}, nil, "{4}",
			[]string{"Island", "Island", "Pit Automaton"}},
	} {
		for _, reversed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reversed %v", tc.name, reversed), func(t *testing.T) {
				field := slices.Clone(tc.field)
				at := 0
				if reversed {
					slices.Reverse(field)
					at = len(field) - 1
				}
				g, p, ids := ra7847Board(t, field, tc.hand)
				moves := ra7847Moves(g, p.ID, ids[at], tc.row)
				if len(moves) == 0 {
					t.Fatalf("%s's %s is not offered: %v", tc.field[0], tc.row, labels(legal.EnumerateFor(g, p.ID)))
				}
				for _, m := range moves {
					after, err := ra7847Dispatch(g, m)
					if err != nil {
						t.Fatalf("offered move %q rejected: %v", m.Label, err)
					}
					if got := ra7847Tapped(g, after, ids[at]); !slices.Equal(got, tc.taps) {
						t.Errorf("%q tapped %v, want %v", m.Label, got, tc.taps)
					}
					if n := after.PlayerByIDForEffect(p.ID).ManaPool.Total(); n != 0 {
						t.Errorf("%q left %d mana floating", m.Label, n)
					}
				}
			})
		}
	}
}

// The other activations restricted mana pays for: a Signet's own {1} (a
// mana ability is an activated ability, CR 605.1a), and cycling and
// channel from the hand.
func TestAutoPayPlansRestrictedManaForManaAbilitiesAndHandAbilities(t *testing.T) {
	for _, tc := range []struct {
		name        string
		field, hand []string
		src         int
		row         string
		taps        []string
	}{
		{"a Signet's {1}", []string{"Azorius Signet", "Powerstone", "Island"}, []string{"Opt"}, 0, "", []string{"Powerstone"}},
		{"channel", []string{"Azorius Signet", "Powerstone", "Forest"}, []string{"Boseiju, Who Endures"}, 3, "", []string{"Forest", "Powerstone"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p, ids := ra7847Board(t, tc.field, tc.hand)
			if tc.src >= len(tc.field) {
				battlefieldCard(g, g.Seats[(g.Turn.ActiveSeat+1)%4], ra7847Card(t, "Mind Stone")) // channel's target
			}
			moves := ra7847Moves(g, p.ID, ids[tc.src], tc.row)
			if len(moves) == 0 {
				t.Fatalf("not offered: %v", labels(legal.EnumerateFor(g, p.ID)))
			}
			for _, m := range moves {
				after, err := ra7847Dispatch(g, m)
				if err != nil {
					t.Fatalf("offered move %q rejected: %v", m.Label, err)
				}
				if got := ra7847Tapped(g, after, ids[tc.src]); !slices.Equal(got, tc.taps) {
					t.Errorf("%q tapped %v, want %v", m.Label, got, tc.taps)
				}
			}
		})
	}
}

// The guards: a restriction that refuses the activation, and mana that
// can't pay generic costs, are planned for nothing. The Ballista is a
// creature, so Ziggurat and the Heirloom refuse it for being an ability
// and for nothing else.
func TestAutoPayNeverPlansRestrictedManaForAnActivationItRefuses(t *testing.T) {
	for _, source := range []string{"Ancient Ziggurat", "Herd Heirloom", "Jegantha", "Eldrazi Temple"} {
		t.Run(source, func(t *testing.T) {
			// Eldrazi Temple's {C} is an ordinary source, so its board is
			// one land shorter: only the refused {C}{C} would pay.
			field := []string{"Walking Ballista", source, "Island", "Island", "Island"}
			if source == "Eldrazi Temple" {
				field = field[:4]
			}
			g, p, ids := ra7847Board(t, field, nil)
			if moves := ra7847Moves(g, p.ID, ids[0], "{4}"); len(moves) != 0 {
				t.Errorf("offered %v", labels(moves))
			}
			battlefieldCard(g, p, ra7847Card(t, "Island"))
			if source == "Eldrazi Temple" {
				battlefieldCard(g, p, ra7847Card(t, "Island"))
			}
			moves := ra7847Moves(g, p.ID, ids[0], "{4}")
			if len(moves) == 0 {
				t.Fatal("four Islands do not pay {4}")
			}
			after, err := ra7847Dispatch(g, moves[0])
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"Island", "Island", "Island", "Island"}
			if source == "Eldrazi Temple" {
				want[0] = source // for its unrestricted {C}
			}
			if got := ra7847Tapped(g, after, ids[0]); !slices.Equal(got, want) {
				t.Errorf("tapped %v, want %v", got, want)
			}
		})
	}
	t.Run("three mana do not pay {4}", func(t *testing.T) {
		g, p, ids := ra7847Board(t, []string{"Walking Ballista", "Power Depot", "Island", "Island"}, nil)
		if moves := ra7847Moves(g, p.ID, ids[0], "{4}"); len(moves) != 0 {
			t.Errorf("offered %v", labels(moves))
		}
	})
	t.Run("Cavern of Souls", func(t *testing.T) {
		g, p, ids := ra7847Board(t, nil, []string{"Lonely Sandbar"})
		namedCavern(t, g, p, "Construct")
		if moves := ra7847Moves(g, p.ID, ids[0], ""); len(moves) != 0 {
			t.Errorf("cycling {U} is offered off a Cavern: %v", labels(moves))
		}
	})
	t.Run("a loyalty ability costs no mana", func(t *testing.T) {
		g, p, ids := ra7847Board(t, []string{"Karn, Scion of Urza", "Powerstone"}, nil)
		moves := ra7847Moves(g, p.ID, ids[0], "")
		if len(moves) == 0 {
			t.Fatal("Karn's loyalty abilities are not offered")
		}
		for _, m := range moves {
			after, err := ra7847Dispatch(g, m)
			if err != nil {
				t.Fatalf("%q: %v", m.Label, err)
			}
			if got := ra7847Tapped(g, after, ids[0]); len(got) != 0 {
				t.Errorf("%q tapped %v", m.Label, got)
			}
		}
	})
}

// The randomized parity sweep of #7847 with activations: on every board,
// every offered activation, mana ability and cast goes through, and no
// activation taps a source whose mana refuses it.
func TestRestrictedAutoPayParitySweep(t *testing.T) {
	sinks := []string{"Walking Ballista", "Hedron Archive", "Bonesplitter", "Mind Stone", "Spawnsire of Ulamog", "Azorius Signet", "Karn, Scion of Urza", "Grizzly Bears", "Glint Hawk Idol"}
	sources := []string{"Powerstone", "Powerstone", "Eldrazi Temple", "Power Depot", "Pit Automaton", "Ancient Ziggurat", "Herd Heirloom", "Jegantha", "Cavern", "Island", "Forest"}
	inHand := []string{"Opt", "Mind Stone", "Grizzly Bears", "Lonely Sandbar", "Boseiju, Who Endures", "Walking Ballista", "Bonesplitter"}
	refuses := map[string]bool{"Ancient Ziggurat": true, "Herd Heirloom": true, "Jegantha": true}
	boards := 400
	if testing.Short() {
		boards = 60
	}
	r := rand.New(rand.NewPCG(7847, 1))
	offered, activated, restricted := 0, 0, 0
	for b := range boards {
		var field, hand []string
		for range 1 + r.IntN(3) {
			field = append(field, sinks[r.IntN(len(sinks))])
		}
		caverns := 0
		for range 2 + r.IntN(5) {
			if s := sources[r.IntN(len(sources))]; s == "Cavern" {
				caverns++
			} else {
				field = append(field, s)
			}
		}
		for range r.IntN(3) {
			hand = append(hand, inHand[r.IntN(len(inHand))])
		}
		g, p, _ := ra7847Board(t, field, hand)
		for range caverns {
			namedCavern(t, g, p, []string{"Construct", "Bear"}[r.IntN(2)])
		}
		for _, m := range legal.EnumerateFor(g, p.ID) {
			if m.Kind != legal.KindActivate && m.Kind != legal.KindMana && m.Kind != legal.KindCast {
				continue
			}
			offered++
			after, err := ra7847Dispatch(g, m)
			if err != nil {
				t.Errorf("board %d %v (hand %v): offered %q rejected: %v", b, field, hand, m.Label, err)
				continue
			}
			if m.Kind == legal.KindCast {
				continue
			}
			activated++
			for _, n := range ra7847Tapped(g, after, m.Source) {
				if refuses[n] {
					t.Errorf("board %d %v: %q tapped %s", b, field, m.Label, n)
				}
				if n == "Powerstone" || n == "Pit Automaton" {
					restricted++
				}
			}
		}
	}
	t.Logf("%d boards, %d offered moves dispatched, %d activations, %d restricted sources tapped for one", boards, offered, activated, restricted)
	if activated < boards || restricted < boards/4 {
		t.Errorf("the sweep is hollow: %d activations, %d restricted taps over %d boards", activated, restricted, boards)
	}
}
