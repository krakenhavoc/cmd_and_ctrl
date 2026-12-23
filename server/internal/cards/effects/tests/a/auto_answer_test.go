package testsa

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_answer_test.go — ADR 0127 (#1961) with the real cards it was
// written for: Rhystic Study's tax and draw, Consecrated Sphinx's "you
// may draw two", Esper Sentinel's changing cost. The engine-level cases
// are in internal/game/auto_answer_test.go.

// rhysticTaxOpen casts a Bolt from seat 0 into seat 1's Rhystic Study
// and resolves the trigger, leaving the caster's tax prompt open.
func rhysticTaxOpen(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	owner := g.Seats[1]
	effectstest.PushPermanentForTest(g, owner.ID, "Rhystic Study", effectstest.RhysticStudyOracle, "Enchantment")
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: owner.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	tax := effectstest.LatestChoiceOfKind(g, game.PendingChoicePayUnless)
	if tax == nil || tax.Chooser != g.Seats[0].ID {
		t.Fatalf("no tax prompt for the caster: %+v", tax)
	}
	return tax
}

func TestAutoAnswerRhysticStudyTaxAndDrawAreTwoKeys(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	tax := rhysticTaxOpen(t, g)
	if !strings.HasSuffix(tax.AutoAnswerKey, "|triggered|Rhystic Study — draw unless caster pays {1}|pay_unless#1") {
		t.Fatalf("tax key = %q, want the row's", tax.AutoAnswerKey)
	}
	if tax.AutoAnswerCard != "Rhystic Study" || tax.AutoAnswerPrompt != "Rhystic Study — pay {1}?" {
		t.Errorf("display copies = %q / %q", tax.AutoAnswerCard, tax.AutoAnswerPrompt)
	}
	effectstest.AnswerPayUnless(t, g, g.Seats[0].ID, false)
	draw := effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm)
	if draw == nil {
		t.Fatal("no draw prompt after the decline")
	}
	if want := tax.AutoAnswerKey + ">confirm#1"; draw.AutoAnswerKey != want {
		t.Errorf("draw key = %q, want %q", draw.AutoAnswerKey, want)
	}
}

func TestAutoAnswerRhysticStudyNeverPayAndAlwaysDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	caster, owner := g.Seats[0], g.Seats[1]
	handBefore := owner.Hand.Size()
	tax := rhysticTaxOpen(t, g)
	if err := g.SetAutoAnswers(caster.ID, map[string]game.AutoAnswer{tax.AutoAnswerKey: game.AutoAnswerNever}); err != nil {
		t.Fatal(err)
	}
	if err := g.SetAutoAnswers(owner.ID, map[string]game.AutoAnswer{tax.AutoAnswerKey + ">confirm#1": game.AutoAnswerAlways}); err != nil {
		t.Fatal(err)
	}
	if n := effectstest.AutoAnswerAll(t, g); n != 2 {
		t.Fatalf("answered %d prompts automatically, want 2 (the tax, then the draw)", n)
	}
	if got := owner.Hand.Size() - handBefore; got != 1 {
		t.Errorf("Study's controller drew %d, want 1", got)
	}
	if len(g.PendingChoices) != 0 {
		t.Errorf("prompts left open: %d", len(g.PendingChoices))
	}
}

func TestAutoAnswerRhysticStudyAlwaysPayTapsALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	caster, owner := g.Seats[0], g.Seats[1]
	handBefore := owner.Hand.Size()
	tax := rhysticTaxOpen(t, g)
	land := effectstest.PushLandFor(g, caster.ID, "Island", "Basic Land — Island")
	if err := g.SetAutoAnswers(caster.ID, map[string]game.AutoAnswer{tax.AutoAnswerKey: game.AutoAnswerAlways}); err != nil {
		t.Fatal(err)
	}
	if n := effectstest.AutoAnswerAll(t, g); n != 1 {
		t.Fatalf("answered %d, want 1", n)
	}
	if c, ok := g.LookupCardForEffect(land); !ok || !c.Tapped {
		t.Error("Always pay did not tap the Island")
	}
	if owner.Hand.Size() != handBefore || effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm) != nil {
		t.Error("a paid tax still offered the draw")
	}
}

// #6804: with no mana and no way to make any, the tax is declined for the
// caster with no standing answer set, and the log says why. With a land
// untapped it is asked.
func TestAutoAnswerRhysticStudyUnpayableIsDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	caster := g.Seats[0]
	tax := rhysticTaxOpen(t, g)
	caster.ManaPool = nil
	land := effectstest.PushLandFor(g, caster.ID, "Island", "Basic Land — Island")
	if n := effectstest.AutoAnswerAll(t, g); n != 0 || tax.AskedByHand != "" {
		t.Fatalf("answered %d (asked by hand %q) with an Island untapped, want the caster asked", n, tax.AskedByHand)
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == land {
			g.Battlefield.Cards[i].Tapped = true
		}
	}
	if n := effectstest.AutoAnswerAll(t, g); n != 1 {
		t.Fatalf("answered %d with nothing to pay with, want the tax", n)
	}
	if effectstest.LatestChoiceOfKind(g, game.PendingChoicePayUnless) != nil {
		t.Error("the tax is still open")
	}
	if draw := effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm); draw == nil || draw.Chooser != g.Seats[1].ID {
		t.Errorf("Study's controller was not offered the draw: %+v", draw)
	}
	logged := false
	for _, ev := range g.Events {
		logged = logged || ev.Kind == game.EventAutoAnswer && ev.Call == game.AutoAnswerCallCantPay && ev.Actor == caster.ID
	}
	if !logged {
		t.Error("no cant_pay automatic answer in the log")
	}
}

// #7492: Ravenous Chupacabra with one creature to destroy is aimed at it
// for its controller, and with two it asks.
func TestAutoAnswerChupacabraPicksItsOnlyTarget(t *testing.T) {
	for _, victims := range []int{1, 2} {
		g := effectstest.NewCatalogGame(t)
		opp := g.Seats[1]
		var bear uuid.UUID
		for range victims {
			bear = effectstest.PushCreatureToBattlefieldForTest(g, opp.ID, "Bear")
		}
		effectstest.CastCatalogSpell(t, g, "Ravenous Chupacabra", "Creature — Beast Horror", effectstest.RavenousChupacabraOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		if prompt := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget); prompt == nil {
			t.Fatal("no target prompt")
		}
		n := effectstest.AutoAnswerAll(t, g)
		if victims == 2 {
			if n != 0 {
				t.Error("picked one of two legal targets")
			}
			continue
		}
		if n != 1 || len(g.PendingChoices) != 0 {
			t.Fatalf("answered %d, left %d open; want the one pick made", n, len(g.PendingChoices))
		}
		effectstest.PassPriorityAroundTable(t, g)
		if opp.Graveyard.Size() != 1 || opp.Graveyard.Cards[0].InstanceID != bear {
			t.Error("the bear was not destroyed")
		}
	}
}

func TestAutoAnswerRhysticStudyAlwaysPayShortOfManaAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	caster := g.Seats[0]
	tax := rhysticTaxOpen(t, g)
	caster.ManaPool = nil
	// Mana auto-pay can't use alone: a Signet owes {1} first (#6804 asks
	// whenever the player has a source that might pay).
	effectstest.PushPermanentForTest(g, caster.ID, "Azorius Signet", effectstest.AzoriusSignetOracle, "Artifact")
	if err := g.SetAutoAnswers(caster.ID, map[string]game.AutoAnswer{tax.AutoAnswerKey: game.AutoAnswerAlways}); err != nil {
		t.Fatal(err)
	}
	if n := effectstest.AutoAnswerAll(t, g); n != 0 {
		t.Fatalf("answered %d with nothing to pay with, want 0", n)
	}
	if tax.AskedByHand != game.AskedByHandNoMana {
		t.Fatalf("AskedByHand = %q, want %q", tax.AskedByHand, game.AskedByHandNoMana)
	}
	// A land arriving now does not answer it under the player.
	effectstest.PushLandFor(g, caster.ID, "Island", "Basic Land — Island")
	if n := effectstest.AutoAnswerAll(t, g); n != 0 {
		t.Errorf("a land drop answered a prompt asked by hand")
	}
}

// sphinxOnStack draws a card for the drawer under the owner's
// Consecrated Sphinx and returns the trigger on the stack: CR 603.5
// puts it there and asks its "you may" as it resolves (#2494).
func sphinxOnStack(t *testing.T, g *game.Game, drawer, sphinxID uuid.UUID) *game.StackItem {
	t.Helper()
	if err := g.DrawCard(drawer); err != nil {
		t.Fatal(err)
	}
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerPrompt) != nil {
		t.Fatal("the Sphinx asked before its trigger went on the stack")
	}
	if effectstest.TriggerOnStack(g, sphinxID) == nil {
		g.RunStateChecksForTest()
	}
	item := effectstest.TriggerOnStack(g, sphinxID)
	if item == nil {
		t.Fatal("the Sphinx's trigger is not on the stack")
	}
	if item.Optional == nil {
		t.Fatal("the Sphinx's trigger does not carry its \"you may\"")
	}
	return item
}

func TestAutoAnswerConsecratedSphinxAlwaysAnswersAtResolution(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	drawer, owner := g.Seats[0], g.Seats[1]
	sphinxID := effectstest.PushDiesCreatureForTest(g, owner.ID, "Consecrated Sphinx", effectstest.ConsecratedSphinxOracle,
		"Creature — Sphinx", 4, 6)
	effectstest.AdvanceToMain(t, g)
	item := sphinxOnStack(t, g, drawer.ID, sphinxID)
	key := item.Optional.AnswerKey
	if !strings.HasSuffix(key, "|triggered|Consecrated Sphinx — draw two cards") {
		t.Fatalf("Sphinx key = %q, want its row", key)
	}
	if err := g.SetAutoAnswers(owner.ID, map[string]game.AutoAnswer{key: game.AutoAnswerAlways}); err != nil {
		t.Fatal(err)
	}
	// Nothing to answer while the trigger waits on the stack.
	if n := effectstest.AutoAnswerAll(t, g); n != 0 {
		t.Fatalf("answered %d before the trigger resolved, want 0", n)
	}
	handBefore := owner.Hand.Size()
	ask := effectstest.AwaitTriggerPrompt(t, g, owner.ID)
	if ask.AutoAnswerKey != key {
		t.Fatalf("prompt key = %q, want the item's %q", ask.AutoAnswerKey, key)
	}
	if n := effectstest.AutoAnswerAll(t, g); n != 1 {
		t.Fatalf("answered %d, want 1", n)
	}
	if got := owner.Hand.Size() - handBefore; got != 2 {
		t.Errorf("Always drew %d, want 2", got)
	}
	var logged *game.Event
	for i := range g.Events {
		if g.Events[i].Kind == game.EventAutoAnswer {
			logged = &g.Events[i]
		}
	}
	if logged == nil || logged.Call != game.AutoAnswerCallYes || logged.Label != item.Label {
		t.Errorf("auto-answer event = %+v, want a yes naming %q", logged, item.Label)
	}
}

func TestAutoAnswerConsecratedSphinxNeverResolvesDoingNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	drawer, owner := g.Seats[0], g.Seats[1]
	sphinxID := effectstest.PushDiesCreatureForTest(g, owner.ID, "Consecrated Sphinx", effectstest.ConsecratedSphinxOracle,
		"Creature — Sphinx", 4, 6)
	effectstest.AdvanceToMain(t, g)
	item := sphinxOnStack(t, g, drawer.ID, sphinxID)
	if err := g.SetAutoAnswers(owner.ID, map[string]game.AutoAnswer{item.Optional.AnswerKey: game.AutoAnswerNever}); err != nil {
		t.Fatal(err)
	}
	handBefore := owner.Hand.Size()
	effectstest.AwaitTriggerPrompt(t, g, owner.ID)
	if n := effectstest.AutoAnswerAll(t, g); n != 1 {
		t.Fatalf("answered %d, want 1", n)
	}
	if got := owner.Hand.Size() - handBefore; got != 0 {
		t.Errorf("Never drew %d, want 0", got)
	}
	if effectstest.TriggerOnStack(g, sphinxID) != nil || len(g.PendingChoices) != 0 {
		t.Error("the declined trigger did not finish resolving")
	}
}

// Esper Sentinel builds its question from its power. The key must not
// follow: a rule set at power 2 still answers at power 3.
func TestAutoAnswerEsperSentinelKeyIgnoresThePower(t *testing.T) {
	keyAt := func(power int) (string, string) {
		g := effectstest.NewCatalogGame(t)
		effectstest.PushDiesCreatureForTest(g, g.Seats[1].ID, "Esper Sentinel", effectstest.EsperSentinelOracle,
			"Artifact Creature — Human Soldier", power, 1)
		effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
			[]game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}})
		effectstest.PassPriorityAroundTable(t, g)
		tax := effectstest.LatestChoiceOfKind(g, game.PendingChoicePayUnless)
		if tax == nil {
			t.Fatalf("no Sentinel tax at power %d", power)
		}
		return tax.AutoAnswerKey, tax.PayCost
	}
	k2, c2 := keyAt(2)
	k3, c3 := keyAt(3)
	if k2 == "" || k2 != k3 {
		t.Errorf("keys at power 2 and 3 = %q, %q; want one non-empty key", k2, k3)
	}
	if c2 == c3 {
		t.Errorf("the cost did not change with the power (%s), so this test proves nothing", c2)
	}
}

// Two Consecrated Sphinxes, both set to Always, would draw both
// libraries out with nobody clicking. An automatic answer is not a
// decision (ADR 0127 §7), so the loop breaker's count runs on and its
// notice stops the automatic answers.
func TestAutoAnswerTwoSphinxesStopAtTheLoopBreaker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	g.LoopThreshold = 3
	a, b := g.Seats[0], g.Seats[1]
	for _, p := range []*game.Player{a, b} {
		for i := 0; i < 200; i++ {
			p.Library.PushTop(game.NewCard("basic-filler", uuid.Nil))
		}
	}
	effectstest.PushDiesCreatureForTest(g, a.ID, "Consecrated Sphinx", effectstest.ConsecratedSphinxOracle, "Creature — Sphinx", 4, 6)
	effectstest.PushDiesCreatureForTest(g, b.ID, "Consecrated Sphinx", effectstest.ConsecratedSphinxOracle, "Creature — Sphinx", 4, 6)
	effectstest.AdvanceToMain(t, g)
	if err := g.DrawCard(a.ID); err != nil {
		t.Fatal(err)
	}
	// The trigger is on the stack, carrying the key it will be asked
	// under as it resolves (CR 603.5, #2494).
	var key string
	g.ReadSnapshot(func() {
		items := append([]*game.StackItem(nil), g.PendingTriggers...)
		for _, it := range g.StackMeta {
			items = append(items, it)
		}
		for _, it := range items {
			if it != nil && it.Optional != nil {
				key = it.Optional.AnswerKey
			}
		}
	})
	if key == "" {
		t.Fatal("no Sphinx trigger carrying a standing-answer key")
	}
	for _, p := range []*game.Player{a, b} {
		if err := g.SetAutoAnswers(p.ID, map[string]game.AutoAnswer{key: game.AutoAnswerAlways}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 500 && g.LoopNotice == nil; i++ {
		if effectstest.AutoAnswerAll(t, g) > 0 {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if g.LoopNotice == nil {
		t.Fatalf("no loop notice; libraries at %d and %d", a.Library.Size(), b.Library.Size())
	}
	if a.Library.Size() == 0 || b.Library.Size() == 0 {
		t.Fatal("a library ran out before the breaker fired")
	}
	if effectstest.AutoAnswerAll(t, g) != 0 {
		t.Error("prompts were answered automatically under the loop notice")
	}
}
