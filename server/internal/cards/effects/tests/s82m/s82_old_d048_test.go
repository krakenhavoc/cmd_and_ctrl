package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d048_test.go — gap batch d048 (S82 OLD, #5610). Every card is the real
// catalog entry played through the engine.

const (
	d048Dragon  = "f9701c1f-66c7-4ac7-8106-074d6f557ad6"
	d048Cleric  = "d71bc551-3fd9-43a9-9477-2acc8683a784"
	d048Reckles = "6c8a8a7a-ee4f-4005-b6a2-fc418e396748"
	d048Charm   = "3d4ec57a-8541-42ed-9790-7933f96c8adf"
	d048Goblin  = "7bca544e-08d8-4e83-aa30-c7201a649a66"
	d048Nameles = "bd8d0498-53f9-484c-a59a-78daca468859"
	d048Mythic  = "e03322a0-e477-4223-969e-27f6772e3d6d"
	d048Prayers = "6eb427e9-e679-4891-a29e-ea54b1935892"
	d048Peer    = "bd6b02f9-277e-4f6a-b0a4-d893a939cf73"
	d048Trance  = "5870175d-83df-43af-b199-fcd1e60b824e"
)

func TestS82OldD048EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d048Dragon: "Quicksilver Dragon", d048Cleric: "Nova Cleric", d048Reckles: "Reckless One",
		d048Charm: "Piety Charm", d048Goblin: "Nosy Goblin", d048Nameles: "Nameless One",
		d048Mythic: "Mythic Proportions", d048Prayers: "Profane Prayers", d048Peer: "Peer Pressure",
		d048Trance: "Psychic Trance",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func TestS82OldD048QuicksilverDragonRedirectsASpellThatTargetsOnlyIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dragon := effectstest.B12Push(g, opp.ID, "Quicksilver Dragon", "Creature — Dragon", d048Dragon, 5, 5)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(dragon))
	if err := effectstest.RavB2Activate(t, g, opp.ID, dragon, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bolt)}, "U"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestRetarget(g, opp.ID)
	if p == nil {
		t.Fatal("the Dragon's controller was not asked for a new target")
	}
	if len(p.PickTargetPlayers) != 0 || len(p.PickTargetCards) != 1 || p.PickTargetCards[0] != bear {
		t.Fatalf("offered players %v cards %v, want only the Bear", p.PickTargetPlayers, p.PickTargetCards)
	}
	effectstest.AnswerRetargetWith(t, g, opp.ID, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the Bolt did not hit the Bear")
	}
	if got := effectstest.DamageMarkedOn(g, dragon); got != 0 {
		t.Errorf("the Dragon took %d damage, want 0", got)
	}
}

func TestS82OldD048QuicksilverDragonLeavesASpellWithAnotherTargetAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dragon := effectstest.B12Push(g, opp.ID, "Quicksilver Dragon", "Creature — Dragon", d048Dragon, 5, 5)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	face := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	// The ability may target any spell, but the condition fails: nothing is retargeted.
	if err := effectstest.RavB2Activate(t, g, opp.ID, dragon, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(face)}, "U"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestRetarget(g, opp.ID) != nil {
		t.Error("asked for a new target for a spell that does not target the Dragon")
	}
	if got := effectstest.LifeOf(g, opp.ID); got != 37 {
		t.Errorf("opponent life %d, want 37 (the Bolt kept its target)", got)
	}
}

func TestS82OldD048QuicksilverDragonMorph(t *testing.T) {
	spec, _ := effects.Lookup(d048Dragon)
	found := false
	for _, ac := range spec.AlternativeCosts {
		if ac.Key == "morph" && ac.FaceDown != nil && ac.FaceDown.FaceUpCost == "{4}{U}" && ac.ManaCost == "{3}" {
			found = true
		}
	}
	if !found {
		t.Error("Quicksilver Dragon has no Morph {4}{U}")
	}
}

func TestS82OldD048NovaClericSacrificesToDestroyEveryEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cleric := effectstest.B12Push(g, me.ID, "Nova Cleric", "Creature — Human Cleric", d048Cleric, 1, 2)
	mine := effectstest.B12Permanent(g, me.ID, "My Enchantment", "Enchantment")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Enchantment", "Enchantment")
	artifact := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	effectstest.ApaMana(me, "C", "C", "W")
	effectstest.B16Activate(t, g, me.ID, cleric, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(cleric) {
		t.Error("the Cleric was not sacrificed")
	}
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("an enchantment survived")
	}
	if !g.Battlefield.Contains(artifact) {
		t.Error("the artifact was destroyed")
	}
}

func TestS82OldD048NosyGoblinDestroysAFaceDownCreatureOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	goblin := effectstest.B12Push(g, me.ID, "Nosy Goblin", "Creature — Goblin", d048Goblin, 2, 1)
	faceUp := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	down := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Face-down", TypeLine: "Creature",
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID, FaceDown: true, FaceDownKind: game.FaceDownMorphed})
	if err := g.ActivateCatalogAbility(me.ID, goblin, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(faceUp)}); err == nil {
		t.Fatal("a face-up creature was accepted")
	}
	effectstest.B16Activate(t, g, me.ID, goblin, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(down)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(down) {
		t.Error("the face-down creature survived")
	}
	if g.Battlefield.Contains(goblin) {
		t.Error("the Goblin was not sacrificed")
	}
	if !g.Battlefield.Contains(faceUp) {
		t.Error("the face-up creature died")
	}
}

func TestS82OldD048RecklessOneCountsGoblinsAndNamelessOneCountsWizards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	reckless := effectstest.B12Push(g, me.ID, "Reckless One", "Creature — Goblin Avatar", d048Reckles, 0, 0)
	nameless := effectstest.B12Push(g, me.ID, "Nameless One", "Creature — Wizard Avatar", d048Nameles, 0, 0)
	if p := effectstest.EffectivePower(t, g, reckless); p != 1 {
		t.Errorf("Reckless One alone: %d, want 1", p)
	}
	effectstest.B12Creature(g, opp.ID, "Goblin", "Creature — Goblin", 1, 1)
	effectstest.B12Creature(g, me.ID, "Goblin Wizard", "Creature — Goblin Wizard", 1, 1)
	if p, to := effectstest.EffectivePower(t, g, reckless), effectstest.EffectiveToughness(t, g, reckless); p != 3 || to != 3 {
		t.Errorf("Reckless One with two more Goblins: %d/%d, want 3/3", p, to)
	}
	if p := effectstest.EffectivePower(t, g, nameless); p != 2 {
		t.Errorf("Nameless One with itself and a Wizard: %d, want 2", p)
	}
	if !effectstest.HasEffectiveKeyword(t, g, reckless, "haste") {
		t.Error("Reckless One lost haste")
	}
	spec, _ := effects.Lookup(d048Nameles)
	found := false
	for _, ac := range spec.AlternativeCosts {
		if ac.Key == "morph" && ac.FaceDown != nil && ac.FaceDown.FaceUpCost == "{2}{U}" && ac.ManaCost == "{3}" {
			found = true
		}
	}
	if !found {
		t.Error("Nameless One has no Morph {2}{U}")
	}
}

func TestS82OldD048MythicProportionsGivesPlusEightAndTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.AuraCast(t, g, "Mythic Proportions", d048Mythic, bear)
	if p, to := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 10 || to != 10 {
		t.Errorf("%d/%d, want 10/10", p, to)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("no trample")
	}
}

func TestS82OldD048ProfanePrayersDamageAndLifeEqualClerics(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Creature(g, me.ID, "Cleric A", "Creature — Human Cleric", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Cleric B", "Creature — Human Cleric", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	life, theirs := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID)
	effectstest.CastCatalogSpell(t, g, "Profane Prayers", "Sorcery", d048Prayers, []game.TargetRef{effectstest.PbPlayer(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != theirs-2 {
		t.Errorf("opponent life %d, want %d", got, theirs-2)
	}
	if got := effectstest.LifeOf(g, me.ID); got != life+2 {
		t.Errorf("your life %d, want %d", got, life+2)
	}
}

func TestS82OldD048PietyCharmModes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	aura := effectstest.AuraCast(t, g, "Mythic Proportions", d048Mythic, host)
	if !g.Battlefield.Contains(aura) {
		t.Fatal("the Aura did not enter")
	}
	effectstest.P1g3CastModal(t, g, "Piety Charm", "Instant", d048Charm, []int{0}, effectstest.PbCard(aura))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(aura) {
		t.Error("the Aura survived")
	}
	soldier := effectstest.B12Creature(g, me.ID, "Soldier", "Creature — Human Soldier", 1, 1)
	effectstest.P1g3CastModal(t, g, "Piety Charm", "Instant", d048Charm, []int{1}, effectstest.PbCard(soldier))
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, soldier); p != 3 {
		t.Errorf("the Soldier is %d power, want 3", p)
	}
	effectstest.P1g3CastModal(t, g, "Piety Charm", "Instant", d048Charm, []int{2})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, soldier, "vigilance") || effectstest.HasEffectiveKeyword(t, g, host, "vigilance") {
		t.Error("vigilance went to the wrong creatures")
	}
}

func TestS82OldD048PeerPressureTakesEveryCreatureOfTheTypeOnlyIfYouControlMore(t *testing.T) {
	for _, tc := range []struct {
		mine, theirs int
		want         bool
	}{{3, 2, true}, {2, 2, false}, {1, 2, false}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		var theirIDs []uuid.UUID
		for i := 0; i < tc.mine; i++ {
			effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
		}
		for i := 0; i < tc.theirs; i++ {
			theirIDs = append(theirIDs, effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf", 1, 1))
		}
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.CastCatalogSpell(t, g, "Peer Pressure", "Sorcery", d048Peer, nil)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range theirIDs {
			c, _ := effectstest.BattlefieldCard(g, id)
			if took := c.Controller == me.ID; took != tc.want {
				t.Errorf("mine %d theirs %d: taken=%v, want %v", tc.mine, tc.theirs, took, tc.want)
			}
		}
		if c, _ := effectstest.BattlefieldCard(g, bear); c.Controller != opp.ID {
			t.Error("a Bear was taken")
		}
	}
}

func TestS82OldD048PsychicTranceLetsYourWizardsCounterASpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wizard := effectstest.B12Creature(g, me.ID, "Wizard", "Creature — Human Wizard", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Psychic Trance", "Instant", d048Trance, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a non-Wizard got the counter ability")
	}
	victim := effectstest.CastCatalogSpell(t, g, "Their Sorcery", "Sorcery", "", nil)
	effectstest.B16Activate(t, g, me.ID, wizard, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(victim)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Stack.Contains(victim) || !me.Graveyard.Contains(victim) {
		t.Error("the spell was not countered")
	}
}
