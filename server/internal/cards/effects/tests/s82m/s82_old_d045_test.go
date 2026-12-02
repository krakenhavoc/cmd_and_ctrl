package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d045_test.go — gap batch d045 (S82 OLD, #5610). Every card is the real
// catalog entry played through the engine.

const (
	d045Harrier    = "7f34f6b4-18ef-40d7-a599-5c29ba468b89"
	d045Runner     = "0f485ea1-af00-4f6c-8e70-103ba172aa18"
	d045Savior     = "3d5205ad-6fd0-4afc-b817-c86b6bddb325"
	d045Skirmisher = "5c9f4fde-b96f-41bf-b214-f83511df1f8e"
	d045Cadaver    = "7f46839f-175d-4292-8057-c3e0da206075"
	d045HeadGames  = "671a8509-3b6e-499c-a744-ff8b3c2b6e6a"
	d045Headhunter = "83578de7-5488-4952-af47-8fe966897210"
	d045Heedless   = "c4ec45e9-1a4d-42a0-beca-e4dcdfc88fa3"
	d045Hystrodon  = "17191fa9-e956-4f46-b541-465790125b6b"
	d045Imagecraft = "9a0c6b4d-b16a-4849-9106-047b009a99b3"
)

func TestS82OldD045EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d045Harrier: "Gustcloak Harrier", d045Runner: "Gustcloak Runner", d045Savior: "Gustcloak Savior",
		d045Skirmisher: "Gustcloak Skirmisher", d045Cadaver: "Haunted Cadaver", d045HeadGames: "Head Games",
		d045Headhunter: "Headhunter", d045Heedless: "Heedless One", d045Hystrodon: "Hystrodon",
		d045Imagecraft: "Imagecrafter",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func d045Combat(g *game.Game, id uuid.UUID) (tapped, attacking bool) {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			return g.Battlefield.Cards[i].Tapped, g.Battlefield.Cards[i].AttackingTarget != uuid.Nil
		}
	}
	return false, false
}

// d045Blocked has `blocked` (and a bystander attacker) attack into a Wall.
func d045Blocked(t *testing.T, name, typeLine, oracle string, p, tough int) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.B12Push(g, me.ID, name, typeLine, oracle, p, tough)
	wall := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4, Keywords: []string{"reach"}})
	effectstest.DeclareAttack(t, g, opp.ID, id)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, id); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	return g, id
}

func TestS82OldD045GustcloakCreaturesMayUntapAndLeaveCombatWhenBlocked(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		p, tough               int
	}{
		{"Gustcloak Harrier", "Creature — Bird Soldier", d045Harrier, 2, 2},
		{"Gustcloak Runner", "Creature — Human Soldier", d045Runner, 1, 1},
		{"Gustcloak Skirmisher", "Creature — Bird Soldier", d045Skirmisher, 2, 3},
		{"Gustcloak Savior", "Creature — Bird Soldier", d045Savior, 3, 4},
	} {
		for _, accept := range []bool{true, false} {
			g, id := d045Blocked(t, tc.name, tc.typeLine, tc.oracle, tc.p, tc.tough)
			if tapped, attacking := d045Combat(g, id); !tapped || !attacking {
				t.Fatalf("%s before the trigger: tapped=%v attacking=%v, want both", tc.name, tapped, attacking)
			}
			effectstest.AnswerLatestTriggerPrompt(t, g, g.Seats[0].ID, accept)
			effectstest.PassPriorityAroundTable(t, g)
			tapped, attacking := d045Combat(g, id)
			if accept && (tapped || attacking) {
				t.Errorf("%s accepted: tapped=%v attacking=%v, want untapped and out of combat", tc.name, tapped, attacking)
			}
			if !accept && (!tapped || !attacking) {
				t.Errorf("%s declined: tapped=%v attacking=%v, want still tapped and attacking", tc.name, tapped, attacking)
			}
		}
	}
}

func TestS82OldD045GustcloakSaviorWorksForAnotherCreatureYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Gustcloak Savior", "Creature — Bird Soldier", d045Savior, 3, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wall := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4, Keywords: []string{"reach"}})
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, bear); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if tapped, attacking := d045Combat(g, bear); tapped || attacking {
		t.Errorf("the blocked Bear: tapped=%v attacking=%v, want untapped and out of combat", tapped, attacking)
	}
}

func TestS82OldD045GustcloakSaviorIgnoresAnOpponentsBlockedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, opp.ID, "Gustcloak Savior", "Creature — Bird Soldier", d045Savior, 3, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wall := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4, Keywords: []string{"reach"}})
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, bear); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	if p := effectstest.LatestTriggerPromptFor(g, opp.ID); p != nil {
		t.Error("the Savior triggered for a creature its controller does not control")
	}
	if tapped, attacking := d045Combat(g, bear); !tapped || !attacking {
		t.Errorf("the blocked Bear: tapped=%v attacking=%v, want it left in combat", tapped, attacking)
	}
}

func d045Hand(g *game.Game, p *game.Player, n int) []uuid.UUID {
	g.WithWriteLock(func() { p.Hand.Cards = nil })
	var ids []uuid.UUID
	for i := 0; i < n; i++ {
		ids = append(ids, effectstest.B20HandCard(p, "Filler", "Sorcery"))
	}
	return ids
}

func TestS82OldD045HeadhunterMakesThePlayerDiscardACardTheyChoose(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hh := effectstest.B12Push(g, me.ID, "Headhunter", "Creature — Human Cleric", d045Headhunter, 1, 1)
	hand := d045Hand(g, opp, 3)
	effectstest.DealCombatDamageToPlayer(g, hh, opp.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SlChoose(t, g, opp.ID, hand[1])
	effectstest.PassPriorityAroundTable(t, g)
	if len(opp.Hand.Cards) != 2 || len(opp.Graveyard.Cards) != 1 || opp.Graveyard.Cards[0].InstanceID != hand[1] {
		t.Errorf("hand %d graveyard %d, want 2 and the chosen card in the graveyard", len(opp.Hand.Cards), len(opp.Graveyard.Cards))
	}
}

func TestS82OldD045HauntedCadaverSacrificesForThreeDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cad := effectstest.B12Push(g, me.ID, "Haunted Cadaver", "Creature — Zombie", d045Cadaver, 2, 2)
	hand := d045Hand(g, opp, 5)
	effectstest.DealCombatDamageToPlayer(g, cad, opp.ID, 2)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SlChoose(t, g, opp.ID, hand[0], hand[1], hand[2])
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(cad) {
		t.Error("the Cadaver was not sacrificed")
	}
	if len(opp.Hand.Cards) != 2 {
		t.Errorf("hand %d, want 2 after discarding three of five", len(opp.Hand.Cards))
	}
}

func TestS82OldD045HauntedCadaverDeclinedDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cad := effectstest.B12Push(g, me.ID, "Haunted Cadaver", "Creature — Zombie", d045Cadaver, 2, 2)
	d045Hand(g, opp, 5)
	effectstest.DealCombatDamageToPlayer(g, cad, opp.ID, 2)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(cad) || len(opp.Hand.Cards) != 5 {
		t.Errorf("on battlefield %v, hand %d: declining must keep both", g.Battlefield.Contains(cad), len(opp.Hand.Cards))
	}
}

func TestS82OldD045HystrodonMayDrawOnCombatDamage(t *testing.T) {
	for _, accept := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		h := effectstest.B12Push(g, me.ID, "Hystrodon", "Creature — Beast", d045Hystrodon, 3, 4)
		effectstest.B10LibraryTop(me, "Top", "Sorcery", "", 0, 0)
		before := len(me.Hand.Cards)
		effectstest.DealCombatDamageToPlayer(g, h, opp.ID, 3)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, accept)
		effectstest.PassPriorityAroundTable(t, g)
		want := before
		if accept {
			want++
		}
		if len(me.Hand.Cards) != want {
			t.Errorf("accept=%v: hand %d, want %d", accept, len(me.Hand.Cards), want)
		}
	}
}

func TestS82OldD045MorphCostsAreRegistered(t *testing.T) {
	for _, tc := range []struct{ oracle, cost string }{
		{d045Headhunter, "{B}"}, {d045Cadaver, "{1}{B}"}, {d045Hystrodon, "{1}{G}{G}"},
	} {
		spec, _ := effects.Lookup(tc.oracle)
		found := false
		for _, ac := range spec.AlternativeCosts {
			if ac.Key == "morph" && ac.FaceDown != nil && ac.FaceDown.FaceUpCost == tc.cost && ac.ManaCost == "{3}" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s has no Morph %s", spec.Name, tc.cost)
		}
	}
}

func TestS82OldD045HeedlessOneCountsEveryElfOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	h := effectstest.B12Push(g, me.ID, "Heedless One", "Creature — Elf Avatar", d045Heedless, 0, 0)
	if p := effectstest.EffectivePower(t, g, h); p != 1 {
		t.Errorf("alone: %d, want 1 (itself)", p)
	}
	effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf Warrior", 1, 1)
	effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf Druid", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if p, to := effectstest.EffectivePower(t, g, h), effectstest.EffectiveToughness(t, g, h); p != 3 || to != 3 {
		t.Errorf("with two more Elves: %d/%d, want 3/3", p, to)
	}
	if !effectstest.HasEffectiveKeyword(t, g, h, "trample") {
		t.Error("Heedless One lost trample")
	}
}

func TestS82OldD045ImagecrafterChoosesATypeOtherThanWall(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ic := effectstest.B12Push(g, me.ID, "Imagecrafter", "Creature — Human Wizard", d045Imagecraft, 1, 1)
	effectstest.UntapForTest(g, ic)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B16Activate(t, g, me.ID, ic, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PbCard(bear)}})
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceCreatureType); c == nil || len(c.ExcludedTypes) == 0 || c.ExcludedTypes[0] != "Wall" {
		t.Fatalf("no creature-type prompt excluding Wall: %+v", c)
	}
	effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, bear)
	if !c.HasSubtypeWord("Goblin") || c.HasSubtypeWord("Bear") {
		t.Errorf("type line after: %q, want Goblin and not Bear", c.TypeLine)
	}
}

func TestS82OldD045HeadGamesPutsTheHandOnTopThenFindsThatManyIntoTheirHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	hand := d045Hand(g, opp, 3)
	var deep []uuid.UUID
	for i := 0; i < 4; i++ {
		deep = append(deep, effectstest.B10LibraryTop(opp, "Deep", "Sorcery", "", 0, 0))
	}
	effectstest.ApaMana(me, "B", "B", "C", "C", "C")
	effectstest.P1g2Cast(t, g, "Head Games", "Sorcery", d045HeadGames, "{3}{B}{B}", game.CastSpellParams{Strict: true, Targets: []game.TargetRef{effectstest.PbPlayer(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	order := effectstest.PutInLibraryChoiceFor(g, opp.ID)
	if order == nil {
		t.Fatal("the opponent was not asked to order the cards going on top")
	}
	if err := g.ResolvePutInLibrary(order.ID, opp.ID, nil, hand); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(opp.Hand.Cards) != 0 {
		t.Fatalf("hand %d, want 0 once it is on top of the library", len(opp.Hand.Cards))
	}
	open := effectstest.ChkB1OpenSearch(g)
	if open == nil {
		t.Fatal("no search prompt for Head Games")
	}
	if open.Chooser != me.ID {
		t.Errorf("the search belongs to %s, want the caster", open.Chooser)
	}
	if err := g.ResolveSearchLibrary(open.ID, me.ID, []uuid.UUID{hand[0], deep[0], deep[1]}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	found := map[uuid.UUID]bool{hand[0]: true, deep[0]: true, deep[1]: true}
	n := 0
	for _, c := range opp.Hand.Cards {
		if found[c.InstanceID] {
			n++
		}
	}
	if len(opp.Hand.Cards) != 3 || n != 3 {
		t.Errorf("opponent hand %d (%d of the found cards), want exactly the three found cards", len(opp.Hand.Cards), n)
	}
	for _, c := range me.Hand.Cards {
		if found[c.InstanceID] {
			t.Errorf("the caster took %s into their own hand", c.Name)
		}
	}
}
