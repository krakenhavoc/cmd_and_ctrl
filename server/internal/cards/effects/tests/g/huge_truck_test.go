package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// huge_truck_test.go — Huge Truck and S82 seam S11-01's backup shares
// (game/backup_shares.go): the Truck gains, for good, what a backup ability
// shares with another creature it targets, keywords and a granted bundle
// alike, and nothing from a backup ability that targets its own creature.

const (
	hugeTruckOracle       = "1fc6eb23-45ab-42fd-820e-b5dd5dbaef80"
	hugeTruckValkyrie     = "8652d88f-edca-4235-b942-6e7467608de8"
	hugeTruckMirrorMaster = "6a871d70-a46d-4357-8c7d-876f7a004eb7"
)

func TestHugeTruckIsFull(t *testing.T) {
	spec, ok := effects.Lookup(hugeTruckOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("want Full with no caveats, got %v %v (registered %v)", spec.Completeness, spec.Caveats, ok)
	}
}

func hugeTruckTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	truck := effectstest.GaPut(g, me.ID, "Huge Truck", "Artifact — Vehicle", hugeTruckOracle)
	bear := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	return g, me, opp, truck, bear
}

func TestHugeTruckPermanentlyGainsTheKeywordsABackupAbilityShares(t *testing.T) {
	g, me, _, truck, bear := hugeTruckTable(t)
	effectstest.CastHoldCreatureNoResolve(t, g, "Boon-Bringer Valkyrie", "Creature — Angel Warrior", hugeTruckValkyrie, 4, 4)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CountersOn(g, bear, game.CounterPlusOne) != 1 {
		t.Fatal("the backup ability did not resolve onto the Bear")
	}
	for _, kw := range []string{"flying", "first strike", "lifelink"} {
		if !effectstest.EffectiveAbilitiesContain(t, g, truck, kw) {
			t.Errorf("the Truck lacks %s: %v", kw, effectstest.EffectiveAbilities(t, g, truck))
		}
	}
	effectstest.EndTurn(t, g)
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "lifelink") {
		t.Error("the Bear kept lifelink past end of turn")
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, truck, "lifelink") {
		t.Error("the Truck's gain ended with the turn; it is permanent")
	}
	_ = me
}

func TestHugeTruckGainsABackupAbilitysGrantedBundle(t *testing.T) {
	g, _, _, truck, bear := hugeTruckTable(t)
	own := len(game.AbilityRowsOf(effectstest.GaLayered(t, g, truck)))
	effectstest.CastHoldCreatureNoResolve(t, g, "Mirror-Style Master", "Creature — Human Warrior", hugeTruckMirrorMaster, 3, 3)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	before := len(game.AbilityRowsOf(effectstest.GaLayered(t, g, bear)))
	got := effectstest.GaLayered(t, g, truck)
	rows := game.AbilityRowsOf(got)
	if len(rows) != own+1 || before != 1 {
		t.Fatalf("the Truck has %d ability rows (own %d) and the Bear %d; both should carry the attack ability", len(rows), own, before)
	}
	effectstest.EndTurn(t, g)
	if n := len(game.AbilityRowsOf(effectstest.GaLayered(t, g, truck))); n != len(rows) {
		t.Errorf("the Truck has %d rows after the turn, want %d", n, len(rows))
	}
}

func TestHugeTruckGainsNothingWhenBackupTargetsItsOwnCreature(t *testing.T) {
	g, _, _, truck, _ := hugeTruckTable(t)
	valkyrie := effectstest.CastHoldCreatureNoResolve(t, g, "Boon-Bringer Valkyrie", "Creature — Angel Warrior", hugeTruckValkyrie, 4, 4)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, valkyrie)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CountersOn(g, valkyrie, game.CounterPlusOne) != 1 {
		t.Fatal("the backup ability did not resolve onto the Valkyrie")
	}
	if effectstest.EffectiveAbilitiesContain(t, g, truck, "lifelink") {
		t.Error("the Truck gained lifelink from a backup ability that shared nothing")
	}
}

func TestHugeTruckIgnoresAnOpponentsCreatureTargetedByBackup(t *testing.T) {
	g, _, opp, truck, _ := hugeTruckTable(t)
	theirs := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	effectstest.CastHoldCreatureNoResolve(t, g, "Boon-Bringer Valkyrie", "Creature — Angel Warrior", hugeTruckValkyrie, 4, 4)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.EffectiveAbilitiesContain(t, g, truck, "flying") {
		t.Error("the Truck gained flying from a backup ability aimed at an opponent's creature")
	}
}
