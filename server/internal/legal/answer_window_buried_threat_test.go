package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// TestAnswersNowThreatUnderHarmlessTrigger is ADR 0009's amendment of
// 2026-12-22 (#7173, the owner's option 2): a threat of an opponent's
// matches the saving kinds only while no opponent's item that threatens
// nothing sits above it. A spell cast into a table of "whenever a player
// casts" triggers puts them above it, and each resolves in turn with the
// same threat underneath; the seat now stops once the triggers have
// resolved and the threat is on top. A threatening item above it still
// matches as its own item, and the seat's own items bury nothing.
func TestAnswersNowThreatUnderHarmlessTrigger(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	wrath := game.Card{Name: "Wrath of God", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}", OracleID: oracleWrathOfGodAW}
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt}

	// harmless pushes an opponent's "whenever a player casts" trigger
	// that targets nothing and declares nothing.
	harmless := func(b *kindBoard, by *game.Player) {
		src := battlefieldCard(b.g, by, creature("Cast Trigger Source", "{1}{R}", 1, 1))
		pushAbilityAW(b.g, by, src, game.StackItemTriggered, "Cast Trigger Source — whenever a player casts a spell", nil)
	}
	main := func(t *testing.T) *kindBoard {
		b := newKindBoard(t, 1, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		return b
	}
	onBear := func(b *kindBoard) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: b.bear} }

	cases := []struct {
		name  string
		build func(t *testing.T) *kindBoard
		want  game.Answers
	}{
		{"Murder on your creature, alone", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			return b
		}, saving | onSpell},
		{"Murder on your creature, under the caster's trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			harmless(b, b.active)
			return b
		}, onSpell},
		{"Murder on your creature, under another opponent's trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			harmless(b, b.other)
			return b
		}, onSpell},
		{"Murder on your creature, under three triggers", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			harmless(b, b.active)
			harmless(b, b.other)
			harmless(b, b.active)
			return b
		}, onSpell},
		{"Murder on your creature, over an opponent's trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			harmless(b, b.active)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			return b
		}, saving | onSpell},
		{"Murder on your creature, under your own trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			harmless(b, b.seat)
			return b
		}, saving | onSpell},
		{"Murder on your creature, under an opponent's trigger aimed at it", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			src := battlefieldCard(b.g, b.active, creature("Ping Source", "{1}{R}", 1, 1))
			pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, "Ping Source — 1 damage to target creature", nil, onBear(b))
			return b
		}, saving | onSpell},
		{"Murder on your creature, under a threatening trigger under a harmless one", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			src := battlefieldCard(b.g, b.active, creature("Ping Source", "{1}{R}", 1, 1))
			pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, "Ping Source — 1 damage to target creature", nil, onBear(b))
			harmless(b, b.other)
			return b
		}, onSpell},
		{"Murder on another player's creature, then Murder on yours, under a trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.otherBear})
			harmless(b, b.active)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			return b
		}, saving | onSpell},
		{"Wrath of God, under the caster's trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, wrath)
			harmless(b, b.active)
			return b
		}, onSpell},
		{"Lightning Bolt at you, under the caster's trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, bolt, game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
			harmless(b, b.active)
			return b
		}, onSpell},
		{"Lightning Bolt at you, alone", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, bolt, game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
			return b
		}, targetOnYouAW | onSpell},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := tc.build(t)
			givePriority(b.g, b.seat)
			b.check(t, tc.want)
		})
	}
}

// targetOnYouAW is legal's targetOnYou: what an item aimed at the seat
// itself threatens.
const targetOnYouAW = game.AnswerProtect | game.AnswerPrevent | game.AnswerSacOutlet

// TestAnswersNowSelfSacrificeUnderHarmlessTrigger: owner answer 4 (a
// "Sacrifice this creature" row while an opponent's item targets its
// creature) waits for the threat to be on top too. An opponent's ability
// is the threat, since a spell would match Ranger-Captain's restrict
// wherever it sits.
func TestAnswersNowSelfSacrificeUnderHarmlessTrigger(t *testing.T) {
	rc := game.Card{Name: "Ranger-Captain of Eos", TypeLine: "Creature — Human Soldier Ranger", OracleID: oracleRangerCaptainAW, ManaCost: "{1}{W}{W}", Power: 3, Toughness: 3}
	for _, buried := range []bool{false, true} {
		name := "on top"
		if buried {
			name = "under a trigger"
		}
		t.Run(name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			captain := battlefieldCard(b.g, b.seat, rc)
			advanceTo(t, b.g, game.StepPrecombatMain)
			pushAbilityAW(b.g, b.active, b.otherBear, game.StackItemTriggered, "Other Bear — damage", nil,
				game.TargetRef{Kind: game.TargetCard, ID: captain})
			if buried {
				src := battlefieldCard(b.g, b.active, creature("Cast Trigger Source", "{1}{R}", 1, 1))
				pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, "Cast Trigger Source — whenever a player casts a spell", nil)
			}
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Ranger-Captain", captain, legal.KindActivate, verdict(!buried))
		})
	}
}
