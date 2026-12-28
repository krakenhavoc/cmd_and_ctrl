package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_team_block_declaration_9085_test.go: #9085. The defending team
// declares its blocks together (CR 805.10d), so "attacks and isn't
// blocked" waits for both players' declarations.

const (
	tb9085Bandit = "dadae60e-b91e-435f-85e0-518dfa419530"
	tb9085Seifer = "417b9d9c-0a67-4554-a275-a6ae15a04bfb"
)

// tb9085Triggers counts the source's triggers, queued or on the stack.
func tb9085Triggers(g *game.Game, source uuid.UUID) int {
	n := effectstest.TriggersOnStackFrom(g, source)
	for _, item := range g.PendingTriggers {
		if item != nil && item.SourceCardID == source {
			n++
		}
	}
	return n
}

// tb9085Case is one way a team declares: which of its players is attacked,
// who has a creature that may block, and whether the teammate blocks.
type tb9085Case struct {
	name           string
	attacked       int
	attackedBlocks bool // the attacked player has a possible blocker
	mateBlocks     bool // the teammate blocks the attacker
	mateHas        bool // the teammate has a possible blocker
	mateFirst      bool // the teammate finishes before the attacked player
}

var tb9085Cases = []tb9085Case{
	{"no blocker, the teammate blocks", 0, false, true, true, false},
	{"a blocker, the teammate blocks", 0, true, true, true, false},
	{"a blocker, the teammate blocks first", 0, true, true, true, true},
	{"no blocker, nobody blocks", 0, false, false, true, false},
	{"a blocker, nobody blocks", 0, true, false, true, false},
	{"a blocker, the teammate finishes first, nobody blocks", 0, true, false, true, true},
	{"a blocker, the teammate has none", 0, true, false, false, false},
	{"neither has a blocker", 0, false, false, false, false},
	{"the second player attacked, no blocker, the teammate blocks", 1, false, true, true, false},
	{"the second player attacked, a blocker, the teammate blocks", 1, true, true, true, false},
	{"the second player attacked, no blocker, nobody blocks", 1, false, false, true, false},
	{"the second player attacked, a blocker, nobody blocks", 1, true, false, true, false},
	{"the second player attacked, a blocker, the teammate has none", 1, true, false, false, false},
}

// tb9085Declare runs the case's attack and blocks. `early` is called while
// one of the team's declarations is still pending.
func tb9085Declare(t *testing.T, g *game.Game, theirs []*game.Player, attacker uuid.UUID, tc tb9085Case, early func(when string)) {
	t.Helper()
	attacked, mate := theirs[tc.attacked], theirs[1-tc.attacked]
	var wall uuid.UUID
	if tc.attackedBlocks {
		effectstest.B12Creature(g, attacked.ID, "Idle Wall", "Creature — Wall", 0, 5)
	}
	if tc.mateHas {
		wall = effectstest.B12Creature(g, mate.ID, "Teammate's Wall", "Creature — Wall", 0, 5)
	}
	effectstest.AttackInto(t, g, map[uuid.UUID]uuid.UUID{attacker: attacked.ID})
	pending := func(p *game.Player) bool {
		return g.BlockDeclarationStatusOf(p.ID) == game.BlockDeclarationPending
	}
	if pending(attacked) != tc.attackedBlocks || pending(mate) != tc.mateHas {
		t.Fatalf("setup: pending %v and %v", pending(attacked), pending(mate))
	}
	if pending(attacked) || pending(mate) {
		early("as the step begins")
	}
	order := []*game.Player{attacked, mate}
	if tc.mateFirst {
		order = []*game.Player{mate, attacked}
	}
	for _, p := range order {
		if !pending(p) {
			continue
		}
		if p == mate && tc.mateBlocks {
			if err := g.DeclareBlocker(wall, attacker); err != nil {
				t.Fatalf("the teammate's block: %v", err)
			}
		}
		if err := g.FinishBlocks(p.ID); err != nil {
			t.Fatalf("FinishBlocks: %v", err)
		}
		if pending(attacked) || pending(mate) {
			early("after the first player finished")
		}
	}
}

func TestCovetedJewelWaitsForTheTeamsBlocks(t *testing.T) {
	for _, tc := range tb9085Cases {
		t.Run(tc.name, func(t *testing.T) {
			g, ours, theirs, _ := tp8955Table(t, "", "")
			controller := theirs[tc.attacked]
			jewel := effectstest.B12Push(g, controller.ID, "Coveted Jewel", "Artifact", effectstest.CovetedJewelOracle, 0, 0)
			attacker := effectstest.B12Creature(g, ours[0].ID, "Attacker", "Creature — Ogre", 3, 3)
			hand := ours[0].Hand.Size()
			tb9085Declare(t, g, theirs, attacker, tc, func(when string) {
				if n := tb9085Triggers(g, jewel); n != 0 {
					t.Errorf("%s the Jewel has triggered %d times, want 0", when, n)
				}
			})
			want, cards, owner := 1, 3, ours[0].ID
			if tc.mateBlocks {
				want, cards, owner = 0, 0, controller.ID
			}
			if n := tb9085Triggers(g, jewel); n != want {
				t.Errorf("the Jewel triggered %d times, want %d", n, want)
			}
			tp8955Settle(t, g)
			if n := ours[0].Hand.Size() - hand; n != cards {
				t.Errorf("the attacking player drew %d, want %d", n, cards)
			}
			if tp8955Controller(g, jewel) != owner {
				t.Error("the Jewel is with the wrong player")
			}
		})
	}
}

// Stinkdrinker Bandit watches EventAttacksUnblocked.
func TestStinkdrinkerBanditWaitsForTheTeamsBlocks(t *testing.T) {
	for _, tc := range tb9085Cases {
		t.Run(tc.name, func(t *testing.T) {
			g, ours, theirs, _ := tp8955Table(t, "", "")
			bandit := effectstest.B12Push(g, ours[0].ID, "Stinkdrinker Bandit", "Creature — Goblin Rogue", tb9085Bandit, 2, 1)
			tb9085Declare(t, g, theirs, bandit, tc, func(when string) {
				if n := tb9085Triggers(g, bandit); n != 0 {
					t.Errorf("%s the Bandit has triggered %d times, want 0", when, n)
				}
			})
			want := 1
			if tc.mateBlocks {
				want = 0
			}
			if n := tb9085Triggers(g, bandit); n != want {
				t.Errorf("the Bandit triggered %d times, want %d", n, want)
			}
			named := 0
			for _, ev := range g.EventsThisTurn() {
				if ev.Kind == game.EventAttacksUnblocked {
					named++
					if ev.Actor != theirs[tc.attacked].ID || ev.CardID != bandit {
						t.Errorf("the event names %s and %s, want the attacked player and the Bandit", ev.Actor, ev.CardID)
					}
				}
			}
			if named != want {
				t.Errorf("%d EventAttacksUnblocked, want %d", named, want)
			}
		})
	}
}

// Both players attacked: only the Jewel whose controller's attacker got
// through triggers, whoever blocked the other.
func TestCovetedJewelsWithBothTeammatesAttacked(t *testing.T) {
	g, ours, theirs, _ := tp8955Table(t, "", "")
	var jewels, attackers []uuid.UUID
	for i, p := range theirs {
		jewels = append(jewels, effectstest.B12Push(g, p.ID, "Coveted Jewel", "Artifact", effectstest.CovetedJewelOracle, 0, 0))
		attackers = append(attackers, effectstest.B12Creature(g, ours[i].ID, "Attacker", "Creature — Ogre", 3, 3))
	}
	first := effectstest.B12Creature(g, theirs[0].ID, "First Wall", "Creature — Wall", 0, 5)
	second := effectstest.B12Creature(g, theirs[1].ID, "Second Wall", "Creature — Wall", 0, 5)
	effectstest.AttackInto(t, g, map[uuid.UUID]uuid.UUID{attackers[0]: theirs[0].ID, attackers[1]: theirs[1].ID})
	if err := g.FinishBlocks(theirs[0].ID); err != nil {
		t.Fatal(err)
	}
	if a, b := tb9085Triggers(g, jewels[0]), tb9085Triggers(g, jewels[1]); a != 0 || b != 0 {
		t.Errorf("with the second player declaring the Jewels triggered %d and %d times, want 0 and 0", a, b)
	}
	if err := g.DeclareBlocker(first, attackers[0]); err == nil {
		t.Error("a player who finished could still block")
	}
	if err := g.DeclareBlocker(second, attackers[0]); err != nil {
		t.Fatal(err)
	}
	if err := g.FinishBlocks(theirs[1].ID); err != nil {
		t.Fatal(err)
	}
	if a, b := tb9085Triggers(g, jewels[0]), tb9085Triggers(g, jewels[1]); a != 0 || b != 1 {
		t.Errorf("the Jewels triggered %d and %d times, want 0 and 1", a, b)
	}
}

// One blocker from each teammate is two blockers (CR 509.3e), because the
// team's blocks are declared together.
func TestSeiferSeesTheTeamsTwoBlockers(t *testing.T) {
	g, ours, theirs, _ := tp8955Table(t, "", "")
	seifer := effectstest.B12Push(g, ours[0].ID, "Seifer, Balamb Rival", "Legendary Creature — Human Mercenary", tb9085Seifer, 3, 3)
	attacker := effectstest.B12Creature(g, ours[0].ID, "Attacker", "Creature — Ogre", 3, 3)
	var walls []uuid.UUID
	for _, p := range theirs {
		walls = append(walls, effectstest.B12Creature(g, p.ID, "Wall", "Creature — Wall", 0, 5))
	}
	effectstest.DeclareAttack(t, g, theirs[0].ID, attacker)
	tp8955Settle(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	for i, p := range theirs {
		if err := g.DeclareBlocker(walls[i], attacker); err != nil {
			t.Fatal(err)
		}
		if err := g.FinishBlocks(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	if n := tb9085Triggers(g, seifer); n != 1 {
		t.Errorf("Seifer triggered %d times, want 1", n)
	}
}
