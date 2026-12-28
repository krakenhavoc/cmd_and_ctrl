package aiseat_test

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestABotAndAPersonAttackAsOneTeam is #9339: in Two-Headed Giant a person
// sends their attack as one declare_attackers and a bot declares one
// creature at a time. Whichever of them is the first player, both attack
// and the combat ends (CR 805.10b).
func TestABotAndAPersonAttackAsOneTeam(t *testing.T) {
	for name, pol := range map[string]aiseat.Policy{"heuristic": heuristic.New(), "aggressive": aggressive()} {
		for _, person := range []int{0, 1} {
			g := game.NewGame()
			for range 4 {
				if _, err := g.AddPlayer("Bot", monoRedDeck(uuid.Nil)); err != nil {
					t.Fatal(err)
				}
			}
			on := true
			if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
				t.Fatal(err)
			}
			if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
				t.Fatal(err)
			}
			for _, p := range g.Seats {
				if err := g.KeepHand(p.ID); err != nil {
					t.Fatal(err)
				}
			}
			var theirs []uuid.UUID
			for range 2 {
				theirs = append(theirs, limitPush(g, g.Seats[person], "Ogre", "Creature — Ogre", "", 5, 5))
				limitPush(g, g.Seats[1-person], "Ogre", "Creature — Ogre", "", 5, 5)
			}
			declared := false
			driveOneCombatWatching(t, g, pol, func() {
				if declared || g.Turn.Step != game.StepDeclareAttackers || g.Turn.PriorityHolder != person {
					return
				}
				declared = true
				decls := []game.AttackDeclaration{
					{Attacker: theirs[0], Target: g.Seats[2].ID}, {Attacker: theirs[1], Target: g.Seats[2].ID},
				}
				if _, err := g.DeclareAttackers(decls); err != nil {
					t.Fatalf("%s, person in seat %d: declare_attackers: %v", name, person, err)
				}
			})
			by := map[uuid.UUID]int{}
			for _, ev := range g.Events {
				if ev.Kind == game.EventAttack {
					by[ev.Actor]++
				}
			}
			if by[g.Seats[person].ID] != 2 || by[g.Seats[1-person].ID] != 2 {
				t.Errorf("%s, person in seat %d: the person attacked with %d and the bot with %d, want 2 each",
					name, person, by[g.Seats[person].ID], by[g.Seats[1-person].ID])
			}
		}
	}
}
