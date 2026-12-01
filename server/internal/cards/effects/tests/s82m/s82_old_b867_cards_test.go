package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b867_cards_test.go — Legends, batch 867 (#5639).

const (
	oldB867SerpentGenerator = "0e3a11f4-c880-4932-bc7e-7aea8a9472bc"
	oldB867Amulet           = "0edf0988-9ed8-4fe6-aa47-4921870f05a8"
	oldB867Sword            = "201f2434-96b3-408c-a5ce-74d0675920ed"
	oldB867JovialEvil       = "274c5367-f02e-44a0-be8a-5ed03c831bda"
	oldB867Manticore        = "35d4e500-28c8-44c9-990f-3aa25ed5dd14"
	oldB867ElderSpawn       = "363b2213-4c70-4cb0-b895-81393c1082a7"
	oldB867PsionicEntity    = "37aae6d1-1de0-47d1-85dd-d4a6d9635c05"
	oldB867PitScorpion      = "4804fc42-588c-487a-8ff7-bcc16749fc1f"
	oldB867WinterBlast      = "594827de-e85f-4aac-b0e6-d92878f0f26c"
	oldB867Silhouette       = "5a074b0a-3a4d-4c6f-b161-5d1281f6136d"
)

func TestOldB867EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		oldB867SerpentGenerator, oldB867Amulet, oldB867Sword, oldB867JovialEvil, oldB867Manticore,
		oldB867ElderSpawn, oldB867PsionicEntity, oldB867PitScorpion, oldB867WinterBlast, oldB867Silhouette,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func TestOldB867PitScorpionGivesAPoisonCounterForAnyDamageToAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	scorpion := effectstest.B12Push(g, me.ID, "Pit Scorpion", "Creature — Scorpion", oldB867PitScorpion, 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(scorpion, bear, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PoisonOn(opp); n != 0 {
		t.Fatalf("damage to a creature gave %d poison counters", n)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(scorpion, opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PoisonOn(opp); n != 1 {
		t.Fatalf("noncombat damage gave %d poison counters, want 1", n)
	}
}

func TestOldB867SerpentGeneratorMakesAPoisoningSnake(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	gen := effectstest.B12Push(g, me.ID, "Serpent Generator", "Artifact", oldB867SerpentGenerator, 0, 0)
	effectstest.ApaMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, gen, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with only three mana")
	}
	effectstest.ApaMana(me, "C")
	effectstest.ApaActivate(t, g, me, gen, 0, game.ActivateAbilityParams{})
	var snake uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && effects.IsToken(c) && c.Name == "Snake" {
			snake = c.InstanceID
			if p, tough := effectstest.PtOf(t, g, c.InstanceID); p != 1 || tough != 1 {
				t.Errorf("the Snake is %d/%d, want 1/1", p, tough)
			}
			if !c.IsArtifact() || !c.IsCreature() || len(c.Colors) != 0 {
				t.Errorf("the Snake is %q with colours %v, want a colorless artifact creature", c.TypeLine, c.Colors)
			}
		}
	}
	if snake == uuid.Nil {
		t.Fatal("no Snake token")
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(snake, opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PoisonOn(opp); n != 1 {
		t.Errorf("the Snake's damage gave %d poison counters, want 1", n)
	}
	if !gen2Tapped(g, gen) {
		t.Error("the Generator did not tap")
	}
}

func gen2Tapped(g *game.Game, id uuid.UUID) bool {
	c := effectstest.FindBattlefieldCardForTest(g, id)
	return c != nil && c.Tapped
}

func TestOldB867CrimsonManticoreShootsAnAttackingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	man := effectstest.B12Push(g, me.ID, "Crimson Manticore", "Creature — Manticore", oldB867Manticore, 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, man, "flying") {
		t.Error("Crimson Manticore has no flying")
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 4, 4)
	effectstest.ApaMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, man, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("a creature that is not attacking or blocking was targeted")
	}
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.ApaMana(me, "R")
	effectstest.ApaActivate(t, g, me, man, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	if got := effectstest.Pr6Marked(g, bear); got != 1 {
		t.Errorf("the attacker has %d damage, want 1", got)
	}
}

func TestOldB867PsionicEntityHurtsItselfToo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	ent := effectstest.B12Push(g, me.ID, "Psionic Entity", "Creature — Illusion", oldB867PsionicEntity, 2, 2)
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, ent, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if opp.Life != life-2 {
		t.Errorf("the target lost %d life, want 2", life-opp.Life)
	}
	if g.Battlefield.Contains(ent) || !me.Graveyard.Contains(ent) {
		t.Error("the 2/2 Entity survived its own 3 damage")
	}
}

func TestOldB867JovialEvilCountsTwiceTheWhiteCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, tc := range []struct {
		name  string
		color []string
	}{{"White One", []string{"W"}}, {"White Two", []string{"W"}}, {"Green One", []string{"G"}}} {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: tc.name, TypeLine: "Creature — Soldier", Colors: tc.color,
			Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID,
		})
	}
	// A white creature of my own does not count: it is the target's.
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "My White", TypeLine: "Creature — Soldier", Colors: []string{"W"},
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Jovial Evil", "Sorcery", oldB867JovialEvil, effectstest.CardTarget(uuid.New())); err == nil {
		t.Fatal("a card was a legal target")
	}
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Jovial Evil", "Sorcery", oldB867JovialEvil, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 4 {
		t.Errorf("the opponent lost %d life, want 4 (two white creatures)", got)
	}
}

func TestOldB867WinterBlastTapsXAndHurtsTheFliers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	flier := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird", Keywords: []string{"flying"},
		Power: 1, Toughness: 4, Owner: opp.ID, Controller: opp.ID,
	})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 4)
	untouched := effectstest.B12Creature(g, opp.ID, "Other", "Creature — Bear", 2, 4)
	id := effectstest.HandCardFull(me, "Winter Blast", "Sorcery", "{X}{G}", oldB867WinterBlast, []string{"G"})
	effectstest.ApaMana(me, "G", "G", "G")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, Targets: effectstest.CardTargets(flier)}); err == nil {
		t.Fatal("X=2 with one target was accepted")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, Targets: effectstest.CardTargets(flier, bear)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range []uuid.UUID{flier, bear} {
		if got := effectstest.FindBattlefieldCardForTest(g, c); got == nil || !got.Tapped {
			t.Errorf("%v was not tapped", c)
		}
	}
	if got := effectstest.FindBattlefieldCardForTest(g, untouched); got.Tapped {
		t.Error("an untargeted creature was tapped")
	}
	if got := effectstest.Pr6Marked(g, flier); got != 2 {
		t.Errorf("the flier has %d damage, want 2", got)
	}
	if got := effectstest.Pr6Marked(g, bear); got != 0 {
		t.Errorf("the ground creature has %d damage, want 0", got)
	}
}

func TestOldB867ForethoughtAmuletCutsBigSpellDamageToTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Push(g, me.ID, "Forethought Amulet", "Artifact", oldB867Amulet, 0, 0)
	before := me.Life
	effectstest.Batch01OpponentCasts(t, g, opp, "Lightning Bolt", effectstest.LightningBoltOracle, "", []game.TargetRef{effectstest.PlayerTarget(me.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if got := before - me.Life; got != 2 {
		t.Errorf("a Bolt dealt %d, want 2", got)
	}
	// A creature's damage is not an instant or sorcery source's.
	bear := effectstest.B12Creature(g, opp.ID, "Their Giant", "Creature — Giant", 5, 5)
	before = me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(bear, me.ID, 4) })
	if got := before - me.Life; got != 4 {
		t.Errorf("a creature dealt %d, want 4", got)
	}
	// The Amulet's controller only: damage to the opponent is unchanged.
	if spec, _ := effects.Lookup(oldB867Amulet); len(spec.Replacements) != 1 || len(spec.Triggered) != 1 {
		t.Errorf("the Amulet has %d replacements and %d triggers, want 1 and 1", len(spec.Replacements), len(spec.Triggered))
	}
}

func TestOldB867ForethoughtAmuletUpkeepPaysThreeOrSacrifices(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[1]
		amulet := effectstest.B12Push(g, me.ID, "Forethought Amulet", "Artifact", oldB867Amulet, 0, 0)
		effectstest.AdvanceTo(t, g, game.StepUpkeep)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.PayUnlessFor(g, me.ID) == nil {
			t.Fatal("no upkeep prompt")
		}
		if pay {
			effectstest.ApaMana(me, "C", "C", "C")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(amulet) != pay {
			t.Errorf("pay=%v: the Amulet on the battlefield = %v", pay, g.Battlefield.Contains(amulet))
		}
	}
}

func TestOldB867SilhouettePreventsOnlyDamageFromTargetingSpellsAndAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 9)
	other := effectstest.B12Creature(g, me.ID, "Other Wall", "Creature — Wall", 0, 9)
	effectstest.CastCatalogSpell(t, g, "Silhouette", "Instant", oldB867Silhouette, effectstest.CardTarget(big))
	effectstest.PassPriorityAroundTable(t, g)
	// A Bolt aimed at the creature is prevented.
	effectstest.Batch01OpponentCasts(t, g, opp, "Lightning Bolt", effectstest.LightningBoltOracle, "", effectstest.CardTarget(big))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.Pr6Marked(g, big); got != 0 {
		t.Errorf("the Bolt put %d damage on the creature, want 0", got)
	}
	// A Bolt at another creature is not.
	effectstest.Batch01OpponentCasts(t, g, opp, "Lightning Bolt", effectstest.LightningBoltOracle, "", effectstest.CardTarget(other))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.Pr6Marked(g, other); got != 3 {
		t.Errorf("the other creature has %d damage, want 3", got)
	}
	// Damage that no spell or ability targeting it causes goes through.
	effectstest.B27Damage(g, effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Bear", 1, 1), big, 2)
	if got := effectstest.Pr6Marked(g, big); got != 2 {
		t.Errorf("untargeted damage left %d on the creature, want 2", got)
	}
}

func TestOldB867ElderSpawnCantBeBlockedByRedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	spawn := effectstest.B12Push(g, me.ID, "Elder Spawn", "Creature — Spawn", oldB867ElderSpawn, 6, 6)
	red := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Red Guard", TypeLine: "Creature — Goblin", Colors: []string{"R"},
		Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID,
	})
	green := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Green Guard", TypeLine: "Creature — Elf", Colors: []string{"G"},
		Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.DeclareAttack(t, g, opp.ID, spawn)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(red, spawn); err == nil {
		t.Error("a red creature blocked the Spawn")
	}
	if err := g.DeclareBlocker(green, spawn); err != nil {
		t.Errorf("a green creature could not block the Spawn: %v", err)
	}
}

func TestOldB867ElderSpawnUpkeepSacrificesAnIslandOrItself(t *testing.T) {
	setup := func(t *testing.T, withIsland bool) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[1]
		spawn := effectstest.B12Push(g, me.ID, "Elder Spawn", "Creature — Spawn", oldB867ElderSpawn, 6, 6)
		var island uuid.UUID
		if withIsland {
			island = effectstest.MgbLand(g, me.ID, "Island", "Basic Land — Island")
			// A Forest is not an Island.
			effectstest.MgbLand(g, me.ID, "Forest", "Basic Land — Forest")
		}
		effectstest.AdvanceTo(t, g, game.StepUpkeep)
		effectstest.PassPriorityAroundTable(t, g)
		return g, me, spawn, island
	}
	t.Run("no Island", func(t *testing.T) {
		g, me, spawn, _ := setup(t, false)
		life := me.Life
		if prompt := effectstest.PayUnlessFor(g, me.ID); prompt != nil {
			effectstest.AnswerPayUnless(t, g, me.ID, false)
		}
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
		if g.Battlefield.Contains(spawn) || !me.Graveyard.Contains(spawn) {
			t.Error("the Spawn stayed with no Island to sacrifice")
		}
		if me.Life != life-6 {
			t.Errorf("life is %d, want %d", me.Life, life-6)
		}
	})
	t.Run("sacrifice an Island", func(t *testing.T) {
		g, me, spawn, island := setup(t, true)
		life := me.Life
		prompt := effectstest.PayUnlessFor(g, me.ID)
		if prompt == nil {
			t.Fatal("no upkeep prompt")
		}
		if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{island}); err != nil {
			t.Fatalf("sacrifice: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(spawn) || g.Battlefield.Contains(island) || me.Life != life {
			t.Errorf("spawn=%v island=%v life=%d, want the Spawn kept, the Island gone, life %d",
				g.Battlefield.Contains(spawn), g.Battlefield.Contains(island), me.Life, life)
		}
	})
	t.Run("decline with an Island", func(t *testing.T) {
		g, me, spawn, island := setup(t, true)
		life := me.Life
		effectstest.AnswerPayUnless(t, g, me.ID, false)
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
		if g.Battlefield.Contains(spawn) || !me.Graveyard.Contains(spawn) || !g.Battlefield.Contains(island) || me.Life != life-6 {
			t.Errorf("spawn=%v island=%v life=%d, want the Spawn gone, the Island kept, life %d",
				g.Battlefield.Contains(spawn), g.Battlefield.Contains(island), me.Life, life-6)
		}
	})
}

func TestOldB867SwordOfTheAgesSacrificesCreaturesForTheirPowerAndExilesThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	sword := effectstest.B12Push(g, me.ID, "Sword of the Ages", "Artifact", oldB867Sword, 0, 0)
	a := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Giant", "Creature — Giant", 3, 3)
	keep := effectstest.B12Creature(g, me.ID, "Kept", "Creature — Bear", 5, 5)
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, sword, 0, game.ActivateAbilityParams{
		Strict: true, SacrificeIDs: []uuid.UUID{a, b}, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 5 {
		t.Errorf("the opponent lost %d, want 5 (2 + 3)", got)
	}
	for _, id := range []uuid.UUID{sword, a, b} {
		if g.Battlefield.Contains(id) || me.Graveyard.Contains(id) || !g.Exile.Contains(id) {
			t.Errorf("%v: battlefield=%v graveyard=%v exile=%v, want exiled", id, g.Battlefield.Contains(id), me.Graveyard.Contains(id), g.Exile.Contains(id))
		}
	}
	if !g.Battlefield.Contains(keep) {
		t.Error("an unsacrificed creature was lost")
	}
}

func TestOldB867SwordOfTheAgesWithNoCreaturesDealsNothingAndIsExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	sword := effectstest.B12Push(g, me.ID, "Sword of the Ages", "Artifact", oldB867Sword, 0, 0)
	life := opp.Life
	effectstest.ApaActivate(t, g, me, sword, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	if opp.Life != life {
		t.Errorf("the opponent lost %d with no creature sacrificed", life-opp.Life)
	}
	if !g.Exile.Contains(sword) {
		t.Error("the Sword was not exiled")
	}
}

func TestOldB867SwordOfTheAgesEntersTapped(t *testing.T) {
	spec, ok := effects.Lookup(oldB867Sword)
	if !ok || len(spec.Replacements) != 1 {
		t.Fatalf("the Sword has %d replacements, want its enters-tapped one", len(spec.Replacements))
	}
}
