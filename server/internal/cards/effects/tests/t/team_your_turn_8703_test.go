package testst

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// team_your_turn_8703_test.go: a card's "your turn" covers both teammates
// under shared team turns (#8703; CR 805.4a, ADR 0248 §7).

const (
	yt8703PriceOfGlory = "35064a72-c052-496f-8f1a-6dbc5e617d3f"
	yt8703HardyVeteran = "fc112282-bc40-4b91-ac5f-ae49db1dabb8"
	yt8703MindStone    = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
)

// yt8703EmperorTable is a started Emperor game: teams, but each player
// takes their own turn (CR 809.4). Seat 1, an emperor, is active.
func yt8703EmperorTable(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Emperor: &on}); err != nil {
		t.Fatal(err)
	}
	for i := range game.EmperorSeats {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatal(err)
	}
	for i := range g.Seats {
		if err := g.KeepHand(g.Seats[(g.StartingSeat+i)%len(g.Seats)].ID); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func yt8703Sides(t *testing.T, g *game.Game) (active, mate, opp *game.Player) {
	t.Helper()
	active = g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		switch {
		case mate == nil && g.AreTeammates(active.ID, p.ID):
			mate = p
		case opp == nil && g.IsOpponent(active.ID, p.ID):
			opp = p
		}
	}
	if mate == nil || opp == nil {
		t.Fatal("no teammate or opponent at the table")
	}
	return active, mate, opp
}

func TestYourTurnOnACardCoversBothTeammates(t *testing.T) {
	castable := func(oracle string) func(*game.Game, uuid.UUID) bool {
		return func(g *game.Game, p uuid.UUID) bool {
			d := game.CatalogLookupComposite(oracle)
			if d == nil || d.CastCondition == nil {
				t.Fatalf("%s has no cast condition", oracle)
			}
			return d.CastCondition(g, p, game.Card{})
		}
	}
	rows := []struct {
		name string
		step game.Step
		is   func(g *game.Game, p uuid.UUID) bool
	}{
		{"IsYourTurn", game.StepUpkeep, effects.IsYourTurn},
		{"IsActivePlayer", game.StepUpkeep, effects.IsActivePlayer},
		{"your main phase", game.StepPrecombatMain, effects.B14InYourMainPhase},
		{"your first three turns", game.StepUpkeep, effects.CmdrB1IsYourFirstThreeTurns},
		{"Seedtime", game.StepUpkeep, castable("3ba50802-57d0-450e-9e2f-a46a09d2f6bb")},
		{"Camouflage", game.StepDeclareAttackers, castable("9cf44db4-627a-4197-9588-6da72e41f03d")},
		{"Savage Beating", game.StepBeginCombat, castable("89d1cd45-8148-4396-a9b8-e0f495e94b5b")},
		{"Melee", game.StepBeginCombat, castable("93fc1ff8-6ef0-42a2-b090-ba95b6f3c98e")},
	}
	for _, table := range []struct {
		name     string
		g        *game.Game
		mateTurn bool
	}{{"Two-Headed Giant", tapTwoHeadedGiantTable(t), true}, {"Emperor", yt8703EmperorTable(t), false}} {
		g := table.g
		active, mate, opp := yt8703Sides(t, g)
		g.WithWriteLock(func() {
			for _, row := range rows {
				g.Turn.Step = row.step
				got := []bool{row.is(g, active.ID), row.is(g, mate.ID), row.is(g, opp.ID)}
				if want := []bool{true, table.mateTurn, false}; !slices.Equal(got, want) {
					t.Errorf("%s, %s: [active teammate opponent] = %v, want %v", table.name, row.name, got, want)
				}
			}
		})
	}
}

// "As long as it's your turn" pumps a teammate's creature on the team's
// turn, and not on the other team's.
func TestAsLongAsItsYourTurnOnATeammatesCreature(t *testing.T) {
	g := tapTwoHeadedGiantTable(t)
	_, mate, opp := yt8703Sides(t, g)
	toughness := func(id uuid.UUID) int {
		_, n := effectstest.PtOf(t, g, id)
		return n
	}
	theirs := effectstest.B12Push(g, mate.ID, "Hardy Veteran", "Creature — Human Warrior", yt8703HardyVeteran, 2, 2)
	other := effectstest.B12Push(g, opp.ID, "Hardy Veteran", "Creature — Human Warrior", yt8703HardyVeteran, 2, 2)
	if a, b := toughness(theirs), toughness(other); a != 4 || b != 2 {
		t.Errorf("on the team's turn: teammate's toughness %d, opponent's %d, want 4 and 2", a, b)
	}
	if err := g.PassTurn(); err != nil {
		t.Fatal(err)
	}
	if a, b := toughness(theirs), toughness(other); a != 2 || b != 4 {
		t.Errorf("on the other team's turn: teammate's toughness %d, opponent's %d, want 2 and 4", a, b)
	}
}

// Price of Glory destroys the land only of a player whose turn it is not:
// neither active player's.
func TestPriceOfGloryOnATeamsTurn(t *testing.T) {
	for i, want := range []int{0, 0, 1, 1} {
		g := tapTwoHeadedGiantTable(t)
		price := effectstest.B12Push(g, g.Seats[0].ID, "Price of Glory", "Enchantment", yt8703PriceOfGlory, 0, 0)
		land := effectstest.PushLandFor(g, g.Seats[i].ID, "Island", "Basic Land — Island")
		if err := g.ActivateManaAbility(g.Seats[i].ID, land, 0, game.ManaAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		if got := effectstest.TriggersOnStackFrom(g, price); got != want {
			t.Errorf("seat %d tapped a land: %d triggers, want %d", i, got, want)
		}
	}
}

// The auto-tapper's toll reads the same turn: a teammate has no reason to
// spend the Mind Stone first, an opponent does.
func TestPriceOfGloryTollOnATeamsTurn(t *testing.T) {
	for i, wantRock := range []bool{false, false, true, true} {
		g := tapTwoHeadedGiantTable(t)
		p := g.Seats[i]
		effectstest.B12Push(g, g.Seats[0].ID, "Price of Glory", "Enchantment", yt8703PriceOfGlory, 0, 0)
		effectstest.PushLandFor(g, p.ID, "Island", "Basic Land — Island")
		rock := effectstest.PushCatalogPermanent(g, p.ID, "Mind Stone", "Artifact", yt8703MindStone, false)
		cost, err := game.ParseCost("{1}")
		if err != nil {
			t.Fatal(err)
		}
		plan, ok := g.AutoTapForCost(p.ID, cost, 0)
		if !ok {
			t.Fatalf("seat %d: {1} unpayable", i)
		}
		if got := slices.Contains(plan, rock); got != wantRock {
			t.Errorf("seat %d: the plan taps the Mind Stone = %v, want %v", i, got, wantRock)
		}
	}
}

// Turn.ActiveSeat names only the active team's primary player, so a
// player compared with it is wrong for their teammate. A card asks
// effects.IsYourTurn.
func TestNoCardComparesAPlayerWithTheActiveSeat(t *testing.T) {
	bad := regexp.MustCompile(`Seats\[(g|ctx\.Game|q\.Game)\.Turn\.ActiveSeat\]\.ID\s*[!=]=|[!=]=\s*(g|ctx\.Game|q\.Game)\.Seats\[(g|ctx\.Game|q\.Game)\.Turn\.ActiveSeat\]\.ID|ActivePlayerIDOf\([^)]*\)\s*[!=]=\s*[^u]`)
	// "target creature that player controls" at each player's end step: the
	// player whose step it is, not whose turn it is.
	allowed := map[string]bool{"louvaq_the_aberrant.go": true}
	scanned := 0
	err := filepath.WalkDir("../..", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "tests" || d.Name() == "effectstest") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || allowed[d.Name()] {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		scanned++
		for i, line := range strings.Split(string(src), "\n") {
			if bad.MatchString(line) {
				t.Errorf("%s:%d compares a player with the active seat; use effects.IsYourTurn (CR 805.4a): %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if scanned < 1000 {
		t.Fatalf("scanned %d files, want the whole catalog", scanned)
	}
}
