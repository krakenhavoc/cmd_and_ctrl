package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f055_test.go — Unknown Event, S82 gap7 batch f055 (#6479). Each
// test plays the real catalog entry.

const (
	f055BirthdayOracle = "a024bd25-dfe8-410e-837a-294b3e6c5af4"
	f055PizzaOracle    = "0b68594c-0146-4f0d-b569-8bcf443514aa"
	f055DelveOracle    = "3ace4689-c822-4434-bb6f-64e56b167a44"
	f055AbzanOracle    = "0e95ea87-6273-470c-9ddb-0926a4e205c0"
	f055JeskaiOracle   = "3a34e9c5-8fa3-4d84-afa3-94a28ec15b2b"
	f055MarduOracle    = "ef064b4d-25c0-4901-9005-f9d5c451768b"
	f055SultaiOracle   = "5bfef37f-a565-4cd7-ac69-abe9c387baba"
	f055TemurOracle    = "b8788f84-f892-4fc3-9e98-3520bc496509"
	f055DialogueOracle = "12739cc0-4286-42ff-8015-658362c2da99"
	f055CarnivalOracle = "95b10ca7-7360-4da5-bd93-686ae3051833"
)

func TestF055EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f055BirthdayOracle: "Davvol's Birthdaymobile", f055PizzaOracle: "Deep Dish Pizza",
		f055DelveOracle: "Delve too Deep", f055AbzanOracle: "Devoted Abzan", f055JeskaiOracle: "Devoted Jeskai",
		f055MarduOracle: "Devoted Mardu", f055SultaiOracle: "Devoted Sultai", f055TemurOracle: "Devoted Temur",
		f055DialogueOracle: "Dialogue Tree",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f055Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

// f055Permanent puts a permanent with a real mana cost on the battlefield.
func f055Permanent(g *game.Game, owner uuid.UUID, name, typeLine, manaCost string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: manaCost, Owner: owner, Controller: owner,
	})
}

// --- Davvol's Birthdaymobile ------------------------------------------------

func f055Birthday() game.Card {
	return game.Card{Name: "Davvol's Birthdaymobile", TypeLine: "Artifact — Vehicle", ManaCost: "{2}{B}", OracleID: f055BirthdayOracle, Power: 4, Toughness: 4}
}

func TestF055BirthdaymobileCostsTwoLessAfterAnElfDiedOrASoldierEntered(t *testing.T) {
	// No discount: {B} alone is refused.
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "B")
	card := f055Birthday()
	card.InstanceID, card.Owner, card.Controller = uuid.New(), me.ID, me.ID
	g.WithWriteLock(func() { me.Hand.PushTop(card) })
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast for {B} with no Elf dead and no Soldier entered")
	}
	// An Elf died this turn.
	elf := effectstest.B12Creature(g, g.Seats[1].ID, "Elf", "Creature — Elf Warrior", 1, 1)
	effectstest.KillCreature(t, g, g.Seats[1].ID, elf)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast for {B} after an Elf died: %v", err)
	}
	// A Soldier entering gives the same discount on a fresh turn's table.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.AdvanceToMain(t, g2)
	g2.WithWriteLock(func() { _ = g2.CreateTokenForEffect(g2.Seats[2].ID, effects.TokenCard("1/1 white Soldier"), 1) })
	effectstest.B10AddMana(me2, "B")
	f055Cast(t, g2, me2, f055Birthday(), game.CastSpellParams{Strict: true})
}

func TestF055BirthdaymobileGivesTheTargetOpponentACarnivalOfSoulsToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "B", "B", "B")
	f055Cast(t, g, me, f055Birthday(), game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == f055CarnivalOracle {
			n++
			if c.Controller != opp.ID || !c.IsToken() {
				t.Errorf("Carnival of Souls controller=%v token=%v, want the opponent's token", c.Controller, c.IsToken())
			}
		}
	}
	if n != 1 {
		t.Errorf("Carnival of Souls tokens = %d, want 1", n)
	}
}

func TestF055BirthdaymobileCrewsAsAFourFourVehicle(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	car := effectstest.PushVehicleForTest(g, me.ID, "Davvol's Birthdaymobile", f055BirthdayOracle, 4, 4)
	small := effectstest.PushCrewerForTest(g, me.ID, "Small", 1)
	if err := g.ActivateCatalogAbility(me.ID, car, 0, game.ActivateAbilityParams{Strict: true, CrewIDs: []uuid.UUID{small}}); err == nil {
		t.Error("crewed with power 1")
	}
	big := effectstest.PushCrewerForTest(g, me.ID, "Big", 2)
	if err := g.ActivateCatalogAbility(me.ID, car, 0, game.ActivateAbilityParams{Strict: true, CrewIDs: []uuid.UUID{big}}); err != nil {
		t.Fatalf("crew 2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCardByID(g, car); !c.IsCreature() {
		t.Error("the Vehicle is not a creature after crewing")
	}
}

// --- Deep Dish Pizza --------------------------------------------------------

func TestF055DeepDishPizzaIsSuspendedNotCastAndPaysOutWhenSacrificed(t *testing.T) {
	spec, _ := effects.Lookup(f055PizzaOracle)
	if len(spec.SpecialActions) != 1 {
		t.Fatalf("%d special actions, want suspend", len(spec.SpecialActions))
	}
	if sa := spec.SpecialActions[0]; sa.Kind != game.SpecialActionSuspend || sa.Counters != 2 || sa.Cost != "{2}" {
		t.Errorf("special action %+v, want suspend 2—{2}", sa)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.HandCardForTest(me, "Deep Dish Pizza", "Artifact — Food", f055PizzaOracle)
	effectstest.StampLayout(g, me, id, "normal")
	effectstest.FloatForTest(g, me, "GGGGGGGG")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("cast Deep Dish Pizza from hand")
	}
	// On the battlefield: {2}, sacrifice it.
	pizza := effectstest.B12Push(g, me.ID, "Deep Dish Pizza", "Artifact — Food", f055PizzaOracle, 0, 0)
	effectstest.B10AddMana(me, "R", "R")
	life, hand := effectstest.LifeOf(g, me.ID), me.Hand.Size()
	oppLife := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		oppLife[p.ID] = effectstest.LifeOf(g, p.ID)
	}
	if err := g.ActivateCatalogAbility(me.ID, pizza, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(pizza) {
		t.Error("the pizza was not sacrificed")
	}
	if got := effectstest.LifeOf(g, me.ID); got != life+3 {
		t.Errorf("your life = %d, want %d", got, life+3)
	}
	if got := me.Hand.Size(); got != hand+3 {
		t.Errorf("hand = %d, want %d", got, hand+3)
	}
	for _, p := range g.Seats {
		if p.ID != me.ID && effectstest.LifeOf(g, p.ID) != oppLife[p.ID]-3 {
			t.Errorf("%s life = %d, want %d", p.Name, effectstest.LifeOf(g, p.ID), oppLife[p.ID]-3)
		}
	}
}

// --- Delve too Deep ---------------------------------------------------------

func TestF055DelveTooDeepShrinksByXAndMakesADemonFromSeven(t *testing.T) {
	for _, tc := range []struct {
		x     int
		demon bool
	}{{3, false}, {7, true}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		victim := effectstest.B12Creature(g, opp.ID, "Giant", "Creature — Giant", 9, 9)
		mana := []string{"B"}
		for i := 0; i < tc.x; i++ {
			mana = append(mana, "B")
		}
		effectstest.B10AddMana(me, mana...)
		f055Cast(t, g, me, game.Card{Name: "Delve too Deep", TypeLine: "Sorcery", ManaCost: "{X}{B}", OracleID: f055DelveOracle},
			game.CastSpellParams{Strict: true, XValue: tc.x, Targets: effectstest.CardTarget(victim)})
		effectstest.PassPriorityAroundTable(t, g)
		if p, tough := effectstest.PtOf(t, g, victim); p != 9-tc.x || tough != 9-tc.x {
			t.Errorf("X=%d: target is %d/%d, want %d/%d", tc.x, p, tough, 9-tc.x, 9-tc.x)
		}
		demons := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.HasSubtype("Demon") && c.IsToken() {
				demons++
				if p, tough := effectstest.PtOf(t, g, c.InstanceID); p != 7 || tough != 7 {
					t.Errorf("the Demon is %d/%d, want 7/7", p, tough)
				}
			}
		}
		if (demons == 1) != tc.demon || demons > 1 {
			t.Errorf("X=%d: Demons = %d, want %v", tc.x, demons, tc.demon)
		}
	}
}

func TestF055DelveTooDeepDelvesTheGraveyardForTheGenericCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Giant", "Creature — Giant", 9, 9)
	a := effectstest.PushGraveyardPermanent(me, "Old A", "Artifact", "{1}")
	b := effectstest.PushGraveyardPermanent(me, "Old B", "Artifact", "{1}")
	effectstest.B10AddMana(me, "B", "B")
	// X=3 costs {3}{B}; two delved cards leave {1}{B}.
	f055Cast(t, g, me, game.Card{Name: "Delve too Deep", TypeLine: "Sorcery", ManaCost: "{X}{B}", OracleID: f055DelveOracle},
		game.CastSpellParams{Strict: true, XValue: 3, Targets: effectstest.CardTarget(victim), DelveIDs: []uuid.UUID{a, b}})
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.CardInZone(me.Graveyard, a); ok {
		t.Error("a delved card is still in the graveyard")
	}
	if p, _ := effectstest.PtOf(t, g, victim); p != 6 {
		t.Errorf("the target's power = %d, want 6 (-3/-3)", p)
	}
}

// --- The Devoted cycle ------------------------------------------------------

func TestF055DevotedAbzanCostsLessByDevotionToAbzan(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	abzan := f055Permanent(g, me.ID, "Devoted Abzan", "Creature — Dog Cleric", "{B}")
	effectstest.BattlefieldCardPtr(t, g, abzan).OracleID = f055AbzanOracle
	effectstest.Unsick(g, abzan)
	// Devotion 1 ({B}): {5} costs {4}.
	effectstest.B10AddMana(me, "R", "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, abzan, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated for 3 mana with devotion 1")
	}
	effectstest.B10AddMana(me, "R")
	life, hand := effectstest.LifeOf(g, me.ID), me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, abzan, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate for {4}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life-1 {
		t.Errorf("life = %d, want %d", got, life-1)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand = %d, want %d", got, hand+1)
	}
	// Two more devotion ({W}{G}, an off-clan {U} counts for nothing): {2}.
	f055Untap(g, abzan)
	f055Permanent(g, me.ID, "Hybrid Rock", "Artifact", "{W}{G}{U}")
	effectstest.B10AddMana(me, "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, abzan, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate for {2} with devotion 3: %v", err)
	}
}

func f055Untap(g *game.Game, id uuid.UUID) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Tapped = false
			}
		}
	})
}

func TestF055DevotedJeskaiBouncesAnOpponentsCreatureWithManaValueAtMostDevotion(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	small := f055Permanent(g, opp.ID, "Small", "Creature — Bear", "{G}")
	big := f055Permanent(g, opp.ID, "Big", "Creature — Giant", "{3}{G}")
	effectstest.B10AddMana(me, "U", "U", "U", "U")
	f055Cast(t, g, me, game.Card{Name: "Devoted Jeskai", TypeLine: "Creature — Bird Monk", ManaCost: "{3}{U}", OracleID: f055JeskaiOracle, Power: 3, Toughness: 4}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	// Devotion to Jeskai is 1 (Devoted Jeskai's own {U}): the {3}{G} creature is no target.
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: big}); err == nil {
		t.Fatal("a creature with mana value 4 was accepted at devotion 1")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: small}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	if p := effectstest.LatestTriggerPromptFor(g, me.ID); p != nil {
		if err := g.ResolveTriggerPrompt(p.ID, me.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestTriggerPromptFor(g, me.ID); p != nil {
		if err := g.ResolveTriggerPrompt(p.ID, me.ID, true); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if g.Battlefield.Contains(small) {
		t.Error("the small creature was not returned to hand")
	}
	if !opp.Hand.Contains(small) {
		t.Error("the small creature is not in its owner's hand")
	}
}

func TestF055DevotedSultaiReturnsACardWithManaValueAtMostDevotion(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	cheap := effectstest.PushGraveyardPermanent(me, "Cheap", "Artifact", "{1}")
	dear := effectstest.PushGraveyardPermanent(me, "Dear", "Artifact", "{4}")
	effectstest.B10AddMana(me, "G", "G", "G")
	f055Cast(t, g, me, game.Card{Name: "Devoted Sultai", TypeLine: "Creature — Snake Druid", ManaCost: "{2}{G}", OracleID: f055SultaiOracle, Power: 3, Toughness: 3}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: dear}); err == nil {
		t.Fatal("a card with mana value 4 was accepted at devotion 1")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: cheap}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	for i := 0; i < 3; i++ {
		if p := effectstest.LatestTriggerPromptFor(g, me.ID); p != nil {
			if err := g.ResolveTriggerPrompt(p.ID, me.ID, true); err != nil {
				t.Fatal(err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !me.Hand.Contains(cheap) {
		t.Error("the cheap card did not return to hand")
	}
	if !me.Graveyard.Contains(dear) {
		t.Error("the expensive card left the graveyard")
	}
}

func TestF055DevotedTemurPumpsByDevotionToTemur(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	f055Permanent(g, me.ID, "Rock", "Artifact", "{U}{U}")
	effectstest.B10AddMana(me, "R", "R", "R")
	f055Cast(t, g, me, game.Card{Name: "Devoted Temur", TypeLine: "Creature — Orc Ranger", ManaCost: "{2}{R}", OracleID: f055TemurOracle, Power: 2, Toughness: 2}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	// {U}{U} on the Rock and {R} on Devoted Temur: devotion 3.
	if p, tough := effectstest.PtOf(t, g, bear); p != 5 || tough != 5 {
		t.Errorf("Bear is %d/%d, want 5/5", p, tough)
	}
}

func TestF055DevotedMarduMobilizesByDevotionToMardu(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mardu := f055Permanent(g, me.ID, "Devoted Mardu", "Creature — Human Warrior", "{4}{W}")
	effectstest.BattlefieldCardPtr(t, g, mardu).OracleID = f055MarduOracle
	effectstest.BattlefieldCardPtr(t, g, mardu).Power, effectstest.BattlefieldCardPtr(t, g, mardu).Toughness = 5, 3
	f055Permanent(g, me.ID, "Rock", "Artifact", "{R}{B}")
	effectstest.DeclareAttack(t, g, opp.ID, mardu)
	effectstest.PassAndSettleAttackSplit(t, g, me.ID)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Warrior") {
			n++
			if !c.Tapped || c.AttackingTarget == uuid.Nil {
				t.Errorf("a Warrior token is not tapped and attacking: %+v", c)
			}
		}
	}
	// {W} on Devoted Mardu plus {R}{B} on the Rock.
	if n != 3 {
		t.Errorf("Warrior tokens = %d, want 3", n)
	}
}

// --- Dialogue Tree ----------------------------------------------------------

func f055CastDialogue(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	effectstest.B10AddMana(me, "U")
	id := f055Cast(t, g, me, game.Card{Name: "Dialogue Tree", TypeLine: "Sorcery", ManaCost: "{U}", OracleID: f055DialogueOracle}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerScryKeepAll(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestF055DialogueTreeScriesThenDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	f055CastDialogue(t, g, me)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt after the scry")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{0}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand = %d, want %d (the spell left, one card drawn)", got, hand+1)
	}
}

func TestF055DialogueTreeCanExileItselfAndReturnAtTheNextEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := f055CastDialogue(t, g, me)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt after the scry")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{1}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
		t.Fatalf("Dialogue Tree is in %v, want exile", z)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(id) {
		t.Error("Dialogue Tree did not return to its owner's hand at the beginning of the next end step")
	}
}
