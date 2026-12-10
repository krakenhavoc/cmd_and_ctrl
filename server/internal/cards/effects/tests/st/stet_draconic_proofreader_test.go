package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// stet_draconic_proofreader_test.go — S82 seam S10-20 (#6479).

const stetOracle = "aff9237a-b6fb-4f78-84bf-b6fa10e8a1ac"

func stetTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		me.DisplayName = "Morgan"
		opp.DisplayName = "Robert"
		g.Seats[2].DisplayName = "Lisa"
		g.Seats[3].DisplayName = "Quinn"
	})
	stet := effectstest.PushVanillaCreature(g, me.ID, "Stet, Draconic Proofreader", 4, 4)
	g.WithWriteLock(func() { effectstest.BattlefieldCardFor(g, stet).OracleID = stetOracle })
	return g, me, opp, stet
}

func stetPlayerName(g *game.Game, p *game.Player) (name, view string) {
	g.ReadSnapshot(func() { name, view = g.PlayerNameForEffect(p), g.EditedPlayerNameLocked(p) })
	return name, view
}

func TestStetDeletesTheFirstLetterOfAPlayersNameUntilEndOfTurn(t *testing.T) {
	g, me, opp, stet := stetTable(t)
	effectstest.AdvanceToMain(t, g)
	for range 2 {
		effectstest.Pr7Activate(t, g, me.ID, stet, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	}
	if name, view := stetPlayerName(g, opp); name != "bert" || view != "bert" {
		t.Fatalf("after two activations the name is %q (view %q), want \"bert\"", name, view)
	}
	if name, view := stetPlayerName(g, me); name != "Morgan" || view != "" {
		t.Fatalf("an untargeted player's name changed: %q / %q", name, view)
	}
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	if name, view := stetPlayerName(g, opp); name != "Robert" || view != "" {
		t.Fatalf("after the turn the name is %q (view %q), want \"Robert\"", name, view)
	}
}

func TestStetDeletesTheFirstLetterOfAPermanentsName(t *testing.T) {
	g, me, opp, stet := stetTable(t)
	bear := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.AdvanceToMain(t, g)
	effectstest.Pr7Activate(t, g, me.ID, stet, 0, game.ActivateAbilityParams{Targets: effectstest.CardTargets(bear)})
	var name string
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		name = game.EffectiveNameOf(*effectstest.BattlefieldCardFor(g, bear))
	})
	if name != "rizzly Bears" {
		t.Fatalf("the permanent is named %q, want \"rizzly Bears\"", name)
	}
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		name = game.EffectiveNameOf(*effectstest.BattlefieldCardFor(g, bear))
	})
	if name != "Grizzly Bears" {
		t.Fatalf("after the turn the permanent is named %q", name)
	}
}

// The attack trigger: exile "Lightning Bolt", then 4 damage to any target
// whose name begins with L: Lisa is legal, Robert is not, and nor is a
// creature named for another letter.
func TestStetAttackExilesACardAndHitsATargetWithItsLetter(t *testing.T) {
	g, me, opp, stet := stetTable(t)
	lisa := g.Seats[2]
	bolt := effectstest.PushCatalogGraveyardCard(me, "Lightning Bolt", "Instant", effectstest.IncubBLightningBoltOracle, 0, 0)
	elves := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf", Power: 1, Toughness: 1})
	bear := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.DeclareAttack(t, g, opp.ID, stet)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SlChoose(t, g, me.ID, bolt)
	if z := g.FindCardZoneForEffect(bolt); z == nil || z.Kind != game.ZoneExile {
		t.Fatal("the picked card was not exiled")
	}
	pick := effectstest.PassUntilPickTarget(t, g, me.ID)
	if pick == nil {
		t.Fatal("the reflexive trigger asked for no target")
	}
	for _, bad := range []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}, {Kind: game.TargetCard, ID: bear}} {
		if err := g.ResolvePickTarget(pick.ID, me.ID, bad); err == nil {
			t.Fatalf("a target whose name does not begin with L was accepted: %+v", bad)
		}
	}
	_ = elves
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: lisa.ID}); err != nil {
		t.Fatalf("Lisa refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if lisa.Life != 36 {
		t.Fatalf("Lisa's life %d, want 36", lisa.Life)
	}
}

// "You may": no card picked, nothing exiled and no trigger.
func TestStetAttackMayExileNothing(t *testing.T) {
	g, me, opp, stet := stetTable(t)
	bolt := effectstest.PushCatalogGraveyardCard(me, "Lightning Bolt", "Instant", effectstest.IncubBLightningBoltOracle, 0, 0)
	effectstest.DeclareAttack(t, g, opp.ID, stet)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SlChoose(t, g, me.ID)
	if z := g.FindCardZoneForEffect(bolt); z == nil || z.Kind != game.ZoneGraveyard {
		t.Fatal("a card was exiled with none picked")
	}
	if pick := effectstest.PassUntilPickTarget(t, g, me.ID); pick != nil {
		t.Fatal("a trigger asked for a target with nothing exiled")
	}
}
