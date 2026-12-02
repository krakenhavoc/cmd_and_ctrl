package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Darksteel gap batch d064 (S82 OLD, #5605).

const (
	oldD064Calm        = "d0bc217b-1149-4a33-a4a1-29e07597dc41"
	oldD064Decay       = "a1e46cc7-47da-4165-8c6b-f1cd2aa79aa5"
	oldD064Ruin        = "e04ca2dc-873e-4d80-b1d7-4873ffdb3af5"
	oldD064Furnace     = "13d92af9-a6e2-4847-b2e9-179fe0cc840e"
	oldD064Gemini      = "eab4241d-a0d8-4914-85a4-56bc4ff718f2"
	oldD064Archaeolog  = "7d61dd63-7c39-4d43-ba8e-a4e1b98c2192"
	oldD064Harvester   = "1e8f17ab-4616-44de-adfd-010882cfcd42"
	oldD064Heartseeker = "9ebd9ceb-05a4-4387-b63e-4c62ead2b98b"
	oldD064Roothold    = "86ebaaf1-82eb-439e-bfca-68521ca199eb"
	oldD064Karstoderm  = "6025ce2f-d527-457c-866c-cb5c119d0bf4"
)

func TestOldD064CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD064Calm: "Echoing Calm", oldD064Decay: "Echoing Decay", oldD064Ruin: "Echoing Ruin",
		oldD064Furnace: "Furnace Dragon", oldD064Gemini: "Gemini Engine", oldD064Archaeolog: "Goblin Archaeologist",
		oldD064Harvester: "Greater Harvester", oldD064Heartseeker: "Heartseeker", oldD064Roothold: "Infested Roothold",
		oldD064Karstoderm: "Karstoderm",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD064CastSpell casts a hand card for free-ish with floated mana and one target.
func oldD064CastSpell(t *testing.T, g *game.Game, me *game.Player, c game.Card, mana string, target uuid.UUID) {
	t.Helper()
	id := oldB071Hand(me, c)
	effectstest.FloatMana(t, g, me, mana)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(target)}); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldD064EchoingRuinDestroysEveryArtifactWithTheTargetsName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Push(g, opp.ID, "Twin Relic", "Artifact", "", 0, 0)
	b := effectstest.B12Push(g, me.ID, "Twin Relic", "Artifact", "", 0, 0)
	c := effectstest.B12Push(g, opp.ID, "Other Relic", "Artifact", "", 0, 0)
	ench := effectstest.B12Push(g, opp.ID, "Twin Relic", "Enchantment", "", 0, 0)
	oldD064CastSpell(t, g, me, game.Card{Name: "Echoing Ruin", TypeLine: "Sorcery", ManaCost: "{1}{R}", OracleID: oldD064Ruin}, "{R}{R}", a)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("an artifact named Twin Relic survived")
	}
	if !g.Battlefield.Contains(c) {
		t.Error("an artifact with another name was destroyed")
	}
	if !g.Battlefield.Contains(ench) {
		t.Error("a non-artifact with the same name was destroyed")
	}
}

func TestOldD064EchoingCalmDestroysEveryEnchantmentWithTheTargetsName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Push(g, opp.ID, "Twin Aura", "Enchantment", "", 0, 0)
	b := effectstest.B12Push(g, opp.ID, "Twin Aura", "Enchantment", "", 0, 0)
	c := effectstest.B12Push(g, opp.ID, "Other Aura", "Enchantment", "", 0, 0)
	oldD064CastSpell(t, g, me, game.Card{Name: "Echoing Calm", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: oldD064Calm}, "{W}{W}", a)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("an enchantment named Twin Aura survived")
	}
	if !g.Battlefield.Contains(c) {
		t.Error("an enchantment with another name was destroyed")
	}
}

func TestOldD064EchoingDecayShrinksEveryCreatureWithTheTargetsName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Push(g, opp.ID, "Grunt", "Creature — Goblin", "", 3, 3)
	b := effectstest.B12Push(g, me.ID, "Grunt", "Creature — Goblin", "", 3, 3)
	c := effectstest.B12Push(g, opp.ID, "Brute", "Creature — Ogre", "", 3, 3)
	oldD064CastSpell(t, g, me, game.Card{Name: "Echoing Decay", TypeLine: "Instant", ManaCost: "{1}{B}", OracleID: oldD064Decay}, "{B}{B}", a)
	for _, id := range []uuid.UUID{a, b} {
		if p, tough := effectstest.PtOf(t, g, id); p != 1 || tough != 1 {
			t.Errorf("a Grunt is %d/%d, want 1/1", p, tough)
		}
	}
	if p, tough := effectstest.PtOf(t, g, c); p != 3 || tough != 3 {
		t.Errorf("the Brute is %d/%d, want 3/3", p, tough)
	}
}

func TestOldD064FurnaceDragonExilesEveryArtifactOnlyWhenCastFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var arts []uuid.UUID
	for i := 0; i < 6; i++ {
		arts = append(arts, effectstest.B12Push(g, me.ID, "My Relic", "Artifact", "", 0, 0))
	}
	theirs := effectstest.B12Push(g, opp.ID, "Their Relic", "Artifact", "", 0, 0)
	effectstest.AdvanceToMain(t, g)
	id := oldB071Hand(me, game.Card{Name: "Furnace Dragon", TypeLine: "Creature — Dragon", ManaCost: "{6}{R}{R}{R}", OracleID: oldD064Furnace, Power: 5, Toughness: 5})
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a Dragon with six artifacts out is not castable for three mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, a := range append(arts, theirs) {
		if g.Battlefield.Contains(a) {
			t.Error("an artifact survived the Dragon")
		}
	}
	if !g.Battlefield.Contains(id) {
		t.Error("the Dragon is not on the battlefield")
	}

	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	relic := effectstest.B12Push(g2, me2.ID, "My Relic", "Artifact", "", 0, 0)
	effectstest.EnterFromHand(t, g2, me2.ID, "Furnace Dragon", "Creature — Dragon", oldD064Furnace)
	effectstest.PassPriorityAroundTable(t, g2)
	if !g2.Battlefield.Contains(relic) {
		t.Error("a Dragon that was not cast exiled the artifacts")
	}
}

func TestOldD064GeminiEngineMakesAnAttackingTwinThatIsSacrificedAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	engine := effectstest.B12Push(g, me.ID, "Gemini Engine", "Artifact Creature — Construct", oldD064Gemini, 3, 4)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
	effectstest.DeclareAttack(t, g, opp.ID, engine)
	effectstest.LockInAttacks(t, g)
	effectstest.PassAndSettleAttackSplit(t, g, me.ID)
	twin := uuid.Nil
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == "Twin" && c.Controller == me.ID {
			twin = c.InstanceID
			if c.AttackingTarget == uuid.Nil {
				t.Error("the Twin is not attacking")
			}
			if len(c.Colors) != 0 {
				t.Errorf("the Twin has colours %v", c.Colors)
			}
		}
	}
	if twin == uuid.Nil {
		t.Fatal("no Twin token")
	}
	if p, tough := effectstest.PtOf(t, g, twin); p != 3 || tough != 4 {
		t.Errorf("the Twin is %d/%d, want 3/4", p, tough)
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(twin) {
		t.Error("the Twin survived the end of combat")
	}
	if !g.Battlefield.Contains(engine) {
		t.Error("the Engine itself was sacrificed")
	}
}

func TestOldD064GoblinArchaeologistFlipsForTheArtifact(t *testing.T) {
	won, lost := 0, 0
	for i := 0; i < 40 && (won == 0 || lost == 0); i++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		gob := effectstest.B12Push(g, me.ID, "Goblin Archaeologist", "Creature — Goblin Artificer", oldD064Archaeolog, 1, 2)
		relic := effectstest.B12Push(g, opp.ID, "Their Relic", "Artifact", "", 0, 0)
		effectstest.AdvanceToMain(t, g)
		effectstest.AddPool(t, g, me.ID, "{R}")
		if err := g.ActivateCatalogAbility(me.ID, gob, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(relic)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceCoinCall, me.ID); c != nil {
			_ = g.ResolveCoinCall(c.ID, me.ID, "heads")
			effectstest.PassPriorityAroundTable(t, g)
		}
		survived := effectstest.FindBattlefieldCardByID(g, gob)
		switch {
		case survived != nil && !g.Battlefield.Contains(relic):
			won++
			if survived.Tapped {
				t.Error("the Archaeologist stayed tapped after a won flip")
			}
		case survived == nil && g.Battlefield.Contains(relic):
			lost++
		default:
			t.Fatalf("inconsistent outcome: archaeologist %v, relic on battlefield %v", survived != nil, g.Battlefield.Contains(relic))
		}
	}
	if won == 0 || lost == 0 {
		t.Errorf("40 flips gave %d wins and %d losses", won, lost)
	}
}

func TestOldD064GreaterHarvesterSacrificesAtUpkeepAndEdictsOnDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	harv := effectstest.B12Push(g, me.ID, "Greater Harvester", "Creature — Horror", oldD064Harvester, 5, 6)
	mine := effectstest.B12Push(g, me.ID, "Spare Relic", "Artifact", "", 0, 0)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceSacrifice, me.ID); p != nil {
		if err := g.ResolveSacrificeChoice(p.ID, me.ID, mine); err != nil {
			t.Fatalf("sacrifice: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	} else {
		t.Fatalf("no upkeep sacrifice prompt: %+v", g.PendingChoices)
	}
	if g.Battlefield.Contains(mine) || !g.Battlefield.Contains(harv) {
		t.Error("the upkeep sacrifice took the wrong permanent")
	}
	a := effectstest.B12Push(g, opp.ID, "Their Land", "Basic Land — Forest", "", 0, 0)
	b := effectstest.B12Push(g, opp.ID, "Their Relic", "Artifact", "", 0, 0)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
	effectstest.DeclareAttack(t, g, opp.ID, harv)
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DealCombatDamage(g, me.ID, harv, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	asked := 0
	for i := 0; i < 4; i++ {
		p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceSacrifice, opp.ID)
		if p == nil {
			break
		}
		asked++
		if err := g.ResolveSacrificeChoice(p.ID, opp.ID, p.SacrificeOptions[0]); err != nil {
			t.Fatalf("their sacrifice: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if asked == 0 {
		t.Fatal("the damaged player was never asked to sacrifice")
	}
	gone := 0
	for _, id := range []uuid.UUID{a, b} {
		if !g.Battlefield.Contains(id) {
			gone++
		}
	}
	if gone < 1 {
		t.Errorf("only the damaged player's choice matters, but none of their two seeded permanents went (asked %d times)", asked)
	}
}

func TestOldD064HeartseekerGrantsADestroyAbilityThatUnattachesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Push(g, me.ID, "Footman", "Creature — Human Soldier", "", 1, 1)
	eq := effectstest.B12Push(g, me.ID, "Heartseeker", "Artifact — Equipment", oldD064Heartseeker, 0, 0)
	victim := effectstest.B12Push(g, opp.ID, "Victim", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(eq, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
			t.Errorf("attach: %v", err)
		}
	})
	if p, tough := effectstest.PtOf(t, g, host); p != 3 || tough != 2 {
		t.Errorf("equipped creature is %d/%d, want 3/2", p, tough)
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, host, 0, game.ActivateAbilityParams{Strict: true, Ref: "grant:heartseeker/destroy-target-creature:0:0", Targets: effectstest.CardRefs(victim)}); err != nil {
		t.Fatalf("activate the granted ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the target survived")
	}
	if c := effectstest.FindBattlefieldCardByID(g, eq); c == nil || c.AttachedTo.ID != uuid.Nil {
		t.Errorf("Heartseeker is still attached after paying its cost: %+v", c)
	}
	if p, tough := effectstest.PtOf(t, g, host); p != 1 || tough != 1 {
		t.Errorf("the unequipped creature is %d/%d, want 1/1", p, tough)
	}
}

func TestOldD064InfestedRootholdMakesAnInsectForAnOpponentsArtifactSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Infested Roothold", "Creature — Wall", oldD064Roothold, 0, 3)
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.CastCatalogSpell(t, g, "My Trinket", "Artifact", "", nil)
	_ = mine
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestConfirmFor(g, me.ID) != nil {
		t.Fatal("my own artifact spell triggered the Roothold")
	}
	id := oldB071Hand(opp, game.Card{Name: "Their Trinket", TypeLine: "Artifact", ManaCost: "{0}", Keywords: []string{"flash"}})
	if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("opponent cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldByName(g, "Insect") == uuid.Nil {
		t.Error("no Insect token")
	}
	if !effectstest.HasEffectiveKeyword(t, g, effectstest.FindBattlefieldByName(g, "Infested Roothold"), "defender") {
		t.Error("the Roothold lacks defender")
	}
}

func TestOldD064KarstodermEntersWithFiveCountersAndLosesOneForEachArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	k := effectstest.EnterFromHand(t, g, me.ID, "Karstoderm", "Creature — Beast", oldD064Karstoderm)
	if n := effectstest.CountersOn(g, k, game.CounterPlusOne); n != 5 {
		t.Fatalf("Karstoderm entered with %d counters, want 5", n)
	}
	effectstest.EnterFromHand(t, g, opp.ID, "Their Relic", "Artifact", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, k, game.CounterPlusOne); n != 4 {
		t.Errorf("Karstoderm has %d counters after an opponent's artifact, want 4", n)
	}
	effectstest.EnterFromHand(t, g, me.ID, "My Land", "Basic Land — Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, k, game.CounterPlusOne); n != 4 {
		t.Errorf("a land cost Karstoderm a counter: %d", n)
	}
}
