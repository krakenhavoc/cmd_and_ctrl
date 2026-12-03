package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f211_test.go — S82 gap7 batch f211 (#6479): spellbook cards on
// the S7-18 seam. Each test plays the real catalog entry; f210Draft and
// f210ConjuredIn are in s82_old_f210_test.go.

const (
	f211EmmaraOracle      = "257191d7-6216-4353-bb34-0587c91bae2a"
	f211RelicsOracle      = "015dd954-f82f-40e9-9dcc-f9efa8c6ec9a"
	f211TajicOracle       = "da9c8b15-cfa1-443f-857e-06ce50c7b3b1"
	f211PathlighterOracle = "92add7ef-7083-42f4-a4e7-c8648806b809"
	f211PilotOracle       = "2b7422a2-badf-4ef2-80ff-c28e20d5387b"
	f211BlademasterOracle = "af33a600-f014-4388-b7c4-3773dcfeda2f"
	f211CleaverOracle     = "36b86a7c-fcd3-4636-9118-0d07da210fdd"
	f211DispenserOracle   = "d66af7be-8d59-4e4a-985a-e6d6ee078587"
	f211MarchOracle       = "f1761d24-a19e-43ea-bbb3-a987b5a2941b"
	f211ElendaOracle      = "8aad5f6d-45f8-4e03-adab-6b8edbfafd95"
)

func f211Hand(g *game.Game, p *game.Player) []string {
	return f210ConjuredIn(g, func() *game.Zone { return p.Hand })
}

func TestF211EmmaraHasConvokeAndDraftsOnEntering(t *testing.T) {
	spec, ok := effects.Lookup(f211EmmaraOracle)
	if !ok || spec.TapCost == nil {
		t.Fatal("Emmara has no convoke")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Emmara, Voice of the Conclave", "Legendary Creature — Elf Cleric", f211EmmaraOracle)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Emmara, Voice of the Conclave", 0)
	if got := f211Hand(g, me); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF211BoseijuPathlighterDraftsALandOnEntering(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Boseiju Pathlighter", "Creature — Human Rogue", f211PathlighterOracle)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Boseiju Pathlighter", 1)
	c, ok := effectstest.HandCardNamed(me, took)
	if !ok || !c.Conjured || !c.IsLand() {
		t.Fatalf("drafted %q is not a conjured land in hand: %+v", took, c)
	}
}

func TestF211RelicsOfTheRubblebeltDraftsTwiceAndPutsOneOntoTheBattlefieldTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastCatalogSpell(t, g, "Relics of the Rubblebelt", "Sorcery", f211RelicsOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	_, first := f210Draft(t, g, me.ID, "Relics of the Rubblebelt", 0)
	_, second := f210Draft(t, g, me.ID, "Relics of the Rubblebelt", 1)
	if got := f211Hand(g, me); len(got) != 2 {
		t.Fatalf("hand holds %v after two drafts, want %q and %q", got, first, second)
	}
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 2 {
		t.Fatalf("put question %+v, want the two drafted cards", pick)
	}
	put := pick.PickOptions[1].Label
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	var onField, tapped bool
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == put {
				onField, tapped = true, c.Tapped
			}
		}
	})
	if !onField || !tapped {
		t.Fatalf("%q on the battlefield %v, tapped %v; want both", put, onField, tapped)
	}
	if got := f211Hand(g, me); len(got) != 1 || got[0] == put && first != second {
		t.Fatalf("hand %v, want the other drafted card", got)
	}
}

func TestF211TajicConjuresTheSpellbookCardWithItsCounterCountAndItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tajic := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Tajic, Legion's Valor", "Legendary Creature — Human Soldier", f211TajicOracle, false)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	tc, _ := effectstest.BattlefieldCard(g, tajic)
	if tc.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("Tajic has %d +1/+1 counters, want 1", tc.Counters[game.CounterPlusOne])
	}
	var recruit game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured {
				recruit = c
			}
		}
	})
	if recruit.Name != "Boros Recruit" {
		t.Fatalf("conjured %q, want Boros Recruit (mana value 1)", recruit.Name)
	}
	if !effectstest.HasEffectiveKeyword(t, g, recruit.InstanceID, "haste") {
		t.Error("the conjured creature has no haste")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	var re *game.AttackRequirementError
	if err := g.PassPriority(); !errors.As(err, &re) || re.Attacker != recruit.InstanceID {
		t.Fatalf("passing without attacking: %v, want the conjured creature's attack requirement", err)
	}
}

func TestF211ExperimentalPilotDraftsForUAndTwoDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	pilot := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Experimental Pilot", "Creature — Human Pilot", f211PilotOracle, false)
	a := effectstest.HandCardForTest(me, "Spare A", "Instant", "")
	effectstest.PayMana(t, g, me, "{U}")
	if err := g.ActivateCatalogAbility(me.ID, pilot, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{a}}); err == nil {
		t.Fatal("activated with one card to discard")
	}
	b := effectstest.HandCardForTest(me, "Spare B", "Instant", "")
	if err := g.ActivateCatalogAbility(me.ID, pilot, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{a, b}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Experimental Pilot", 2)
	if got := f211Hand(g, me); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	spec, _ := effects.Lookup(f211PilotOracle)
	if len(spec.Static) != 1 || len(spec.Triggered) != 1 {
		t.Fatalf("Pilot statics %d / triggers %d, want the crew bonus and ward", len(spec.Static), len(spec.Triggered))
	}
}

func TestF211ImperialBlademasterDraftsWhenASamuraiAttacksAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bm := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Imperial Blademaster", "Creature — Human Samurai", f211BlademasterOracle, false)
	effectstest.DeclareAttack(t, g, opp.ID, bm)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Imperial Blademaster", 0)
	if got := f211Hand(g, me); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF211ImperialBlademasterDoesNotDraftForTwoAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bm := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Imperial Blademaster", "Creature — Human Samurai", f211BlademasterOracle, false)
	other := effectstest.B12Push(g, me.ID, "Test Warrior", "Creature — Human Warrior", "", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, bm, other)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("drafted though two creatures attacked")
	}
}

func TestF211BladeholdCleaverMakesARebelAndDraftsWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cleaver := effectstest.EnterFromHand(t, g, me.ID, "Bladehold Cleaver", "Artifact — Equipment", f211CleaverOracle)
	effectstest.PassPriorityAroundTable(t, g)
	host := effectstest.AttachmentHostOf(t, g, cleaver)
	if host.ID == uuid.Nil {
		t.Fatal("For Mirrodin! attached the Cleaver to nothing")
	}
	rebel, _ := effectstest.BattlefieldCard(g, host.ID)
	if rebel.CurrentPower() != 4 || rebel.CurrentToughness() != 4 {
		t.Fatalf("equipped Rebel is %d/%d, want 4/4", rebel.CurrentPower(), rebel.CurrentToughness())
	}
	effectstest.KillCreature(t, g, me.ID, host.ID)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Bladehold Cleaver", 0)
	if got := f211Hand(g, me); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF211ContagionDispenserProliferatesAndDraftsOnlyOnceEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	first := effectstest.EnterFromHand(t, g, me.ID, "Contagion Dispenser", "Artifact", f211DispenserOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ProliferatePrompt(g) != nil {
		effectstest.AnswerProliferate(t, g)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || pick.Source != first {
		t.Fatalf("no draft from the first Dispenser after its proliferate: %+v", pick)
	}
	f210Draft(t, g, me.ID, "Contagion Dispenser", 0)
	// A second proliferate this turn: only the new Dispenser drafts.
	second := effectstest.EnterFromHand(t, g, me.ID, "Contagion Dispenser", "Artifact", f211DispenserOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ProliferatePrompt(g) != nil {
		effectstest.AnswerProliferate(t, g)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick = effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || pick.Source != second {
		t.Fatalf("draft %+v, want only the second Dispenser's", pick)
	}
	f210Draft(t, g, me.ID, "Contagion Dispenser", 0)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("the first Dispenser drafted twice in one turn")
	}
	if got := f211Hand(g, me); len(got) != 2 {
		t.Fatalf("conjured %v, want two drafts", got)
	}
}

func TestF211ContagionDispenserDoesNotDraftOnAnotherPlayersTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), opp.ID, "Contagion Dispenser", "Artifact", f211DispenserOracle, false)
	effectstest.EnterFromHand(t, g, opp.ID, "Contagion Dispenser", "Artifact", f211DispenserOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ProliferatePrompt(g) != nil {
		effectstest.AnswerProliferate(t, g)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, opp.ID) != nil {
		t.Fatal("drafted on another player's turn")
	}
	_ = me
}

func TestF211MarchTowardPerfectionGivesABoonAndDrafts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastCatalogSpell(t, g, "March Toward Perfection", "Sorcery", f211MarchOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "March Toward Perfection", 0)
	if got := f211Hand(g, me); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	if em := g.EmblemsForPlayer(me.ID); len(em) != 1 || em[0].Label != "March Toward Perfection boon" {
		t.Fatalf("emblems %+v, want the boon", em)
	}
	cast := func(name, typeLine string) uuid.UUID {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: "{0}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
		me.Hand.PushTop(c)
		if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast %s: %v", name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		return c.InstanceID
	}
	bear := cast("Plain Bear", "Creature — Bear")
	if c, _ := effectstest.BattlefieldCard(g, bear); len(c.Counters) != 0 {
		t.Fatalf("a non-Phyrexian creature got %v", c.Counters)
	}
	horror := cast("Test Horror", "Creature — Phyrexian Horror")
	c, _ := effectstest.BattlefieldCard(g, horror)
	if c.Counters[game.CounterPlusOne] != 1 || c.Counters[game.CounterDeathtouch] != 1 {
		t.Fatalf("Phyrexian creature counters %v, want a +1/+1 and a deathtouch counter", c.Counters)
	}
	if em := g.EmblemsForPlayer(me.ID); len(em) != 0 {
		t.Fatalf("the boon is still there: %+v", em)
	}
}

func TestF211SaintElendaConjuresAFreeSpellbookCardAndMakesAnAvatar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	elenda := effectstest.EnterFromHand(t, g, me.ID, "Saint Elenda", "Legendary Creature — Vampire Cleric", f211ElendaOracle)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != len(effects.Spellbook("Saint Elenda")) {
		t.Fatalf("Saint Elenda's pick %+v, want the whole spellbook", pick)
	}
	took := pick.PickOptions[1].Label
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	c, ok := effectstest.HandCardNamed(me, took)
	if !ok || !c.Conjured {
		t.Fatalf("%q is not conjured into hand", took)
	}
	perm := effectstest.GrantedPermissionOn(g, me.ID, c.InstanceID, game.ZoneHand)
	if perm == nil || perm.Cost != "{0}" {
		t.Fatalf("permission %+v, want a free cast of %q", perm, took)
	}
	g.WithWriteLock(func() {
		_ = effects.GainLife{Amount: 3}.Apply(effects.KeyedContext(g, me.ID, elenda))
	})
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var avatar game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Name == "Avatar" {
				avatar = c
			}
		}
	})
	if avatar.CurrentPower() != 3 || avatar.CurrentToughness() != 3 || !avatar.HasColor("W") {
		t.Fatalf("Avatar %+v, want a 3/3 white one", avatar)
	}
}
