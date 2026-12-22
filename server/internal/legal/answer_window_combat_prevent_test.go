package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_combat_prevent_test.go — passaudit8's cause (#7251): a fog
// ("Prevent all combat damage that would be dealt this turn") declares
// `prevent`, a saving kind, so it matched every opponent's item that
// threatens the seat: a wipe, an edict, targeted removal. No item on the
// stack deals combat damage (CR 510.1), so a fog answers none of them. Fog,
// Arachnogenesis and Spore Frog held 241 idle stops in 164 games.
//
// A row or spell that declares Purpose.PreventsOnlyCombatDamage now
// matches `prevent` only where a combat that involves the seat makes it
// match. A prevention that reaches other damage (the kind board's prevent
// relic) keeps every window, and owner answer 4 still holds Spore Frog
// when it is the target.

const oracleSporeFrog = "97db6c39-e690-49b6-93a6-e51b8dfad10b"

var sporeFrog = game.Card{Name: "Spore Frog", TypeLine: "Creature — Frog", ManaCost: "{G}",
	Power: 1, Toughness: 1, OracleID: oracleSporeFrog}

type fogRows struct{ fog, frog, relic uuid.UUID }

// fogBoard is a kindBoard whose seat holds a Forest, Fog in hand and
// Spore Frog on the battlefield, beside the board's prevent relic.
func fogBoard(t *testing.T, offset int) (*kindBoard, fogRows) {
	t.Helper()
	b := newKindBoard(t, offset, false)
	lands(b.g, b.seat, "Forest", "Forest", 1)
	return b, fogRows{
		fog:   handCard(b.seat, game.Card{Name: "Fog", TypeLine: "Instant", ManaCost: "{G}", OracleID: oracleFogVO}),
		frog:  battlefieldCard(b.g, b.seat, sporeFrog),
		relic: b.rows[game.AnswerPrevent],
	}
}

func TestAnswersNowFogMatchesOnlyACombat(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	wrath := game.Card{Name: "Wrath of God", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}", OracleID: oracleWrathOfGodAW}
	mystery := game.Card{Name: "Mystery Sorcery", TypeLine: "Sorcery", ManaCost: "{2}{B}"}

	onTheirMain := func(push func(b *kindBoard, r fogRows)) func(t *testing.T) (*kindBoard, fogRows) {
		return func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 1)
			advanceTo(t, b.g, game.StepPrecombatMain)
			push(b, r)
			givePriority(b.g, b.seat)
			return b, r
		}
	}
	attacker := func(b *kindBoard) uuid.UUID {
		return battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
	}

	for _, tc := range []struct {
		name             string
		build            func(t *testing.T) (*kindBoard, fogRows)
		fog, frog, relic bool
	}{
		{"an opponent's undeclared untargeted sorcery", onTheirMain(func(b *kindBoard, _ fogRows) {
			pushSpellAW(b.g, b.active, mystery)
		}), false, false, true},
		{"an opponent's declared creature sweep", onTheirMain(func(b *kindBoard, _ fogRows) {
			pushSpellAW(b.g, b.active, wrath)
		}), false, false, true},
		{"an opponent's Murder on your creature", onTheirMain(func(b *kindBoard, _ fogRows) {
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), false, false, true},
		// Owner answer 4: Spore Frog may sacrifice itself in response.
		{"an opponent's Murder on Spore Frog", onTheirMain(func(b *kindBoard, r fogRows) {
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: r.frog})
		}), false, true, true},
		{"an attack on you, blockers declared, unblocked", func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 1)
			b.attack(t, attacker(b), b.seat.ID)
			b.toBlockers(t, nil, b.seat)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true, true},
		{"your creature blocking", func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 1)
			a := attacker(b)
			b.attack(t, a, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: a}, b.seat)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true, true},
		// #7111 unchanged: before blocks with an empty stack the saving
		// kinds wait for declare blockers.
		{"an attack on you, before blockers, empty stack", func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 1)
			b.attack(t, attacker(b), b.seat.ID)
			givePriority(b.g, b.seat)
			return b, r
		}, false, false, false},
		// #7111 unchanged too: an opponent's item there keeps the combat's
		// match (#7229's question).
		{"an attack on you, before blockers, an opponent's sorcery on the stack", func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 1)
			b.attack(t, attacker(b), b.seat.ID)
			pushSpellAW(b.g, b.active, mystery)
			givePriority(b.g, b.seat)
			return b, r
		}, true, true, true},
		// #7261: an unblocked attacker of yours is dealt no combat damage
		// (CR 510.1a), so no prevention helps it; a blocked one is.
		{"your attacker, unblocked", func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 0)
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, nil, b.other)
			return b, r
		}, false, false, false},
		{"your attacker, blocked", func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 0)
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: b.bear}, b.other)
			return b, r
		}, true, true, true},
		// Spore Frog attacking keeps owner answer 4 (sacrifice while it
		// attacks), unblocked or not.
		{"Spore Frog attacking, unblocked", func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 0)
			b.attack(t, r.frog, b.other.ID)
			b.toBlockers(t, nil, b.other)
			return b, r
		}, false, true, false},
		{"another player's fight, an opponent's sorcery on the stack", func(t *testing.T) (*kindBoard, fogRows) {
			b, r := fogBoard(t, 1)
			a := attacker(b)
			b.attack(t, a, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: a}, b.other)
			pushSpellAW(b.g, b.active, mystery)
			givePriority(b.g, b.seat)
			return b, r
		}, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, r := tc.build(t)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Fog", r.fog, legal.KindCast, verdict(tc.fog))
			wantVerdict(t, moves, "Spore Frog", r.frog, legal.KindActivate, verdict(tc.frog))
			wantVerdict(t, moves, "prevent relic", r.relic, legal.KindActivate, verdict(tc.relic))
		})
	}
}
