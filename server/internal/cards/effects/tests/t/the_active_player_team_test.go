package testst

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_active_player_team_test.go: CR 805.9 at a Two-Headed Giant table
// (ADR 0248 §7, checked against the pinned CR, 2026-09-25): "Any ability
// that refers to the 'active player' refers to one specific active
// player, not to all of the active players. The ability's controller
// chooses which one the ability refers to at the time its effect is
// applied." Team 1 is seats 0 (primary, the active seat) and 1; team 2 is
// seats 2 and 3.

const (
	tapMaddeningImp = "97dea59e-2090-4653-9ed9-86820a20605f"
	tapBelbe        = "f1c303d8-6d77-4bc6-82d1-2a409a6f2cfd"
	tapNettlingImp  = "c58dfcbf-49e6-4ef0-bd31-ebd81b0cfa41"
)

func tapTwoHeadedGiantTable(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("setup: seat %d starts, want 0", g.Turn.ActiveSeat)
	}
	return g
}

func tapMustAttack(g *game.Game, id uuid.UUID) bool {
	for _, e := range g.ScopedEffects {
		for _, m := range e.Mods {
			if m.Kind != game.ModAddAttackRequirement {
				continue
			}
			for _, a := range e.Affected {
				if a.ID == id {
					return true
				}
			}
		}
	}
	return false
}

func tapActivePlayerPrompt(t *testing.T, g *game.Game, chooser uuid.UUID) *game.PendingChoice {
	t.Helper()
	c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
	if c == nil {
		t.Fatal("no prompt asked which active player the ability refers to")
	}
	if c.Chooser != chooser || len(c.PickOptions) != 2 {
		t.Fatalf("prompt: chooser %v with %d options; want the ability's controller choosing between the two active players", c.Chooser, len(c.PickOptions))
	}
	return c
}

func tapPick(t *testing.T, g *game.Game, c *game.PendingChoice, player uuid.UUID) {
	t.Helper()
	for i, o := range c.PickOptions {
		if o.Player == player {
			if err := g.ResolveOptionPick(c.ID, c.Chooser, i); err != nil {
				t.Fatalf("ResolveOptionPick: %v", err)
			}
			return
		}
	}
	t.Fatalf("player %v is not an option", player)
}

// Nettling Imp's "target non-Wall creature the active player has
// controlled continuously since the beginning of the turn" admits the
// second active player's creature: choosing it chooses the active player.
// Before, only the active seat's creatures were legal targets.
func TestCR8059NettlingImpMayTargetEitherActivePlayersCreature(t *testing.T) {
	g := tapTwoHeadedGiantTable(t)
	s := g.Seats
	imp := effectstest.PushCatalogPermanent(g, s[2].ID, "Nettling Imp", "Creature — Imp", tapNettlingImp, false)
	bear := effectstest.ApaPush(g, s[1].ID, s[1].ID, effectstest.ApaCreature("Teammate's Bear", "", 2, 2))
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if err := g.ActivateCatalogAbility(s[2].ID, imp, 0, game.ActivateAbilityParams{Targets: effectstest.LtCardTarget(bear)}); err != nil {
		t.Fatalf("activate at the second active player's creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !tapMustAttack(g, bear) {
		t.Error("the second active player's creature was not required to attack")
	}
}

// Maddening Imp's "Non-Wall creatures the active player controls attack
// this turn if able" asks its controller which active player, and only
// that player's creatures are forced.
func TestCR8059MaddeningImpsControllerChoosesTheActivePlayer(t *testing.T) {
	g := tapTwoHeadedGiantTable(t)
	s := g.Seats
	imp := effectstest.PushCatalogPermanent(g, s[2].ID, "Maddening Imp", "Creature — Imp", tapMaddeningImp, false)
	primary := effectstest.ApaPush(g, s[0].ID, s[0].ID, effectstest.ApaCreature("Primary's Bear", "", 2, 2))
	mate := effectstest.ApaPush(g, s[1].ID, s[1].ID, effectstest.ApaCreature("Teammate's Bear", "", 2, 2))
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	if err := g.ActivateCatalogAbility(s[2].ID, imp, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	tapPick(t, g, tapActivePlayerPrompt(t, g, s[2].ID), s[1].ID)
	if !tapMustAttack(g, mate) {
		t.Error("the chosen active player's creature was not forced to attack")
	}
	if tapMustAttack(g, primary) {
		t.Error("the other active player's creature was forced too: the ability refers to one active player")
	}
}

// Belbe's "the active player adds {C}{C} for each of your opponents who
// lost life this turn": Belbe's controller chooses which active player
// gets the mana.
func TestCR8059BelbesControllerChoosesWhichActivePlayerAddsTheMana(t *testing.T) {
	g := tapTwoHeadedGiantTable(t)
	s := g.Seats
	effectstest.PushCatalogPermanent(g, s[0].ID, "Belbe, Corrupted Observer", "Legendary Creature — Phyrexian Zombie Advisor", tapBelbe, false)
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(uuid.New(), s[2].ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	tapPick(t, g, tapActivePlayerPrompt(t, g, s[0].ID), s[1].ID)
	// Seat 2 lost life. Seat 3's total moved with the team's, but life
	// loss happens to each player individually (CR 810.9), so one
	// opponent lost life: {C}{C}.
	if got := s[1].ManaPool.Total(); got != 2 {
		t.Errorf("the chosen active player has %d colorless mana, want 2", got)
	}
	if got := s[0].ManaPool.Total(); got != 0 {
		t.Errorf("the other active player has %d colorless mana, want 0", got)
	}
}

// At a free-for-all table nothing is asked: Maddening Imp forces the
// active player's creatures at once, as before.
func TestMaddeningImpAsksNothingAtAFreeForAllTable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	s := g.Seats
	imp := effectstest.PushCatalogPermanent(g, s[1].ID, "Maddening Imp", "Creature — Imp", tapMaddeningImp, false)
	bear := effectstest.ApaPush(g, s[0].ID, s[0].ID, effectstest.ApaCreature("Bear", "", 2, 2))
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	if err := g.ActivateCatalogAbility(s[1].ID, imp, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick); c != nil {
		t.Fatalf("a free-for-all table was asked %+v", c)
	}
	if !tapMustAttack(g, bear) {
		t.Error("the active player's creature was not forced to attack")
	}
}
