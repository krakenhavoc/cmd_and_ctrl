package testsa

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap71_cast_life_test.go — tap71. #7937 took an activation's own
// life cost off the auto-tapper's pain budget (one less than the payer's
// life, so a click never takes them to 0), and left casts for a follow-up.
// A cast pays its life costs as the spell goes on the stack, after the
// auto-tap has made its mana: the Phyrexian life it announced, a "pay X
// life" additional cost (Toxic Deluge), and a commander tax paid in life
// (Liesa, Shroud of Dusk, cast from the command zone). The budget counted
// none of them, so City of Brass paid the last pip and its damage took the
// caster to 0.

const (
	toxicDelugeOracle = "afaef788-34d1-460b-b884-9d7ae6ddeb18"
	dismemberOracle   = "fd74f8eb-0253-42dd-8277-186d4934da38"
	liesaShroudOracle = "2270daaf-252d-40c4-bed5-bd46ae15f041"
)

func tap71Land(g *game.Game, me *game.Player, name string) uuid.UUID {
	oracle := ""
	typeLine := "Basic Land — " + name
	if name == "City of Brass" {
		oracle, typeLine = cityOfBrassOracle, "Land"
	}
	return effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
}

func tap71Board(t *testing.T, life int, lands ...string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil; me.Life = life })
	var city uuid.UUID
	for _, n := range lands {
		id := tap71Land(g, me, n)
		if n == "City of Brass" {
			city = id
		}
	}
	return g, me, city
}

func tap71Tapped(g *game.Game, id uuid.UUID) bool {
	c := effectstest.FindBattlefieldCardByID(g, id)
	return c != nil && c.Tapped
}

// tap71Offers is whether the move list offers a cast of `card`, and the
// largest X it announces (ADR 0122 §6.2's open range, or the move's own
// X). The enumerator plans with the same budget (#544): it never offers
// a cast the auto-tap refuses.
func tap71Offers(t *testing.T, g *game.Game, me *game.Player, card uuid.UUID) (bool, int) {
	t.Helper()
	offered, maxX := false, -1
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != "cast_spell" || m.Source != card {
			continue
		}
		offered = true
		var p struct {
			X int `json:"x_value"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatalf("params: %v", err)
		}
		x := p.X
		if m.Value != nil && m.Value.Max != nil && *m.Value.Max > x {
			x = *m.Value.Max
		}
		if x > maxX {
			maxX = x
		}
	}
	return offered, maxX
}

// wantRefused checks a refused auto-paid cast: an InsufficientManaError,
// City of Brass untapped and no life paid.
func wantRefused(t *testing.T, g *game.Game, me *game.Player, city uuid.UUID, life int, err error) {
	t.Helper()
	var short *game.InsufficientManaError
	if !errors.As(err, &short) {
		t.Fatalf("cast err = %v, want an InsufficientManaError: City of Brass would take the caster to 0", err)
	}
	if tap71Tapped(g, city) {
		t.Error("City of Brass was tapped for a refused cast")
	}
	if me.Life != life {
		t.Errorf("life = %d, want %d: a refused cast pays nothing", me.Life, life)
	}
}

// Toxic Deluge at X = 3 and 4 life: two Swamps and City of Brass. The
// 3 life and City's 1 damage would leave 0, so the auto-pay is refused.
// At 5 life it pays, and ends at 1.
func TestAutoTapCountsToxicDelugesLifeAgainstCityOfBrass(t *testing.T) {
	for _, tc := range []struct {
		life int
		pays bool
	}{{4, false}, {5, true}} {
		g, me, city := tap71Board(t, tc.life, "Swamp", "Swamp", "City of Brass")
		deluge := effectstest.HandCardOf(g, me, "Toxic Deluge", "Sorcery", "{2}{B}", toxicDelugeOracle)
		// The largest X offered is the one that leaves City its 1: X = 2
		// at 4 life (4 - 2 - 1), X = 3 at 5.
		if offered, maxX := tap71Offers(t, g, me, deluge); !offered || maxX != tc.life-2 {
			t.Errorf("life %d: offered %v at X up to %d, want X up to %d", tc.life, offered, maxX, tc.life-2)
		}
		err := g.CastSpell(me.ID, deluge, game.CastSpellParams{XValue: 3, Strict: true, AutoTap: true})
		if !tc.pays {
			wantRefused(t, g, me, city, tc.life, err)
			continue
		}
		if err != nil {
			t.Fatalf("life %d: %v", tc.life, err)
		}
		if !tap71Tapped(g, city) || me.Life != tc.life-3 {
			t.Errorf("life %d: City tapped %v, life %d, want City tapped and %d life before its trigger", tc.life, tap71Tapped(g, city), me.Life, tc.life-3)
		}
	}
}

// Dismember with both Phyrexian symbols paid in life (4) at 5 life, City
// of Brass for the {1}: refused. At 6 life it pays.
func TestAutoTapCountsPhyrexianLifeOfACastAgainstCityOfBrass(t *testing.T) {
	for _, tc := range []struct {
		life int
		pays bool
	}{{5, false}, {6, true}} {
		g, me, city := tap71Board(t, tc.life, "City of Brass")
		bear := effectstest.P1Creature(g, g.Seats[1].ID, 2, 2)
		dismember := effectstest.HandCardOf(g, me, "Dismember", "Instant", "{1}{B/P}{B/P}", dismemberOracle)
		if offered, _ := tap71Offers(t, g, me, dismember); offered != tc.pays {
			t.Errorf("life %d: Dismember offered %v, want %v", tc.life, offered, tc.pays)
		}
		err := g.CastSpell(me.ID, dismember, game.CastSpellParams{PhyrexianLife: 2, Targets: effectstest.CardRefs(bear), Strict: true, AutoTap: true})
		if !tc.pays {
			wantRefused(t, g, me, city, tc.life, err)
			continue
		}
		if err != nil {
			t.Fatalf("life %d: %v", tc.life, err)
		}
		if !tap71Tapped(g, city) || me.Life != tc.life-4 {
			t.Errorf("life %d: City tapped %v, life %d, want City tapped and %d life", tc.life, tap71Tapped(g, city), me.Life, tc.life-4)
		}
	}
}

// Liesa, Shroud of Dusk's second cast from the command zone pays its tax
// as 2 life. With two Plains, two Swamps and City of Brass at 3 life, the
// 2 life and City's 1 would leave 0: refused. At 4 life it pays.
func TestAutoTapCountsLiesasCommanderTaxLifeAgainstCityOfBrass(t *testing.T) {
	for _, tc := range []struct {
		life int
		pays bool
	}{{3, false}, {4, true}} {
		g, me, city := tap71Board(t, tc.life, "Plains", "Plains", "Swamp", "Swamp", "City of Brass")
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Command.PushTop(game.Card{
				InstanceID: id, Name: "Liesa, Shroud of Dusk", TypeLine: "Legendary Creature — Angel",
				ManaCost: "{2}{W}{W}{B}", OracleID: liesaShroudOracle, Power: 5, Toughness: 5,
				Owner: me.ID, Controller: me.ID, IsCommander: true, KnownBy: map[uuid.UUID]bool{me.ID: true},
			})
			me.CommanderCasts[id] = 1
		})
		if offered, _ := tap71Offers(t, g, me, id); offered != tc.pays {
			t.Errorf("life %d: Liesa offered %v, want %v", tc.life, offered, tc.pays)
		}
		err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "command", Strict: true, AutoTap: true})
		if !tc.pays {
			wantRefused(t, g, me, city, tc.life, err)
			if !me.Command.Contains(id) {
				t.Error("a refused cast moved Liesa out of the command zone")
			}
			continue
		}
		if err != nil {
			t.Fatalf("life %d: %v", tc.life, err)
		}
		if !tap71Tapped(g, city) || me.Life != tc.life-2 {
			t.Errorf("life %d: City tapped %v, life %d, want City tapped and %d life", tc.life, tap71Tapped(g, city), me.Life, tc.life-2)
		}
	}
}

// Guard: a painless source still pays Toxic Deluge at 4 life.
func TestAutoTapStillPaysToxicDelugeWithSwampsAtFourLife(t *testing.T) {
	g, me, _ := tap71Board(t, 4, "Swamp", "Swamp", "Swamp", "City of Brass")
	deluge := effectstest.HandCardOf(g, me, "Toxic Deluge", "Sorcery", "{2}{B}", toxicDelugeOracle)
	if err := g.CastSpell(me.ID, deluge, game.CastSpellParams{XValue: 3, Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if me.Life != 1 {
		t.Errorf("life = %d, want 1: three Swamps pay, City stays untapped", me.Life)
	}
}
