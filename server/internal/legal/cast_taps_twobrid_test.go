package legal_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// cast_taps_twobrid_test.go — #9404, #9407: what the permanents tapped
// for convoke or improvise, and the cards delved, may pay. CR 601.2b: a
// {2/B} may be announced as {2}, which is generic mana, so all three may
// pay it.

const (
	tapsStatuaryOracle  = "78b2b68d-6e27-49f3-8373-6e19faf6f679" // nonartifact spells have improvise
	tapsBeseechOracle   = "cf94cafc-527e-4b27-8a28-7807435aaccf"
	tapsTevalOracle     = "f6cf359a-91cb-4b3c-8837-be53e4ed9c93" // spells have delve
	tapsReaperOracle    = "70034860-5198-421f-871d-7c1676337b6e"
	tapsEngineerOracle  = "02dbb6f8-ef84-4156-87dc-34033e64fdb7" // artifact spells have convoke
	tapsConsumeOracle   = "861fa80d-99e0-4332-a2b8-5aa959fd41a4"
	tapsDismemberOracle = "fd74f8eb-0253-42dd-8277-186d4934da38"
)

// statuaryAnd puts Inspiring Statuary and `n` more artifacts that make no
// mana on the board, and returns all of them.
func statuaryAnd(g *game.Game, p *game.Player, n int) []uuid.UUID {
	out := []uuid.UUID{tapsPermanent(g, p, "Inspiring Statuary", "Artifact", tapsStatuaryOracle)}
	for i := 0; i < n; i++ {
		out = append(out, tapsPermanent(g, p, fmt.Sprintf("Bauble %d", i), "Artifact", ""))
	}
	return out
}

func beseechTheQueen() game.Card {
	return game.Card{Name: "Beseech the Queen", TypeLine: "Sorcery", ManaCost: "{2/B}{2/B}{2/B}", OracleID: tapsBeseechOracle, Colors: []string{"B"}}
}

func reaperKing() game.Card {
	return game.Card{Name: "Reaper King", TypeLine: "Legendary Artifact Creature — Scarecrow", ManaCost: "{2/W}{2/U}{2/B}{2/R}{2/G}",
		OracleID: tapsReaperOracle, Power: 6, Toughness: 6}
}

// offersAndTakes asserts `spell` is offered, every offered move is one
// the engine takes, and the engine takes `params`.
func offersAndTakes(t *testing.T, g *game.Game, me *game.Player, spell uuid.UUID, params game.CastSpellParams) {
	t.Helper()
	moves := legal.EnumerateFor(g, me.ID)
	if len(cantSpendManaCastMoves(moves, spell)) == 0 {
		t.Error("the cast is not offered")
	}
	dispatchAll(t, g, me.ID, moves)
	params.Strict, params.AutoTap = true, true
	if err := g.CastSpell(me.ID, spell, params); err != nil {
		t.Errorf("the engine refuses the cast: %v", err)
	}
}

func TestImprovisePaysTwoGenericForATwobrid(t *testing.T) {
	for _, tc := range []struct{ artifacts, swamps int }{{6, 0}, {4, 1}, {3, 2}} {
		t.Run(fmt.Sprintf("%d artifacts and %d Swamps", tc.artifacts, tc.swamps), func(t *testing.T) {
			g, me := castTapsTable(t)
			taps := statuaryAnd(g, me, tc.artifacts-1)
			basicLands(g, me, tc.swamps, "Swamp")
			spell := handCard(me, beseechTheQueen())
			if tc.artifacts == 3 {
				// {2/B} from each Swamp, {2} from two artifacts: a third
				// is still legal, it pays half of a second hybrid.
				taps = taps[:2]
			}
			offersAndTakes(t, g, me, spell, game.CastSpellParams{TapIDs: taps})
		})
	}
}

func TestDelvePaysTwoGenericForATwobrid(t *testing.T) {
	g, me := castTapsTable(t)
	tapsPermanent(g, me, "Teval, Arbiter of Virtue", "Legendary Creature — Spirit Dragon", tapsTevalOracle, "B")
	var fuel []uuid.UUID
	for i := 0; i < 6; i++ {
		fuel = append(fuel, graveyardCard(me, game.Card{Name: fmt.Sprintf("Fuel %d", i), TypeLine: "Sorcery"}))
	}
	spell := handCard(me, beseechTheQueen())
	offersAndTakes(t, g, me, spell, game.CastSpellParams{DelveIDs: fuel})
}

// The announcement leaves the hybrids the lands pay: whichever of the
// five colours the four lands lack, the two creatures or cards pay it.
func TestTwobridAnnouncedAsGenericIsTheOneTheLandsCannotPay(t *testing.T) {
	basics := []string{"Plains", "Island", "Swamp", "Mountain", "Forest"}
	for missing := range basics {
		board := func(t *testing.T) (*game.Game, *game.Player) {
			g, me := castTapsTable(t)
			for i, b := range basics {
				if i != missing {
					basicLands(g, me, 1, b)
				}
			}
			return g, me
		}
		t.Run("convoke without a "+basics[missing], func(t *testing.T) {
			g, me := board(t)
			tapsPermanent(g, me, "Chief Engineer", "Creature — Vedalken Artificer", tapsEngineerOracle, "U")
			taps := []uuid.UUID{
				tapsPermanent(g, me, "Golem", "Artifact Creature — Golem", ""),
				tapsPermanent(g, me, "Golem", "Artifact Creature — Golem", ""),
			}
			offersAndTakes(t, g, me, handCard(me, reaperKing()), game.CastSpellParams{TapIDs: taps})
		})
		t.Run("delve without a "+basics[missing], func(t *testing.T) {
			g, me := board(t)
			tapsPermanent(g, me, "Teval, Arbiter of Virtue", "Legendary Creature — Spirit Dragon", tapsTevalOracle, "B")
			fuel := []uuid.UUID{
				graveyardCard(me, game.Card{Name: "Fuel 0", TypeLine: "Sorcery"}),
				graveyardCard(me, game.Card{Name: "Fuel 1", TypeLine: "Sorcery"}),
			}
			offersAndTakes(t, g, me, handCard(me, reaperKing()), game.CastSpellParams{DelveIDs: fuel})
		})
	}
}

// "Spend only black mana on X": an improvised {1} leaves the X black, so
// three Forests don't pay for X=3 and three more Swamps do.
func TestImproviseKeepsConsumeSpiritsXBlack(t *testing.T) {
	for _, tc := range []struct {
		land string
		ok   bool
	}{{"Forest", false}, {"Swamp", true}} {
		g, me := castTapsTable(t)
		taps := statuaryAnd(g, me, 0)
		basicLands(g, me, 1, "Swamp")
		basicLands(g, me, 3, tc.land)
		spell := handCard(me, game.Card{Name: "Consume Spirit", TypeLine: "Sorcery", ManaCost: "{X}{1}{B}", OracleID: tapsConsumeOracle, Colors: []string{"B"}})
		err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, XValue: 3, TapIDs: taps,
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}}})
		if (err == nil) != tc.ok {
			t.Errorf("X=3 with one Swamp and three %ss: err = %v, want it paid = %v", tc.land, err, tc.ok)
		}
	}
}

// Stoke the Flames ({2}{R}{R}) has two symbols a white creature can pay
// (CR 702.51a). Four of them, or three, tap for nothing; two pay, and a
// red one pays a {R}. The offered cast taps no creature for nothing.
func TestConvokeRefusesACreatureThatPaysForNothing(t *testing.T) {
	g, me := castTapsTable(t)
	basicLands(g, me, 2, "Mountain")
	var white []uuid.UUID
	for i := 0; i < 4; i++ {
		white = append(white, tapsPermanent(g, me, "White Bear", "Creature — Bear", "", "W"))
	}
	red := tapsPermanent(g, me, "Red Bear", "Creature — Bear", "", "R")
	spell := handCard(me, stokeTheFlames())
	target := []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}}
	for _, tc := range []struct {
		taps []uuid.UUID
		ok   bool
	}{
		{white, false},
		{white[:3], false},
		{white[:2], true},
		{append([]uuid.UUID{red}, white[:2]...), true},
		{append([]uuid.UUID{red}, white[:3]...), false},
	} {
		c := g.Clone()
		err := c.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, TapIDs: tc.taps, Targets: target})
		if (err == nil) != tc.ok {
			t.Errorf("%d creatures tapped: err = %v, want it taken = %v", len(tc.taps), err, tc.ok)
		}
		if err != nil {
			for i := range c.Battlefield.Cards {
				if c.Battlefield.Cards[i].Tapped {
					t.Fatalf("the refused cast tapped %s", c.Battlefield.Cards[i].Name)
				}
			}
		}
	}
	moves := legal.EnumerateFor(g, me.ID)
	if len(cantSpendManaCastMoves(moves, spell)) == 0 {
		t.Error("the cast is not offered")
	}
	dispatchAll(t, g, me.ID, moves)
}

// Under K'rrik each {B} may cost 2 life, and it is still a {B} a black
// creature pays: two black creatures convoke Lethal Scheme's {B}{B}, and
// neither is refused as tapped for nothing.
func TestConvokePaysASymbolALifeGrantCovers(t *testing.T) {
	g, me := castTapsTable(t)
	krrik := tapsPermanent(g, me, "K'rrik, Son of Yawgmoth", "Legendary Creature — Phyrexian Horror Minion", tapsKrrikOracle, "B")
	bear := tapsPermanent(g, me, "Black Bear", "Creature — Bear", "", "B")
	basicLands(g, me, 2, "Forest")
	victim := battlefieldCard(g, g.Seats[1], game.Card{Name: "Big", TypeLine: "Creature — Giant", Power: 3, Toughness: 3})
	spell := handCard(me, game.Card{Name: "Lethal Scheme", TypeLine: "Instant", ManaCost: "{2}{B}{B}", OracleID: "c4660b3c-a234-4a3e-83e7-e2fa9d556685", Colors: []string{"B"}})
	offersAndTakes(t, g, me, spell, game.CastSpellParams{TapIDs: []uuid.UUID{krrik, bear}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}})
}

// Dismember ({1}{B/P}{B/P}) with one artifact and no land: the artifact
// improvises the {1} and 4 life pay the rest. At 3 life nothing does.
func TestImproviseWithPhyrexianLifeIsOffered(t *testing.T) {
	for _, life := range []int{3, 5} {
		g, me := castTapsTable(t)
		taps := statuaryAnd(g, me, 0)
		victim := battlefieldCard(g, g.Seats[1], game.Card{Name: "Big", TypeLine: "Creature — Giant", Power: 3, Toughness: 3})
		me.Life = life
		spell := handCard(me, game.Card{Name: "Dismember", TypeLine: "Instant", ManaCost: "{1}{B/P}{B/P}", OracleID: tapsDismemberOracle, Colors: []string{"B"}})
		if life == 3 {
			if n := len(cantSpendManaCastMoves(legal.EnumerateFor(g, me.ID), spell)); n != 0 {
				t.Errorf("3 life: %d casts offered that cost 4", n)
			}
			continue
		}
		offersAndTakes(t, g, me, spell, game.CastSpellParams{TapIDs: taps, PhyrexianLife: 2, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}})
	}
}
