package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f057_test.go — Unknown Event, S82 gap7 batch f057 (#6479).

const (
	f057FearItself = "a8ab0a68-5b08-4b03-b8e1-ef145447079d"
	f057Forestfolk = "2724677f-7ae8-4e6b-9bd8-d8a76b31d0b4"
	f057FirstStage = "c42ea780-2fe9-4f90-9cff-42446450aa8e"
	f057FastFur    = "298a6369-1c1f-4d75-aa97-69c56323c122"
	f057FearLoath  = "9e02cefb-43f2-4c2a-8a26-c56b6cc99ea3"
	f057Flockmate  = "17c125b7-3c1c-4e44-98cb-11ea79e282c8"
	f057Museum     = "f175d659-4f1e-4a72-a6d8-12ec9293db67"
	f057Rowan      = "d2653823-04f4-4a6e-86f9-e2cb16ebe587"
)

func TestF057EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f057FearItself: "Fear of Fear Itself", f057Forestfolk: "Forestfolk", f057FirstStage: "First Stage of Magic Design",
		f057FastFur: "Fast", f057FastFur + "#1": "Furious", f057FearLoath: "Fear (split card)", f057FearLoath + "#1": "Loathing",
		f057Flockmate: "Farseeing Flockmate", f057Museum: "Famous Museum", f057Rowan: "Force of Rowan",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f057Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestF057FearOfFearItselfGrantsFear(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	nm := effectstest.B12Push(g, me.ID, "Fear of Fear Itself", "Enchantment Creature — Nightmare", f057FearItself, 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if effectstest.HasKeywordOnBattlefield(t, g, bear, "fear") {
		t.Fatal("the Bear starts with fear")
	}
	if err := g.ActivateCatalogAbility(me.ID, nm, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("activated without paying {2}")
	}
	effectstest.B10AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, nm, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "fear") {
		t.Error("the Bear did not gain fear")
	}
}

func TestF057ForestfolkFetchesATappedBasicAndDrawsOnLeaving(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	forest := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	effectstest.B10AddMana(me, "U", "G", "C", "C")
	id := f057Cast(t, g, me, game.Card{Name: "Forestfolk", TypeLine: "Creature — Elf Wizard", ManaCost: "{2}{U}{G}", OracleID: f057Forestfolk, Power: 2, Toughness: 2}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{forest}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.OnBattlefieldByID(g, forest) || !effectstest.AlliTapped(t, g, forest) {
		t.Error("the Forest is not on the battlefield tapped")
	}
	hand := me.Hand.Size()
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(id) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand = %d, want %d (drew on leaving)", got, hand+1)
	}
}

func TestF057FirstStageDoesAllFiveThings(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for i := 0; i < 4; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	}
	effectstest.B10AddMana(me, "W", "U", "B", "R", "G")
	life, oppLife, hand := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID), me.Hand.Size()
	f057Cast(t, g, me, game.Card{Name: "First Stage of Magic Design", TypeLine: "Instant", ManaCost: "{W}{U}{B}{R}{G}", OracleID: f057FirstStage},
		game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}, {Kind: game.TargetCard, ID: bear}}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life+3 {
		t.Errorf("life = %d, want %d", got, life+3)
	}
	if got := effectstest.LifeOf(g, opp.ID); got != oppLife-3 {
		t.Errorf("opponent life = %d, want %d", got, oppLife-3)
	}
	if got := me.Hand.Size(); got != hand+3 {
		t.Errorf("hand = %d, want %d", got, hand+3)
	}
	if p, tough := effectstest.PtOf(t, g, bear); p != 5 || tough != 5 {
		t.Errorf("Bear is %d/%d, want 5/5", p, tough)
	}
	if got := effectstest.PoolSize(g, me.ID); got != 3 {
		t.Errorf("mana pool = %d, want 3 ({B}{B}{B})", got)
	}
}

func TestF057FastGivesHasteAndNarrowsBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	plain := effectstest.B12Creature(g, opp.ID, "Plain", "Creature — Ogre", 3, 3)
	hasty := effectstest.Pr7bCreature(g, opp.ID, "Hasty", 1, "", nil, "haste")
	effectstest.B10AddMana(me, "R", "R")
	card := f057FastFurCard(me.ID)
	me.Hand.PushTop(card)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("cast Fast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "haste") {
		t.Fatal("the Bear did not gain haste")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(plain, bear); err == nil {
		t.Error("a creature without haste blocked a creature that can't be blocked except by hasty creatures")
	}
	if err := g.DeclareBlocker(hasty, bear); err != nil {
		t.Errorf("a creature with haste could not block: %v", err)
	}
}

func f057FastFurCard(owner uuid.UUID) game.Card {
	c := game.Card{
		InstanceID: uuid.New(), OracleID: f057FastFur, Layout: game.LayoutSplit, Owner: owner, Controller: owner,
		Faces: []game.Face{
			{Name: "Fast", TypeLine: "Instant", ManaCost: "{1}{R}",
				OracleText: "Target creature gains haste until end of turn. It can't be blocked this turn except by Vehicles or by creatures with haste.\nFuse (You may cast one or both halves of this card from your hand.)"},
			{Name: "Furious", TypeLine: "Instant", ManaCost: "{2}{R}",
				OracleText: "Target creature gets +3/+0 until end of turn.\nFuse (You may cast one or both halves of this card from your hand.)"},
		},
	}
	c.SettleImported()
	return c
}

func TestF057FuriousAndTheFusedCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B10AddMana(me, "R", "R", "R")
	card := f057FastFurCard(me.ID)
	me.Hand.PushTop(card)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Strict: true, Face: 1, Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("cast Furious: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, bear); p != 5 {
		t.Errorf("power = %d, want 5", p)
	}
	// Fused: {1}{R} + {2}{R} both on one creature.
	effectstest.B10AddMana(me, "R", "R", "R", "R", "R")
	card2 := f057FastFurCard(me.ID)
	me.Hand.PushTop(card2)
	if err := g.CastSpell(me.ID, card2.InstanceID, game.CastSpellParams{Strict: true, Fuse: true, Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: bear, Slot: 0}, {Kind: game.TargetCard, ID: bear, Slot: 1}}}); err != nil {
		t.Fatalf("cast fused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, bear); p != 8 {
		t.Errorf("power after the fused cast = %d, want 8", p)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "haste") {
		t.Error("the fused cast did not give haste")
	}
}

func TestF057FearAndLoathing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for i := 0; i < 4; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	}
	effectstest.B10AddMana(me, "B", "B", "B")
	card := f057FearLoathCard(me.ID)
	me.Hand.PushTop(card)
	hand, life, oppLife := me.Hand.Size(), effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Strict: true, Fuse: true, Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: bear, Slot: 0}}}); err != nil {
		t.Fatalf("cast fused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "fear") {
		t.Error("the Bear did not gain fear")
	}
	if got := me.Hand.Size(); got != hand-1+2 {
		t.Errorf("hand = %d, want %d (two draws)", got, hand+1)
	}
	if got := effectstest.LifeOf(g, me.ID); got != life-2 {
		t.Errorf("my life = %d, want %d", got, life-2)
	}
	if got := effectstest.LifeOf(g, opp.ID); got != oppLife-2 {
		t.Errorf("opponent life = %d, want %d", got, oppLife-2)
	}
}

func f057FearLoathCard(owner uuid.UUID) game.Card {
	c := game.Card{
		InstanceID: uuid.New(), OracleID: f057FearLoath, Layout: game.LayoutSplit, Owner: owner, Controller: owner,
		Faces: []game.Face{
			{Name: "Fear (split card)", TypeLine: "Sorcery", ManaCost: "{B}",
				OracleText: "Target creature gains fear until end of turn. Draw a card.\nFuse (You may cast one or both halves of this card from your hand.)"},
			{Name: "Loathing", TypeLine: "Sorcery", ManaCost: "{1}{B}",
				OracleText: "Each player loses 2 life. Draw a card.\nFuse (You may cast one or both halves of this card from your hand.)"},
		},
	}
	c.SettleImported()
	return c
}

func TestF057FlockmateBacksUpWithAFlyingCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B10AddMana(me, "U", "C", "C", "C")
	f057Cast(t, g, me, game.Card{Name: "Farseeing Flockmate", TypeLine: "Creature — Bird Wizard", ManaCost: "{3}{U}", OracleID: f057Flockmate, Power: 3, Toughness: 2}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, bear, game.CounterFlying); got != 1 {
		t.Errorf("flying counters on the Bear = %d, want 1", got)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Error("the Bear does not fly with the counter")
	}
	// Another creature also gains the surveil ability: it surveils on combat damage to a player.
	for i := 0; i < 4; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	}
	effectstest.Pr7bAttack(t, g, g.Seats[1].ID, bear)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.AcCountEvents(g, game.EventSurveil) < 1 && !f057HasSurveilPrompt(g, me.ID) {
		t.Errorf("the backed-up Bear did not surveil after dealing combat damage: life=%d step=%v choices=%d stack=%d", effectstest.LifeOf(g, g.Seats[1].ID), g.Turn.Step, len(g.PendingChoices), g.Stack.Size())
	}
}

func f057HasSurveilPrompt(g *game.Game, who uuid.UUID) bool {
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Chooser == who {
			return true
		}
	}
	return false
}

func TestF057MuseumCountsDeathsAndProducesThatMuchMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	m := effectstest.PushCatalogPermanent(g, me.ID, "Famous Museum", "Artifact", f057Museum, false)
	for i := 0; i < 2; i++ {
		id := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(id) })
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := effectstest.CounterCount(g, m, "art"); got != 2 {
		t.Fatalf("art counters = %d, want 2", got)
	}
	before := effectstest.PoolSize(g, me.ID)
	if err := g.ActivateManaAbility(me.ID, m, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	if got := effectstest.PoolSize(g, me.ID) - before; got != 3 {
		t.Errorf("mana = %d, want 3 ({C} plus one per art counter)", got)
	}
}

func TestF057ForceOfRowanPitchesARedCardToCopyASpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	red := effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", "", []string{"R"})
	blue := effectstest.HandCardFull(me, "Brainstorm", "Instant", "{U}", "", []string{"U"})
	rowan := effectstest.HandCardFull(me, "Force of Rowan", "Instant", "{3}{R}{R}", f057Rowan, []string{"R"})
	victim := effectstest.CastCatalogSpell(t, g, "Their Spell", "Sorcery", "", nil)
	target := []game.TargetRef{{Kind: game.TargetCard, ID: victim}}
	if err := g.CastSpell(me.ID, rowan, game.CastSpellParams{AlternativeCost: "pitch", AltCostIDs: []uuid.UUID{blue}, Targets: target}); err == nil {
		t.Error("pitching a blue card was accepted")
	}
	life := me.Life
	if err := g.CastSpell(me.ID, rowan, game.CastSpellParams{
		Strict: true, AlternativeCost: "pitch", AltCostIDs: []uuid.UUID{red}, Targets: target,
	}); err != nil {
		t.Fatalf("Force of Rowan on a pitch: %v", err)
	}
	if me.Life != life-1 {
		t.Errorf("life = %d, want %d (1 paid)", me.Life, life-1)
	}
	if !g.Exile.Contains(red) {
		t.Error("the pitched red card did not reach exile")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.AcCountEvents(g, game.EventSpellCopied) < 1 {
		t.Error("Force of Rowan did not copy the spell")
	}
}
