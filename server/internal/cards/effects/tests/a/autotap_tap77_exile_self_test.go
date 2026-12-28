package testsa

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap77_exile_self_test.go — tap77 (#8934). A battlefield mana
// ability whose cost is "{T}, Exile this artifact" (Abyssal Lotus, in the
// Tides of the Deep preview deck, and Mirrored Lotus) was planned by the
// auto-tapper, but its executor only tapped the source and minted the
// mana: the exile was never paid, so a one-shot Lotus paid again every
// turn (CR 118.3, CR 602.2b: the whole cost is paid). The planner also
// ranked it like a land, the preview showed it as a tap, and a Lotus
// named to a sacrifice cost could be exiled for its mana first.

const (
	tap77AbyssalLotus  = "3424cd7f-4fe8-4ab5-8e24-fb2eb2478d1b"
	tap77MirroredLotus = "446a4d60-fb4e-4f43-a34c-3c4fa34608a8"
	tap77DeadlyDispute = "457af74a-02b3-4659-846d-63e482667f34"
)

// tap77Board is a main phase with an empty hand and eight permanent
// cards in the graveyard, so Abyssal Lotus's descend 8 holds.
func tap77Board(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	for i := 0; i < 8; i++ {
		effectstest.PushGraveyardPermanent(me, "Dead Bear", "Creature — Bear", "{1}")
	}
	return g, me
}

func tap77Lotus(g *game.Game, me *game.Player, name string) uuid.UUID {
	oracle := tap77AbyssalLotus
	if name == "Mirrored Lotus" {
		oracle = tap77MirroredLotus
	}
	return effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", oracle, false)
}

func tap77Swamp(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, me.ID, "Swamp", "Basic Land — Swamp", "", false)
}

func tap77OnBattlefield(g *game.Game, id uuid.UUID) bool {
	_, ok := effectstest.BattlefieldCard(g, id)
	return ok
}

// An auto-paid {B}{B}{B} with only the Lotus exiles it, as a hand-clicked
// activation does, and the next {B}{B}{B} finds nothing to pay with.
func TestAutoTapExilesALotusItTapsForMana(t *testing.T) {
	for _, name := range []string{"Abyssal Lotus", "Mirrored Lotus"} {
		g, me := tap77Board(t)
		lotus := tap77Lotus(g, me, name)
		first := effectstest.HandSpell(me, "First Spell", "Sorcery", "{B}{B}{B}")
		if err := g.CastSpell(me.ID, first, game.CastSpellParams{FromZone: "hand", Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("%s: first cast: %v", name, err)
		}
		if tap77OnBattlefield(g, lotus) || !g.Exile.Contains(lotus) {
			t.Fatalf("%s: on the battlefield %v, in exile %v after paying with it; want it exiled", name, tap77OnBattlefield(g, lotus), g.Exile.Contains(lotus))
		}
		effectstest.PassPriorityAroundTable(t, g)
		second := effectstest.HandSpell(me, "Second Spell", "Sorcery", "{B}{B}{B}")
		var short *game.InsufficientManaError
		if err := g.CastSpell(me.ID, second, game.CastSpellParams{FromZone: "hand", Strict: true, AutoTap: true}); !errors.As(err, &short) {
			t.Errorf("%s: second cast err = %v, want an InsufficientManaError: the Lotus is gone", name, err)
		}
	}
}

// The preview says what the payment does to the Lotus: it is tapped and
// exiled, not just tapped.
func TestAutoTapPreviewMarksALotusExiled(t *testing.T) {
	g, me := tap77Board(t)
	lotus := tap77Lotus(g, me, "Abyssal Lotus")
	cost, err := game.ParseCost("{B}{B}{B}")
	if err != nil {
		t.Fatal(err)
	}
	plan, ok := g.AutoTapPlanPreferringExcluding(me.ID, cost, 0, nil, 0)
	if !ok || len(plan) != 1 || plan[0].CardID != lotus {
		t.Fatalf("plan %+v ok %v, want the Lotus alone", plan, ok)
	}
	if e := plan[0]; !e.Taps || !e.Exiles || e.Sacrifices {
		t.Errorf("entry %+v, want Taps and Exiles", e)
	}
}

// A one-shot Lotus is held back as a Treasure is: lands pay first. A
// {1}{B} with two Swamps beside the Lotus taps the Swamps.
func TestAutoTapSpendsLandsBeforeALotus(t *testing.T) {
	g, me := tap77Board(t)
	lotus := tap77Lotus(g, me, "Abyssal Lotus")
	s1, s2 := tap77Swamp(g, me), tap77Swamp(g, me)
	sp := effectstest.HandSpell(me, "Spell", "Sorcery", "{1}{B}")
	if err := g.CastSpell(me.ID, sp, game.CastSpellParams{FromZone: "hand", Strict: true, AutoTap: true}); err != nil {
		t.Fatal(err)
	}
	if !tap77OnBattlefield(g, lotus) {
		t.Error("the Lotus was spent with two Swamps untapped beside it")
	}
	for _, s := range []uuid.UUID{s1, s2} {
		if c, ok := effectstest.BattlefieldCard(g, s); !ok || !c.Tapped {
			t.Error("a Swamp stayed untapped while the Lotus paid")
		}
	}
}

// Deadly Dispute names the Lotus to its sacrifice. The Lotus's mana
// ability would exile it and leave the sacrifice nothing, so the
// auto-tapper may not plan it (ADR 0135 §4). A Swamp and the Lotus can't
// pay {1}{B} without it: the cast is refused with nothing spent.
func TestAutoTapNeverExilesALotusNamedToASacrifice(t *testing.T) {
	g, me := tap77Board(t)
	lotus := tap77Lotus(g, me, "Abyssal Lotus")
	swamp := tap77Swamp(g, me)
	dispute := effectstest.HandCardOf(g, me, "Deadly Dispute", "Instant", "{1}{B}", tap77DeadlyDispute)
	err := g.CastSpell(me.ID, dispute, game.CastSpellParams{FromZone: "hand", Strict: true, AutoTap: true, SacrificeIDs: []uuid.UUID{lotus}})
	var short *game.InsufficientManaError
	if !errors.As(err, &short) {
		t.Fatalf("cast err = %v, want an InsufficientManaError", err)
	}
	if !tap77OnBattlefield(g, lotus) {
		t.Error("the Lotus left the battlefield for a refused cast")
	}
	if c, ok := effectstest.BattlefieldCard(g, swamp); !ok || c.Tapped {
		t.Error("the Swamp was tapped for a refused cast")
	}
}
