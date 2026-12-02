package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d112_cards_test.go — Champions of Kamigawa, gap batch d112 (#5603).
// Each test plays the real catalog entry and asserts what its text says.

const (
	d112ReaverOracle   = "e602f06e-64ff-4d1b-813c-6612ee514ea6"
	d112WarriorsOracle = "4920492e-c210-4d99-ace9-184d65e697f5"
	d112KikuOracle     = "98d68954-bffe-460e-ab83-6a4bbb59cc13"
	d112DivinerOracle  = "2281ab3f-fad7-4b42-9621-5c35fec4c0f6"
	d112RiftwalkerOID  = "87e44296-6c79-4065-aa54-33e508293a79"
	d112KodamaOracle   = "655ff78d-3e77-4c97-a1e2-bd6a3c65cd77"
	d112HatamotoOracle = "6c076776-f497-4abf-ab06-f551768cffae"
	d112KuroOracle     = "c80a7d22-076a-4fd7-bcf4-4769143647f0"
	d112KusariOracle   = "b5585eb5-4df3-4ae2-8c39-a8e7a9706dc2"
	d112LanternOracle  = "bddb6b9b-5120-48d2-a57f-eb5d46d38cec"
)

func TestD112EveryCardIsRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{
		d112ReaverOracle: "Kashi-Tribe Reaver", d112WarriorsOracle: "Kashi-Tribe Warriors", d112KikuOracle: "Kiku, Night's Flower",
		d112DivinerOracle: "Kitsune Diviner", d112RiftwalkerOID: "Kitsune Riftwalker", d112KodamaOracle: "Kodama of the South Tree",
		d112HatamotoOracle: "Konda's Hatamoto", d112KuroOracle: "Kuro, Pitlord", d112KusariOracle: "Kusari-Gama",
		d112LanternOracle: "Lantern Kami",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s registration: %+v", name, spec)
		}
	}
}

func TestD112LanternKamiFlies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Lantern Kami", "Creature — Spirit", d112LanternOracle, 1, 1)
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "flying") {
		t.Error("Lantern Kami lacks flying")
	}
}

func TestD112KashiTribeCombatDamageTapsAndFreezes(t *testing.T) {
	for _, tc := range []struct{ name, oracle string }{
		{"Kashi-Tribe Reaver", d112ReaverOracle},
		{"Kashi-Tribe Warriors", d112WarriorsOracle},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		hitter := effectstest.InvB1Push(g, me.ID, tc.name, "Creature — Snake Warrior", tc.oracle, 2, 2)
		wall := effectstest.InvB1Push(g, opp.ID, "Wall", "Creature — Wall", "", 0, 4)
		effectstest.Mrd3BlockedBy(t, g, opp.ID, hitter, wall)
		effectstest.AdvanceTo(t, g, game.StepCombatDamage)
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.IsTapped(g, wall) {
			t.Errorf("%s: the damaged creature is not tapped", tc.name)
		}
		c, ok := effectstest.BattlefieldCard(g, wall)
		if !ok || len(c.NextUntapSkips) != 1 {
			t.Errorf("%s: the damaged creature has %d untap holds, want 1", tc.name, len(c.NextUntapSkips))
		}
	}
}

func TestD112KashiTribeReaverRegenerates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	reaver := effectstest.B12Push(g, me.ID, "Kashi-Tribe Reaver", "Creature — Snake Warrior", d112ReaverOracle, 3, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.RavB2MustActivate(t, g, me.ID, reaver, 0, game.ActivateAbilityParams{}, "G", "C")
	effectstest.DestroyIt(t, g, reaver)
	if !g.Battlefield.Contains(reaver) {
		t.Error("the Reaver was destroyed through its regeneration shield")
	}
}

func TestD112KikuMakesACreatureDamageItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	kiku := effectstest.B12Push(g, me.ID, "Kiku, Night's Flower", "Legendary Creature — Human Assassin", d112KikuOracle, 1, 1)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	big := effectstest.B12Creature(g, opp.ID, "Giant", "Creature — Giant", 3, 6)
	effectstest.AdvanceToMain(t, g)
	effectstest.RavB2MustActivate(t, g, me.ID, kiku, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(ogre)}, "B", "B", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(ogre) {
		t.Error("a 3/3 survived dealing 3 damage to itself")
	}
	if !effectstest.IsTapped(g, kiku) {
		t.Error("the {T} cost did not tap Kiku")
	}
	// A creature whose toughness exceeds its power survives, marked.
	g2 := effectstest.NewCatalogGame(t)
	kiku2 := effectstest.B12Push(g2, g2.Seats[0].ID, "Kiku, Night's Flower", "Legendary Creature — Human Assassin", d112KikuOracle, 1, 1)
	big2 := effectstest.B12Creature(g2, g2.Seats[1].ID, "Giant", "Creature — Giant", 3, 6)
	effectstest.AdvanceToMain(t, g2)
	effectstest.RavB2MustActivate(t, g2, g2.Seats[0].ID, kiku2, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(big2)}, "B", "B", "C", "C")
	effectstest.PassPriorityAroundTable(t, g2)
	if c := effectstest.B12Card(t, g2, big2); !g2.Battlefield.Contains(big2) || c.DamageMarked != 3 {
		t.Errorf("the 3/6 has %d damage marked, want 3 and alive", c.DamageMarked)
	}
	_ = big
}

func TestD112KitsuneDivinerTapsOnlySpirits(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	diviner := effectstest.B12Push(g, me.ID, "Kitsune Diviner", "Creature — Fox Cleric", d112DivinerOracle, 0, 1)
	spirit := effectstest.B12Creature(g, opp.ID, "A Spirit", "Creature — Spirit", 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.ActivateOn(t, g, me.ID, diviner, 0, bear); err == nil {
		t.Fatal("a non-Spirit was a legal target")
	}
	if err := effectstest.ActivateOn(t, g, me.ID, diviner, 0, spirit); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, spirit) {
		t.Error("the Spirit was not tapped")
	}
}

func TestD112KodamaPumpsEachOtherCreatureOnASpiritOrArcaneSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	kodama := effectstest.B12Push(g, me.ID, "Kodama of the South Tree", "Legendary Creature — Spirit", d112KodamaOracle, 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Plain Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Fatal("a Bear spell triggered the Kodama")
	}
	effectstest.CastCatalogSpell(t, g, "An Arcane Spell", "Instant — Arcane", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("my Bear is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "trample") {
		t.Error("my Bear did not gain trample")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, kodama); p != 4 || tough != 4 {
		t.Errorf("the Kodama pumped itself (%d/%d)", p, tough)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 2 || effectstest.HasKeywordOnBattlefield(t, g, theirs, "trample") {
		t.Error("an opponent's creature was pumped")
	}
	effectstest.DcCleanup(g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Error("the bonus outlived the turn")
	}
}

func TestD112KondasHatamotoNeedsALegendarySamurai(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hat := effectstest.B12Push(g, me.ID, "Konda's Hatamoto", "Creature — Human Samurai", d112HatamotoOracle, 1, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, hat); p != 1 || tough != 2 || effectstest.HasKeywordOnBattlefield(t, g, hat, "vigilance") {
		t.Fatalf("alone it is %d/%d, want 1/2 with no vigilance", p, tough)
	}
	effectstest.B12Creature(g, me.ID, "Plain Samurai", "Creature — Human Samurai", 2, 2)
	effectstest.B12Creature(g, me.ID, "Legendary Ogre", "Legendary Creature — Ogre", 2, 2)
	effectstest.B12Creature(g, g.Seats[1].ID, "Their Legend", "Legendary Creature — Human Samurai", 2, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, hat); p != 1 || tough != 2 {
		t.Fatalf("with no legendary Samurai of mine it is %d/%d, want 1/2", p, tough)
	}
	effectstest.B12Creature(g, me.ID, "Legendary Samurai", "Legendary Creature — Human Samurai", 2, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, hat); p != 2 || tough != 4 {
		t.Errorf("with a legendary Samurai it is %d/%d, want 2/4", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, hat, "vigilance") {
		t.Error("it lacks vigilance")
	}
}

func TestD112KondasHatamotoHasBushido(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.B12Push(g, me.ID, "Konda's Hatamoto", "Creature — Human Samurai", d112HatamotoOracle, 1, 2)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBecomesBlocked, Actor: opp.ID, Source: id, CardID: id, Target: id})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != 2 || tough != 3 {
		t.Errorf("it is %d/%d after becoming blocked, want 2/3", p, tough)
	}
}

func TestD112KuroIsSacrificedUnlessYouPayFourBlack(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		kuro := effectstest.B12Push(g, me.ID, "Kuro, Pitlord", "Legendary Creature — Demon Spirit", d112KuroOracle, 9, 9)
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			effectstest.DcMana(t, g, me.ID, "{B}{B}{B}{B}")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		if got := g.Battlefield.Contains(kuro); got != pay {
			t.Errorf("pay=%v: Kuro on the battlefield = %v", pay, got)
		}
	}
}

func TestD112KuroPaysLifeForMinusOneMinusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	kuro := effectstest.B12Push(g, me.ID, "Kuro, Pitlord", "Legendary Creature — Demon Spirit", d112KuroOracle, 9, 9)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	life := effectstest.LifeOf(g, me.ID)
	for i := 0; i < 2; i++ {
		if err := effectstest.ActivateOn(t, g, me.ID, kuro, 0, bear); err != nil {
			t.Fatalf("activate %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	g.RunStateChecksForTest()
	if got := effectstest.LifeOf(g, me.ID); got != life-2 {
		t.Errorf("life %d → %d, want -2", life, got)
	}
	if g.Battlefield.Contains(bear) {
		t.Error("two activations should have killed the 2/2")
	}
}

func TestD112KusariGamaPumpsAndPunishesTheDefendersBoard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	hitter := effectstest.InvB1Push(g, me.ID, "Attacker", "Creature — Bear", "", 3, 3)
	kusari := effectstest.B12Push(g, me.ID, "Kusari-Gama", "Artifact — Equipment", d112KusariOracle, 0, 0)
	effectstest.AttachForTest(t, g, kusari, hitter)
	wall := effectstest.InvB1Push(g, opp.ID, "Wall", "Creature — Wall", "", 0, 5)
	small := effectstest.InvB1Push(g, opp.ID, "Small", "Creature — Bear", "", 2, 2)
	mine := effectstest.InvB1Push(g, me.ID, "Mine", "Creature — Bear", "", 2, 2)
	effectstest.Mrd3BlockedBy(t, g, opp.ID, hitter, wall)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(small) {
		t.Error("the defending player's other creature survived 3 damage")
	}
	if c := effectstest.B12Card(t, g, wall); c.DamageMarked != 3 {
		t.Errorf("the blocker has %d damage marked, want only the 3 from the attacker", c.DamageMarked)
	}
	if !g.Battlefield.Contains(mine) {
		t.Error("my own creature was damaged")
	}
}

func TestD112KusariGamaGrantsAPumpAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	kusari := effectstest.B12Push(g, me.ID, "Kusari-Gama", "Artifact — Equipment", d112KusariOracle, 0, 0)
	effectstest.AttachForTest(t, g, kusari, bear)
	effectstest.AdvanceToMain(t, g)
	effectstest.RavB2MustActivate(t, g, me.ID, bear, 0, game.ActivateAbilityParams{}, "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 3 {
		t.Errorf("the Bear's power is %d, want 3", p)
	}
	effectstest.RavB2MustActivate(t, g, me.ID, bear, 0, game.ActivateAbilityParams{}, "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 4 {
		t.Errorf("the Bear's power is %d after a second pump, want 4", p)
	}
}

func TestD112KitsuneRiftwalkerHasProtectionFromSpiritsAndArcane(t *testing.T) {
	const rendFleshOracle = "079d4698-dc11-4d29-91b6-725d78dfb75d" // Rend Flesh, Instant — Arcane, {2}{B}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	walker := effectstest.B12Push(g, opp.ID, "Kitsune Riftwalker", "Creature — Fox Wizard", d112RiftwalkerOID, 2, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	cast := func(target uuid.UUID) error {
		effectstest.FloatForTest(g, me, "CCB")
		id := effectstest.HandCardOf(g, me, "Rend Flesh", "Instant — Arcane", "{2}{B}", rendFleshOracle)
		return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(target)})
	}
	if err := cast(walker); err == nil {
		t.Error("an Arcane spell could target the Riftwalker")
	}
	if err := cast(bear); err != nil {
		t.Errorf("the same spell could not target an unprotected Bear: %v", err)
	}
}

func TestD112KitsuneRiftwalkerCannotBeBlockedBySpirits(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	walker := effectstest.B12Push(g, me.ID, "Kitsune Riftwalker", "Creature — Fox Wizard", d112RiftwalkerOID, 2, 1)
	spirit := effectstest.B12Creature(g, opp.ID, "A Spirit", "Creature — Spirit", 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(walker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(spirit, walker); err == nil {
		t.Error("a Spirit blocked the Riftwalker")
	}
	if err := g.DeclareBlocker(bear, walker); err != nil {
		t.Errorf("a Bear could not block the Riftwalker: %v", err)
	}
}

func TestD112KitsuneRiftwalkerTakesNoCombatDamageFromASpirit(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	spirit := effectstest.B12Creature(g, me.ID, "A Spirit", "Creature — Spirit", 3, 3)
	walker := effectstest.B12Push(g, opp.ID, "Kitsune Riftwalker", "Creature — Fox Wizard", d112RiftwalkerOID, 2, 1)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(spirit, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(walker, spirit); err != nil {
		t.Fatalf("the Riftwalker could not block a Spirit: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(walker) {
		t.Error("the Riftwalker died to a Spirit's combat damage")
	}
}
