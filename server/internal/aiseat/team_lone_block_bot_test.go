package aiseat_test

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestBotTeamsFinishABlockWithTobysBeast is #9159: in Two-Headed Giant the
// Beast token that can't block alone may block with a teammate's creature
// (CR 805.10d). Whoever holds it, and whether or not the teammate has a
// creature, the bots finish the combat and it never blocks alone.
func TestBotTeamsFinishABlockWithTobysBeast(t *testing.T) {
	policies := map[string]aiseat.Policy{
		"heuristic":   heuristic.New(),
		"aggressive":  aggressive(),
		"beast-first": beastFirst{},
	}
	for name, pol := range policies {
		for _, holder := range []int{2, 3} {
			for _, bear := range []bool{false, true} {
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
				limitPush(g, g.Seats[0], "Ogre", "Creature — Ogre", "", 3, 3)
				limitPush(g, g.Seats[0], "Ogre", "Creature — Ogre", "", 3, 3)
				beast := limitPush(g, g.Seats[holder], "Beast", "Token Creature — Beast", "", 4, 4)
				g.WithWriteLock(func() {
					for i := range g.Battlefield.Cards {
						if c := &g.Battlefield.Cards[i]; c.InstanceID == beast {
							c.TokenKey = game.TokenKey("beast-not-alone")
						}
					}
				})
				if bear {
					limitPush(g, g.Seats[5-holder], "Bear", "Creature — Bear", "", 2, 2)
				}
				joined := false
				driveOneCombatWatching(t, g, pol, func() {
					if g.Turn.Step != game.StepDeclareBlockers ||
						g.BlockDeclarationStatusOf(g.Seats[2].ID) != game.BlockDeclarationDeclared ||
						g.BlockDeclarationStatusOf(g.Seats[3].ID) != game.BlockDeclarationDeclared {
						return
					}
					blockers, beastBlocks := 0, false
					for i := range g.Battlefield.Cards {
						if c := &g.Battlefield.Cards[i]; c.BlockingTarget != uuid.Nil {
							blockers++
							beastBlocks = beastBlocks || c.InstanceID == beast
						}
					}
					if beastBlocks && blockers < 2 {
						t.Fatalf("%s, holder %d, bear %v: the Beast blocks alone", name, holder, bear)
					}
					joined = joined || beastBlocks
				})
				if name == "aggressive" && joined != bear {
					t.Errorf("%s, holder %d, bear %v: the Beast blocked: %v", name, holder, bear, joined)
				}
			}
		}
	}
}
