package testsav

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch_end_timing_test.go: a trigger that counts a whole declaration
// ("attacks with three or more creatures") goes on the stack in the step it
// was declared in, with the active player's priority (#9634, CR 508.2).

const (
	beHistoryOfBenalia = "c15bb7eb-aaaa-4468-9641-8f706d6137e8"
	beObNixilis        = "55b6434b-1542-40fd-b12a-697d40976582"
)

// beAttacker is a creature every counting card in the catalog counts.
func beAttacker(g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	id := effectstest.PushDiesCreatureForTest(g, owner, name, "",
		"Legendary Artifact Creature — Pirate Soldier Spider Zombie Vehicle", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, id).Keywords = []string{"flying", "haste"}
	})
	return id
}

func beTeam(g *game.Game, owner uuid.UUID, n int) []uuid.UUID {
	var ids []uuid.UUID
	for i := range n {
		ids = append(ids, beAttacker(g, owner, "Attacker "+string(rune('A'+i))))
	}
	return ids
}

// beDeclare declares the attackers and makes the one pass that ends the
// declaration, as the active player does. Nothing else runs.
func beDeclare(t *testing.T, g *game.Game, defender uuid.UUID, ids ...uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range ids {
		if err := g.DeclareAttacker(id, defender); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("the active player's pass: %v", err)
	}
}

// beWaiting is how many triggers of `source` are on the stack or being
// announced (a target, mode or cost still to choose).
func beWaiting(g *game.Game, source uuid.UUID) int {
	n := effectstest.TriggersOnStackFrom(g, source)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind != game.PendingChoiceTriggerOrder && c.Source == source {
			n++
		}
	}
	return n
}

func beCountsAttack(tr game.TriggeredAbility) bool {
	return tr.AtBatchEnd != nil && slices.Contains(tr.Watches, game.EventAttack)
}

// Every catalog card whose trigger waits for the whole attack declaration.
func TestEveryCountedAttackTriggerIsOnTheStackInDeclareAttackers(t *testing.T) {
	tested := 0
	for _, spec := range effects.All() {
		want, graveyard := 0, false
		for _, tr := range spec.Triggered {
			if beCountsAttack(tr) {
				want++
				graveyard = slices.Contains(tr.Zones, game.ZoneGraveyard)
			}
		}
		if spec.Name == "Firemane Commando" {
			want = 1 // its second trigger is about another player's attack
		}
		if spec.Name == "Champions from Beyond" {
			want = 1 // the other wants eight attackers
		}
		if spec.Name == "Struggle for Project Purity" {
			continue // counts attacks on its controller, tested below
		}
		if want == 0 {
			continue
		}
		tested++
		t.Run(spec.Name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			var src uuid.UUID
			if graveyard {
				src = uuid.New()
				me.Graveyard.PushTop(game.Card{InstanceID: src, Name: spec.Name, OracleID: spec.OracleID,
					TypeLine: "Creature — Phoenix", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
			} else {
				src = effectstest.PushDiesCreatureForTest(g, me.ID, spec.Name, spec.OracleID, "Legendary Creature — Test", 3, 3)
			}
			beDeclare(t, g, opp.ID, beTeam(g, me.ID, 5)...)
			effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
			if g.Turn.Step != game.StepDeclareAttackers || g.Turn.PriorityHolder != 0 {
				t.Fatalf("in %s with seat %d on priority", g.Turn.Step, g.Turn.PriorityHolder)
			}
			if got := beWaiting(g, src); got != want {
				t.Errorf("%d triggers waiting in declare attackers, want %d", got, want)
			}
		})
	}
	t.Logf("%d cards", tested)
	if tested < 28 {
		t.Errorf("only %d cards found, want 28 or more", tested)
	}
}

func beAurelia(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushDiesCreatureForTest(g, owner, "Aurelia, the Law Above",
		effectstest.B16AureliaTheLawAboveOracle, "Legendary Creature — Angel", 4, 4)
}

func beOnce(t *testing.T, g *game.Game, src uuid.UUID, when string) {
	t.Helper()
	if got := beWaiting(g, src); got != 1 || g.Turn.Step != game.StepDeclareAttackers {
		t.Fatalf("%s: %d triggers on the stack in %s, want 1 in declare_attackers", when, got, g.Turn.Step)
	}
}

// The defending player holds priority over the trigger, and it does not
// trigger a second time later in the combat.
func TestCountedAttackTriggerIsThereForTheDefenderAndOnlyOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := beAurelia(g, me.ID)
	beDeclare(t, g, opp.ID, beTeam(g, me.ID, 3)...)
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if g.Turn.PriorityHolder != 1 {
		t.Fatalf("seat %d has priority, want the defender", g.Turn.PriorityHolder)
	}
	beOnce(t, g, src, "the defender's window")
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d over the whole combat, want 1", got)
	}
}

// An attacker that leaves in response is still one of those declared.
func TestCountedAttackTriggerKeepsTheCountOfTheDeclaration(t *testing.T) {
	for name, remove := range map[string]func(t *testing.T, g *game.Game, id uuid.UUID){
		"bounced": beLeave,
		"destroyed": func(t *testing.T, g *game.Game, id uuid.UUID) {
			g.WithWriteLock(func() {
				if err := g.DestroyPermanentForEffect(id); err != nil {
					t.Fatal(err)
				}
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			aurelia := beAurelia(g, me.ID)
			alliance := effectstest.PushPermanentForTest(g, me.ID, "Amazing Alliance", "5a824aff-52fe-4402-b074-884afb5286d4", "Enchantment")
			team := beTeam(g, me.ID, 3)
			beDeclare(t, g, g.Seats[1].ID, team...)
			effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
			beOnce(t, g, aurelia, "Aurelia")
			beOnce(t, g, alliance, "Amazing Alliance")
			remove(t, g, team[0])
			remove(t, g, team[1])
			hand, life := me.Hand.Size(), me.Life
			effectstest.PassPriorityAroundTable(t, g)
			if got := me.Hand.Size() - hand; got != 1 {
				t.Errorf("drew %d, want 1", got)
			}
			if got := me.Life - life; got != 3 {
				t.Errorf("gained %d, want 3 for three legendary attackers", got)
			}
		})
	}
}

// An intervening "if" is asked again as the trigger resolves (CR 603.4).
// ED-E: one attacker over one quest counter triggers; with the attacker gone
// in response it does nothing.
func TestCountedAttackTriggerRechecksItsCondition(t *testing.T) {
	for _, removed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		ede := effectstest.PushDiesCreatureForTest(g, me.ID, "ED-E, Lonesome Eyebot", "1b1bbad2-13b3-4716-85ef-3956268e23ad",
			"Legendary Artifact Creature — Robot", 2, 1)
		team := beTeam(g, me.ID, 1)
		beDeclare(t, g, g.Seats[1].ID, team...)
		beOnce(t, g, ede, "ED-E")
		if removed {
			beLeave(t, g, team[0])
		}
		effectstest.PassPriorityAroundTable(t, g)
		want := 1
		if removed {
			want = 0
		}
		if got := effectstest.FindBattlefieldCardForTest(g, ede).Counters["quest"]; got != want {
			t.Errorf("removed %v: %d quest counters, want %d", removed, got, want)
		}
	}
}

func TestCountedAttackTriggerWithFirstStrikersAndGoadedAttackers(t *testing.T) {
	for _, mod := range []string{"first strike", "goaded"} {
		t.Run(mod, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			src := beAurelia(g, me.ID)
			team := beTeam(g, me.ID, 3)
			g.WithWriteLock(func() {
				if mod == "goaded" {
					// Goaded by the third seat, so attacking the second is legal.
					g.GoadForEffect(team[0], g.Seats[2].ID)
					return
				}
				for _, id := range team[:2] {
					c := effectstest.FindBattlefieldCardForTest(g, id)
					c.Keywords = append(c.Keywords, "first strike")
				}
			})
			hand := me.Hand.Size()
			beDeclare(t, g, opp.ID, team...)
			beOnce(t, g, src, mod)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
			if got := me.Hand.Size() - hand; got != 1 {
				t.Errorf("drew %d over the combat, want 1", got)
			}
		})
	}
}

// An attacker added after a first lock-in (a goaded creature keeps the
// declaration open, CR 508.1d) joins the count, and is not counted twice.
func TestAttackerAddedToAnOpenDeclarationIsCountedOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	aurelia := beAurelia(g, me.ID)
	consultant := effectstest.PushDiesCreatureForTest(g, me.ID, "Seasoned Consultant", "9ee64b00-6619-451e-bb48-10af107dcb2f", "Creature — Human Detective", 1, 3)
	effectstest.PushPermanentForTest(g, me.ID, "Amazing Alliance", "5a824aff-52fe-4402-b074-884afb5286d4", "Enchantment")
	team := beTeam(g, me.ID, 4)
	g.WithWriteLock(func() { g.GoadForEffect(team[3], g.Seats[2].ID) })
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	declare := func(ids ...uuid.UUID) {
		for _, id := range ids {
			if err := g.DeclareAttacker(id, opp.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	declare(team[:3]...)
	g.RunStateChecksForTest()
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	declare(team[3])
	g.RunStateChecksForTest()
	if a, c := beWaiting(g, aurelia), beWaiting(g, consultant); a != 1 || c != 1 {
		t.Errorf("Aurelia triggered %d times and Seasoned Consultant %d, want once each", a, c)
	}
	life := me.Life
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Life - life; got != 4 {
		t.Errorf("gained %d, want 4 for four legendary attackers", got)
	}
}

// beLeave returns a permanent to its owner's hand.
func beLeave(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.BounceToHandForEffect(id); err != nil {
			t.Fatalf("bounce: %v", err)
		}
	})
}

// beRestart is a server restart: the restore point through JSON and back.
func beRestart(t *testing.T, g *game.Game) *game.Game {
	t.Helper()
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var s game.GameSnapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	r, err := s.RestoreStrict()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// A restart after any one action from the declaration on loses nothing.
func TestCountedAttackTriggerSurvivesARestart(t *testing.T) {
	for restartAt := range 7 {
		g := effectstest.NewCatalogGame(t)
		beAurelia(g, g.Seats[0].ID)
		team := beTeam(g, g.Seats[0].ID, 3)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		hand := g.Seats[0].Hand.Size()
		for i := range 7 {
			if i < 3 {
				if err := g.DeclareAttacker(team[i], g.Seats[1].ID); err != nil {
					t.Fatal(err)
				}
			} else if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
			if i == restartAt {
				g = beRestart(t, g)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Seats[0].Hand.Size() - hand; got != 1 {
			t.Errorf("restart after action %d: drew %d, want 1", restartAt, got)
		}
	}
}

// Struggle for Project Purity counts the attackers of another player's
// declaration: its trigger is there before its controller can act.
func TestCountedAttackOnYouIsOnTheStackInDeclareAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.CastSiege(t, g, "Struggle for Project Purity", "5958e9e3-9457-48e1-afc1-a5c89e3b0ed0", "Enclave")
	effectstest.PassPriorityAroundTable(t, g)
	var siege uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Struggle for Project Purity" {
			siege = c.InstanceID
		}
	}
	team := beTeam(g, g.Seats[1].ID, 2)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 1)
	beDeclare(t, g, g.Seats[0].ID, team...)
	beOnce(t, g, siege, "Struggle for Project Purity")
}

// An "until" return that a state-based pass makes is counted in the same
// boundary (CR 610.3): Banisher Priest dies and its artifact comes back.
func TestUntilReturnIsCountedBeforeAnyoneGetsPriority(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	art := effectstest.PushDiesCreatureForTest(g, opp.ID, "Ingenious Artillerist", "752c7723-90f8-4e3a-8266-f251ee0dadd8", "Creature — Human Artificer", 3, 1)
	golem := effectstest.PushDiesCreatureForTest(g, opp.ID, "Golem", "", "Artifact Creature — Golem", 2, 2)
	effectstest.AdvanceToMain(t, g)
	priest := effectstest.CastCatalogSpell(t, g, "Banisher Priest", "Creature — Human Cleric", "9f560b83-32d4-4bb4-a956-8f5db18599db", nil)
	effectstest.PassUntilSpellResolves(t, g)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, golem)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, golem) != nil {
		t.Fatal("the Golem was not exiled")
	}
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, priest)
		c.Power, c.Toughness, c.DamageMarked = 2, 2, 2
	})
	g.BumpLayerVersionForTest()
	g.RunStateChecksForTest()
	if effectstest.NamedOnBattlefield(g, "Golem", opp.ID) != 1 {
		t.Fatal("the Golem did not come back")
	}
	if got := beWaiting(g, art); got != 1 {
		t.Errorf("Ingenious Artillerist: %d triggers at the boundary the Golem came back in, want 1", got)
	}
}

// A Saga's lore counter is a turn-based action of the step the table's last
// pass began: All Will Be One counts it as the main phase starts.
func TestStepEntryCountersAreCountedAsTheStepBegins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	awbo := effectstest.PushPermanentForTest(g, me.ID, "All Will Be One", "477374dc-042c-48f7-9ebe-99c15d8ae04f", "Enchantment")
	effectstest.PushPermanentForTest(g, me.ID, "History of Benalia", beHistoryOfBenalia, "Enchantment — Saga")
	for i := 0; i < 4 && g.Turn.Step == game.StepDraw; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Turn.Step != game.StepPrecombatMain {
		t.Fatalf("in %s", g.Turn.Step)
	}
	if got := beWaiting(g, awbo); got != 1 {
		t.Errorf("All Will Be One: %d triggers as the main phase begins, want 1", got)
	}
}

// Two entries one after the other in a window are two triggers, each with
// its own count.
func TestCountAfterASettleStartsAgain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	art := effectstest.PushPermanentForTest(g, me.ID, "Ingenious Artillerist", "752c7723-90f8-4e3a-8266-f251ee0dadd8", "Creature — Human Artificer")
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, art).Toughness = 1 })
	life := opp.Life
	for range 2 {
		g.WithWriteLock(func() {
			if err := g.CreateTokenForEffect(me.ID, game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure"}, 1); err != nil {
				t.Fatal(err)
			}
		})
		g.RunStateChecksForTest()
	}
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 2 {
		t.Errorf("two artifacts one at a time dealt %d, want 1 + 1", got)
	}
}

// A resolution paused on its own question holds the boundary, so what its
// damage triggers is still waiting when the server restarts.
func TestStagedTriggerSurvivesARestartInsideAResolution(t *testing.T) {
	for _, restart := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushDiesCreatureForTest(g, opp.ID, "Darien, King of Kjeldor", effectstest.B43DarienOracle, "Legendary Creature — Human Soldier", 3, 3)
		effectstest.AdvanceToMain(t, g)
		effectstest.CastCatalogSpell(t, g, "Bolt of Keranos", "Sorcery", "e07f50fb-98b2-40b7-9610-b8e9438be394",
			[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.ScryChoiceFor(g, me.ID) == nil {
			t.Fatal("the scry was not asked")
		}
		if restart {
			g = beRestart(t, g)
		}
		effectstest.AnswerScryKeepAll(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerMayChoice(t, g, opp.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.B43TokensNamed(g, opp.ID, "Soldier"); n != 3 {
			t.Errorf("restart %v: %d Soldiers, want 3", restart, n)
		}
	}
}

// Two damage instructions are two groups and the life lost is one total,
// before and after a restart.
func TestStagedTotalsAreTheSameAfterARestart(t *testing.T) {
	for _, restart := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		darien := effectstest.PushDiesCreatureForTest(g, opp.ID, "Darien, King of Kjeldor", effectstest.B43DarienOracle, "Legendary Creature — Human Soldier", 3, 3)
		kingpin := effectstest.PushDiesCreatureForTest(g, me.ID, "Ob Nixilis, Captive Kingpin", beObNixilis, "Legendary Creature — Demon", 4, 3)
		hit := func(n int) {
			g.WithWriteLock(func() {
				if err := g.DealDamageToPlayerForEffect(kingpin, opp.ID, n); err != nil {
					t.Fatal(err)
				}
			})
		}
		hit(1)
		hit(2)
		g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(kingpin, g.Seats[2].ID, -1) })
		if restart {
			g = beRestart(t, g)
		}
		g.RunStateChecksForTest()
		effectstest.AnswerOpenOrderingIfAny(t, g, opp.ID)
		var amounts []int
		for _, it := range g.StackMeta {
			if it.SourceCardID == darien {
				amounts = append(amounts, it.Trigger.Event.Amount)
			}
		}
		slices.Sort(amounts)
		if !slices.Equal(amounts, []int{1, 2}) {
			t.Errorf("restart %v: Darien's totals %v, want 1 and 2", restart, amounts)
		}
		// Seat 1 lost 3 and seat 2 lost exactly 1.
		if got := beWaiting(g, kingpin); got != 1 {
			t.Errorf("restart %v: Ob Nixilis triggered %d times, want 1", restart, got)
		}
	}
}

// Under shared team turns the combined attack is announced once, and its
// counted triggers join the stack in that step (CR 805.10b).
func TestCountedAttackTriggerAtATwoHeadedGiantTable(t *testing.T) {
	g := beTeamTable(t)
	src := beAurelia(g, g.Seats[1].ID)
	mine, mates := beTeam(g, g.Seats[0].ID, 3), beTeam(g, g.Seats[1].ID, 1)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range mine {
		if err := g.DeclareAttacker(id, g.Seats[2].ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if beWaiting(g, src) != 0 {
		t.Fatal("triggered before the teammate declared")
	}
	if err := g.DeclareAttacker(mates[0], g.Seats[3].ID); err != nil {
		t.Fatal(err)
	}
	if g.Turn.PriorityHolder == 1 {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	beOnce(t, g, src, "two-headed giant")
	if g.Turn.PriorityHolder != 0 {
		t.Errorf("seat %d has priority, want the active seat", g.Turn.PriorityHolder)
	}
}

func beTeamTable(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 4 {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

// The trigger is asked before the state-based actions of the boundary the
// attack is announced at, so a source that dies there has still triggered.
func TestCountedAttackTriggerOfASourceThatDiesAsTheAttackIsAnnounced(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	src := beAurelia(g, me.ID)
	team := beTeam(g, me.ID, 3)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, src).DamageMarked = 4 })
	beDeclare(t, g, g.Seats[1].ID, team...)
	if effectstest.FindBattlefieldCardForTest(g, src) != nil {
		t.Fatal("Aurelia survived lethal damage")
	}
	beOnce(t, g, src, "Aurelia died in the same boundary")
}

// A discard to hand size is a batch of its own: the counting trigger is on
// the stack in the cleanup step, once, and the active player gets priority
// there (CR 514.3a), also after a restart while the discard is owed.
func TestCountedCleanupDiscardIsOnTheStackInTheCleanupStep(t *testing.T) {
	for _, restart := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		src := effectstest.PushCatalogPermanent(g, me.ID, "Magmakin Artillerist", "Creature — Elemental Pirate", effectstest.MagmakinOracle, false)
		effectstest.AdvanceTo(t, g, game.StepEnd)
		for len(me.Hand.Cards) < 10 {
			effectstest.HandCard(me, "Fodder", "Sorcery")
		}
		for i := 0; i < 8 && g.Turn.Step == game.StepEnd; i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		if restart {
			g = beRestart(t, g)
			me = g.Seats[0]
		}
		if g.Turn.Step != game.StepCleanup || g.DiscardPending[me.ID] != 3 {
			t.Fatalf("in %s owing %v, want 3 at cleanup", g.Turn.Step, g.DiscardPending)
		}
		var pick []uuid.UUID
		for _, c := range me.Hand.Cards[:3] {
			pick = append(pick, c.InstanceID)
		}
		if err := g.DiscardSelection(me.ID, pick); err != nil {
			t.Fatal(err)
		}
		if got := effectstest.TriggerAmountsFrom(g, src); !slices.Equal(got, []int{3}) {
			t.Errorf("restart %v: triggers %v, want [3]", restart, got)
		}
		if g.Turn.Step != game.StepCleanup || g.Turn.PriorityHolder != 0 {
			t.Errorf("restart %v: %s with seat %d on priority, want cleanup with seat 0", restart, g.Turn.Step, g.Turn.PriorityHolder)
		}
	}
}

// An Emperor table: a general attacks the general next door, and the
// trigger is on the stack in declare attackers there as well.
func TestCountedAttackTriggerAtAnEmperorTable(t *testing.T) {
	g := game.NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Emperor: &on}); err != nil {
		t.Fatal(err)
	}
	for i := range 6 {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatal(err)
	}
	for i := range g.Seats {
		if err := g.KeepHand(g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)].ID); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range g.Seats {
		p.Hand.Cards = nil // no discard to hand size on the way
	}
	general, foe := -1, uuid.Nil
	for tries := 0; tries < 6 && general < 0; tries++ {
		seat := g.Turn.ActiveSeat
		var next []string
		g.WithWriteLock(func() { next = g.AttackNeighbourIDsLocked(g.Seats[seat]) })
		if len(next) > 0 {
			general, foe = seat, uuid.MustParse(next[0])
			break
		}
		for i := 0; i < 400 && g.Turn.ActiveSeat == seat; i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if general < 0 {
		t.Fatal("no general's turn came")
	}
	src := beAurelia(g, g.Seats[general].ID)
	team := beTeam(g, g.Seats[general].ID, 3)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range team {
		if err := g.DeclareAttacker(id, foe); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	beOnce(t, g, src, "emperor")
}
