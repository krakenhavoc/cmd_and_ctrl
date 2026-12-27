package testsm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mana_tap_toll_test.go — tap55 (#8386, #8387): a tap for mana that
// another permanent or a face-up plane charges for. Manabarbs and Tember
// City deal 1 damage to whoever taps a land for mana, Price of Glory
// destroys a land tapped off its controller's turn, and an opponent's
// Vorinclex keeps it tapped. The auto-tapper planned each such land as
// free and tapped it ahead of a Mind Stone that pays the same for nothing.

const (
	tollMindStone     = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
	tollManabarbs     = "0f1afedd-c60f-454f-b84a-c8117aec0128"
	tollOverabundance = "b1ee0503-be92-4a06-89cd-5dfa937930d3"
	tollPriceOfGlory  = "35064a72-c052-496f-8f1a-6dbc5e617d3f"
	tollStormCauldron = "5a51b168-02d1-4eb4-8ccc-614ab6f6cffa"
	tollVorinclex     = "dbf0ad03-ab31-49d2-89b1-05b45948a61f"
)

var tollOrchard = effectstest.PlaneFixture{Oracle: "2c8f3a32-6dc7-42e4-9a14-2ff376e157d0", Name: "Forbidden Peach Orchard", TypeLine: "Plane — Atlanta"}

var tollTember = effectstest.PlaneFixture{Oracle: "bbb1d13c-a3ce-4151-883a-cce9bbd584d0", Name: "Tember City", TypeLine: "Plane — Kinshala"}

func tollCost(t *testing.T, s string) game.ParsedCost {
	t.Helper()
	c, err := game.ParseCost(s)
	if err != nil {
		t.Fatalf("ParseCost(%q): %v", s, err)
	}
	return c
}

// tollBoard is two Islands and a Mind Stone for `me`, who is not the
// active player when `offTurn`, with `name` controlled by `ctrl`.
type tollBoard struct {
	g                   *game.Game
	me                  *game.Player
	island, other, rock uuid.UUID
}

func newTollBoard(t *testing.T, offTurn, oppControls bool, name, typeLine, oracle string) tollBoard {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	active := g.Seats[g.Turn.ActiveSeat]
	me := active
	if offTurn {
		me = effectstest.OpponentOf(g)
	}
	ctrl := me
	if oppControls {
		ctrl = active
		if !offTurn {
			ctrl = effectstest.OpponentOf(g)
		}
	}
	effectstest.PushCatalogPermanent(g, ctrl.ID, name, typeLine, oracle, false)
	b := tollBoard{g: g, me: me}
	b.island = effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	b.other = effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	b.rock = effectstest.PushCatalogPermanent(g, me.ID, "Mind Stone", "Artifact", tollMindStone, false)
	return b
}

func (b tollBoard) plan(t *testing.T, cost string) []uuid.UUID {
	t.Helper()
	plan, ok := b.g.AutoTapForCost(b.me.ID, tollCost(t, cost), 0)
	if !ok {
		t.Fatalf("%s unpayable", cost)
	}
	return plan
}

func (b tollBoard) lands(plan []uuid.UUID) int {
	n := 0
	for _, id := range plan {
		if id == b.island || id == b.other {
			n++
		}
	}
	return n
}

// #8386: an opponent's Manabarbs makes a land tap cost 1 life; the Mind
// Stone pays a {1} for none.
func TestAutoTapPaysAroundAnOpponentsManabarbs(t *testing.T) {
	b := newTollBoard(t, true, true, "Manabarbs", "Enchantment", tollManabarbs)
	if plan := b.plan(t, "{1}"); !slices.Equal(plan, []uuid.UUID{b.rock}) {
		t.Errorf("{1} under Manabarbs: plan %v, want the Mind Stone alone", plan)
	}
	// Guard: the {U} only a land makes still taps one, and just one.
	plan := b.plan(t, "{1}{U}")
	if b.lands(plan) != 1 || !slices.Contains(plan, b.rock) {
		t.Errorf("{1}{U} under Manabarbs: plan %v, want one Island and the Mind Stone", plan)
	}
}

// #8386: Overabundance's damage rides its triggered mana ability
// (ManaTrigger.SourceDamagesTapper).
func TestAutoTapPaysAroundAnOpponentsOverabundance(t *testing.T) {
	b := newTollBoard(t, true, true, "Overabundance", "Enchantment", tollOverabundance)
	if plan := b.plan(t, "{1}"); !slices.Equal(plan, []uuid.UUID{b.rock}) {
		t.Errorf("{1} under Overabundance: plan %v, want the Mind Stone alone", plan)
	}
	// Guard: a doubled Island still pays {1}{U} alone, for 1 life.
	if plan := b.plan(t, "{1}{U}"); len(plan) != 1 || b.lands(plan) != 1 {
		t.Errorf("{1}{U} under Overabundance: plan %v, want one Island", plan)
	}
}

// #8386: a face-up Tember City damages its own planar controller too,
// and the planar die's {N} is paid through the same planner.
func TestAutoTapPaysAroundTemberCity(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, tollTember)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	island := effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Mind Stone", "Artifact", tollMindStone, false)
	plan, ok := g.AutoTapForCost(me.ID, tollCost(t, "{1}"), 0)
	if !ok || !slices.Equal(plan, []uuid.UUID{rock}) {
		t.Errorf("{1} under Tember City: ok=%v plan %v, want the Mind Stone alone", ok, plan)
	}
	if plan, ok := g.AutoTapForCost(me.ID, tollCost(t, "{U}"), 0); !ok || !slices.Equal(plan, []uuid.UUID{island}) {
		t.Errorf("{U} under Tember City: ok=%v plan %v, want the Island", ok, plan)
	}

	// The second roll of the turn costs {1}.
	roll := game.SpecialActionParams{Strict: true, AutoTap: true}
	if err := g.PerformSpecialAction(me.ID, uuid.Nil, game.SpecialActionPlanarDie, roll); err != nil {
		t.Fatalf("first roll: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	if err := g.PerformSpecialAction(me.ID, uuid.Nil, game.SpecialActionPlanarDie, roll); err != nil {
		t.Fatalf("second roll: %v", err)
	}
	var islandTapped, rockTapped bool
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			switch c.InstanceID {
			case island:
				islandTapped = c.Tapped
			case rock:
				rockTapped = c.Tapped
			}
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if islandTapped || !rockTapped || me.Life != life {
		t.Errorf("the die's {1}: Island tapped %v, Mind Stone tapped %v, life %d -> %d; want the Mind Stone and no damage",
			islandTapped, rockTapped, life, me.Life)
	}
}

// #8387: Price of Glory destroys a land tapped on another player's turn.
func TestAutoTapKeepsLandsFromPriceOfGloryOnAnOpponentsTurn(t *testing.T) {
	b := newTollBoard(t, true, true, "Price of Glory", "Enchantment", tollPriceOfGlory)
	if plan := b.plan(t, "{1}"); !slices.Equal(plan, []uuid.UUID{b.rock}) {
		t.Errorf("{1}: plan %v, want the Mind Stone alone", plan)
	}
	if plan := b.plan(t, "{1}{U}"); b.lands(plan) != 1 || !slices.Contains(plan, b.rock) {
		t.Errorf("{1}{U}: plan %v, want one Island and the Mind Stone, not both Islands", plan)
	}
}

// Guard: on your own turn Price of Glory takes nothing, so the plan is
// the one it was (an Island pays a {1} before the rock, #6690).
func TestAutoTapIgnoresPriceOfGloryOnYourOwnTurn(t *testing.T) {
	b := newTollBoard(t, false, true, "Price of Glory", "Enchantment", tollPriceOfGlory)
	if plan := b.plan(t, "{1}"); b.lands(plan) != 1 {
		t.Errorf("{1} on your own turn: plan %v, want an Island", plan)
	}
}

// #8387: Storm Cauldron returns a land tapped for mana to its owner's hand.
func TestAutoTapKeepsLandsFromStormCauldron(t *testing.T) {
	b := newTollBoard(t, false, true, "Storm Cauldron", "Artifact", tollStormCauldron)
	if plan := b.plan(t, "{1}"); !slices.Equal(plan, []uuid.UUID{b.rock}) {
		t.Errorf("{1}: plan %v, want the Mind Stone alone", plan)
	}
}

// #8387: an opponent's Vorinclex keeps the land tapped through your
// next untap step; your own doubles it.
func TestAutoTapKeepsLandsFromAnOpponentsVorinclex(t *testing.T) {
	const vt = "Legendary Creature — Phyrexian Praetor"
	b := newTollBoard(t, true, true, "Vorinclex, Voice of Hunger", vt, tollVorinclex)
	if plan := b.plan(t, "{1}"); !slices.Equal(plan, []uuid.UUID{b.rock}) {
		t.Errorf("{1} under an opponent's Vorinclex: plan %v, want the Mind Stone alone", plan)
	}
	// Guard: your own Vorinclex is a doubler, and one Island pays {1}{U}.
	own := newTollBoard(t, false, false, "Vorinclex, Voice of Hunger", vt, tollVorinclex)
	if plan := own.plan(t, "{1}{U}"); len(plan) != 1 || own.lands(plan) != 1 {
		t.Errorf("{1}{U} under your own Vorinclex: plan %v, want one Island", plan)
	}
}

// Every row whose trigger charges for a tap for mana declares it, so the
// planner sees the toll (#8386, #8387).
func TestTapTollRowsDeclareTheirToll(t *testing.T) {
	cases := []struct {
		name, oracle string
		want         game.TapToll
	}{
		{"Manabarbs", tollManabarbs, game.TapToll{Damage: 1}},
		{"Tember City", tollTember.Oracle, game.TapToll{Damage: 1}},
		{"Burning Earth", "21b8192e-46a2-4a6a-abd5-3a074efa30a9", game.TapToll{Damage: 1, Nonbasic: true}},
		{"Scald", "1de0b522-f12a-4597-9d5f-9a246443487e", game.TapToll{Damage: 1, Subtype: "Island"}},
		{"Haunting Wind", "cbd2d38b-6402-44b7-ba27-d854268e31d0", game.TapToll{Damage: 1, Of: game.TapTollArtifact}},
		{"Price of Glory", tollPriceOfGlory, game.TapToll{Loss: true, OffTurnOnly: true}},
		{"Storm Cauldron", tollStormCauldron, game.TapToll{Loss: true}},
		{"Mana Web", "82909ff4-f6f7-44f1-bbd0-6e54afa5ee6d", game.TapToll{Loss: true, OpponentsOnly: true}},
		{"War's Toll", "ba4e4afb-24bb-47de-aba8-89d21b11d45c", game.TapToll{Loss: true, OpponentsOnly: true}},
		{"Treasure Nabber", "20a6d576-a5b2-43b4-8be9-75be001e567d", game.TapToll{Loss: true, Of: game.TapTollArtifact, OpponentsOnly: true}},
		{"Vorinclex, Voice of Hunger", tollVorinclex, game.TapToll{Loss: true, OpponentsOnly: true}},
		{"Forbidden Peach Orchard", tollOrchard.Oracle, game.TapToll{Gift: true, ControllerOnly: true, Nonbasic: true}},
	}
	for _, c := range cases {
		spec, ok := effects.Lookup(c.oracle)
		if !ok || spec.Name != c.name {
			t.Errorf("%s: not registered under %s", c.name, c.oracle)
			continue
		}
		var got []game.TapToll
		for _, tr := range spec.Triggered {
			if tr.TapToll != (game.TapToll{}) {
				got = append(got, tr.TapToll)
			}
		}
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: declared tolls %+v, want one %+v", c.name, got, c.want)
		}
	}
}

// tap70 (#8651): under a face-up Forbidden Peach Orchard, each opponent
// creates a Food whenever the planar controller taps a nonbasic land for
// mana. A basic or a rock beside it pays the same for nothing, in either
// board order; off the planar controller's turn the trigger is not theirs.
func TestAutoTapPaysAroundForbiddenPeachOrchard(t *testing.T) {
	const (
		seatOfTheSynod = "39451b4d-cd7a-40da-b457-cb51b609173f"
		tropicalIsland = "74b7fe23-5d3a-4092-8d78-7c0eba8f6f73"
	)
	type src struct{ name, typeLine, oracle string }
	seat := src{"Seat of the Synod", "Artifact Land", seatOfTheSynod}
	island := src{"Island", "Basic Land — Island", ""}
	trop := src{"Tropical Island", "Land — Forest Island", tropicalIsland}
	stone := src{"Mind Stone", "Artifact", tollMindStone}
	cases := []struct {
		name  string
		board []src
		cost  string
		want  string
	}{
		{"Seat first, {1}", []src{seat, island}, "{1}", "Island"},
		{"Seat first, {U}", []src{seat, island}, "{U}", "Island"},
		{"Island first, {1}", []src{island, seat}, "{1}", "Island"},
		{"Island first, {U}", []src{island, seat}, "{U}", "Island"},
		{"Tropical Island, {1}", []src{trop, stone}, "{1}", "Mind Stone"},
		{"Mind Stone first, {1}", []src{stone, trop}, "{1}", "Mind Stone"},
	}
	for _, tc := range cases {
		for _, offTurn := range []bool{false, true} {
			g, _ := effectstest.NewPlaneGame(t, tollOrchard)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			if offTurn {
				me = effectstest.OpponentOf(g)
			}
			ids := map[uuid.UUID]string{}
			for _, s := range tc.board {
				var id uuid.UUID
				if s.oracle == "" {
					id = effectstest.PushLandFor(g, me.ID, s.name, s.typeLine)
				} else {
					id = effectstest.PushCatalogPermanent(g, me.ID, s.name, s.typeLine, s.oracle, false)
				}
				ids[id] = s.name
			}
			g.BumpLayerVersionForTest()
			plan, ok := g.AutoTapForCost(me.ID, tollCost(t, tc.cost), 0)
			if !ok || len(plan) != 1 {
				t.Errorf("%s (off turn %v): ok=%v plan %v, want one source", tc.name, offTurn, ok, plan)
				continue
			}
			// Off the planar controller's turn no toll applies: either
			// source may pay, as without the plane.
			if !offTurn && ids[plan[0]] != tc.want {
				t.Errorf("%s: tapped %s, want %s", tc.name, ids[plan[0]], tc.want)
			}
		}
	}
	// Guard: a nonbasic land that alone pays is still tapped for it.
	g, _ := effectstest.NewPlaneGame(t, tollOrchard)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	tropID := effectstest.PushCatalogPermanent(g, me.ID, trop.name, trop.typeLine, trop.oracle, false)
	effectstest.PushLandFor(g, me.ID, island.name, island.typeLine)
	g.BumpLayerVersionForTest()
	if plan, ok := g.AutoTapForCost(me.ID, tollCost(t, "{G}"), 0); !ok || !slices.Equal(plan, []uuid.UUID{tropID}) {
		t.Errorf("{G} under Forbidden Peach Orchard: ok=%v plan %v, want Tropical Island", ok, plan)
	}
}
