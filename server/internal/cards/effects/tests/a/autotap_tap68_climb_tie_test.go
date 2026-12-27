package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap68_climb_tie_test.go — tap68 (#8559). Jeskai, Birds of
// Paradise, a Plains, a donated Llanowar Elves and Ancient Tomb, paying
// {4}. The recruit booked the Elves, Birds and the Tomb, and the Keep
// retry's climb left out one of the two creatures in plan order, so it
// dropped the Elves and kept Birds: Birds' colours are the deck's, the
// Elves' {G} pays only a generic. Ordering only (#1212).
func TestTap68ClimbDropsBirdsBeforeTheDonatedElves(t *testing.T) {
	names := []string{"Birds of Paradise", "Plains", "Llanowar Elves", "Ancient Tomb"}
	g, me, ids := tap65Board(t, []string{"R", "U", "W"}, names...)
	tap65Cast(t, g, me, "{4}")
	tap65Want(t, g, names, ids, false, true, true, true)
}

// The same board in the other order: the Elves first on the battlefield.
func TestTap68ClimbDropsBirdsBeforeTheDonatedElvesEitherOrder(t *testing.T) {
	names := []string{"Llanowar Elves", "Plains", "Birds of Paradise", "Ancient Tomb"}
	g, me, ids := tap65Board(t, []string{"R", "U", "W"}, names...)
	tap65Cast(t, g, me, "{4}")
	tap65Want(t, g, names, ids, true, true, false, true)
}

// The issue's Castle Ardenvale boards, as a stolen Castle (#6204): its
// {W} pays a generic before a source of the deck's colours, and its
// {2}{W}{W} can't be paid either way (tap63-1, #8507).
func TestTap68StolenCastlePaysTheGeneric(t *testing.T) {
	cases := []struct {
		name     string
		identity []string
		board    []string
		cost     string
		tapped   []bool
	}{
		{"Temur, Castle and two Islands, {2}", []string{"G", "R", "U"}, []string{"Island", "Castle Ardenvale", "Island"}, "{2}", nil},
		{"Golgari, Swamp, Forest and Castle, {1}", []string{"B", "G"}, []string{"Swamp", "Forest", "Castle Ardenvale"}, "{1}", []bool{false, false, true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ids := tap68Board(t, tc.identity, tc.board...)
			tap65Cast(t, g, me, tc.cost)
			if tc.tapped != nil {
				tap65Want(t, g, tc.board, ids, tc.tapped...)
				return
			}
			assertTapped(t, g, ids[1], true, "Castle Ardenvale")
		})
	}
}

const (
	tap68TreetopOracle   = "b53f216d-1592-4eee-b204-502a805fbc8c"
	tap68TowerOracle     = "0895c9b7-ae7d-4bb3-af17-3b75deb50a25"
	tap68MindStoneOracle = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
)

// tap68StolenBoard is tap65Board with the issue's utility lands and Mind
// Stone among the names.
func tap68StolenBoard(t *testing.T, identity []string, names ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", identity)
	var ids []uuid.UUID
	for _, name := range names {
		switch name {
		case "Treetop Village":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap68TreetopOracle, false))
		case "Command Tower":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap68TowerOracle, false))
		case "Castle Ardenvale":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap68CastleOracle, false))
		case "Mind Stone":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", tap68MindStoneOracle, false))
		default:
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false))
		}
	}
	return g, me, ids
}

// The issue's other boards, each with the off-identity land stolen.
func TestTap68StolenUtilityLandPaysTheGeneric(t *testing.T) {
	cases := []struct {
		name     string
		identity []string
		board    []string
		cost     string
		tapped   []bool
	}{
		{"Izzet, Treetop Village and an Island, {1}", []string{"R", "U"}, []string{"Island", "Treetop Village"}, "{1}", []bool{false, true}},
		// The guard: here the issue's "better" payment is not. A Mountain
		// and an Island pay, and the Island and Treetop's own {G} can
		// still animate it, which #6690's Keep ranks above the {R}.
		{"Grixis, Treetop, a Mountain and two Islands, {2}", []string{"B", "R", "U"}, []string{"Mountain", "Island", "Island", "Treetop Village"}, "{2}", []bool{true, true, false, false}},
		{"Azorius, two Islands, Treetop and a Plains, {2}{U}", []string{"U", "W"}, []string{"Island", "Island", "Plains", "Treetop Village"}, "{2}{U}", []bool{true, true, false, true}},
		{"Dimir, Mind Stone, Swamp, Castle, Island and Command Tower, {3}", []string{"B", "U"}, []string{"Command Tower", "Island", "Castle Ardenvale", "Swamp", "Mind Stone"}, "{3}", []bool{false, true, true, true, false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ids := tap68StolenBoard(t, tc.identity, tc.board...)
			tap65Cast(t, g, me, tc.cost)
			tap65Want(t, g, tc.board, ids, tc.tapped...)
		})
	}
}
