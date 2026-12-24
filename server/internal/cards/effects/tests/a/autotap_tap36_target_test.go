package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap36_target_test.go — tap36 (#7926). An equip or an Aura aimed
// at one of the payer's own mana creatures is for that body. Between two
// mana creatures equal on every other key the auto-tapper tapped the one
// that entered first, so Bonesplitter's equip onto Llanowar Elves could
// tap the Elves and leave Elvish Mystic idle: the equipped Elves then
// can't attack. The target is now the last creature tapped.

// elvesBoard puts Llanowar Elves and Elvish Mystic on the battlefield, in
// either order, and returns them.
func elvesBoard(t *testing.T, elvesFirst bool) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	push := func(name, oracle string) uuid.UUID {
		return effectstest.PushCatalogPermanent(g, me.ID, name, "Creature — Elf Druid", oracle, false)
	}
	var elves, mystic uuid.UUID
	if elvesFirst {
		elves = push("Llanowar Elves", effectstest.LlanowarElvesOracle)
		mystic = push("Elvish Mystic", effectstest.ElvishMysticOracle)
	} else {
		mystic = push("Elvish Mystic", effectstest.ElvishMysticOracle)
		elves = push("Llanowar Elves", effectstest.LlanowarElvesOracle)
	}
	return g, me, elves, mystic
}

func equipBonesplitter(t *testing.T, g *game.Game, me *game.Player, bones, host uuid.UUID) {
	t.Helper()
	abilities := game.ActivatedAbilitiesForCard(game.Card{OracleID: effectstest.BonesplitterOracle})
	if err := g.ActivateCatalogAbility(me.ID, bones, len(abilities)-1, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}},
		Strict:  true, AutoTap: true,
	}); err != nil {
		t.Fatalf("equip: %v", err)
	}
}

func assertTapped(t *testing.T, g *game.Game, id uuid.UUID, want bool, what string) {
	t.Helper()
	if c := effectstest.FindBattlefieldCardByID(g, id); c == nil || c.Tapped != want {
		t.Errorf("%s tapped = %v, want %v", what, c != nil && c.Tapped, want)
	}
}

func TestAutoTapEquipKeepsTheEquippedManaCreatureUntapped(t *testing.T) {
	for _, elvesFirst := range []bool{true, false} {
		g, me, elves, mystic := elvesBoard(t, elvesFirst)
		bones := effectstest.PushCatalogPermanent(g, me.ID, "Bonesplitter", effectstest.EquipTypeLine, effectstest.BonesplitterOracle, false)
		equipBonesplitter(t, g, me, bones, elves)
		assertTapped(t, g, elves, false, "the equipped Llanowar Elves")
		assertTapped(t, g, mystic, true, "Elvish Mystic")
	}
}

func TestAutoTapAuraKeepsTheEnchantedManaCreatureUntapped(t *testing.T) {
	for _, elvesFirst := range []bool{true, false} {
		g, me, elves, mystic := elvesBoard(t, elvesFirst)
		rancor := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: rancor, Name: "Rancor", TypeLine: effectstest.AuraTypeLine,
			OracleID: effectstest.RancorOracle, ManaCost: "{G}", Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, rancor, game.CastSpellParams{
			Targets: []game.TargetRef{{Kind: game.TargetCard, ID: elves}},
			Strict:  true, AutoTap: true,
		}); err != nil {
			t.Fatalf("Rancor: %v", err)
		}
		assertTapped(t, g, elves, false, "the enchanted Llanowar Elves")
		assertTapped(t, g, mystic, true, "Elvish Mystic")
	}
}

// Guard: ordering only. With no other source the target still pays.
func TestAutoTapEquipStillTapsTheTargetWhenNothingElsePays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	elves := effectstest.PushCatalogPermanent(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", effectstest.LlanowarElvesOracle, false)
	bones := effectstest.PushCatalogPermanent(g, me.ID, "Bonesplitter", effectstest.EquipTypeLine, effectstest.BonesplitterOracle, false)
	equipBonesplitter(t, g, me, bones, elves)
	assertTapped(t, g, elves, true, "the lone Llanowar Elves")
}

// Guard: a land still pays before the target, and before the other Elf.
func TestAutoTapEquipStillPaysWithALandFirst(t *testing.T) {
	g, me, elves, mystic := elvesBoard(t, true)
	forest := effectstest.BlbB1Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	bones := effectstest.PushCatalogPermanent(g, me.ID, "Bonesplitter", effectstest.EquipTypeLine, effectstest.BonesplitterOracle, false)
	equipBonesplitter(t, g, me, bones, elves)
	assertTapped(t, g, forest, true, "the Forest")
	assertTapped(t, g, elves, false, "the equipped Llanowar Elves")
	assertTapped(t, g, mystic, false, "Elvish Mystic")
}
