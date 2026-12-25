package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_you_prevent_test.go is #7313: a row or spell whose only
// prevention is of damage dealt to its controller (Thought Lash's
// "Prevent the next 1 damage that would be dealt to you this turn", Riot
// Control) declared a bare `prevent`, one of the saving kinds, so it
// matched wherever a threat to anything of the seat's did: an opponent's
// item aimed only at one of the seat's permanents, and a fight of the
// seat's blocked or blocking creatures. It saves no permanent.
//
// Such a row now declares PreventsOnlyDamageToYou, and its `prevent`
// matches only where a threat reaches the player: an opponent's item that
// targets the seat, an untargeted item that could reach it, one that also
// damages the player, or an attacker that could deal combat damage to it.
// A plain `prevent` row is unchanged.

const (
	oracleRiotControlAW = "a189e20f-1072-4608-9e50-da2a9d7a7ee3"
	oracleThoughtLashAW = "81fe7c5e-503e-488c-b06c-1615ed38e5a3"

	oracleSmashToSmithereensYPT = "e0583f29-c344-4b56-b0dc-bef1089a95c7"
	oracleFieryConfluenceYPT    = "3c22e031-4804-4c31-bd3c-c3f29d456b34"
	oracleChandraFlamesFuryYPT  = "408966d2-08c0-4531-a3b4-e666840ee95c"
	oracleThunderingRaijuYPT    = "3d713c11-36a7-4b19-8c42-a9b61ef5902c"
	oracleIcyManipulatorYPT     = "3608f1f7-8dc5-4dd1-ae91-c830e1de9529"
)

// youShieldRelic is a free row declaring a prevention of damage to you.
func youShieldRelic() game.Card {
	return game.Card{
		Name: "You Shield Relic", TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Prevent the next 1 damage that would be dealt to you this turn",
			Purpose: game.Purpose{Answers: game.AnswerPrevent, PreventsOnlyDamageToYou: true},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	}
}

func TestAnswersNowYouOnlyPreventMatchesOnlyAThreatToYou(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt}
	smash := game.Card{Name: "Smash to Smithereens", TypeLine: "Instant", ManaCost: "{1}{R}", OracleID: oracleSmashToSmithereensYPT}
	unknown := game.Card{Name: "Uncatalogued Trick", TypeLine: "Instant", ManaCost: "{R}"}
	confluence := game.Card{Name: "Fiery Confluence", TypeLine: "Sorcery", ManaCost: "{2}{R}{R}", OracleID: oracleFieryConfluenceYPT}
	chandra := game.Card{Name: "Chandra, Flame's Fury", TypeLine: "Legendary Planeswalker — Chandra", OracleID: oracleChandraFlamesFuryYPT}
	raiju := game.Card{Name: "Thundering Raiju", TypeLine: "Creature — Spirit Beast", OracleID: oracleThunderingRaijuYPT}
	plus, plusLabel := activatedRefAW(t, chandra, "+1: Chandra deals 2 damage")
	minus, minusLabel := activatedRefAW(t, chandra, "−2: Chandra deals 4 damage")
	raijuAttack, raijuLabel := triggerRefAW(t, raiju, "damage to each opponent")
	modal := func(b *kindBoard, modes ...int) {
		id := pushSpellAW(b.g, b.active, confluence, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		b.g.WithWriteLock(func() { b.g.StackMeta[id].Modes = modes })
	}
	// #8281: a damage sweep; a destroy sweep is nothing a prevention answers.
	pyroclasm := game.Card{Name: "Pyroclasm", TypeLine: "Sorcery", ManaCost: "{1}{R}", OracleID: oraclePyroclasmPS}
	onTheirMain := func(push func(b *kindBoard)) func(t *testing.T, b *kindBoard) {
		return func(t *testing.T, b *kindBoard) {
			advanceTo(t, b.g, game.StepPrecombatMain)
			push(b)
		}
	}
	for _, tc := range []struct {
		name   string
		offset int
		setup  func(t *testing.T, b *kindBoard)
		want   bool // the you-only row
		plain  bool // a plain prevent row beside it
	}{
		{"an opponent's Murder on your creature", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), false, true},
		{"an opponent's Lightning Bolt at you", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, bolt, game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
		}), true, true},
		{"an opponent's untargeted sweep", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, pyroclasm)
		}), true, true},
		{"an opponent attacks you, your bear blocks", 1, func(t *testing.T, b *kindBoard) {
			atk := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, atk, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: atk}, b.seat)
		}, false, true},
		{"an opponent attacks you, unblocked", 1, func(t *testing.T, b *kindBoard) {
			atk := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, atk, b.seat.ID)
			b.toBlockers(t, nil, b.seat)
		}, true, true},
		{"an opponent's damage to your creature", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, bolt, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), false, true},
		{"an opponent's removal that also damages you", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, smash, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), true, true},
		{"an opponent's modal spell whose chosen modes only destroy", 1, onTheirMain(func(b *kindBoard) {
			modal(b, 0, 2, 2)
		}), false, true},
		{"an opponent's modal spell with a chosen mode that damages you", 1, onTheirMain(func(b *kindBoard) {
			modal(b, 1, 2, 2)
		}), true, true},
		{"an opponent's uncatalogued spell at your creature", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, unknown, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), true, true},
		{"an opponent's ability that damages your creature", 1, onTheirMain(func(b *kindBoard) {
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemActivated, plusLabel, plus, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), false, true},
		{"an opponent's ability that also damages you", 1, onTheirMain(func(b *kindBoard) {
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemActivated, minusLabel, minus, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), true, true},
		{"an opponent's ability with no catalog row at your creature", 1, onTheirMain(func(b *kindBoard) {
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, "When you do, damage to target creature", nil, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), true, true},
		{"an opponent's trigger at its own creature that damages each opponent, beside a Murder", 1, onTheirMain(func(b *kindBoard) {
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, raijuLabel, raijuAttack, game.TargetRef{Kind: game.TargetCard, ID: b.otherBear})
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), true, true},
		{"a Murder on your creature while an attacker you haven't blocked yet attacks you", 1, func(t *testing.T, b *kindBoard) {
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}, false, true},
		{"a Lightning Bolt at you under a harmless item, a Murder on your creature on top", 1, onTheirMain(func(b *kindBoard) {
			pushSpellAW(b.g, b.active, bolt, game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemActivated, plusLabel, plus, game.TargetRef{Kind: game.TargetPlayer, ID: b.active.ID})
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}), false, true},
		{"your bear blocks a trampler attacking you", 1, func(t *testing.T, b *kindBoard) {
			trampler := creature("Trampler", "{2}{G}", 3, 3)
			trampler.Keywords = []string{"trample"}
			atk := battlefieldCard(b.g, b.active, trampler)
			b.attack(t, atk, b.seat.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: atk}, b.seat)
		}, true, true},
		{"an opponent attacks your planeswalker, unblocked", 1, func(t *testing.T, b *kindBoard) {
			walker := battlefieldCard(b.g, b.seat, game.Card{
				Name: "Seat Walker", TypeLine: "Legendary Planeswalker — Test", Counters: map[string]int{"loyalty": 4},
			})
			atk := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, atk, walker)
			b.toBlockers(t, nil, b.seat)
		}, false, true},
		{"your attacker is blocked", 0, func(t *testing.T, b *kindBoard) {
			b.attack(t, b.bear, b.other.ID)
			b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: b.bear}, b.other)
		}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			relic := battlefieldCard(b.g, b.seat, youShieldRelic())
			tc.setup(t, b)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "You Shield Relic", relic, legal.KindActivate, verdict(tc.want))
			wantVerdict(t, moves, "prevent relic", b.rows[game.AnswerPrevent], legal.KindActivate, verdict(tc.plain))
		})
	}
}

// TestAnswersNowRiotControlAndThoughtLashOnlyForYou is the issue's shape
// on the catalog cards: P1 seed 400004 turn 21 (Riot Control under an
// opponent's tap aimed at the seat's permanent) and K3 seed 400804 turn 5
// (Thought Lash under an opponent's untap aimed at the seat's artifact).
func TestAnswersNowRiotControlAndThoughtLashOnlyForYou(t *testing.T) {
	for _, tc := range []struct {
		name  string
		atYou bool
	}{
		{"an opponent's item aimed at your creature", false},
		{"an opponent's item aimed at you", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			for range 3 {
				battlefieldCard(b.g, b.seat, basic("Plains", "Plains"))
			}
			riot := handCard(b.seat, game.Card{Name: "Riot Control", TypeLine: "Instant", ManaCost: "{2}{W}", OracleID: oracleRiotControlAW})
			lash := battlefieldCard(b.g, b.seat, game.Card{Name: "Thought Lash", TypeLine: "Enchantment", ManaCost: "{2}{U}{U}", OracleID: oracleThoughtLashAW})
			b.g.WithWriteLock(func() {
				b.seat.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Card", TypeLine: "Instant", Owner: b.seat.ID})
			})
			advanceTo(t, b.g, game.StepPrecombatMain)
			target := game.TargetRef{Kind: game.TargetCard, ID: b.bear}
			if tc.atYou {
				target = game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID}
			}
			icy := game.Card{Name: "Icy Manipulator", TypeLine: "Artifact", OracleID: oracleIcyManipulatorYPT}
			ref, label := activatedRefAW(t, icy, "Tap target")
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemActivated, label, ref, target)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Riot Control", riot, legal.KindCast, verdict(tc.atYou))
			wantVerdict(t, moves, "Thought Lash", lash, legal.KindActivate, verdict(tc.atYou))
		})
	}
}

// TestAnswersNowCombatFogForYouOnlyNeedsACombatAtYou is a row declaring
// both narrowings (Inkshield, Druid's Deliverance): a burn spell at you
// while your own attacker is blocked is neither combat damage to you nor
// a combat that could deal you any.
func TestAnswersNowCombatFogForYouOnlyNeedsACombatAtYou(t *testing.T) {
	fogRelic := youShieldRelic()
	fogRelic.ActivatedAbilities[0].Purpose.PreventsCombatDamageOnly = true
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt}

	b := newKindBoard(t, 0, false)
	relic := battlefieldCard(b.g, b.seat, fogRelic)
	b.attack(t, b.bear, b.other.ID)
	b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: b.bear}, b.other)
	pushSpellAW(b.g, b.other, bolt, game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
	givePriority(b.g, b.seat)
	wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "your blocked attack, a bolt at you", relic, legal.KindActivate, verdict(false))

	b = newKindBoard(t, 1, false)
	relic = battlefieldCard(b.g, b.seat, fogRelic)
	atk := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
	b.attack(t, atk, b.seat.ID)
	b.toBlockers(t, nil, b.seat)
	givePriority(b.g, b.seat)
	wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "an attacker unblocked at you", relic, legal.KindActivate, verdict(true))
}
