package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// frankensteins_monster_test.go — Frankenstein's Monster (The Dark, S82
// seam entry-exile-x-from-graveyard, ADR 0170 amendment 2026-12-01):
//
//	"As this creature enters, exile X creature cards from your graveyard.
//	 If you can't, put this creature into its owner's graveyard instead of
//	 onto the battlefield. For each creature card exiled this way, this
//	 creature enters with a +2/+0, +1/+1, or +0/+2 counter on it."

const frankensteinOracle = "100218ce-1572-4bce-bb00-d2df5f68705c"

func TestFrankensteinsMonsterIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(frankensteinOracle)
	if !ok {
		t.Fatal("Frankenstein's Monster is not registered")
	}
	if spec.Name != "Frankenstein's Monster" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// fmGrave puts a card into a player's graveyard.
func fmGrave(p *game.Player, name, typeLine string) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
	return id
}

// fmCast casts the Monster with X = x, paying {X}{B}{B} from a pool of
// black mana, and passes priority so it resolves.
func fmCast(t *testing.T, g *game.Game, x int) (uuid.UUID, *game.Player) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Frankenstein's Monster", TypeLine: "Creature — Zombie", ManaCost: "{X}{B}{B}",
		OracleID: frankensteinOracle, Power: 0, Toughness: 1, Owner: me.ID, Controller: me.ID})
	effectstest.FillPoolColored(me, "B", x+2)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: x, Strict: true}); err != nil {
		t.Fatalf("cast with X=%d: %v", x, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id, me
}

func fmCounterPrompt(g *game.Game, me uuid.UUID) *game.PendingChoice {
	return effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryCounterKind, me)
}

func fmAnswerCounter(t *testing.T, g *game.Game, me uuid.UUID, kind string) {
	t.Helper()
	c := fmCounterPrompt(g, me)
	if c == nil {
		t.Fatalf("no entry_counter_kind prompt open to answer %s", kind)
	}
	for i, o := range c.PickOptions {
		if o.Label == kind {
			if err := g.ResolveEntryCounterKind(c.ID, me, i); err != nil {
				t.Fatalf("ResolveEntryCounterKind %s: %v", kind, err)
			}
			return
		}
	}
	t.Fatalf("the counter prompt offers %+v, not %s", c.PickOptions, kind)
}

func fmCounters(t *testing.T, g *game.Game, id uuid.UUID) map[string]int {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("Frankenstein's Monster is not on the battlefield")
	}
	return c.Counters
}

// CR 614.12, 107.3m: X = 2 asks for exactly two creature cards from the
// caster's own graveyard before the Monster enters, then one counter
// question per card exiled; the Monster arrives with those counters.
func TestFrankensteinsMonsterExilesXAndEntersWithAChosenCounterForEach(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bearA := fmGrave(me, "Bear A", "Creature — Bear")
	bearB := fmGrave(me, "Bear B", "Creature — Bear")
	bearC := fmGrave(me, "Bear C", "Artifact Creature — Golem")
	sorcery := fmGrave(me, "Old Sorcery", "Sorcery")
	theirs := fmGrave(opp, "Their Bear", "Creature — Bear")

	id, _ := fmCast(t, g, 2)
	c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileFromGraveyard, me.ID)
	if c == nil {
		t.Fatal("the Monster did not ask which creature cards to exile")
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Fatal("the Monster entered before the choice (CR 614.12)")
	}
	if c.ChooseMin != 2 || c.ChooseMax != 2 {
		t.Errorf("bounds %d..%d, want 2..2 (X)", c.ChooseMin, c.ChooseMax)
	}
	offered := map[uuid.UUID]bool{}
	for _, cand := range c.ChooseCards {
		offered[cand] = true
	}
	if len(offered) != 3 || !offered[bearA] || !offered[bearB] || !offered[bearC] {
		t.Errorf("candidates %v, want the three creature cards in my graveyard", c.ChooseCards)
	}
	if offered[sorcery] || offered[theirs] {
		t.Error("a noncreature card or another player's card was offered")
	}

	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyard, me.ID, bearA, bearC)
	if !g.Exile.Contains(bearA) || !g.Exile.Contains(bearC) || !me.Graveyard.Contains(bearB) {
		t.Fatal("the two named creature cards were not exiled (and only they)")
	}
	cp := fmCounterPrompt(g, me.ID)
	if cp == nil {
		t.Fatal("no counter question after the exile")
	}
	if cp.Count != 2 || len(cp.PickOptions) != 3 || cp.PickOptions[0].Label != "+2/+0" || cp.PickOptions[1].Label != "+1/+1" || cp.PickOptions[2].Label != "+0/+2" {
		t.Errorf("counter prompt count %d options %+v, want 2 left over +2/+0, +1/+1, +0/+2", cp.Count, cp.PickOptions)
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Fatal("the Monster entered before its counters were chosen")
	}
	fmAnswerCounter(t, g, me.ID, "+2/+0")
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Fatal("the Monster entered with one counter question still open")
	}
	fmAnswerCounter(t, g, me.ID, "+0/+2")
	got := fmCounters(t, g, id)
	if got["+2/+0"] != 1 || got["+0/+2"] != 1 || got[game.CounterPlusOne] != 0 {
		t.Errorf("counters %v, want one +2/+0 and one +0/+2", got)
	}
	card, _ := effectstest.BattlefieldCard(g, id)
	if card.PowerForComparison() != 2 || card.CurrentToughness() != 3 {
		t.Errorf("P/T %d/%d, want 2/3 (CR 122.1a)", card.PowerForComparison(), card.CurrentToughness())
	}
	if len(g.PendingChoices) != 0 {
		t.Errorf("prompts left open: %+v", g.PendingChoices)
	}
}

// "If you can't": with fewer than X creature cards in the graveyard
// nothing is asked or exiled, and the Monster goes to its owner's
// graveyard instead of the battlefield.
func TestFrankensteinsMonsterGoesToTheGraveyardWhenItCannotExileX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := fmGrave(me, "Bear", "Creature — Bear")
	fmGrave(me, "Old Sorcery", "Sorcery")

	id, _ := fmCast(t, g, 2)
	if c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileFromGraveyard, me.ID); c != nil {
		t.Fatalf("asked with too few creature cards: %+v", c)
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Fatal("the Monster entered though it could not exile two creature cards")
	}
	if !me.Graveyard.Contains(id) {
		t.Error("the Monster is not in its owner's graveyard")
	}
	if !me.Graveyard.Contains(bear) || g.Exile.Contains(bear) {
		t.Error("the lone creature card was exiled")
	}
}

// X = 0 exiles nothing and asks nothing: the Monster enters as a 0/1.
func TestFrankensteinsMonsterWithXZeroEntersBare(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := fmGrave(me, "Bear", "Creature — Bear")
	id, _ := fmCast(t, g, 0)
	if len(g.PendingChoices) != 0 {
		t.Fatalf("X = 0 asked something: %+v", g.PendingChoices)
	}
	if got := fmCounters(t, g, id); len(got) != 0 {
		t.Errorf("counters %v, want none", got)
	}
	if !me.Graveyard.Contains(bear) {
		t.Error("X = 0 exiled a creature card")
	}
}

// The refusals: an answer of the wrong size, a noncreature card, and a
// counter index out of range are refused with the prompt still open.
func TestFrankensteinsMonsterRefusesIllegalAnswers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bearA := fmGrave(me, "Bear A", "Creature — Bear")
	bearB := fmGrave(me, "Bear B", "Creature — Bear")
	sorcery := fmGrave(me, "Old Sorcery", "Sorcery")
	id, _ := fmCast(t, g, 2)
	c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileFromGraveyard, me.ID)
	if c == nil {
		t.Fatal("no exile prompt")
	}
	for _, bad := range [][]uuid.UUID{nil, {bearA}, {bearA, sorcery}, {bearA, bearB, sorcery}} {
		if err := g.ResolveEntryCardChoice(c.ID, me.ID, bad); err == nil {
			t.Fatalf("answer %v was accepted", bad)
		}
	}
	if effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryExileFromGraveyard, me.ID) == nil {
		t.Fatal("a refused answer closed the prompt")
	}
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyard, me.ID, bearA, bearB)
	cp := fmCounterPrompt(g, me.ID)
	if cp == nil {
		t.Fatal("no counter prompt")
	}
	for _, idx := range []int{-1, 3} {
		if err := g.ResolveEntryCounterKind(cp.ID, me.ID, idx); err == nil {
			t.Fatalf("counter index %d was accepted", idx)
		}
	}
	fmAnswerCounter(t, g, me.ID, "+1/+1")
	fmAnswerCounter(t, g, me.ID, "+1/+1")
	if got := fmCounters(t, g, id)[game.CounterPlusOne]; got != 2 {
		t.Errorf("+1/+1 counters %d, want 2", got)
	}
}

// The bot's move list offers both prompts: the exile as a fixed-size set,
// and one move per counter kind.
func TestFrankensteinsMonsterPromptsAreEnumerated(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bearA := fmGrave(me, "Bear A", "Creature — Bear")
	bearB := fmGrave(me, "Bear B", "Creature — Bear")
	fmCast(t, g, 1)
	exiles := 0
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeResolveChoice {
			exiles++
		}
	}
	if exiles != 2 {
		t.Errorf("%d exile answers enumerated, want 2 (one per creature card, X = 1)", exiles)
	}
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyard, me.ID, bearA)
	_ = bearB
	kinds := 0
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeResolveChoice {
			kinds++
		}
	}
	if kinds != 3 {
		t.Errorf("%d counter answers enumerated, want 3", kinds)
	}
}

// A table paused between two counter questions is a restore point: the
// restored table still waits, and the answers finish the entry with every
// counter, the one chosen before the snapshot included.
func TestFrankensteinsMonsterCounterQuestionIsARestorePoint(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bearA := fmGrave(me, "Bear A", "Creature — Bear")
	bearB := fmGrave(me, "Bear B", "Creature — Bear")
	id, _ := fmCast(t, g, 2)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryExileFromGraveyard, me.ID, bearA, bearB)
	fmAnswerCounter(t, g, me.ID, "+2/+0")

	g = effectstest.RestoreRoundTrip(t, g, true)
	cp := fmCounterPrompt(g, me.ID)
	if cp == nil || cp.Count != 1 {
		t.Fatalf("the restored table has no counter question with one left: %+v", cp)
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Fatal("the Monster is on the restored battlefield before its last counter")
	}
	fmAnswerCounter(t, g, me.ID, "+0/+2")
	got := fmCounters(t, g, id)
	if got["+2/+0"] != 1 || got["+0/+2"] != 1 {
		t.Errorf("counters %v after the restored answer, want one +2/+0 and one +0/+2", got)
	}
}
