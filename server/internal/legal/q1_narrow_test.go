package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// q1_narrow_test.go is ADR 0009's amendment of 2026-12-29 (#10010 and
// #10011, the owner's option (b) on each): a move whose only answer is
// `remove` is false under an opponent's ability that does nothing to the
// seat, and a move whose only answer is a cast ban matches an opponent's
// spell only on that opponent's own turn.

const (
	oracleTirelessTrackerQ1  = "e6555cca-e608-4c87-b835-9cd47fd1f543"
	oracleZulaportCutthroat1 = "76b003e0-15af-4f22-bdf2-1ade5430964a"
	oracleSilenceQ1          = "8aed54cb-d1bb-45ad-adbe-38e55d84ff31"
)

func trackerQ1() game.Card {
	return game.Card{Name: "Tireless Tracker", TypeLine: "Creature — Human Scout", ManaCost: "{2}{G}",
		OracleID: oracleTirelessTrackerQ1, Power: 3, Toughness: 2}
}

func zulaportQ1() game.Card {
	return game.Card{Name: "Zulaport Cutthroat", TypeLine: "Creature — Human Rogue Ally", ManaCost: "{1}{B}",
		OracleID: oracleZulaportCutthroat1, Power: 1, Toughness: 1}
}

// pushTriggerQ1 puts `c`'s catalog trigger whose key contains `label` on
// the stack under `by`, its source on `by`'s battlefield.
func pushTriggerQ1(t *testing.T, g *game.Game, by *game.Player, c game.Card, label string, targets ...game.TargetRef) {
	t.Helper()
	ref, key := triggerRefAW(t, c, label)
	src := battlefieldCard(g, by, c)
	pushAbilityAW(g, by, src, game.StackItemTriggered, key, ref, targets...)
}

// TestAnswersNowRemoveOnlyUnderAnOpponentsAbility10010 is #10010: Swords
// to Plowshares and a free row declaring `remove` alone are false under
// an opponent's trigger that does nothing to the seat, and keep no
// verdict wherever the ability reaches the seat, a spell is on top of
// the stack, a combat involves the seat, or the ability can't be read.
// Since #10092 a trigger above an opponent's spell is such a window too,
// and since #10094 a row that also declares sac_outlet (Yawgmoth, Thran
// Physician) follows the same verdict, its sac_outlet matching none of
// these windows.
func TestAnswersNowRemoveOnlyUnderAnOpponentsAbility10010(t *testing.T) {
	bears := game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, b *kindBoard)
		want  *bool
	}{
		{"an opponent's landfall trigger that does nothing to you", func(t *testing.T, b *kindBoard) {
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
		}, verdict(false)},
		{"the same trigger controlled by a non-active opponent", func(t *testing.T, b *kindBoard) {
			pushTriggerQ1(t, b.g, b.other, trackerQ1(), "investigate")
		}, verdict(false)},
		{"the trigger aimed at your creature", func(t *testing.T, b *kindBoard) {
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate", game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		}, nil},
		{"the trigger aimed at you", func(t *testing.T, b *kindBoard) {
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate", game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
		}, nil},
		{"an opponent's each-opponent drain (Zulaport Cutthroat)", func(t *testing.T, b *kindBoard) {
			pushTriggerQ1(t, b.g, b.active, zulaportQ1(), "each opponent loses")
		}, nil},
		{"an opponent's trigger with no catalog row", func(t *testing.T, b *kindBoard) {
			src := battlefieldCard(b.g, b.active, creature("Mystery Source", "{1}{R}", 1, 1))
			pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, "Mystery Source — something", nil)
		}, nil},
		{"the landfall trigger above an opponent's spell", func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, bears)
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
		}, verdict(false)}, // #10092: the spell's own window comes back.
		{"the landfall trigger in an attack on you", func(t *testing.T, b *kindBoard) {
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			pushTriggerQ1(t, b.g, b.active, trackerQ1(), "investigate")
		}, nil},
		{"your own landfall trigger", func(t *testing.T, b *kindBoard) {
			pushTriggerQ1(t, b.g, b.seat, trackerQ1(), "investigate")
		}, nil},
		{"an empty stack in an opponent's main phase", func(t *testing.T, b *kindBoard) {}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			lands(b.g, b.seat, "Plains", "Plains", 1)
			remove := battlefieldCard(b.g, b.seat, declaredRelic(game.AnswerRemove))
			removeSac := battlefieldCard(b.g, b.seat, declaredRelic(game.AnswerRemove|game.AnswerSacOutlet))
			swords := handCard(b.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
			advanceTo(t, b.g, game.StepPrecombatMain)
			c.setup(t, b)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "remove row", remove, legal.KindActivate, c.want)
			wantVerdict(t, moves, "Swords to Plowshares", swords, legal.KindCast, c.want)
			// #10094: sac_outlet matches none of these windows.
			wantVerdict(t, moves, "remove and sac_outlet row", removeSac, legal.KindActivate, c.want)
		})
	}
}

// TestAnswersNowCastBanOnTheCastersOwnTurn10011 is #10011: Ranger-Captain
// of Eos's sacrifice and Silence match an opponent's upkeep and a spell
// the active opponent controls, and no longer a spell another player
// casts on someone else's turn. A `restrict` row that is no cast ban
// keeps matching every opponent's spell.
func TestAnswersNowCastBanOnTheCastersOwnTurn10011(t *testing.T) {
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt}
	for _, c := range []struct {
		name     string
		offset   int
		step     game.Step
		caster   func(b *kindBoard) *game.Player
		castBan  bool
		restrict bool
	}{
		{"the active opponent's spell", 1, game.StepPrecombatMain, func(b *kindBoard) *game.Player { return b.active }, true, true},
		{"another opponent's spell on the active opponent's turn", 1, game.StepPrecombatMain, func(b *kindBoard) *game.Player { return b.other }, false, true},
		{"an opponent's spell on your own turn", 0, game.StepPrecombatMain, func(b *kindBoard) *game.Player { return b.other }, false, true},
		// Offset 3: the next turn, whose upkeep this is, is an opponent's.
		{"an opponent's upkeep, the stack empty", 3, game.StepUpkeep, nil, true, true},
		{"an opponent's end step, the stack empty", 1, game.StepEnd, nil, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newKindBoard(t, c.offset, false)
			lands(b.g, b.seat, "Plains", "Plains", 1)
			rc := battlefieldCard(b.g, b.seat, game.Card{Name: "Ranger-Captain of Eos", TypeLine: "Creature — Human Soldier Ranger",
				OracleID: oracleRangerCaptainAW, ManaCost: "{1}{W}{W}", Power: 3, Toughness: 3})
			silence := handCard(b.seat, game.Card{Name: "Silence", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSilenceQ1})
			advanceTo(t, b.g, c.step)
			if c.caster != nil {
				pushSpellAW(b.g, c.caster(b), bolt)
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Ranger-Captain of Eos", rc, legal.KindActivate, verdict(c.castBan))
			wantVerdict(t, moves, "Silence", silence, legal.KindCast, verdict(c.castBan))
			wantVerdict(t, moves, "restrict row", b.rows[game.AnswerRestrict], legal.KindActivate, verdict(c.restrict))
		})
	}
}
