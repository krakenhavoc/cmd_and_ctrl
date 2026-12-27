package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_counter_activation_test.go — #7787 and #7805 for a counter
// that is an activated ability: Glen Elendra Archmage held at a spell that
// can't be countered stopped its controller, and so did Disruptive Student
// at a spell their own counter already targets. A payment that is worth
// making whatever the counter does keeps the stop.

var (
	archmageCA   = game.Card{Name: "Glen Elendra Archmage", TypeLine: "Creature — Faerie Wizard", ManaCost: "{3}{U}", Power: 2, Toughness: 2, OracleID: "5f3f68b5-8c6a-4181-bb8a-9c73967d198a"}
	studentCA    = game.Card{Name: "Disruptive Student", TypeLine: "Creature — Human Wizard", ManaCost: "{2}{U}", Power: 1, Toughness: 1, OracleID: "74315869-46e3-43a2-abc0-d86d0a70d343"}
	hexcatcherCA = game.Card{Name: "Vodalian Hexcatcher", TypeLine: "Creature — Merfolk Wizard", ManaCost: "{1}{U}", Power: 1, Toughness: 2, OracleID: "4246b503-0da8-4de7-9343-9dfb3c3672df"}
	savantCA     = game.Card{Name: "Soratami Savant", TypeLine: "Creature — Moonfolk Wizard", ManaCost: "{2}{U}{U}", Power: 2, Toughness: 2, OracleID: "33cbb650-a756-4e06-8b18-6cc97b2340b4"}
	willCA       = game.Card{Name: "Wisedrafter's Will", TypeLine: "Enchantment", ManaCost: "{U}", OracleID: "7e09daa4-a0e6-447b-b0c5-6b1bf728525f"}
	machinistCA  = game.Card{Name: "Stronghold Machinist", TypeLine: "Creature — Human Spellshaper", ManaCost: "{2}{U}", Power: 1, Toughness: 1, OracleID: "50bbbb39-4709-478f-bb51-716c7e4f8323"}
	broochCA     = game.Card{Name: "Null Brooch", TypeLine: "Artifact", ManaCost: "{4}", OracleID: "6f885041-3e57-4a69-84f2-fd207ff9f31b"}
	patronCA     = game.Card{Name: "Patron Wizard", TypeLine: "Creature — Human Wizard", ManaCost: "{U}{U}{U}", Power: 2, Toughness: 2, OracleID: "2d70b4fe-7aaf-4ffd-920c-023b44707e1f"}
	crabCA       = game.Card{Name: "Mirrorshell Crab", TypeLine: "Artifact Creature — Crab", ManaCost: "{5}{U}{U}", Power: 5, Toughness: 7, OracleID: "cd727e02-5064-4b89-9398-e3cc4463ba56"}
	sayerCA      = game.Card{Name: "The Sayer of Don't", TypeLine: "Legendary Creature — Human Performer", ManaCost: "{5}{U}", Power: 4, Toughness: 4, OracleID: "8580fa33-5bbc-4dff-9c54-226d547afd3f"}
	corruptedCA  = game.Card{Name: "Ertai, the Corrupted", TypeLine: "Legendary Creature — Phyrexian Human Wizard", ManaCost: "{2}{W}{U}{B}", Power: 3, Toughness: 4, OracleID: "36934bd0-b275-4222-926c-b5a74cf0967d"}

	divinationCA = game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}", OracleID: "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"}
	damnationCA  = game.Card{Name: "Damnation", TypeLine: "Sorcery", ManaCost: "{2}{B}{B}", OracleID: oracleDamnationSS}
	starCA       = game.Card{Name: "Star of Extinction", TypeLine: "Sorcery", ManaCost: "{5}{R}{R}", OracleID: "48220e6c-5752-46e0-9b7f-f0eef274d929"}
	emmaraCA     = game.Card{Name: "Emmara, Soul of the Accord", TypeLine: "Legendary Creature — Elf Cleric", ManaCost: "{G}{W}", Power: 2, Toughness: 2, OracleID: "c65ba242-3369-48a9-864f-1b1f85238f67"}
	buccaneerCA  = game.Card{Name: "Glint-Horn Buccaneer", TypeLine: "Creature — Minotaur Pirate", ManaCost: "{1}{R}{R}", Power: 2, Toughness: 4, OracleID: "64ad5657-78e9-4f34-8877-18c4f51fff9a"}
	rootwallaCA  = game.Card{Name: "Basking Rootwalla", TypeLine: "Creature — Lizard", ManaCost: "{G}", Power: 1, Toughness: 1, OracleID: "b2ec080f-ad5d-4274-91e3-bc6ac89fc3e4"}
)

// counterRowBoard is an opponent's precombat main phase with the seat
// holding five Islands and nothing in hand.
func counterRowBoard(t *testing.T) *kindBoard {
	t.Helper()
	b := newKindBoard(t, 1, false)
	advanceTo(t, b.g, game.StepPrecombatMain)
	lands(b.g, b.seat, "Island", "Island", 5)
	return b
}

// uncounterableAt puts the active player's spell on the stack, marked
// uncounterable.
func uncounterableAt(b *kindBoard, c game.Card, targets ...game.TargetRef) uuid.UUID {
	id := pushSpellAW(b.g, b.active, c, targets...)
	markUncounterable(b.g, id)
	return id
}

// activationVerdicts is every verdict on source's activations that name
// target, keyed by the verdict.
func activationVerdicts(t *testing.T, b *kindBoard, source, target uuid.UUID) map[string]int {
	t.Helper()
	givePriority(b.g, b.seat)
	out := map[string]int{}
	for _, m := range movesFrom(legal.EnumerateFor(b.g, b.seat.ID), source, legal.KindActivate) {
		if paramsName(m, target) {
			out[verdictString(m.AnswersNow)]++
		}
	}
	return out
}

func wantOnly(t *testing.T, what string, got map[string]int, want string) {
	t.Helper()
	if len(got) != 1 || got[want] == 0 {
		t.Errorf("%s: answers_now %v, want every move %s", what, got, want)
	}
}

// TestAnswersNowActivatedCounterAtAnUncounterableSpell: each cost shape is
// false at a spell that can't be countered and threatens nothing, and keeps
// its class at the same spell when it can be countered.
func TestAnswersNowActivatedCounterAtAnUncounterableSpell(t *testing.T) {
	for _, tc := range []struct {
		card  game.Card
		setup func(b *kindBoard)
	}{
		{card: archmageCA},
		{card: studentCA},
		{card: hexcatcherCA},
		{card: savantCA},
		{card: willCA},
		{card: patronCA},
		{card: machinistCA, setup: func(b *kindBoard) { handCard(b.seat, divinationCA) }},
		{card: broochCA, setup: func(b *kindBoard) { handCard(b.seat, divinationCA) }},
	} {
		t.Run(tc.card.Name, func(t *testing.T) {
			b := counterRowBoard(t)
			src := battlefieldCard(b.g, b.seat, tc.card)
			if tc.setup != nil {
				tc.setup(b)
			}
			div := pushSpellAW(b.g, b.active, divinationCA)
			wantOnly(t, "at a Divination", activationVerdicts(t, b, src, div), "absent")
			markUncounterable(b.g, div)
			wantOnly(t, "at an uncounterable Divination", activationVerdicts(t, b, src, div), "false")
		})
	}
}

// TestAnswersNowChanneledCounter: a channel ability is activated from the
// hand and gives up only its own card, so it reads as any other counter. A
// discard payoff keeps its stop.
func TestAnswersNowChanneledCounter(t *testing.T) {
	b := counterRowBoard(t)
	crab := handCard(b.seat, crabCA)
	div := pushSpellAW(b.g, b.active, divinationCA)
	wantOnly(t, "Mirrorshell Crab at a Divination", activationVerdicts(t, b, crab, div), "absent")
	markUncounterable(b.g, div)
	wantOnly(t, "Mirrorshell Crab at an uncounterable Divination", activationVerdicts(t, b, crab, div), "false")
	damnation := uncounterableAt(b, damnationCA)
	wantOnly(t, "Mirrorshell Crab at an uncounterable Damnation", activationVerdicts(t, b, crab, damnation), "false")
	battlefieldCard(b.g, b.seat, buccaneerCA)
	wantOnly(t, "Mirrorshell Crab beside Glint-Horn Buccaneer", activationVerdicts(t, b, crab, damnation), "absent")
}

// TestAnswersNowActivatedCounterWhosePaymentAnswers: the payment is worth
// making though the counter does nothing, so the stop stays.
func TestAnswersNowActivatedCounterWhosePaymentAnswers(t *testing.T) {
	at := func(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: id} }
	for _, tc := range []struct {
		name  string
		card  game.Card
		spell func(b *kindBoard, src uuid.UUID) uuid.UUID
	}{
		{"sacrificing itself under a sweep", archmageCA, func(b *kindBoard, _ uuid.UUID) uuid.UUID {
			return uncounterableAt(b, damnationCA)
		}},
		{"sacrificing itself under removal aimed at it", archmageCA, func(b *kindBoard, src uuid.UUID) uuid.UUID {
			return uncounterableAt(b, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}, at(src))
		}},
		{"sacrificing itself under a targeted spell that also sweeps", archmageCA, func(b *kindBoard, _ uuid.UUID) uuid.UUID {
			land := battlefieldCard(b.g, b.other, basic("Mountain", "Mountain"))
			return uncounterableAt(b, starCA, at(land))
		}},
		{"sacrificing another creature under a sweep", hexcatcherCA, func(b *kindBoard, _ uuid.UUID) uuid.UUID {
			return uncounterableAt(b, damnationCA)
		}},
		{"discarding with a madness card in hand", machinistCA, func(b *kindBoard, _ uuid.UUID) uuid.UUID {
			handCard(b.seat, rootwallaCA)
			handCard(b.seat, divinationCA)
			return uncounterableAt(b, divinationCA)
		}},
		{"discarding a hand with a madness card in it", broochCA, func(b *kindBoard, _ uuid.UUID) uuid.UUID {
			handCard(b.seat, rootwallaCA)
			handCard(b.seat, divinationCA)
			return uncounterableAt(b, divinationCA)
		}},
		{"discarding for a payoff", machinistCA, func(b *kindBoard, _ uuid.UUID) uuid.UUID {
			battlefieldCard(b.g, b.seat, buccaneerCA)
			handCard(b.seat, divinationCA)
			return uncounterableAt(b, divinationCA)
		}},
		{"declaring sac_outlet", corruptedCA, func(b *kindBoard, _ uuid.UUID) uuid.UUID {
			return uncounterableAt(b, damnationCA)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := counterRowBoard(t)
			src := battlefieldCard(b.g, b.seat, tc.card)
			target := tc.spell(b, src)
			got := activationVerdicts(t, b, src, target)
			if len(got) == 0 || got["false"] != 0 {
				t.Errorf("answers_now %v, want no false", got)
			}
		})
	}
}

// TestAnswersNowActivatedCounterReadsThePaymentItMakes: with one creature
// targeted, only the payment that gives that one up keeps its class.
func TestAnswersNowActivatedCounterReadsThePaymentItMakes(t *testing.T) {
	b := counterRowBoard(t)
	hex := battlefieldCard(b.g, b.seat, hexcatcherCA)
	fish := battlefieldCard(b.g, b.seat, game.Card{Name: "Other Merfolk", TypeLine: "Creature — Merfolk", ManaCost: "{U}", Power: 1, Toughness: 1})
	murder := uncounterableAt(b, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
		game.TargetRef{Kind: game.TargetCard, ID: fish})
	givePriority(b.g, b.seat)
	saw := map[string]bool{}
	for _, m := range movesFrom(legal.EnumerateFor(b.g, b.seat.ID), hex, legal.KindActivate) {
		want := "false"
		if paramsName(m, fish) {
			want = "absent"
		}
		saw[want] = true
		if got := verdictString(m.AnswersNow); got != want {
			t.Errorf("%s at the Murder %s: answers_now %s, want %s", m.Label, murder, got, want)
		}
	}
	if len(saw) != 2 {
		t.Errorf("saw payments %v, want one of each", saw)
	}
}

// TestAnswersNowActivatedCounterThatTaps: a creature tapped before blocks
// can't be made to attack or block, so the stop stays there, and so it does
// beside a payoff for the tap.
func TestAnswersNowActivatedCounterThatTaps(t *testing.T) {
	for _, step := range []game.Step{game.StepPrecombatMain, game.StepBeginCombat} {
		b := counterRowBoard(t)
		student := battlefieldCard(b.g, b.seat, studentCA)
		patron := battlefieldCard(b.g, b.seat, patronCA)
		advanceTo(t, b.g, step)
		div := uncounterableAt(b, divinationCA)
		want := "false"
		if step == game.StepBeginCombat {
			want = "absent"
		}
		wantOnly(t, "Disruptive Student in "+string(step), activationVerdicts(t, b, student, div), want)
		wantOnly(t, "Patron Wizard in "+string(step), activationVerdicts(t, b, patron, div), want)
	}
	b := counterRowBoard(t)
	emmara := emmaraCA
	emmara.TypeLine = "Legendary Creature — Elf Wizard"
	battlefieldCard(b.g, b.seat, emmara)
	patron := battlefieldCard(b.g, b.seat, patronCA)
	wantOnly(t, "Patron Wizard tapping for a payoff", activationVerdicts(t, b, patron, uncounterableAt(b, divinationCA)), "absent")
}

// TestAnswersNowActivatedCounterThatRemovesCounters: a don't counter does
// nothing by itself, and taking a -1/-1 counter off makes the creature
// bigger.
func TestAnswersNowActivatedCounterThatRemovesCounters(t *testing.T) {
	for _, tc := range []struct{ kind, want string }{{"don't", "false"}, {game.CounterMinusOne, "absent"}} {
		b := counterRowBoard(t)
		sayer := sayerCA
		sayer.Counters = map[string]int{tc.kind: 2}
		src := battlefieldCard(b.g, b.seat, sayer)
		wantOnly(t, "removing two "+tc.kind+" counters", activationVerdicts(t, b, src, uncounterableAt(b, divinationCA)), tc.want)
	}
}

// studentAt puts the seat's Disruptive Student activation on the stack,
// aimed at target.
func studentAt(t *testing.T, b *kindBoard, target uuid.UUID) uuid.UUID {
	t.Helper()
	tapped := studentCA
	tapped.Tapped = true
	src := battlefieldCard(b.g, b.seat, tapped)
	ref, label := activatedRefAW(t, studentCA, "Counter target spell")
	return pushAbilityAW(b.g, b.seat, src, game.StackItemActivated, label, ref, game.TargetRef{Kind: game.TargetCard, ID: target})
}

// TestAnswersNowSecondCounterBesideAnActivatedOne is #7805 with an
// activated counter on either side: the seat's Disruptive Student ability
// at the Divination passes a Negate and a second Student, and a
// Counterspell there passes a Student. An opponent's item above the
// ability keeps the stop.
func TestAnswersNowSecondCounterBesideAnActivatedOne(t *testing.T) {
	b, _, div, _, _ := ownCounterBoard(t, 1, ownCounterspell())
	student := battlefieldCard(b.g, b.seat, studentCA)
	wantOnly(t, "Disruptive Student under your Counterspell", activationVerdicts(t, b, student, div), "false")

	b, negate, div, _, own := ownCounterBoard(t, 1, ownCounterspell())
	b.g.WithWriteLock(func() { b.g.StackMeta[own].Targets[0].ID = uuid.New() })
	if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "absent" {
		t.Fatalf("Negate with no counter at the Divination: answers_now %s, want absent", got)
	}
	studentAt(t, b, div)
	if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "false" {
		t.Errorf("Negate under your Disruptive Student: answers_now %s, want false", got)
	}
	second := battlefieldCard(b.g, b.seat, studentCA)
	wantOnly(t, "a second Disruptive Student", activationVerdicts(t, b, second, div), "false")
	pushSpellAW(b.g, b.other, game.Card{Name: "Hush", TypeLine: "Instant", ManaCost: "{W}"})
	if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "absent" {
		t.Errorf("Negate with an opponent's spell above the ability: answers_now %s, want absent", got)
	}
	wantOnly(t, "a second Disruptive Student under it", activationVerdicts(t, b, second, div), "absent")
}

// TestAnswersNowActivatedCounterGetsALaterWindow plays the pass out from
// every seat: the opponent pays {1} for Disruptive Student, and the seat
// has priority with the Divination still on the stack and both backups'
// stops back.
func TestAnswersNowActivatedCounterGetsALaterWindow(t *testing.T) {
	for offset := 1; offset < 4; offset++ {
		b := newKindBoard(t, offset, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		lands(b.g, b.seat, "Island", "Island", 4)
		lands(b.g, b.active, "Island", "Island", 1)
		negate := handCard(b.seat, game.Card{Name: "Negate", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: oracleNegate})
		div := pushSpellAW(b.g, b.active, divinationCA)
		pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		first := battlefieldCard(b.g, b.seat, studentCA)
		givePriority(b.g, b.seat)
		if err := b.g.ActivateCatalogAbility(b.seat.ID, first, 0, game.ActivateAbilityParams{
			Targets: []game.TargetRef{{Kind: game.TargetCard, ID: div}},
		}); err != nil {
			t.Fatalf("activate Disruptive Student: %v", err)
		}
		second := battlefieldCard(b.g, b.seat, studentCA)
		if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "false" {
			t.Errorf("seat +%d: Negate under your Disruptive Student: answers_now %s, want false", offset, got)
		}
		wantOnly(t, "a second Disruptive Student", activationVerdicts(t, b, second, div), "false")
		givePriority(b.g, b.active)
		for range 8 {
			if len(b.g.PendingChoices) > 0 {
				break
			}
			if err := b.g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		if len(b.g.PendingChoices) == 0 {
			t.Fatal("Disruptive Student never asked for {1}")
		}
		if err := b.g.ResolvePayUnless(b.g.PendingChoices[0].ID, b.active.ID, true); err != nil {
			t.Fatalf("pay {1}: %v", err)
		}
		passUntilOnStack(t, b.g, b.seat, 2)
		if got := ownStackVerdict(t, b.g, b.seat, negate, legal.KindCast, div); got != "absent" {
			t.Errorf("seat +%d: Negate once the ability is gone: answers_now %s, want absent", offset, got)
		}
		wantOnly(t, "a second Disruptive Student once the first is gone", activationVerdicts(t, b, second, div), "absent")
	}
}
