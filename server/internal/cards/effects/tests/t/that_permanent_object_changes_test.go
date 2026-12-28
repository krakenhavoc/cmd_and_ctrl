package testst

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_permanent_object_changes_test.go: what may happen to "it" while a
// trigger waits without making it another object. Only a zone change does
// (CR 400.7), so each of these the trigger still finds.

const ferventChargeOracle = "6226db2b-d1a8-4c41-b802-67d3f65d2ca3"

func phase(t *testing.T, g *game.Game, id uuid.UUID, in bool) {
	t.Helper()
	g.WithWriteLock(func() {
		if in {
			g.PhaseInForEffect(id)
			return
		}
		if err := g.PhaseOutForEffect(uuid.Nil, id); err != nil {
			t.Fatalf("phase out: %v", err)
		}
	})
}

// becomesCopyOf turns id into a copy of another permanent, until end of turn.
func becomesCopyOf(t *testing.T, g *game.Game, controller, id, of uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		ctx := effectstest.CtxFor(g, &game.StackItem{ID: uuid.New(), Controller: controller})
		if err := (effects.BecomeCopy{Targets: []uuid.UUID{id}, Of: of}).Apply(ctx); err != nil {
			t.Fatalf("become a copy: %v", err)
		}
	})
}

// Fervent Charge's "it gets +2/+2" on an attacker of base power 2.
func TestATriggerStillFindsAPermanentThatChangedWithoutLeaving(t *testing.T) {
	for _, tc := range []struct {
		name   string
		token  bool
		change func(t *testing.T, g *game.Game, me, opp *game.Player, id uuid.UUID)
		want   int
	}{
		{name: "phased out and in", want: 4, change: func(t *testing.T, g *game.Game, _, _ *game.Player, id uuid.UUID) {
			phase(t, g, id, false)
			phase(t, g, id, true)
		}},
		{name: "changed controller", want: 4, change: func(t *testing.T, g *game.Game, _, opp *game.Player, id uuid.UUID) {
			g.WithWriteLock(func() {
				if !g.GainControlForEffect(uuid.Nil, id, opp.ID, g.UntilEndOfTurnDuration(), "test") {
					t.Fatal("control did not change")
				}
			})
		}},
		{name: "became a copy", want: 7, change: func(t *testing.T, g *game.Game, me, opp *game.Player, id uuid.UUID) {
			giant := effectstest.B12Creature(g, opp.ID, "Giant", "Creature — Giant", 5, 5)
			becomesCopyOf(t, g, me.ID, id, giant)
		}},
		{name: "a token", token: true, want: 4},
		{name: "gained an Equipment", want: 4, change: func(t *testing.T, g *game.Game, me, _ *game.Player, id uuid.UUID) {
			effectstest.AttachForTest(t, g, effectstest.B12Permanent(g, me.ID, "Blade", "Artifact — Equipment"), id)
		}},
		{name: "blinked", want: 2, change: func(t *testing.T, g *game.Game, _, _ *game.Player, id uuid.UUID) {
			effectstest.FlickerInResponse(t, g, id)
		}},
		{name: "phased out, in and blinked", want: 2, change: func(t *testing.T, g *game.Game, _, _ *game.Player, id uuid.UUID) {
			phase(t, g, id, false)
			phase(t, g, id, true)
			effectstest.FlickerInResponse(t, g, id)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			effectstest.B12Push(g, me.ID, "Fervent Charge", "Enchantment", ferventChargeOracle, 0, 0)
			typeLine := "Creature — Bear"
			if tc.token {
				typeLine = "Token " + typeLine
			}
			bear := pushSubject(g, me.ID, "Bear", typeLine)
			subjectAttacks(t, g, me, opp, bear)
			subjectTrigger(t, g, bear)
			if tc.change != nil {
				tc.change(t, g, me, opp, bear)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.EffectivePowerWithCounters(t, g, bear); got != tc.want {
				t.Errorf("power %d, want %d", got, tc.want)
			}
		})
	}
}

// A phased-out permanent is treated as though it does not exist
// (CR 702.26b): the trigger does nothing, and does not catch up later.
func TestATriggerDoesNothingToAPhasedOutPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.B12Push(g, me.ID, "Fervent Charge", "Enchantment", ferventChargeOracle, 0, 0)
	bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
	subjectAttacks(t, g, me, opp, bear)
	phase(t, g, bear, false)
	effectstest.PassPriorityAroundTable(t, g)
	phase(t, g, bear, true)
	if got := effectstest.EffectivePowerWithCounters(t, g, bear); got != 2 {
		t.Errorf("power %d, want 2", got)
	}
}

// An attachment that is itself the subject is the same object wherever it is
// attached, and so is one the resolving ability attaches.
func TestTheGuardAcceptsAnAttachmentThatMoved(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
	elk := pushSubject(g, me.ID, "Elk", "Creature — Elk")
	for _, typeLine := range []string{"Artifact — Equipment", "Enchantment — Aura"} {
		it := effectstest.B12Permanent(g, me.ID, "Attachment", typeLine)
		ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Kind: game.StackItemTriggered, SourceCardID: bear, Controller: me.ID,
			Trigger: &game.TriggerContext{Event: game.Event{CardID: it}, Object: &game.ObjectSnapshot{ID: it, Epoch: effectstest.ObjectOf(t, g, it).Epoch}}})
		for _, host := range []uuid.UUID{bear, elk} {
			effectstest.AttachForTest(t, g, it, host)
			if ctx.IsNewTriggerSubject(it) || !ctx.TriggerSubjectHere(it) {
				t.Errorf("%s: refused after it was attached", typeLine)
			}
		}
		effectstest.FlickerInResponse(t, g, it)
		if !ctx.IsNewTriggerSubject(it) || ctx.TriggerSubjectHere(it) {
			t.Errorf("%s: accepted as a new object", typeLine)
		}
	}
}

// "Return that card" follows the card to the graveyard (CR 400.7e). The
// return makes a new object, and the trigger that object sets off finds it.
func TestATriggerFindsThePermanentAnotherTriggerReturned(t *testing.T) {
	for _, savedBetween := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		effectstest.B12Push(g, me.ID, "Surrak and Goreclaw", "Legendary Creature — Human Bear", "95be5f72-1f81-4ec6-9bd9-f0b07bfc874b", 6, 5)
		bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
		aura := effectstest.B12Push(g, me.ID, "Necrogen Communion", "Enchantment — Aura", "ff58459a-0015-4012-86c0-580da4e02676", 0, 0)
		effectstest.AttachForTest(t, g, aura, bear)
		effectstest.KillCreature(t, g, me.ID, bear)
		g.RunStateChecksForTest()
		for i := 0; i < 8 && !g.Battlefield.Contains(bear); i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		subjectTrigger(t, g, bear)
		if savedBetween {
			g = effectstest.RestoreThroughJSON(t, g)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CounterCount(g, bear, game.CounterPlusOne); got != 1 {
			t.Errorf("saved between %v: %d counters on the returned creature, want 1", savedBetween, got)
		}
	}
}

// Strionic Resonator's copy is about the same object as the trigger it copies.
func TestACopiedTriggerIsAboutTheSameObject(t *testing.T) {
	for _, blinked := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		effectstest.B12Push(g, me.ID, "Fervent Charge", "Enchantment", ferventChargeOracle, 0, 0)
		resonator := effectstest.PushCatalogPermanent(g, me.ID, "Strionic Resonator", "Artifact", effectstest.StrionicResonatorOracle, false)
		bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
		subjectAttacks(t, g, me, opp, bear)
		effectstest.FloatForTest(g, me, "CC")
		if err := g.ActivateCatalogAbility(me.ID, resonator, 0, game.ActivateAbilityParams{
			Targets: effectstest.CardRefs(subjectTrigger(t, g, bear))}); err != nil {
			t.Fatalf("Strionic Resonator: %v", err)
		}
		effectstest.AcPassUntilCopy(t, g)
		if n := effectstest.AcCopiesOnStack(g); n != 1 {
			t.Fatalf("setup: %d copies", n)
		}
		want := 6
		if blinked {
			effectstest.FlickerInResponse(t, g, bear)
			want = 2
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.EffectivePowerWithCounters(t, g, bear); got != want {
			t.Errorf("blinked %v: power %d, want %d", blinked, got, want)
		}
	}
}

// "Sacrifice it at the beginning of the next end step": the delayed trigger is
// made by a trigger, and pins the creature itself (ADR 0018 Decision 19).
func TestADelayedSacrificeMadeByATriggerFollowsTheObject(t *testing.T) {
	for _, blinked := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Junkyo Bell", "Artifact", "2935b603-d459-4f50-b244-0746febaaacd", 0, 0)
		bear := pushSubject(g, me.ID, "Bear", "Creature — Bear")
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.AnswerTriggerTargets(t, g, me.ID, bear)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if blinked {
			effectstest.FlickerInResponse(t, g, bear)
		}
		effectstest.AdvanceToEndStep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
		if got := g.Battlefield.Contains(bear); got != blinked {
			t.Errorf("blinked %v: still on the battlefield %v, want %v", blinked, got, blinked)
		}
	}
}

// A trigger saved with no object to compare still resolves: this file's
// renown trigger came from combat damage, which records none.
func TestASavedTriggerWithNoObjectStillResolves(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "game", "testdata", "snapshots", "v7", "renown_trigger_pending.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Snapshot *game.GameSnapshot `json:"snapshot"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	g, err := file.Snapshot.Restore()
	if err != nil {
		t.Fatal(err)
	}
	var item *game.StackItem
	for _, it := range g.StackMeta {
		item = it
	}
	if item == nil || item.Trigger == nil || item.Trigger.Object != nil {
		t.Fatalf("setup: want one trigger with no object, got %+v", item)
	}
	knight := item.SourceCardID
	if effects.NewContext(g, item).IsNewTriggerSubject(knight) {
		t.Error("the guard refused a permanent the save says nothing about")
	}
	before := effectstest.CounterCount(g, knight, game.CounterPlusOne)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, knight, game.CounterPlusOne); got != before+2 {
		t.Errorf("%d counters, want %d (renown 2)", got, before+2)
	}
}

// A land the player picks for Overburden is one of "a land they control". It
// may be the very creature land that entered, back as a new object: the pick
// is a member of a group, not "it" (ADR 0018 Decision 20).
func TestAPickMayBeTheTriggersOwnSubjectBackAsANewObject(t *testing.T) {
	for _, lands := range []int{1, 2} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		effectstest.B12Push(g, me.ID, "Overburden", "Enchantment", "8104e454-77f5-4d38-894e-41ed0d74c17c", 0, 0)
		if lands == 2 {
			effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
		}
		arbor := enters(g, me.ID, game.Card{Name: "Arbor", TypeLine: "Land Creature — Forest Dryad", Power: 1, Toughness: 1})
		subjectTrigger(t, g, arbor)
		effectstest.FlickerInResponse(t, g, arbor)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: {arbor}})
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(arbor) {
			t.Errorf("%d lands: the picked land was not returned", lands)
		}
	}
}
