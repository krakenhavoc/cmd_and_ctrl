package testsav

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// battle_protector_changes_test.go — CR 310.11, 704.5x and 704.5y: a Siege
// whose protector has left the game, or has become the Siege's controller,
// gets a new protector, chosen by its controller.

const zealousConscriptsOracle = "1dae6f39-2cbd-485c-b190-017a26401fd4"

// karsusProtectedBy puts an imported Invasion of Karsus onto the battlefield
// under `owner`'s control with `protector` protecting it, and resolves its
// entry trigger.
func karsusProtectedBy(t *testing.T, g *game.Game, owner, protector *game.Player) uuid.UUID {
	t.Helper()
	id := enterKarsus(t, g, owner)
	effectstest.AnswerProtectorPrompt(t, g, owner.ID, protector.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func enterKarsus(t *testing.T, g *game.Game, owner *game.Player) uuid.UUID {
	t.Helper()
	id := effectstest.ImportToHand(effectstest.SiegeRow(effects.InvasionOfKarsusOracleID, "Invasion of Karsus",
		"Refraction Elemental", "{2}{R}{R}", "4", "Creature — Elemental", "4", "4"), owner)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: owner.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("move the Siege to the battlefield: %v", err)
	}
	return id
}

func seatsFromActive(g *game.Game) [4]*game.Player {
	var out [4]*game.Player
	for i := range out {
		out[i] = g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]
	}
	return out
}

func protectorPromptFor(g *game.Game, battle uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseProtector && c.Source == battle {
			return c
		}
	}
	return nil
}

func canAttackBattle(g *game.Game, who, battle uuid.UUID) bool {
	return slices.Contains(g.AttackTargetsForEffect(who), game.AttackTargetRef{Kind: game.AttackTargetBattle, ID: battle})
}

func TestSiegeGetsANewProtectorWhenItsProtectorLeavesTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	s := seatsFromActive(g)
	id := karsusProtectedBy(t, g, s[0], s[1])
	if err := g.Concede(s[1].ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}

	pc := protectorPromptFor(g, id)
	if pc == nil {
		t.Fatal("the protector left the game and nobody was asked for a new one")
	}
	if pc.Chooser != s[0].ID || !slices.Equal(sortedIDs(pc.PickTargetPlayers), sortedIDs([]uuid.UUID{s[2].ID, s[3].ID})) {
		t.Fatalf("prompt = chooser %v players %v, want the controller choosing between the two remaining opponents", pc.Chooser, pc.PickTargetPlayers)
	}
	if err := g.ResolveChooseProtector(pc.ID, s[0].ID, s[2].ID); err != nil {
		t.Fatalf("ResolveChooseProtector: %v", err)
	}
	if got := effectstest.BattlefieldCardFor(g, id).ProtectorPlayerID; got != s[2].ID {
		t.Errorf("protector = %v, want the newly chosen opponent", got)
	}
	if canAttackBattle(g, s[2].ID, id) || !canAttackBattle(g, s[0].ID, id) || !canAttackBattle(g, s[3].ID, id) {
		t.Error("everyone but the new protector should be able to attack the Siege")
	}
	if protectorPromptFor(g, id) != nil {
		t.Error("the protector was asked for again")
	}
}

// A player who leaves while the entry's own prompt is open is no longer an
// answer to it.
func TestOpenProtectorPromptStopsOfferingAPlayerWhoLeft(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	s := seatsFromActive(g)
	id := enterKarsus(t, g, s[0])
	if err := g.Concede(s[1].ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	pc := protectorPromptFor(g, id)
	if pc == nil {
		t.Fatal("the entry's protector prompt went away")
	}
	if slices.Contains(pc.PickTargetPlayers, s[1].ID) || len(pc.PickTargetPlayers) != 2 {
		t.Errorf("options = %v, want the two opponents still in the game", pc.PickTargetPlayers)
	}
}

// Zealous Conscripts takes a Siege its controller protects. Only an opponent
// of a Siege's controller can protect it (CR 310.12a), so the new controller
// chooses one, and may then attack it. When it goes back the thief is an
// opponent again, so whoever was chosen stays, unless that was the owner.
func TestSiegeStolenByItsProtectorGetsANewProtector(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	s := seatsFromActive(g)
	owner, thief := s[1], s[0]
	id := karsusProtectedBy(t, g, owner, thief)

	effectstest.CastCatalogSpell(t, g, "Zealous Conscripts", "Creature — Human Warrior", zealousConscriptsOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: id}); err != nil {
				t.Fatalf("target the Siege: %v", err)
			}
			break
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.BattlefieldCardFor(g, id).Controller; got != thief.ID {
		t.Fatalf("controller = %v, want the thief", got)
	}
	effectstest.AnswerProtectorPrompt(t, g, thief.ID, owner.ID)
	if !canAttackBattle(g, thief.ID, id) || canAttackBattle(g, owner.ID, id) {
		t.Error("the thief may attack the Siege and its new protector may not")
	}

	// The Siege goes back at end of turn, protected by its own controller,
	// who chooses again.
	turn := g.Turn.Seq
	for i := 0; i < 30 && g.Turn.Seq == turn && protectorPromptFor(g, id) == nil; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.AnswerProtectorPrompt(t, g, owner.ID, s[2].ID)
	if got := effectstest.BattlefieldCardFor(g, id).ProtectorPlayerID; got != s[2].ID {
		t.Errorf("protector = %v, want the owner's new choice", got)
	}
}

func sortedIDs(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	slices.Sort(out)
	return out
}
