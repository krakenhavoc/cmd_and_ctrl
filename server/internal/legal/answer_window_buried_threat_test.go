package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// TestAnswersNowThreatUnderHarmlessTrigger is ADR 0009's amendment of
// 2026-12-23 (#7173, the owner's option 2): a threat of an opponent's
// matches the saving kinds only while no opponent's item that threatens
// nothing sits above it. A spell cast into a table of "whenever a player
// casts" triggers puts them above it, and each resolves in turn with the
// same threat underneath; the seat now stops once the triggers have
// resolved and the threat is on top. A threatening item above it still
// matches as its own item. Under the seat's own trigger on top every
// match waits (#7859, ownTopHold).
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
			// #7859: every match waits until your own trigger has resolved.
		}, 0},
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
		// What #7357, #7375 and #7228 read as harmless, or as nothing.
		{"Murder on your creature, under an opponent's goad of it", func(t *testing.T) *kindBoard {
			withOracleTexts(t, map[string]string{oidTOP: "{T}: Goad target creature."})
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			src := creature("Goad Source", "{1}{R}", 1, 1)
			src.OracleID = oidTOP
			pushAbilityAW(b.g, b.active, battlefieldCard(b.g, b.active, src), game.StackItemActivated, "goad target creature", nil, onBear(b))
			return b
		}, onSpell},
		{"Murder on your creature, under an opponent's Flawless Maneuver", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			pushSpellAW(b.g, b.other, game.Card{Name: "Flawless Maneuver", TypeLine: "Instant", ManaCost: "{2}{W}", OracleID: oracleFlawlessManvr})
			return b
		}, onSpell},
		{"Murder on your creature, under a goad-ends trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			pushDelayedAW(b.g, b.active, "goad — the goad ends", game.GoadEndsBody, b.bear)
			return b
		}, saving | onSpell},
		// Only what is not buried says what survive answers (#7396).
		{"Murder on your creature, under a trigger, under an exile of it", func(t *testing.T) *kindBoard {
			withOracleTexts(t, map[string]string{oidTOP: "Exile target creature."})
			b := main(t)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			harmless(b, b.active)
			pushSpellAW(b.g, b.active, game.Card{Name: "Toy Exile", TypeLine: "Instant", ManaCost: "{W}", OracleID: oidTOP}, onBear(b))
			return b
		}, saving&^game.AnswerSurvive | onSpell},
		// With #7229: before blocks the combat adds only its own kinds,
		// and with #7852 it waits under the harmless trigger too: the
		// Murder and the combat both match once the trigger resolves.
		{"an attack on you, with Murder on your creature under the attacker's trigger", func(t *testing.T) *kindBoard {
			b := newKindBoard(t, 1, false)
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			pushSpellAW(b.g, b.active, murder, onBear(b))
			harmless(b, b.active)
			return b
		}, onSpell},
		// An item from a snapshot older than Seq keeps the old reading.
		{"Murder with no Seq on your creature, under a trigger", func(t *testing.T) *kindBoard {
			b := main(t)
			id := pushSpellAW(b.g, b.active, murder, onBear(b))
			harmless(b, b.active)
			b.g.WithWriteLock(func() { b.g.StackMeta[id].Seq = 0 })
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

// TestAnswersNowOwnPumpUnderHarmlessTrigger: a pump that counts only
// while its own creature is targeted (#7194) or could be swept (#7227)
// waits for that threat to be on top as well. The sweep deals damage,
// which toughness answers (#8281).
func TestAnswersNowOwnPumpUnderHarmlessTrigger(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	pyroclasm := game.Card{Name: "Pyroclasm", TypeLine: "Sorcery", ManaCost: "{1}{R}", OracleID: oraclePyroclasmPS}
	for _, buried := range []bool{false, true} {
		name := "on top"
		if buried {
			name = "under a trigger"
		}
		t.Run(name, func(t *testing.T) {
			for _, c := range []struct {
				row     game.Card
				threat  game.Card
				targets bool
			}{{firebreather(), murder, true}, {adapter(), pyroclasm, false}} {
				b := newKindBoard(t, 1, false)
				row := battlefieldCard(b.g, b.seat, c.row)
				advanceTo(t, b.g, game.StepPrecombatMain)
				if c.targets {
					pushSpellAW(b.g, b.active, c.threat, targetCard(row))
				} else {
					pushSpellAW(b.g, b.active, c.threat)
				}
				if buried {
					src := battlefieldCard(b.g, b.active, creature("Cast Trigger Source", "{1}{R}", 1, 1))
					pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, "Cast Trigger Source — whenever a player casts a spell", nil)
				}
				givePriority(b.g, b.seat)
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), c.row.Name, row, legal.KindActivate, verdict(!buried))
			}
		})
	}
}

// TestAnswersNowRedirectUnderHarmlessTrigger: Spellskite's redirect
// (#7416) is an answer to the threat it moves, so it waits with it.
func TestAnswersNowRedirectUnderHarmlessTrigger(t *testing.T) {
	g, me, opp, other, skite, bear := skiteBoard(t)
	murder := pushSpellAW(g, opp, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}"}, targetCard(bear))
	src := battlefieldCard(g, other, creature("Cast Trigger Source", "{1}{R}", 1, 1))
	trigger := pushAbilityAW(g, other, src, game.StackItemTriggered, "Cast Trigger Source — whenever a player casts a spell", nil)
	if got := skiteVerdict(t, g, me, skite, murder); got != "false" {
		t.Errorf("Spellskite at a Murder under another opponent's trigger: answers_now %s, want false", got)
	}
	g.WithWriteLock(func() { delete(g.StackMeta, trigger) })
	if got := skiteVerdict(t, g, me, skite, murder); got != "true" {
		t.Errorf("Spellskite at the Murder once the trigger has resolved: answers_now %s, want true", got)
	}
}
