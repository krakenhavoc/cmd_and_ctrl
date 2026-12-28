package testscm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	fx "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// combat_round_9645_test.go — the combat audit of 2026-12-28: #9645, #9646,
// #9647, #9648, #9649 and #9654.

// combatRoundSettle resolves everything, taking each trigger-order prompt as offered.
func combatRoundSettle(t *testing.T, g *game.Game) {
	t.Helper()
	for range 30 {
		if fx.TriggerOrderPrompt(g) != nil {
			fx.AnswerTriggerOrderInOfferedOrder(t, g)
			continue
		}
		if fx.StackFullyEmpty(g) || len(g.PendingChoices) > 0 {
			return
		}
		fx.PassPriorityAroundTable(t, g)
	}
}

// combatRoundTo walks to the next `step`, resolving what comes up on the way.
func combatRoundTo(t *testing.T, g *game.Game, step game.Step) {
	t.Helper()
	for i := 0; i < 40; i++ {
		combatRoundSettle(t, g)
		if g.Turn.Step == step && i > 0 {
			return
		}
		fx.StepOnce(t, g)
		combatRoundSettle(t, g)
		if g.Turn.Step == step {
			return
		}
	}
	t.Fatalf("never reached %s", step)
}

func combatRoundGoblins(g *game.Game) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.HasSubtype("Goblin") {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// #9645: "equal to its toughness rather than its power" has no "if it's
// greater", so a 5/1 deals 1.
func TestDamageByToughnessIsNotOnlyForTheGreater(t *testing.T) {
	for _, oracle := range []string{
		"a46d96d9-8e59-4777-8208-7730b9e33240", // Doran, the Siege Tower
		"e1a13723-a6b1-4160-8eb5-f7a4860898a3", // Huatli, the Sun's Heart
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Fatalf("%s is not registered", oracle)
		}
		g := fx.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		fx.AdvanceTo(t, g, game.StepPrecombatMain)
		fx.B12Push(g, me.ID, spec.Name, "Enchantment", oracle, 0, 0)
		glass := fx.B12Creature(g, me.ID, "Glass", "Creature — Elemental", 5, 1)
		life := opp.Life
		fx.DeclareAttack(t, g, opp.ID, glass)
		combatRoundTo(t, g, game.StepEndCombat)
		if got := life - opp.Life; got != 1 {
			t.Errorf("%s: a 5/1 dealt %d, want 1", spec.Name, got)
		}
	}
}

// #9646: Legion Warboss's token "attacks THIS combat if able", so the extra
// combat leaves it free.
func TestCombatRoundWarbossTokenIsFreeInTheExtraCombat(t *testing.T) {
	g := fx.NewCatalogGame(t)
	a, b := g.Seats[0], g.Seats[1]
	fx.AdvanceTo(t, g, game.StepPrecombatMain)
	fx.B12Push(g, a.ID, "Legion Warboss", "Creature — Goblin Soldier", "0ccb9af3-6902-4130-a59c-4c882dc3a2fd", 2, 2)
	aur := fx.B12Push(g, a.ID, "Aurelia, the Warleader", "Legendary Creature — Angel", "0f5a3a09-2f07-4774-9e0f-e99d9a444166", 3, 4)
	combatRoundTo(t, g, game.StepBeginCombat)
	first := combatRoundGoblins(g)
	if len(first) != 1 {
		t.Fatalf("tokens %d", len(first))
	}
	fx.DeclareAttack(t, g, b.ID, aur, first[0])
	combatRoundSettle(t, g)
	combatRoundTo(t, g, game.StepEndCombat)
	combatRoundTo(t, g, game.StepBeginCombat)
	toks := combatRoundGoblins(g)
	fx.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range toks {
		if id != first[0] {
			if err := g.DeclareAttacker(id, b.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Errorf("first token forced to attack in the second combat: %v", err)
	}
}

// #9648: one player's Aura and spell are one goad, so with one other goader
// each attack obeys as much as the other.
func TestCombatRoundSameGoaderTwiceIsOneGoad(t *testing.T) {
	g := fx.NewCatalogGame(t)
	a, b, c, d := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	if err := g.Concede(d.ID); err != nil {
		t.Fatal(err)
	}
	bear := fx.B12Creature(g, a.ID, "Bear", "Creature — Bear", 2, 2)
	aura := fx.B12Push(g, b.ID, "Shiny Impetus", "Enchantment — Aura", "aae76e5c-f5e0-4d18-b465-e6a829be908a", 0, 0)
	fx.AttachForTest(t, g, aura, bear)
	if err := g.SetGoaded(bear, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := g.SetGoaded(bear, c.ID); err != nil {
		t.Fatal(err)
	}
	fx.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, b.ID); err != nil {
		t.Errorf("goaded by B (Aura + spell) and C once: attack at B refused: %v", err)
	}
	if err := g.DeclareAttacker(bear, c.ID); err != nil {
		t.Errorf("attack at C refused: %v", err)
	}
}

// combatRoundMelee attacks one opponent with the named creature beside Adeline,
// whose tokens enter attacking the others, and reads its power. The keyword is
// stamped as the deck importer stamps it.
func combatRoundMelee(t *testing.T, name, oracle string, reversed bool) int {
	g := fx.NewCatalogGame(t)
	a, b := g.Seats[0], g.Seats[1]
	fx.AdvanceTo(t, g, game.StepPrecombatMain)
	m := fx.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Legendary Creature — Human", OracleID: oracle,
		Power: 4, Toughness: 4, Owner: a.ID, Controller: a.ID, Keywords: []string{"melee"},
	})
	fx.B12Push(g, a.ID, "Adeline, Resplendent Cathar", "Legendary Creature — Human Knight", "38515f89-348b-4cf3-b7bd-1f6fe4ce2fba", 0, 4)
	fx.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(m, b.ID); err != nil {
		t.Fatal(err)
	}
	fx.LockInAttacks(t, g)
	if ch := fx.TriggerOrderPrompt(g); ch != nil && reversed {
		ids := slices.Clone(ch.TriggerOrderIDs)
		slices.Reverse(ids)
		if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, ids); err != nil {
			t.Fatal(err)
		}
	}
	combatRoundSettle(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("Adeline made %d tokens, want 3", n)
	}
	return fx.EffectivePower(t, g, m)
}

// #9647: Tifa's melee is the keyword: one trigger, counting the opponents
// attacked as declared.
func TestCombatRoundMeleeWithAdeline(t *testing.T) {
	for _, first := range []bool{false, true} {
		k := combatRoundMelee(t, "Adriana, Captain of the Guard", "de23275e-e9c1-4151-aed8-f79ead03d5d4", first)
		f := combatRoundMelee(t, "Tifa, Martial Artist", "0836c8d1-c453-4a3a-a52a-eb66839b8542", first)
		if k != 5 || f != 5 {
			t.Errorf("triggers reversed %v: one opponent attacked, powers Adriana %d Tifa %d, want 5 and 5", first, k, f)
		}
	}
}

// #9647: an attacker that has left still attacked.
func TestCombatRoundTifaCountsAnAttackerThatLeft(t *testing.T) {
	g := fx.NewCatalogGame(t)
	a, b, c := g.Seats[0], g.Seats[1], g.Seats[2]
	fx.AdvanceTo(t, g, game.StepPrecombatMain)
	m := fx.B12Push(g, a.ID, "Tifa", "Legendary Creature — Human", "0836c8d1-c453-4a3a-a52a-eb66839b8542", 4, 4)
	x := fx.B12Creature(g, a.ID, "Bear", "Creature — Bear", 2, 2)
	fx.AdvanceTo(t, g, game.StepDeclareAttackers)
	_ = g.DeclareAttacker(m, b.ID)
	_ = g.DeclareAttacker(x, c.ID)
	fx.LockInAttacks(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(x) })
	combatRoundSettle(t, g)
	if p := fx.EffectivePower(t, g, m); p != 6 {
		t.Errorf("Tifa power %d, want 6 (attacked two opponents)", p)
	}
}

// #9649: "each creature it blocked this combat" is both of them.
func TestCombatRoundCathedralMembraneBlockingTwo(t *testing.T) {
	g := fx.NewCatalogGame(t)
	a, b := g.Seats[0], g.Seats[1]
	fx.PushCatalogPermanent(g, b.ID, "Brave the Sands", "Enchantment", "4e89bd75-f59d-4f08-be51-5660fbbba3c2", false)
	m := fx.B12Push(g, b.ID, "Cathedral Membrane", "Artifact Creature — Phyrexian Wall", "0297eeb2-47ec-4f9a-b1ad-4e7286994f00", 0, 3)
	x := fx.B12Creature(g, a.ID, "X", "Creature — Bear", 5, 5)
	y := fx.B12Creature(g, a.ID, "Y", "Creature — Bear", 5, 5)
	fx.DeclareAttack(t, g, b.ID, x, y)
	fx.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: m, Attacker: x}, {Blocker: m, Attacker: y}}); err != nil {
		t.Fatal(err)
	}
	fx.LockInBlocks(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(m) })
	combatRoundSettle(t, g)
	if g.Battlefield.Contains(x) || g.Battlefield.Contains(y) {
		t.Errorf("X alive %v, Y alive %v; it blocked both", g.Battlefield.Contains(x), g.Battlefield.Contains(y))
	}
}

// combatRoundThassa puts Thassa, God of the Sea (a 5/5 creature while her
// controller's devotion to blue is five or more) and the four blue symbols that
// make her one onto the battlefield, and returns both.
func combatRoundThassa(t *testing.T, g *game.Game, p *game.Player) (god, devotion uuid.UUID) {
	t.Helper()
	god = fx.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Thassa, God of the Sea", TypeLine: "Legendary Enchantment Creature — God",
		OracleID: "69e5df2f-be1f-4608-a90f-3e2f51e2fea4", ManaCost: "{2}{U}", Power: 5, Toughness: 5, Owner: p.ID, Controller: p.ID,
	})
	return god, combatRoundDevotion(g, p)
}

func combatRoundDevotion(g *game.Game, p *game.Player) uuid.UUID {
	return fx.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Blue Thing", TypeLine: "Enchantment", ManaCost: "{U}{U}{U}{U}", Owner: p.ID, Controller: p.ID,
	})
}

// #9654: an attacking creature that stops being a creature is removed from
// combat, and stays out when it is one again.
func TestCombatRoundAnAttackerThatStopsBeingACreatureLeavesCombat(t *testing.T) {
	for _, again := range []bool{false, true} {
		g := fx.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		god, devotion := combatRoundThassa(t, g, me)
		fx.DeclareAttack(t, g, opp.ID, god)
		life := opp.Life
		fx.P1Destroy(t, g, devotion)
		if c := fx.LayeredCard(t, g, god); c.IsCreature() || c.AttackingTarget != uuid.Nil {
			t.Fatalf("creature %v, attacking %v: want neither", c.IsCreature(), c.AttackingTarget != uuid.Nil)
		}
		if again {
			combatRoundDevotion(g, me)
			if c := fx.LayeredCard(t, g, god); !c.IsCreature() || c.AttackingTarget != uuid.Nil {
				t.Fatalf("creature again %v, attacking %v: want a creature out of combat", c.IsCreature(), c.AttackingTarget != uuid.Nil)
			}
		}
		combatRoundTo(t, g, game.StepEndCombat)
		if opp.Life != life {
			t.Errorf("again %v: Thassa dealt %d, want 0", again, life-opp.Life)
		}
	}
}

// #9654: a blocker that stops being a creature deals no damage. What it blocked
// stays blocked, so only a trampler gets through.
func TestCombatRoundABlockerThatStopsBeingACreatureLeavesCombat(t *testing.T) {
	for _, trample := range []bool{false, true} {
		g := fx.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		god, devotion := combatRoundThassa(t, g, opp)
		card := game.Card{InstanceID: uuid.New(), Name: "Attacker", TypeLine: "Creature — Beast", Power: 4, Toughness: 9, Owner: me.ID, Controller: me.ID}
		want := 0
		if trample {
			card.Keywords, want = []string{"trample"}, 4
		}
		attacker := fx.PushBattlefieldCardWithTimestamp(g, card)
		life := opp.Life
		fx.DeclareAttack(t, g, opp.ID, attacker)
		fx.AdvanceTo(t, g, game.StepDeclareBlockers)
		if err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: god, Attacker: attacker}}); err != nil {
			t.Fatal(err)
		}
		fx.FinishBlockDeclarations(t, g)
		if g.Turn.Step != game.StepDeclareBlockers {
			t.Fatalf("at %s, want the declare blockers step", g.Turn.Step)
		}
		fx.P1Destroy(t, g, devotion)
		combatRoundTo(t, g, game.StepEndCombat)
		if got := life - opp.Life; got != want {
			t.Errorf("trample %v: %d got through, want %d", trample, got, want)
		}
		if got := fx.Pr6Marked(g, attacker); got != 0 {
			t.Errorf("trample %v: Thassa dealt %d, want 0", trample, got)
		}
	}
}

// #9647: a saved game may hold the trigger Tifa had before melee was the
// keyword, so the row stays, by its old key, and never triggers.
func TestCombatRoundTifaKeepsHerOldMeleeRowForSavedGames(t *testing.T) {
	spec, ok := effects.Lookup("0836c8d1-c453-4a3a-a52a-eb66839b8542")
	if !ok || len(spec.Triggered) == 0 {
		t.Fatal("Tifa has no triggers")
	}
	const key = "Tifa, Martial Artist — Melee: +1/+1 until end of turn for each opponent you attacked this combat"
	if spec.Triggered[0].Key != key {
		t.Errorf("first row is %q, want %q", spec.Triggered[0].Key, key)
	}
}
