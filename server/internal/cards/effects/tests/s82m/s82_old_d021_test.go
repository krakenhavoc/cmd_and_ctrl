package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d021_test.go — Odyssey, gap batch d021 (#5613): each test plays the
// real catalog entry through the real cast, activation and trigger paths.

const (
	oldD021Doppelganger = "b9be00a5-448f-4c90-b9ca-b30bcdfe95f2"
	oldD021Coals        = "08261613-1af3-4bd7-9a4d-a366fd508d5f"
	oldD021Simplify     = "853cac98-34dc-471f-af87-1a94b0022b67"
	oldD021SparkMage    = "f427a1ed-d7ca-40e5-a759-a1096bad166d"
	oldD021Centaur      = "81de0cb1-6665-41eb-8dfc-bb30192e1359"
	oldD021Duty         = "c1612eef-5059-46fd-a5fd-c8ebf6779a6e"
	oldD021Grace        = "e45de1f7-ad45-494d-855e-3e11f109909d"
	oldD021Law          = "a8da7c57-c60f-42b1-b611-64a0a43295f2"
	oldD021Reason       = "de85c961-622d-4d70-8cd7-f722c1ac5ed1"
	oldD021Truth        = "e6325604-cdce-4872-af03-e436631004de"
)

func TestOldD021CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD021Doppelganger: "Shifty Doppelganger", oldD021Coals: "Shower of Coals", oldD021Simplify: "Simplify",
		oldD021SparkMage: "Spark Mage", oldD021Centaur: "Spellbane Centaur", oldD021Duty: "Sphere of Duty",
		oldD021Grace: "Sphere of Grace", oldD021Law: "Sphere of Law", oldD021Reason: "Sphere of Reason",
		oldD021Truth: "Sphere of Truth",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func TestOldD021SpheresPreventTwoFromTheirColorOnly(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, color, other string
	}{
		{"Sphere of Duty", oldD021Duty, "G", "R"},
		{"Sphere of Grace", oldD021Grace, "B", "G"},
		{"Sphere of Law", oldD021Law, "R", "U"},
		{"Sphere of Reason", oldD021Reason, "U", "W"},
		{"Sphere of Truth", oldD021Truth, "W", "B"},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushCatalogPermanent(g, me.ID, tc.name, "Enchantment", tc.oracle, false)
		match := effectstest.SeedColoredCreature(g, opp.ID, "Matching", []string{tc.color}, 0)
		off := effectstest.SeedColoredCreature(g, opp.ID, "Other", []string{tc.other}, 0)
		colorless := effectstest.SeedColoredCreature(g, opp.ID, "Colorless", nil, 0)
		before := me.Life
		g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(match, me.ID, 3) })
		if me.Life != before-1 {
			t.Errorf("%s: 3 damage from a matching source left life %d, want %d", tc.name, me.Life, before-1)
		}
		g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(match, me.ID, 1) })
		if me.Life != before-1 {
			t.Errorf("%s: 1 damage should be fully prevented, life %d", tc.name, me.Life)
		}
		g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(off, me.ID, 3) })
		g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(colorless, me.ID, 3) })
		if me.Life != before-7 {
			t.Errorf("%s: other sources should deal full damage, life %d, want %d", tc.name, me.Life, before-7)
		}
		oppBefore := opp.Life
		g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(match, opp.ID, 3) })
		if opp.Life != oppBefore-3 {
			t.Errorf("%s protected another player: %d, want %d", tc.name, opp.Life, oppBefore-3)
		}
	}
}

func TestOldD021SimplifyMakesEachPlayerSacrificeAnEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Permanent(g, me.ID, "My Aura", "Enchantment")
	other := effectstest.B12Permanent(g, me.ID, "My Other", "Enchantment")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Aura", "Enchantment")
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	effectstest.CastCatalogSpell(t, g, "Simplify", "Sorcery", oldD021Simplify, nil)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.SacrificeChoiceFor(g, me.ID)
	if p == nil {
		t.Fatal("no sacrifice prompt for the caster")
	}
	opts := effectstest.SacrificeOptions(p)
	if !effectstest.HasID(opts, mine) || !effectstest.HasID(opts, other) || effectstest.HasID(opts, theirs) || effectstest.HasID(opts, rock) {
		t.Errorf("options %v are not exactly the caster's enchantments", opts)
	}
	effectstest.AnswerSacrifice(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("a chosen enchantment survived")
	}
	if !g.Battlefield.Contains(other) || !g.Battlefield.Contains(rock) {
		t.Error("an unchosen permanent was sacrificed")
	}
}

func TestOldD021SparkMageMayPingACreatureThePlayerControls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mage := effectstest.B12Push(g, me.ID, "Spark Mage", "Creature — Dwarf Wizard", oldD021SparkMage, 1, 1)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Elf", 2, 1)
	bystander := effectstest.B12Creature(g, g.Seats[2].ID, "Bystander", "Creature — Elf", 2, 1)
	effectstest.DealCombatDamageToPlayer(g, mage, opp.ID, 1)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if effectstest.HasID(p.PickTargetCards, bystander) {
		t.Error("a creature another player controls was offered")
	}
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the 2/1 survived 1 damage")
	}
	if !g.Battlefield.Contains(bystander) {
		t.Error("the bystander died")
	}
}

func TestOldD021SpellbaneCentaurShieldsYourCreaturesFromBlueOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Spellbane Centaur", "Creature — Centaur", oldD021Centaur, 3, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	cast := func(owner *game.Player, color string, target uuid.UUID) error {
		id := uuid.New()
		g.WithWriteLock(func() {
			owner.Hand.PushTop(game.Card{InstanceID: id, Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{" + color + "}", Colors: []string{color}, OracleID: "4457ed35-7c10-48c8-9776-456485fdf070", Owner: owner.ID, Controller: owner.ID})
			g.Turn.ActiveSeat = owner.Seat
		})
		effectstest.FloatForTest(g, owner, "UR")
		return g.CastSpell(owner.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}})
	}
	if err := cast(opp, "U", mine); err == nil {
		t.Error("a blue spell could target a creature the Centaur's controller controls")
	}
	if err := cast(me, "U", mine); err == nil {
		t.Error("the controller's own blue spell could target their creature")
	}
	if err := cast(opp, "R", mine); err != nil {
		t.Errorf("a red spell could not target it: %v", err)
	}
	if err := cast(opp, "U", theirs); err != nil {
		t.Errorf("a blue spell could not target an opponent's creature: %v", err)
	}
}

func TestOldD021ShowerOfCoalsDealsTwoToEachOfUpToThreeAndFourAtThreshold(t *testing.T) {
	for _, threshold := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Ox", 1, 9)
		b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Ox", 1, 9)
		if threshold {
			g.WithWriteLock(func() {
				for i := 0; i < 7; i++ {
					me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
				}
			})
		}
		want := 2
		if threshold {
			want = 4
		}
		life := opp.Life
		effectstest.CastCatalogSpell(t, g, "Shower of Coals", "Sorcery", oldD021Coals, []game.TargetRef{
			{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: b}, {Kind: game.TargetPlayer, ID: opp.ID},
		})
		effectstest.PassPriorityAroundTable(t, g)
		if opp.Life != life-want {
			t.Errorf("threshold=%v: the player took %d, want %d", threshold, life-opp.Life, want)
		}
		for _, id := range []uuid.UUID{a, b} {
			if got := effectstest.DamageOn(t, g, id); got != want {
				t.Errorf("threshold=%v: a creature has %d damage, want %d", threshold, got, want)
			}
		}
	}
}

func TestOldD021ShiftyDoppelgangerPutsACreatureInThenSwapsBackAtTheEndStep(t *testing.T) {
	for _, decline := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		shifty := effectstest.PushCatalogPermanent(g, me.ID, "Shifty Doppelganger", "Creature — Shapeshifter", oldD021Doppelganger, false)
		big := effectstest.RfdHandCard(me, "Big", "Creature — Giant", "", "", 9, 9)
		effectstest.FloatForTest(g, me, "UUUU")
		if err := g.ActivateCatalogAbility(me.ID, shifty, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		if g.Battlefield.Contains(shifty) {
			t.Fatal("the Doppelganger was not exiled as a cost")
		}
		effectstest.PassPriorityAroundTable(t, g)
		if decline {
			effectstest.AnswerChooseCards(t, g, me.ID)
			effectstest.PassPriorityAroundTable(t, g)
			if g.Battlefield.Contains(big) || g.Battlefield.Contains(shifty) {
				t.Error("declining still put a card onto the battlefield")
			}
			continue
		}
		effectstest.AnswerChooseCards(t, g, me.ID, big)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(big) {
			t.Fatal("the creature did not enter")
		}
		if !effectstest.HasEffectiveKeyword(t, g, big, "haste") {
			t.Error("the creature did not gain haste")
		}
		effectstest.AdvanceToEndStep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(big) {
			t.Error("the creature was not sacrificed at the end step")
		}
		returned := false
		for _, c := range g.Battlefield.Cards {
			if c.OracleID == oldD021Doppelganger {
				returned = true
			}
		}
		if !returned {
			t.Error("the Doppelganger did not return after the sacrifice")
		}
	}
}
