package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap7446_big_funder_test.go — #7446's third payment: the costed
// fallback beside two big sources. Leaving Thran Dynamo out of the plan
// had the planner reach for Gaea's Cradle, which floats more, so the
// climb stopped before it reached the land that funds the Signet alone.

const (
	test7446Dynamo = "test-7446b-thran-dynamo"
	test7446Cradle = "test-7446b-gaeas-cradle"
	test7446Forest = "test-7446b-forest"
	test7446Island = "test-7446b-island"
	test7446Izzet  = "test-7446b-izzet-signet"
	test7446Gruul  = "test-7446b-gruul-signet"
	test7446Pain   = "test-7446b-life-land"
	test7446Keep   = "test-7446b-utility-land"
	test7446Bounce = "test-7446b-bounce-land"
)

func tap7446Hook(oracleID string) []ManaAbilityShape {
	switch oracleID {
	case test7446Dynamo:
		return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}"}}
	case test7446Cradle: // with four creatures
		return []ManaAbilityShape{{TapCost: true, Produced: "{G}{G}{G}{G}", Label: "Add {G} for each creature"}}
	case test7446Forest:
		return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
	case test7446Island:
		return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
	case test7446Izzet:
		return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}", Label: "{1}, {T}: Add {U}{R}"}}
	case test7446Gruul:
		return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{G}", Label: "{1}, {T}: Add {R}{G}"}}
	case test7446Pain:
		return []ManaAbilityShape{{TapCost: true, LifeCost: 1, Produced: "{G}", Label: "{T}, Pay 1 life: Add {G}"}}
	case test7446Keep:
		return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
	case test7446Bounce:
		return []ManaAbilityShape{{TapCost: true, Produced: "{U}{G}", Label: "Add {U}{G}"}}
	}
	return nil
}

// tap7446Pays auto-pays `cost` from `board` (oracle ids, in battlefield
// order) and reports how many of each were tapped, the mana floating and
// the life spent.
func tap7446Pays(t *testing.T, cost string, board ...string) (map[string]int, int, int) {
	t.Helper()
	withCatalogHook(t, tap7446Hook)
	stubActivatedFor(t, test7446Keep, ActivatedAbilityShape{
		Label:  "{T}, Sacrifice this: Destroy target land.",
		Cost:   AbilityCost{Tap: true},
		Effect: func(*Game, *StackItem) error { return nil },
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	life := p.Life
	ids := make([]uuid.UUID, len(board))
	for i, oracle := range board {
		typeLine := "Land"
		if oracle == test7446Dynamo || oracle == test7446Izzet || oracle == test7446Gruul {
			typeLine = "Artifact"
		}
		ids[i] = pushBattlefieldForTest(g, p.ID, oracle, typeLine, oracle)
	}
	if err := castAutoTapped(g, p, cost); err != nil {
		t.Fatalf("auto-tapped %s: %v", cost, err)
	}
	tapped := map[string]int{}
	for i, id := range ids {
		if tappedForTest(g, id) {
			tapped[board[i]]++
		}
	}
	return tapped, p.ManaPool.Total(), life - p.Life
}

func tap7446Is(t *testing.T, got map[string]int, want ...string) {
	t.Helper()
	n := 0
	for _, oracle := range want {
		if got[oracle] == 0 {
			t.Errorf("tapped %v, want %v", got, want)
			return
		}
	}
	for _, k := range got {
		n += k
	}
	if n != len(want) {
		t.Errorf("tapped %v, want %v", got, want)
	}
}

// The smallest board that shows it: Spitfire Handler's {R} from Thran
// Dynamo, Gaea's Cradle, a Forest and Izzet Signet. The engine funded the
// Signet from Thran Dynamo and floated three; the Forest funds it and
// only the Signet's {U} floats. Without the Cradle, or without the
// Dynamo, the Forest already paid.
func TestAutoTapFundsASignetFromAForestBesideTwoBigSources(t *testing.T) {
	for _, board := range [][]string{
		{test7446Dynamo, test7446Cradle, test7446Forest, test7446Izzet},
		{test7446Izzet, test7446Forest, test7446Cradle, test7446Dynamo},
		{test7446Dynamo, test7446Forest, test7446Izzet},
		{test7446Cradle, test7446Forest, test7446Izzet},
	} {
		got, floats, _ := tap7446Pays(t, "{R}", board...)
		tap7446Is(t, got, test7446Forest, test7446Izzet)
		if floats != 1 {
			t.Errorf("board %v floats %d, want the Signet's {U} alone", board, floats)
		}
	}
}

// 113201 r11's own board: two Forests, three Islands and Gruul Signet
// beside them. Any basic funds the Signet for one mana; both big sources
// stay untapped.
func TestAutoTapSpitfireHandlerBoardLeavesBothBigSources(t *testing.T) {
	got, floats, _ := tap7446Pays(t, "{R}", test7446Dynamo, test7446Cradle, test7446Izzet, test7446Gruul,
		test7446Island, test7446Island, test7446Island, test7446Forest, test7446Forest)
	if got[test7446Dynamo]+got[test7446Cradle] != 0 || got[test7446Island]+got[test7446Forest] != 1 || got[test7446Izzet]+got[test7446Gruul] != 1 {
		t.Errorf("tapped %v, want one basic and one Signet", got)
	}
	if floats != 1 {
		t.Errorf("floats %d, want 1", floats)
	}
}

// With no one-mana land, the climb steps down through the big sources: a
// bounce land's two fund the Signet and float less than the Dynamo's.
func TestAutoTapFundsASignetFromTheSmallestBigSource(t *testing.T) {
	got, floats, _ := tap7446Pays(t, "{R}", test7446Dynamo, test7446Cradle, test7446Bounce, test7446Izzet)
	tap7446Is(t, got, test7446Bounce, test7446Izzet)
	if floats != 2 {
		t.Errorf("floats %d, want 2", floats)
	}
}

// The guards: nothing dearer stands in for a big source. With no
// one-mana land Thran Dynamo pays, alone for {2} and through the Signet
// for {R}; a land that costs life or a utility land (#6690's Keep) does
// not take its place.
func TestAutoTapThranDynamoStillPaysWhereNoPlainLandFundsTheSignet(t *testing.T) {
	got, _, _ := tap7446Pays(t, "{2}", test7446Dynamo, test7446Cradle, test7446Izzet)
	tap7446Is(t, got, test7446Dynamo)
	for _, extra := range []string{"", test7446Pain, test7446Keep} {
		board := []string{test7446Dynamo, test7446Cradle, test7446Izzet}
		if extra != "" {
			board = append(board, extra)
		}
		got, _, life := tap7446Pays(t, "{R}", board...)
		tap7446Is(t, got, test7446Dynamo, test7446Izzet)
		if life != 0 {
			t.Errorf("board %v paid %d life", board, life)
		}
	}
}
