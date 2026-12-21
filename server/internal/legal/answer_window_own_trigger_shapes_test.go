package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_trigger_shapes_test.go — #6999, ADR 0009's amendment
// of 2026-12-19. With the seat's own trigger on top of the stack, a move
// the trigger would change or lose answers it now, not only a move aimed
// at the trigger itself (#6523): one aimed at the trigger's source
// (Otawara bouncing your own Mystic Remora in response to its cumulative
// upkeep, seed 50319 t4), a copy of the seat's spell below it (Stella Lee
// under her own exile trigger, seed 51100 t6), and an activation the
// trigger would copy (Deepfathom Skulker under Ulalek, seed 51600 t9).
// The seat's own spell on top keeps passing (#323).

const (
	oracleOtawaraOT   = "e9b6a394-691c-425a-9307-76d8edc7375e"
	oracleRemoraOT    = "8a52f3c0-2552-4425-b2e3-5496eb2232a7"
	oracleStellaLeeOT = "8d0da2f9-0e05-4a94-8d42-fd57d06b09ba"
	oracleSkulkerOT   = "a09a4556-8913-495c-8768-e05413c48f0b"
	oracleUlalekOT    = "9f6828e3-39d9-45d9-9bf1-0e3737a0321e"

	remoraUpkeepLabel = "Mystic Remora — cumulative upkeep {1}"
	stellaTrigLabel   = "Stella Lee, Wild Card — exile the top card of your library; you may play it until the end of your next turn"
	ulalekTrigLabel   = "Ulalek, Fused Atrocity — you may pay {C}{C}; if you do, copy all spells you control, then copy all other activated and triggered abilities you control"
)

// ownTopBoard is the active seat at `step`, hands cleared.
func ownTopBoard(t *testing.T, step game.Step) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, step)
	return g, me, opp
}

// moveNaming is the move of `kind` from `source` whose params name `id`.
func moveNaming(t *testing.T, g *game.Game, seat, source uuid.UUID, kind legal.Kind, id uuid.UUID) legal.Move {
	t.Helper()
	moves := legal.EnumerateFor(g, seat)
	for _, m := range movesFrom(moves, source, kind) {
		if paramsName(m, id) {
			return m
		}
	}
	t.Fatalf("no %s move from %s names %s: %v", kind, source, id, labels(moves))
	return legal.Move{}
}

// otawaraBoard is the Otawara shape: Mystic Remora's cumulative upkeep
// trigger on the stack in the seat's upkeep, Otawara in hand, four
// Islands, and a second permanent of the seat's to aim at instead.
func otawaraBoard(t *testing.T) (g *game.Game, me *game.Player, ota, remora, other, trig uuid.UUID) {
	t.Helper()
	g, me, _ = ownTopBoard(t, game.StepUpkeep)
	remora = battlefieldCard(g, me, game.Card{Name: "Mystic Remora", TypeLine: "Enchantment", OracleID: oracleRemoraOT})
	other = battlefieldCard(g, me, game.Card{Name: "Your Rock", TypeLine: "Artifact"})
	ota = handCard(me, game.Card{Name: "Otawara, Soaring City", TypeLine: "Legendary Land", OracleID: oracleOtawaraOT})
	lands(g, me, "Island", "Island", 4)
	trig = pushAbilityAW(g, me, remora, game.StackItemTriggered, remoraUpkeepLabel, nil)
	givePriority(g, me)
	return g, me, ota, remora, other, trig
}

func TestAnswersNowOwnTriggerSourceIsAnsweredByAMoveAimedAtIt(t *testing.T) {
	g, me, ota, remora, _, _ := otawaraBoard(t)
	m := moveNaming(t, g, me.ID, ota, legal.KindActivate, remora)
	if verdictString(m.AnswersNow) != "true" {
		t.Errorf("Otawara bouncing the source of your own trigger on top of the stack: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
	}
}

func TestAnswersNowOwnTriggerMoveAimedElsewhereKeepsTheVerdict(t *testing.T) {
	g, me, ota, _, other, _ := otawaraBoard(t)
	m := moveNaming(t, g, me.ID, ota, legal.KindActivate, other)
	if verdictString(m.AnswersNow) == "true" {
		t.Errorf("Otawara aimed at a permanent the trigger does not involve: answers_now true, want the verdict it had before #6999 (%s)", m.Label)
	}
}

func TestAnswersNowOwnSpellOnTopOfTheSourceTriggerKeepsTheVerdict(t *testing.T) {
	g, me, ota, remora, _, _ := otawaraBoard(t)
	pushSpellAW(g, me, game.Card{Name: "Your Spell", TypeLine: "Instant", ManaCost: "{U}"})
	m := moveNaming(t, g, me.ID, ota, legal.KindActivate, remora)
	if verdictString(m.AnswersNow) == "true" {
		t.Errorf("your own spell on top: answers_now true, want the verdict it had before #6999 (%s)", m.Label)
	}
}

// stellaBoard is the Stella Lee shape: the seat has cast three spells
// this turn, its instant is on the stack, and Stella Lee's own exile
// trigger is on top of it (unless spellOnTop puts a second spell there).
func stellaBoard(t *testing.T, trigger bool) (g *game.Game, me *game.Player, stella, spell uuid.UUID) {
	t.Helper()
	g, me, _ = ownTopBoard(t, game.StepPrecombatMain)
	stella = battlefieldCard(g, me, game.Card{Name: "Stella Lee, Wild Card", TypeLine: "Legendary Creature — Human Rogue", OracleID: oracleStellaLeeOT})
	g.WithWriteLock(func() {
		if g.SpellsCastThisTurn == nil {
			g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{}
		}
		g.SpellsCastThisTurn[me.ID] = game.CastTally{Total: 3}
	})
	spell = pushSpellAW(g, me, game.Card{Name: "Your Spell", TypeLine: "Instant", ManaCost: "{U}"})
	if trigger {
		pushAbilityAW(g, me, stella, game.StackItemTriggered, stellaTrigLabel, nil)
	}
	givePriority(g, me)
	return g, me, stella, spell
}

func TestAnswersNowOwnTriggerOverYourSpellIsAnsweredByACopyOfTheSpell(t *testing.T) {
	g, me, stella, spell := stellaBoard(t, true)
	m := moveNaming(t, g, me.ID, stella, legal.KindActivate, spell)
	if verdictString(m.AnswersNow) != "true" {
		t.Errorf("Stella Lee copying your spell below your own trigger: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
	}
}

func TestAnswersNowYourSpellOnTopIsNotAnsweredByACopyOfIt(t *testing.T) {
	g, me, stella, spell := stellaBoard(t, false)
	m := moveNaming(t, g, me.ID, stella, legal.KindActivate, spell)
	if verdictString(m.AnswersNow) == "true" {
		t.Errorf("your own spell alone on the stack: answers_now true, want the #323 carve-out to pass it (%s)", m.Label)
	}
}

// ulalekBoard is the Ulalek shape: Deepfathom Skulker, {3}{C} from Sol
// Ring and two Islands, Ulalek on the battlefield, and a trigger of the
// seat's on top: Ulalek's (which declares CopiesOwnAbilities) or another
// of its own that copies nothing.
func ulalekBoard(t *testing.T, ulalek bool) (g *game.Game, me *game.Player, skulker uuid.UUID) {
	t.Helper()
	g, me, _ = ownTopBoard(t, game.StepPrecombatMain)
	skulker = battlefieldCard(g, me, game.Card{Name: "Deepfathom Skulker", TypeLine: "Creature — Eldrazi", OracleID: oracleSkulkerOT, Power: 4, Toughness: 4})
	battlefieldCard(g, me, game.Card{Name: "Sol Ring", TypeLine: "Artifact", OracleID: oracleSolRingLegal})
	lands(g, me, "Island", "Island", 2)
	src := battlefieldCard(g, me, game.Card{Name: "Ulalek, Fused Atrocity", TypeLine: "Legendary Creature — Eldrazi", OracleID: oracleUlalekOT, Power: 2, Toughness: 5})
	label := ulalekTrigLabel
	if !ulalek {
		src = battlefieldCard(g, me, game.Card{Name: "Trigger Source", TypeLine: "Artifact"})
		label = "your trigger"
	}
	pushAbilityAW(g, me, src, game.StackItemTriggered, label, nil)
	givePriority(g, me)
	return g, me, skulker
}

func TestAnswersNowOwnTriggerThatCopiesYourAbilitiesIsAnsweredByAnActivation(t *testing.T) {
	g, me, skulker := ulalekBoard(t, true)
	ms := movesFrom(legal.EnumerateFor(g, me.ID), skulker, legal.KindActivate)
	if len(ms) == 0 {
		t.Fatal("Deepfathom Skulker offers no activation")
	}
	for _, m := range ms {
		if verdictString(m.AnswersNow) != "true" {
			t.Errorf("Deepfathom Skulker activated under your own Ulalek trigger, which copies it: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
		}
	}
}

func TestAnswersNowOwnTriggerThatCopiesNothingKeepsAnActivationsVerdict(t *testing.T) {
	g, me, skulker := ulalekBoard(t, false)
	for _, m := range movesFrom(legal.EnumerateFor(g, me.ID), skulker, legal.KindActivate) {
		if verdictString(m.AnswersNow) == "true" {
			t.Errorf("an activation under your own trigger that copies nothing: answers_now true, want the verdict it had before #6999 (%s)", m.Label)
		}
	}
}

func TestUlalekDeclaresCopiesOwnAbilities(t *testing.T) {
	c := game.Card{Name: "Ulalek, Fused Atrocity", OracleID: oracleUlalekOT}
	p, ok := game.TriggeredKeyPurpose(&c, ulalekTrigLabel)
	if !ok {
		t.Fatalf("Ulalek has no triggered ability keyed %q", ulalekTrigLabel)
	}
	if !p.CopiesOwnAbilities {
		t.Error("Ulalek's trigger does not declare CopiesOwnAbilities")
	}
}

// TestAnswersNowOwnTriggerThatLeavesItsSourceAloneKeepsTheVerdict is
// #7052: a move aimed at the source of the seat's own trigger matches
// only when the trigger would sacrifice that source (cumulative upkeep,
// echo, fading, vanishing). A trigger that does nothing to its source (a
// creature's own "you gain 2 life", Niv-Mizzet's draw) leaves a Lightning
// Bolt aimed at it the same play after it resolves, so the bolt keeps the
// verdict it had before #6999 and the own-stack carve-out passes.
func TestAnswersNowOwnTriggerThatLeavesItsSourceAloneKeepsTheVerdict(t *testing.T) {
	g, me, _ := ownTopBoard(t, game.StepPrecombatMain)
	src := battlefieldCard(g, me, creature("Your Drainer", "{2}{B}", 4, 5))
	bolt := handCard(me, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt})
	lands(g, me, "Mountain", "Mountain", 1)
	pushAbilityAW(g, me, src, game.StackItemTriggered, "Your Drainer — you gain 2 life", nil)
	givePriority(g, me)
	m := moveNaming(t, g, me.ID, bolt, legal.KindCast, src)
	if verdictString(m.AnswersNow) == "true" {
		t.Errorf("Lightning Bolt aimed at the source of your own trigger that leaves it alone: answers_now true, want the verdict it had before #6999 (%s)", m.Label)
	}
}
