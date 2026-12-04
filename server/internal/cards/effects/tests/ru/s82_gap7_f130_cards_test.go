package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f130_cards_test.go — S82 GAP7 batch f130 (#6479): perpetual
// changes (seam S7-04) of Alchemy: Streets of New Capenna and Secrets of
// Strixhaven.

const (
	f130AttendantOracle = "1d014d1c-4a46-4cc9-a944-06c47bbbcd08"
	f130FinaleOracle    = "08509a74-a356-4fe0-95c7-2b0d8884bc0d"
	f130SaviorOracle    = "7a10f50a-69dc-48a6-96c0-da4172eb8b81"
	f130BodyguardOracle = "c3ea054e-018a-4870-bb87-d8dd08834bfd"
	f130PrankOracle     = "a7b28e04-7a82-43cc-b14e-6f1bc1cf0adb"
	f130FloralOracle    = "bedcb58e-7958-4364-8783-790ab52f92ea"
	f130HistoryOracle   = "57fb51a2-9702-4d49-9fd7-ac59319607dd"
	f130BotanistOracle  = "c32fb920-81e9-4020-8a05-cf028df2a7af"
)

func TestF130EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f130AttendantOracle: "Rope Line Attendant", f130FinaleOracle: "Shattering Finale",
		f130SaviorOracle: "Skyline Savior", f130BodyguardOracle: "Spara's Bodyguard",
		f130PrankOracle: "Traumatic Prank", f130FloralOracle: "Advanced Floral Invocations",
		f130HistoryOracle: "Consumed by History", f130BotanistOracle: "Distracted Botanist",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f130Card(me *game.Player, name, typeLine, cost string, p, tough int) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(c)
	return c.InstanceID
}

func f130Find(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// --- Rope Line Attendant -------------------------------------------------------

func TestF130AttendantGivesHandCreaturesACitizenOnEntering(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := f130Card(me, "Hand Bear", "Creature — Bear", "{0}", 2, 2)
	spell := f130Card(me, "Hand Spell", "Instant", "{0}", 0, 0)
	effectstest.CastAndResolveCreature(t, g, "Rope Line Attendant", "Creature — Cat Citizen", f130AttendantOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f130Find(g, bear).Perpetual); n != 1 {
		t.Fatalf("the creature card has %d perpetual changes, want 1", n)
	}
	if n := len(f130Find(g, spell).Perpetual); n != 0 {
		t.Errorf("an instant gained %d", n)
	}
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountBattlefieldNamed(g, me.ID, "Citizen"); got != 1 {
		t.Errorf("%d Citizen tokens, want 1", got)
	}
}

// --- Shattering Finale ---------------------------------------------------------

func TestF130FinaleShrinksAnOpposingCreaturePerpetually(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	foe := effectstest.PushVanillaCreature(g, opp.ID, "Foe", 2, 5)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 5)
	effectstest.B06AddMana(me, "B", "B", "B")
	if err := effectstest.CastCatalogSpellErr(t, g, "Shattering Finale", "Sorcery", f130FinaleOracle, []game.TargetRef{{Kind: game.TargetCard, ID: mine}}); err == nil {
		t.Fatal("my own creature was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Shattering Finale", "Sorcery", f130FinaleOracle, []game.TargetRef{{Kind: game.TargetCard, ID: foe}})
	effectstest.PassPriorityAroundTable(t, g)
	if ch := f130Find(g, foe).Effective(); ch.Power != 2 || ch.Toughness != 2 {
		t.Errorf("the creature is %d/%d, want 2/2 (-0/-3)", ch.Power, ch.Toughness)
	}
	f115Bounce(t, g, opp, foe)
	if ch := f130Find(g, foe).Effective(); ch.Toughness != 2 {
		t.Errorf("in hand the creature has toughness %d, want 2", ch.Toughness)
	}
}

// --- Distracted Botanist -------------------------------------------------------

func TestF130BotanistGivesPermanentCardsInTheGraveyardAnEntersDraw(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	for i := 0; i < 3; i++ {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	rock := effectstest.PushGraveyardCardForTest(me, "Grave Rock")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == rock {
				me.Graveyard.Cards[i].TypeLine = "Artifact"
			}
		}
	})
	spell := effectstest.PushGraveyardCardForTest(me, "Grave Spell")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == spell {
				me.Graveyard.Cards[i].TypeLine = "Sorcery"
			}
		}
	})
	botanist := effectstest.PushCatalogPermanent(g, me.ID, "Distracted Botanist", "Creature — Frog Druid", f130BotanistOracle, false)
	effectstest.WoeB1Destroy(t, g, botanist)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f130Find(g, rock).Perpetual); n != 1 {
		t.Fatalf("the artifact card has %d perpetual changes, want 1", n)
	}
	if n := len(f130Find(g, spell).Perpetual); n != 0 {
		t.Errorf("a sorcery card gained %d", n)
	}
	if n := len(f130Find(g, botanist).Perpetual); n != 1 {
		t.Errorf("the dead Botanist (a permanent card) has %d perpetual changes, want 1", n)
	}
	// Returned to the battlefield, the artifact draws and gains life.
	life, lib := me.Life, me.Library.Size()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, rock); err != nil {
		t.Fatalf("return: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 || me.Library.Size() != lib-1 {
		t.Errorf("life %d library %d, want %d and %d", me.Life, me.Library.Size(), life+1, lib-1)
	}
}

// --- Traumatic Prank -----------------------------------------------------------

func TestF130PrankStealsUntapsAndMakesTheCreatureAHazardToItsOwner(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	foe := effectstest.PushVanillaCreature(g, opp.ID, "Foe", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == foe {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.B06AddMana(me, "R", "R", "R")
	effectstest.CastCatalogSpell(t, g, "Traumatic Prank", "Sorcery", f130PrankOracle, []game.TargetRef{{Kind: game.TargetCard, ID: foe}})
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, foe)
	if c.Controller != me.ID {
		t.Errorf("the creature is controlled by %v, want me", c.Controller)
	}
	if c.Tapped {
		t.Error("the creature is still tapped")
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, foe, "haste") {
		t.Error("the creature did not gain haste")
	}
	if n := len(f130Find(g, foe).Perpetual); n != 2 {
		t.Errorf("%d perpetual changes, want 2 (can't block, upkeep damage)", n)
	}
	// After the turn it goes home and pings its owner at their upkeep.
	effectstest.AdvanceToUpkeepOf(t, g, indexOfSeat(g, opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 39 {
		t.Errorf("the owner's life is %d after the upkeep, want 39 (40 − 1)", opp.Life)
	}
}

// --- Skyline Savior ------------------------------------------------------------

func TestF130SaviorMakesABouncedNonAngelCreatureAnAngel(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.CastAndResolveCreature(t, g, "Skyline Savior", "Creature — Angel", f130SaviorOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(bear) {
		t.Fatal("the Bear did not return to hand")
	}
	c := f130Find(g, bear)
	ch := c.Effective()
	if ch.Power != 3 || ch.Toughness != 3 {
		t.Errorf("the Bear is %d/%d, want 3/3", ch.Power, ch.Toughness)
	}
	angel := false
	for _, st := range ch.Subtypes {
		angel = angel || st == "Angel"
	}
	if !angel || !effectstest.HasAbility(ch.Abilities, "flying") {
		t.Errorf("the Bear is Angel=%v with abilities %v, want an Angel with flying", angel, ch.Abilities)
	}
}

func TestF130SaviorLeavesAnAngelAndANoncreatureAlone(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	rock := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact", Owner: me.ID})
	effectstest.CastAndResolveCreature(t, g, "Skyline Savior", "Creature — Angel", f130SaviorOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(rock) || len(f130Find(g, rock).Perpetual) != 0 {
		t.Error("the artifact must return unchanged")
	}
}

// --- Spara's Bodyguard ---------------------------------------------------------

func TestF130BodyguardGivesACreatureCardAShieldOnEnteringOrTakesOneItself(t *testing.T) {
	// With a creature card in hand, picking it: it enters with a shield counter.
	g, me, _ := effectstest.EoTable(t)
	bear := f130Card(me, "Hand Bear", "Creature — Bear", "{0}", 2, 2)
	guard := effectstest.EnterFromHand(t, g, me.ID, "Spara's Bodyguard", "Creature — Rhino Warrior", f130BodyguardOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Counters[game.CounterShield] != 1 {
		t.Errorf("the creature entered with %d shield counters, want 1", c.Counters[game.CounterShield])
	}
	// The Bodyguard itself has none: the pick was made.
	c, ok := effectstest.BattlefieldCard(g, guard)
	if !ok {
		t.Fatal("the Bodyguard is not on the battlefield")
	}
	if c.Counters[game.CounterShield] != 0 {
		t.Errorf("the Bodyguard has %d shield counters, want 0 (a card was chosen)", c.Counters[game.CounterShield])
	}
}

func TestF130BodyguardWithNoCreatureCardInHandShieldsItself(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	id := effectstest.EnterFromHand(t, g, me.ID, "Spara's Bodyguard", "Creature — Rhino Warrior", f130BodyguardOracle)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("the Bodyguard is not on the battlefield")
	}
	if c.Counters[game.CounterShield] != 1 {
		t.Errorf("the Bodyguard has %d shield counters, want 1", c.Counters[game.CounterShield])
	}
}

func TestF130BodyguardGrowsForShieldCountersOnOtherCreaturesAtEachCombat(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	guard := effectstest.PushCatalogPermanent(g, me.ID, "Spara's Bodyguard", "Creature — Rhino Warrior", f130BodyguardOracle, false)
	shielded := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Shielded", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Counters: map[string]int{game.CounterShield: 2}})
	effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Shielded", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Counters: map[string]int{game.CounterShield: 5}})
	if c, _ := effectstest.BattlefieldCard(g, shielded); c.Counters[game.CounterShield] != 2 {
		t.Fatalf("setup: the shielded creature has %v counters", c.Counters)
	}
	before := effectstest.EffectivePower(t, g, guard)
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	// +1/+1 for each of the two shield counters on my other creature; the
	// opponent's five count for nothing.
	if got := effectstest.EffectivePower(t, g, guard); got != before+2 {
		t.Errorf("the Bodyguard has power %d, want %d (+2)", got, before+2)
	}
}

// --- Advanced Floral Invocations -------------------------------------------------

func TestF130FloralMillsOnLandfallAndLevelsUp(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	for i := 0; i < 6; i++ {
		me.Library.PushTop(game.NewCard("Filler", me.ID))
	}
	cls := effectstest.PushCatalogPermanent(g, me.ID, "Advanced Floral Invocations", "Enchantment — Class", f130FloralOracle, false)
	gy := effectstest.PushGraveyardCardForTest(me, "Grave Bear")
	lib := me.Library.Size()
	effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	if got := lib - me.Library.Size(); got != 2 {
		t.Errorf("the library fell by %d, want 2 (landfall mills two)", got)
	}
	if ch := f130Find(g, gy).Effective(); ch.Power != 1 {
		t.Errorf("at level 1 the graveyard creature has power %d, want 1 (no pump yet)", ch.Power)
	}
	effectstest.B06AddMana(me, "B", "G")
	if err := g.ActivateCatalogAbility(me.ID, cls, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("level 2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if classLevel(g, cls) != 2 {
		t.Fatalf("the Class is at level %d, want 2", classLevel(g, cls))
	}
}

// --- Consumed by History -------------------------------------------------------

func TestF130HistoryDamagesEveryCreatureAndDeadNontokensGainUnearth(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 3)
	tough := effectstest.PushVanillaCreature(g, opp.ID, "Tough", 2, 9)
	tok := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	effectstest.B06AddMana(me, "R", "R")
	effectstest.CastCatalogSpell(t, g, "Consumed by History", "Sorcery", f130HistoryOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mine, theirs} {
		if !me.Graveyard.Contains(id) && !effectstest.PlayerByIDForTest(g, opp.ID).Graveyard.Contains(id) {
			t.Errorf("a creature that took 3 damage did not die")
		}
	}
	if n := len(f130Find(g, mine).Perpetual); n != 1 {
		t.Errorf("my dead creature card has %d perpetual changes, want 1 (unearth)", n)
	}
	if n := len(f130Find(g, theirs).Perpetual); n != 1 {
		t.Errorf("the opponent's dead creature card has %d perpetual changes, want 1", n)
	}
	if c, _ := effectstest.BattlefieldCard(g, tough); c.DamageMarked != 3 {
		t.Errorf("the 2/9 has %d damage, want 3", c.DamageMarked)
	}
	_ = tok
	// The unearth works: {5} returns it with haste.
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, mine, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("unearth {5}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountBattlefieldNamed(g, me.ID, "Mine"); got != 1 {
		t.Errorf("%d \"Mine\" on the battlefield after the unearth, want 1", got)
	}
}

func classLevel(g *game.Game, id uuid.UUID) int {
	var n int
	g.WithWriteLock(func() { n = g.ClassLevelFor(id) })
	return n
}
