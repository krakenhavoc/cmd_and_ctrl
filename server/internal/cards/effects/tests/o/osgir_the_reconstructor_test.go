package testso

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// osgir_the_reconstructor_test.go — #5458 (S82): "{X}, {T}, Exile an
// artifact card with mana value X from your graveyard: Create two tokens
// that are copies of the exiled card. Activate only as a sorcery."

const (
	osgirOracle    = "add020f8-a6ae-4ce1-8d4e-f48f3fd14767"
	osgirSolRingOr = "6ad8011d-3471-4369-9d68-b264cc027487"
)

func osgirGraveyard(g *game.Game, me *game.Player, name, typeLine, cost, oracle string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Owner: me.ID, Controller: me.ID})
	})
	return id
}

func osgirCopies(g *game.Game, me *game.Player, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name && c.IsToken() && c.Controller == me.ID {
			n++
		}
	}
	return n
}

// The clause it was skipped for: the artifact card's mana value is the X,
// the {X} is paid at it, and two token copies of it are created.
func TestOsgirExilesAnArtifactWithManaValueXAndCopiesItTwice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	osgir := effectstest.B12Push(g, me.ID, "Osgir, the Reconstructor", "Legendary Creature — Giant Artificer", osgirOracle, 4, 4)
	ring := osgirGraveyard(g, me, "Sol Ring", "Artifact", "{1}", osgirSolRingOr)
	bear := osgirGraveyard(g, me, "Bear", "Creature — Bear", "{1}", "")
	rock := osgirGraveyard(g, me, "Three Rock", "Artifact", "{3}", "")
	effectstest.FillPoolColored(me, "R", 2)

	for name, p := range map[string]game.ActivateAbilityParams{
		"a creature card":            {XValue: 1, ExileIDs: []uuid.UUID{bear}},
		"no card":                    {XValue: 1},
		"a three-drop on a {2} pool": {XValue: 3, ExileIDs: []uuid.UUID{rock}},
	} {
		p.Strict = true
		if err := g.ActivateCatalogAbility(me.ID, osgir, 1, p); err == nil {
			t.Fatalf("%s: activation accepted", name)
		}
		if !me.Graveyard.Contains(bear) || !me.Graveyard.Contains(rock) || me.ManaPool.Total() != 2 || effectstest.B16Tapped(t, g, osgir) {
			t.Fatalf("%s: a refused activation paid something", name)
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, osgir, 1, game.ActivateAbilityParams{Strict: true, XValue: 1, ExileIDs: []uuid.UUID{ring}}); err != nil {
		t.Fatalf("activate naming Sol Ring: %v", err)
	}
	if me.Graveyard.Contains(ring) || me.ManaPool.Total() != 1 || !effectstest.B16Tapped(t, g, osgir) {
		t.Fatalf("Sol Ring exiled %v, pool %v, tapped %v: want exiled, {1} paid, tapped",
			!me.Graveyard.Contains(ring), me.ManaPool, effectstest.B16Tapped(t, g, osgir))
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := osgirCopies(g, me, "Sol Ring"); n != 2 {
		t.Errorf("%d Sol Ring token copies, want 2", n)
	}
}

// "Activate only as a sorcery": refused with a spell on the stack.
func TestOsgirCopiesOnlyAtSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	osgir := effectstest.B12Push(g, me.ID, "Osgir, the Reconstructor", "Legendary Creature — Giant Artificer", osgirOracle, 4, 4)
	ring := osgirGraveyard(g, me, "Sol Ring", "Artifact", "{1}", osgirSolRingOr)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.FillPoolColored(me, "R", 1)
	if err := g.ActivateCatalogAbility(me.ID, osgir, 1, game.ActivateAbilityParams{Strict: true, XValue: 1, ExileIDs: []uuid.UUID{ring}}); err == nil {
		t.Fatal("activated in the upkeep")
	}
	if !me.Graveyard.Contains(ring) {
		t.Fatal("a refused activation exiled the card")
	}
}

// "{1}, Sacrifice an artifact: Target creature you control gets +2/+0."
func TestOsgirSacrificesAnArtifactForTwoPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	osgir := effectstest.B12Push(g, me.ID, "Osgir, the Reconstructor", "Legendary Creature — Giant Artificer", osgirOracle, 4, 4)
	rock := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.FillPoolColored(me, "R", 1)
	if err := g.ActivateCatalogAbility(me.ID, osgir, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs), SacrificeIDs: []uuid.UUID{rock}}); err == nil {
		t.Fatal("targeted a creature an opponent controls")
	}
	effectstest.ApaActivate(t, g, me, osgir, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(osgir), SacrificeIDs: []uuid.UUID{rock}})
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact was not sacrificed")
	}
	if p, _ := effectstest.EffectivePTOf(t, g, osgir); p != 6 {
		t.Errorf("Osgir's power = %d, want 6", p)
	}
}

// The enumerator's copy moves announce the exiled card's mana value as X,
// so each is one the engine accepts (#544).
func TestOsgirCopyMovesAnnounceTheCardsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	osgir := effectstest.B12Push(g, me.ID, "Osgir, the Reconstructor", "Legendary Creature — Giant Artificer", osgirOracle, 4, 4)
	ring := osgirGraveyard(g, me, "Sol Ring", "Artifact", "{1}", osgirSolRingOr)
	effectstest.FillPoolColored(me, "R", 1)
	found := 0
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != legal.TypeActivateAbility || m.Source != osgir {
			continue
		}
		var p struct {
			Index    int      `json:"ability_index"`
			XValue   int      `json:"x_value"`
			ExileIDs []string `json:"exile_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if len(p.ExileIDs) == 0 {
			continue
		}
		found++
		if p.XValue != 1 || p.ExileIDs[0] != ring.String() {
			t.Errorf("copy move = %+v, want Sol Ring with X = 1", p)
		}
	}
	if found == 0 {
		t.Fatal("no copy move offered with Sol Ring in the graveyard and {1} floating")
	}
}
