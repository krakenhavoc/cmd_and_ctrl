package testsex

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// firecat_blitz_test.go — #5458 (S82): "Create X 1/1 red Elemental Cat
// creature tokens with haste. Exile them at the beginning of the next end
// step. Flashback—{R}{R}, Sacrifice X Mountains."

const firecatBlitzOracle = "8f262a8b-2553-45c9-b37f-218a5547fcff"

func firecatCard(g *game.Game, me *game.Player, inGraveyard bool) uuid.UUID {
	id := uuid.New()
	c := game.Card{InstanceID: id, Name: "Firecat Blitz", OracleID: firecatBlitzOracle, TypeLine: "Sorcery",
		ManaCost: "{X}{R}{R}", Owner: me.ID, Controller: me.ID}
	g.WithWriteLock(func() {
		if inGraveyard {
			me.Graveyard.PushTop(c)
		} else {
			me.Hand.PushTop(c)
		}
	})
	return id
}

func firecatCats(g *game.Game, me *game.Player) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Elemental Cat" && c.Controller == me.ID && c.IsToken() {
			out = append(out, c)
		}
	}
	return out
}

func firecatMountain(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.PushLandFor(g, me.ID, "Mountain", "Basic Land — Mountain")
}

// Cast from hand with X = 2: two hasty 1/1 red Elemental Cats, exiled at
// the beginning of the next end step.
func TestFirecatBlitzMakesXCatsThatLeaveAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spell := firecatCard(g, me, false)
	effectstest.FillPoolColored(me, "R", 4)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("cast X = 2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	cats := firecatCats(g, me)
	if len(cats) != 2 {
		t.Fatalf("%d Elemental Cats, want 2", len(cats))
	}
	for _, c := range cats {
		if c.Power != 1 || c.Toughness != 1 || !c.HasColor("R") || !effectstest.P1g2HasKeyword(g, c.InstanceID, "haste") || !c.HasSubtype("Cat") || !c.HasSubtype("Elemental") {
			t.Errorf("token %+v is not a 1/1 red Elemental Cat with haste", c)
		}
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(firecatCats(g, me)); n != 0 {
		t.Errorf("%d Cats left after the end step, want 0", n)
	}
}

// The clause it was skipped for: flashback with X = 2 sacrifices exactly
// two Mountains, pays {R}{R}, makes two Cats and exiles the spell.
func TestFirecatBlitzFlashbackSacrificesXMountains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spell := firecatCard(g, me, true)
	m1, m2, m3 := firecatMountain(g, me), firecatMountain(g, me), firecatMountain(g, me)
	forest := effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	effectstest.FillPoolColored(me, "R", 2)
	for name, p := range map[string]game.CastSpellParams{
		"one Mountain for X = 2": {XValue: 2, AltCostIDs: []uuid.UUID{m1}},
		"a Forest for X = 1":     {XValue: 1, AltCostIDs: []uuid.UUID{forest}},
		"three for X = 2":        {XValue: 2, AltCostIDs: []uuid.UUID{m1, m2, m3}},
	} {
		p.Strict, p.FromZone, p.AlternativeCost = true, "graveyard", "flashback"
		if err := g.CastSpell(me.ID, spell, p); err == nil {
			t.Fatalf("%s: cast accepted", name)
		}
		if !me.Graveyard.Contains(spell) || !g.Battlefield.Contains(m1) || !g.Battlefield.Contains(forest) || me.ManaPool.Total() != 2 {
			t.Fatalf("%s: a refused cast paid something", name)
		}
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "flashback",
		XValue: 2, AltCostIDs: []uuid.UUID{m1, m2}}); err != nil {
		t.Fatalf("flashback X = 2: %v", err)
	}
	if g.Battlefield.Contains(m1) || g.Battlefield.Contains(m2) || !g.Battlefield.Contains(m3) {
		t.Fatal("not exactly the two named Mountains were sacrificed")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %v, want {R}{R} spent", me.ManaPool)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(firecatCats(g, me)); n != 2 {
		t.Errorf("%d Cats, want 2", n)
	}
	if me.Graveyard.Contains(spell) {
		t.Error("a flashed-back Firecat Blitz went to the graveyard instead of exile (CR 702.34a)")
	}
}

// The enumerator's flashback moves sacrifice exactly the X they announce.
func TestFirecatBlitzFlashbackMovesNameExactlyX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spell := firecatCard(g, me, true)
	firecatMountain(g, me)
	firecatMountain(g, me)
	effectstest.FillPoolColored(me, "R", 2)
	flash := 0
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != legal.TypeCastSpell || m.Source != spell {
			continue
		}
		var p struct {
			XValue     int      `json:"x_value"`
			AltCostIDs []string `json:"alt_cost_ids"`
			AltCost    string   `json:"alternative_cost"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if p.AltCost != "flashback" {
			continue
		}
		flash++
		if len(p.AltCostIDs) != p.XValue {
			t.Errorf("flashback move announces X = %d but sacrifices %d", p.XValue, len(p.AltCostIDs))
		}
	}
	if flash == 0 {
		t.Fatal("no flashback move")
	}
}
