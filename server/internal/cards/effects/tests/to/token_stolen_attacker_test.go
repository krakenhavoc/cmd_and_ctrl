package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_stolen_attacker_test.go — the ruling on Crafty Cutpurse: "If a token
// would be created tapped and attacking, but the token's controller isn't an
// attacking player, that token is created tapped but not attacking. If a token
// would be created blocking a creature, but the token's controller isn't a
// defending player, that token is created but isn't blocking."

const tsaCutpurseID = "2ef53e18-0baf-4eee-b671-4c19b464cbfb"

func tsaCutpurse(t *testing.T, g *game.Game, thief uuid.UUID) {
	t.Helper()
	effectstest.CastFlashPermanentInPlace(t, g, thief, "Crafty Cutpurse", "Creature — Human Pirate", tsaCutpurseID)
	effectstest.TctSettle(t, g, thief)
}

func TestStolenAttackingTokensAreNotAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, thief := g.Seats[0], g.Seats[1]
	garrison := tamlPut(g, me.ID, tamlGarrison, "Hanweir Garrison", 2, 3)
	effectstest.AdvanceToMain(t, g)
	tsaCutpurse(t, g, thief.ID)
	effectstest.Pr7bAttack(t, g, thief.ID, garrison)
	tamlSettle(t, g, me.ID)

	humans := tamlNamed(g, thief.ID, "Human")
	if len(humans) != 2 {
		t.Fatalf("the Cutpurse's controller has %d Humans, want 2", len(humans))
	}
	for _, c := range humans {
		if !c.Tapped || c.AttackingTarget != uuid.Nil {
			t.Errorf("Human tapped=%v attacking=%v, want tapped and not attacking its own controller", c.Tapped, c.AttackingTarget)
		}
	}
	life := thief.Life
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if got := life - thief.Life; got != 2 {
		t.Errorf("the defending player lost %d life, want the Garrison's 2", got)
	}
}

// "Crafty Cutpurse's replacement effect is applied before any other
// replacement effects that would also modify how the token enters the
// battlefield. For example, if an opponent controls Anointed Procession, your
// Crafty Cutpurse's effect applies before that of Anointed Procession and you
// won't get twice as many tokens."
func TestStolenTokensAreNotDoubledByTheirMakersDoubler(t *testing.T) {
	for _, c := range []struct {
		name         string
		thiefDoubles bool
		want         int
	}{{"the maker's Parallel Lives", false, 2}, {"the thief's Parallel Lives", true, 4}} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, thief := g.Seats[0], g.Seats[1]
			owner := me.ID
			if c.thiefDoubles {
				owner = thief.ID
			}
			effectstest.PushTokenReplacementCard(g, effectstest.ParallelLivesOracle, "Parallel Lives", "Enchantment", owner)
			effectstest.AdvanceToMain(t, g)
			tsaCutpurse(t, g, thief.ID)
			effectstest.MakeTokens(t, g, me.ID, effects.TokenCard("1/1 white Soldier"), 2)
			for _, p := range g.PendingChoices {
				if p != nil {
					t.Fatalf("%s was asked %s: the Cutpurse goes first, with nothing to choose", p.Kind, p.Reason)
				}
			}
			if n := len(tamlNamed(g, thief.ID, "Soldier")); n != c.want {
				t.Errorf("the thief has %d Soldiers, want %d", n, c.want)
			}
		})
	}
}

func TestStolenBlockingTokenIsNotBlocking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, foe := g.Seats[0], g.Seats[1]
	brimaz := tamlPut(g, foe.ID, tamlBrimaz, "Brimaz, King of Oreskos", 3, 4)
	attacker := effectstest.SeedCreature(g, "Bear", me.ID)
	effectstest.AdvanceToMain(t, g)
	tsaCutpurse(t, g, me.ID)
	effectstest.Pr7bAttack(t, g, foe.ID, attacker)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{brimaz: attacker})
	effectstest.TctSettle(t, g, foe.ID)

	cats := tamlNamed(g, me.ID, "Cat Soldier")
	if len(cats) != 1 {
		t.Fatalf("the Cutpurse's controller has %d Cat Soldiers, want 1", len(cats))
	}
	if cats[0].BlockingTarget != uuid.Nil {
		t.Error("the Cat Soldier is blocking its own controller's creature")
	}
}
