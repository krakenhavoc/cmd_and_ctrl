package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_tap_creature_test.go is #8258, the owner's decision of
// 2026-12-27: "'Tap target creature' stops smart auto-pass only around
// combat: before attacks on an opponent's turn, and before blocks on
// yours." The two windows are an opponent's beginning of combat, for a
// target that could still attack, and the seat's own declare attackers step
// once attackers are declared, for a target that could still block one.

const oracleDrownerOfHopeAW = "2b3f2e85-5ea4-44d6-86e8-e8ce6d4f98c0"

// tapBoard is a kindBoard with Drowner of Hope and one Eldrazi Scion to
// sacrifice to it, and an untapped creature of the active player's (when
// that isn't the seat).
type tapBoard struct {
	*kindBoard
	drowner, scion, theirs uuid.UUID
}

func newTapBoard(t *testing.T, offset int) *tapBoard {
	t.Helper()
	b := &tapBoard{kindBoard: newKindBoard(t, offset, false)}
	b.drowner = battlefieldCard(b.g, b.seat, game.Card{
		Name: "Drowner of Hope", TypeLine: "Creature — Eldrazi", ManaCost: "{5}{U}",
		OracleID: oracleDrownerOfHopeAW, Power: 5, Toughness: 5,
	})
	scion := token("Eldrazi Scion", "Creature — Eldrazi Scion")
	scion.Power, scion.Toughness = 1, 1
	b.scion = battlefieldCard(b.g, b.seat, scion)
	if b.seat != b.active {
		b.theirs = battlefieldCard(b.g, b.active, creature("Their Ogre", "{3}{R}", 3, 3))
	}
	return b
}

// wantTaps asserts the verdict of every "tap target creature" move of
// source's: true exactly for the targets in want.
func wantTaps(t *testing.T, g *game.Game, seat, source uuid.UUID, want ...uuid.UUID) {
	t.Helper()
	stops := map[string]bool{}
	for _, id := range want {
		stops[id.String()] = true
	}
	moves := movesFrom(legal.EnumerateFor(g, seat), source, legal.KindActivate)
	if len(moves) == 0 {
		t.Fatal("the tap row offers no move")
	}
	seen := map[string]bool{}
	for _, m := range moves {
		var p struct {
			Targets []struct {
				ID string `json:"id"`
			} `json:"targets"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || len(p.Targets) != 1 {
			t.Fatalf("%s: params %s: %v", m.Label, m.Params, err)
		}
		id := p.Targets[0].ID
		seen[id] = true
		if got := verdictString(m.AnswersNow); got != verdictString(verdict(stops[id])) {
			t.Errorf("answers_now %s, want %v (%s)", got, stops[id], m.Label)
		}
	}
	for id := range stops {
		if !seen[id] {
			t.Errorf("no move targets %s", id)
		}
	}
}

// scry is an opponent's activated ability that does nothing to anyone.
func (b *tapBoard) scry(by *game.Player) {
	pushAbilityAW(b.g, by, b.otherBear, game.StackItemActivated, "Scry 1.", nil)
}

func TestTapCreatureRowUnderAnOpponentsHarmlessAbility(t *testing.T) {
	for _, step := range []game.Step{game.StepUpkeep, game.StepPrecombatMain, game.StepBeginCombat, game.StepEnd} {
		t.Run(string(step), func(t *testing.T) {
			b := newTapBoard(t, 1)
			advanceTo(t, b.g, step)
			b.scry(b.active)
			givePriority(b.g, b.seat)
			wantTaps(t, b.g, b.seat.ID, b.drowner)
		})
	}
}

func TestTapCreatureRowBeforeAttacksOnAnOpponentsTurn(t *testing.T) {
	b := newTapBoard(t, 1)
	tapped := battlefieldCard(b.g, b.active, creature("Tapped Ogre", "{3}{R}", 3, 3))
	wall := creature("Their Wall", "{1}{W}", 0, 4)
	wall.Keywords = []string{"defender"}
	battlefieldCard(b.g, b.active, wall)
	advanceTo(t, b.g, game.StepBeginCombat)
	b.g.WithWriteLock(func() {
		for i := range b.g.Battlefield.Cards {
			if c := &b.g.Battlefield.Cards[i]; c.InstanceID == tapped {
				c.Tapped = true
			}
		}
	})
	givePriority(b.g, b.seat)
	// Not the tapped creature, the one with defender, the seat's own or
	// another opponent's: none of them could attack this turn.
	wantTaps(t, b.g, b.seat.ID, b.drowner, b.theirs)
}

func TestTapCreatureRowBeforeAttacksUnderAThreat(t *testing.T) {
	b := newTapBoard(t, 1)
	advanceTo(t, b.g, game.StepBeginCombat)
	pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
		game.TargetRef{Kind: game.TargetCard, ID: b.drowner})
	givePriority(b.g, b.seat)
	wantTaps(t, b.g, b.seat.ID, b.drowner, b.theirs)
}

func TestTapCreatureRowNotOnceAttackersAreDeclared(t *testing.T) {
	for _, tc := range []struct {
		name string
		to   func(t *testing.T, b *tapBoard)
	}{
		{"declare attackers", func(*testing.T, *tapBoard) {}},
		{"declare blockers", func(t *testing.T, b *tapBoard) {
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: b.theirs}, b.seat)
		}},
		{"end step", func(t *testing.T, b *tapBoard) { advanceTo(t, b.g, game.StepEnd) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newTapBoard(t, 1)
			// A creature that stayed home can't be declared any more.
			battlefieldCard(b.g, b.active, creature("Home Ogre", "{3}{R}", 3, 3))
			b.attack(t, b.theirs, b.seat.ID)
			tc.to(t, b)
			givePriority(b.g, b.seat)
			wantTaps(t, b.g, b.seat.ID, b.drowner)
		})
	}
}

func TestTapCreatureRowBeforeBlocksOnYourTurn(t *testing.T) {
	b := newTapBoard(t, 0)
	tapped := creature("Tapped Bear", "{1}{R}", 2, 2)
	tapped.Tapped = true
	battlefieldCard(b.g, b.other, tapped)
	var third *game.Player
	for _, p := range b.g.Seats {
		if p != b.seat && p != b.other {
			third = p
		}
	}
	battlefieldCard(b.g, third, creature("Bystander", "{1}{G}", 2, 2))
	b.attack(t, b.bear, b.other.ID)
	givePriority(b.g, b.seat)
	// Only the attacked player's untapped creature could block.
	wantTaps(t, b.g, b.seat.ID, b.drowner, b.otherBear)

	b.scry(b.other)
	givePriority(b.g, b.seat)
	wantTaps(t, b.g, b.seat.ID, b.drowner)
}

func TestTapCreatureRowNotAtABlockerThatCantBlockTheAttacker(t *testing.T) {
	b := newTapBoard(t, 0)
	flier := creature("Seat Flier", "{2}{U}", 2, 2)
	flier.Keywords = []string{"flying"}
	id := battlefieldCard(b.g, b.seat, flier)
	b.attack(t, id, b.other.ID)
	givePriority(b.g, b.seat)
	wantTaps(t, b.g, b.seat.ID, b.drowner)
}

func TestTapCreatureRowNotOnceBlockersAreDeclared(t *testing.T) {
	for _, blocks := range []bool{true, false} {
		b := newTapBoard(t, 0)
		b.attack(t, b.bear, b.other.ID)
		m := map[uuid.UUID]uuid.UUID{}
		if blocks {
			m[b.otherBear] = b.bear
		}
		b.toBlockers(t, m, b.other)
		givePriority(b.g, b.seat)
		wantTaps(t, b.g, b.seat.ID, b.drowner)
	}
}

func TestTapCreatureRowNotBeforeYouAttack(t *testing.T) {
	b := newTapBoard(t, 0)
	advanceTo(t, b.g, game.StepDeclareAttackers)
	givePriority(b.g, b.seat)
	wantTaps(t, b.g, b.seat.ID, b.drowner)
}

// At the seat's own beginning of combat the row carries no verdict, so the
// step stops a player who ticked it, and nobody else (the owner's decision
// of 2026-10-31, #4734).
func TestTapCreatureRowKeepsNoVerdictAtYourBeginningOfCombat(t *testing.T) {
	b := newTapBoard(t, 0)
	advanceTo(t, b.g, game.StepBeginCombat)
	givePriority(b.g, b.seat)
	wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Drowner of Hope", b.drowner, legal.KindActivate, nil)
}

// A row that declared `restrict` before (Squall Drifter) follows the same
// windows: no stop in an opponent's upkeep or under their spell.
func TestTapCreatureRowDeclaringRestrictFollowsTheSameWindows(t *testing.T) {
	drifter := func(t *testing.T) (*tapBoard, uuid.UUID) {
		b := newTapBoard(t, 1)
		lands(b.g, b.seat, "Plains", "Plains", 1)
		return b, battlefieldCard(b.g, b.seat, game.Card{
			Name: "Squall Drifter", TypeLine: "Snow Creature — Elemental", ManaCost: "{1}{W}",
			OracleID: "63ec5617-0da6-4534-b502-34304b1ea02b", Power: 1, Toughness: 1,
		})
	}
	b, id := drifter(t)
	advanceTo(t, b.g, game.StepUpkeep)
	pushSpellAW(b.g, b.active, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
	givePriority(b.g, b.seat)
	wantTaps(t, b.g, b.seat.ID, id)
	b, id = drifter(t)
	advanceTo(t, b.g, game.StepBeginCombat)
	givePriority(b.g, b.seat)
	wantTaps(t, b.g, b.seat.ID, id, b.theirs)
}
