package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap56_land_entry_test.go — tap56 (#8413). With a land drop
// left, the held-cards check counts a land in hand as mana this turn
// (#6777). tap30 (#7767) left out a land that always enters tapped; a
// land whose own entry depends on the board was counted whatever the
// board said. Here each would enter tapped, so it can't stand in for
// the Swamp a held {B} instant needs, and the Mountain pays.

const (
	tap56ChokedEstuaryOracle     = "d473b507-8c33-4118-bc10-b0a268776074"
	tap56IsolatedChapelOracle    = "7e5d9efe-48a9-434b-bb09-056e0e09cc9a"
	tap56BlackcleaveCliffsOracle = "5ad94412-6f79-4c5d-bbd4-4ef5779a7b6d"
	tap56MorphicPoolOracle       = "bd004c9d-771e-4e63-a97d-a2259c096af8"
)

var (
	tap56Swamp    = game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"}
	tap56Mountain = game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"}
	tap56Forest   = game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}
	tap56Island   = game.Card{Name: "Island", TypeLine: "Basic Land — Island"}
	tap56Estuary  = game.Card{Name: "Choked Estuary", TypeLine: "Land", OracleID: tap56ChokedEstuaryOracle}
	tap56Chapel   = game.Card{Name: "Isolated Chapel", TypeLine: "Land", OracleID: tap56IsolatedChapelOracle}
	tap56Cliffs   = game.Card{Name: "Blackcleave Cliffs", TypeLine: "Land", OracleID: tap56BlackcleaveCliffsOracle}
	tap56Pool     = game.Card{Name: "Morphic Pool", TypeLine: "Land", OracleID: tap56MorphicPoolOracle}
)

// tap56Board seats `battlefield` and `hand` for seat 0 in its main phase,
// with a {B} instant and an {R}{B} instant held, and returns the
// battlefield ids in order.
func tap56Board(t *testing.T, battlefield, hand []game.Card) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	var ids []uuid.UUID
	for _, c := range battlefield {
		ids = append(ids, effectstest.BlbB1Push(g, me.ID, c.Name, c.TypeLine, c.OracleID, 0, 0))
	}
	for _, c := range hand {
		c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
		me.Hand.PushTop(c)
	}
	effectstest.HandSpell(me, "Black Instant", "Instant", "{B}")
	effectstest.HandSpell(me, "Red-Black Instant", "Instant", "{R}{B}")
	return g, me, ids
}

func tap56Pay(t *testing.T, g *game.Game, me *game.Player, cost string) {
	t.Helper()
	spell := effectstest.HandSpell(me, "Paid Sorcery", "Sorcery", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast refused: %v", err)
	}
}

func TestAutoTapDoesNotCountALandInHandWhoseConditionalEntryIsTapped(t *testing.T) {
	for _, tc := range []struct {
		name        string
		battlefield []game.Card
		hand        []game.Card
		cost        string
		eliminate   bool
		// keep is the index of the black source that must stay untapped,
		// pay the indexes that pay the cost.
		keep int
		pay  []int
	}{
		{"a reveal land with nothing to reveal", []game.Card{tap56Swamp, tap56Mountain}, []game.Card{tap56Estuary}, "{1}", false, 0, []int{1}},
		{"a checkland with neither of its types", []game.Card{tap56Pool, tap56Mountain}, []game.Card{tap56Chapel}, "{1}", false, 0, []int{1}},
		{"a fastland beside three other lands", []game.Card{tap56Swamp, tap56Mountain, tap56Forest}, []game.Card{tap56Cliffs}, "{2}", false, 0, []int{1, 2}},
		{"a bond land with one opponent left", []game.Card{tap56Swamp, tap56Mountain}, []game.Card{tap56Pool}, "{1}", true, 0, []int{1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ids := tap56Board(t, tc.battlefield, tc.hand)
			if tc.eliminate {
				// CR 800.4a: a player who left the game is no one's
				// opponent.
				g.Seats[2].Eliminated = true
				g.Seats[3].Eliminated = true
			}
			tap56Pay(t, g, me, tc.cost)
			assertTapped(t, g, ids[tc.keep], false, tc.battlefield[tc.keep].Name+" (the held {B} instant needs it)")
			for _, i := range tc.pay {
				assertTapped(t, g, ids[i], true, tc.battlefield[i].Name)
			}
		})
	}
}

// Guards: the same lands entering untapped still stand in for the Swamp,
// as a basic does (#7767's guard). Tapping the Swamp and playing the land
// leaves both instants castable, so the Mountain is kept for the {R}.
func TestAutoTapStillCountsALandInHandWhoseConditionalEntryIsUntapped(t *testing.T) {
	for _, tc := range []struct {
		name        string
		battlefield []game.Card
		hand        []game.Card
	}{
		{"a reveal land with an Island to reveal", []game.Card{tap56Swamp, tap56Mountain}, []game.Card{tap56Estuary, tap56Island}},
		{"a checkland beside a Swamp", []game.Card{tap56Swamp, tap56Mountain}, []game.Card{tap56Chapel}},
		{"a fastland beside two other lands", []game.Card{tap56Swamp, tap56Mountain}, []game.Card{tap56Cliffs}},
		{"a bond land with three opponents", []game.Card{tap56Swamp, tap56Mountain}, []game.Card{tap56Pool}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ids := tap56Board(t, tc.battlefield, tc.hand)
			tap56Pay(t, g, me, "{1}")
			assertTapped(t, g, ids[0], true, "the Swamp")
			assertTapped(t, g, ids[1], false, "the Mountain (the {R}{B} instant needs it)")
		})
	}
}

// #8422: an entry no purpose field projects. A land whose only own
// replacement is effects.SelfEntersTappedUnless's row is asked its own
// condition: Stingerquill Annex with no planeswalker, Temple of Khonshu
// with no Dimension and Turbulent Crater with the opponents holding no
// lands each enter tapped, so the Mountain pays.
const (
	tap56StingerquillAnnexOracle = "26e20ae5-4059-4d63-9db5-6e12421d1aba"
	tap56TempleOfKhonshuOracle   = "34916c4b-fc1b-4864-bb3f-968977fd533d"
	tap56TurbulentCraterOracle   = "e86a0b64-fe4a-4ea8-99e8-35860dbac765"
	tap56ChandraTorchOracle      = "12cc800c-c7be-4811-8207-fd01a99cc892"
)

var tap56Annex = game.Card{Name: "Stingerquill Annex", TypeLine: "Land", OracleID: tap56StingerquillAnnexOracle}

func TestAutoTapAsksAnUnprojectedEntryConditionOfALandInHand(t *testing.T) {
	for _, land := range []game.Card{
		tap56Annex,
		{Name: "Temple of Khonshu", TypeLine: "Land", OracleID: tap56TempleOfKhonshuOracle},
		{Name: "Turbulent Crater", TypeLine: "Land — Swamp Mountain", OracleID: tap56TurbulentCraterOracle},
	} {
		t.Run(land.Name, func(t *testing.T) {
			g, me, ids := tap56Board(t, []game.Card{tap56Swamp, tap56Mountain}, []game.Card{land})
			tap56Pay(t, g, me, "{1}")
			assertTapped(t, g, ids[0], false, "the Swamp (the held {B} instant needs it)")
			assertTapped(t, g, ids[1], true, "the Mountain")
		})
	}
}

// Guard: beside a planeswalker the Annex enters untapped, so it stands
// in for the Swamp and the Mountain is kept for the {R}{B} instant.
func TestAutoTapStillCountsAnAnnexBesideAPlaneswalker(t *testing.T) {
	chandra := game.Card{Name: "Chandra, Torch of Defiance", TypeLine: "Legendary Planeswalker — Chandra", OracleID: tap56ChandraTorchOracle}
	g, me, ids := tap56Board(t, []game.Card{tap56Swamp, tap56Mountain, chandra}, []game.Card{tap56Annex})
	tap56Pay(t, g, me, "{1}")
	assertTapped(t, g, ids[0], true, "the Swamp")
	assertTapped(t, g, ids[1], false, "the Mountain (the {R}{B} instant needs it)")
}
