package testsi

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const interrogationRobotOracle = "9cf93bd7-b1b4-4044-aa48-595e9537ee5d"

type robotPool struct{ cards []game.Card }

func (p robotPool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p robotPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func robotActivate(t *testing.T, g *game.Game, me *game.Player, robot uuid.UUID) *game.PendingChoice {
	t.Helper()
	fodder := effectstest.HandSpell(me, "Spare Card", "Sorcery", "{9}")
	effectstest.B16Activate(t, g, me.ID, robot, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{fodder}})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatal("the Robot asks for a name")
	}
	return c
}

func robotLabels(c *game.PendingChoice) []string {
	var out []string
	for _, o := range c.PickOptions {
		out = append(out, o.Label)
	}
	return out
}

// The first activation offers all five names; choosing What makes a copy
// of the split card whose cast opens only the What half. The second
// activation of the same Robot no longer offers What.
func TestInterrogationRobotCopiesTheNamedHalfAndRemembersIt(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = robotPool{cards: []game.Card{{
		OracleID: "adfe1b07-dd82-4c39-a7a6-ded0b1c39761", Name: "Who // What // When // Where // Why",
		TypeLine: "Instant // Instant // Instant // Instant // Instant", ManaCost: "{X}{W} // {2}{R} // {2}{U} // {3}{B}{R} // {1}{G}",
	}}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	robot := effectstest.PushCatalogPermanent(g, me.ID, "Interrogation Robot", "Artifact Creature — Construct", interrogationRobotOracle, false)

	c := robotActivate(t, g, me, robot)
	if got := robotLabels(c); !slices.Equal(got, []string{"Who", "What", "When", "Where", "Why"}) {
		t.Fatalf("names = %v, want all five", got)
	}
	if err := g.ResolveOptionPick(c.ID, me.ID, 1); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	var copyID uuid.UUID
	if me.Sideboard == nil {
		t.Fatal("no copy was made outside the game")
	}
	for _, card := range me.Sideboard.Cards {
		if card.OracleID == "adfe1b07-dd82-4c39-a7a6-ded0b1c39761" {
			copyID = card.InstanceID
		}
	}
	if copyID == uuid.Nil {
		t.Fatal("a copy of Who // What // When // Where // Why is made outside the game")
	}
	var perm *game.CastPermission
	for i := range me.CastPermissions {
		for _, ref := range me.CastPermissions[i].Cards {
			if ref.ID == copyID {
				perm = &me.CastPermissions[i]
			}
		}
	}
	if perm == nil || !slices.Equal(perm.Faces, []int{1}) {
		t.Fatalf("permission = %+v, want the What face (1) only", perm)
	}
	if perm.Cost != "" {
		t.Errorf("the copy costs %q; you still pay its costs", perm.Cost)
	}
	effectstest.DeclineResolutionCasts(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)

	effectstest.FindBattlefieldCardForTest(g, robot).Tapped = false
	c = robotActivate(t, g, me, robot)
	if got := robotLabels(c); !slices.Equal(got, []string{"Who", "When", "Where", "Why"}) {
		t.Fatalf("names = %v, want What gone", got)
	}
}
