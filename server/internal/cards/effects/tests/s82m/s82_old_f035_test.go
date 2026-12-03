package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f035_test.go — gap7 batch f035 (#6479): conjure cards.

const (
	f035Hydra      = "9f46989f-e12e-4086-87f5-da650bc65322"
	f035Ghalma     = "bac5a457-22f7-457b-a3b6-300092472ff2"
	f035Sledge     = "ad1695cc-d2b6-46c5-a092-774658454566"
	f035Host       = "56e05866-a441-4487-a5c8-cf62b78c9012"
	f035Scrapyard  = "99b7f9d0-02fd-4391-8ef9-89179bff9ef6"
	f035Lapidary   = "e7b3dab1-7d27-4e57-b66f-542442663b92"
	f035Archfiend  = "ba3f0051-ccd9-4b45-a1de-76c982935cbd"
	f035Recruiter  = "d746290f-f7e7-4f73-b0a4-58ecaa56ffe8"
	f035Corpse     = "077885dc-3a88-4ad4-bd5d-bf709aa71e8d"
	f035Conductor  = "5c478d7d-87ce-4601-bb7e-963f70d74fa0"
	f035ConductorB = f035Conductor + "#1"
)

func f035Conjured(z *game.Zone, name string) int {
	n := 0
	if z == nil {
		return 0
	}
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			n++
		}
	}
	return n
}

func f035Named(g *game.Game, controller uuid.UUID, name string) []game.Card {
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == name && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

func TestF035CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f035Hydra: "Darksteel Hydra", f035Ghalma: "Ghalma the Shaper", f035Sledge: "Hexgold Sledge",
		f035Host: "Nettling Host", f035Scrapyard: "Phyrexian Scrapyard", f035Lapidary: "Quicksilver Lapidary",
		f035Archfiend: "Graven Archfiend", f035Recruiter: "Syndicate Recruiter", f035Corpse: "Corpseweaver Prodigy",
		f035Conductor: "Crescendo Conductor", f035ConductorB: "Boltwave",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec)
		}
	}
}

func TestF035QuicksilverLapidaryConjuresAMoxOpal(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Quicksilver Lapidary", "Creature — Phyrexian Artificer", f035Lapidary)
	effectstest.PassPriorityAroundTable(t, g)
	if f035Conjured(me.Hand, "Mox Opal") != 1 {
		t.Errorf("%d conjured Mox Opal, want 1", f035Conjured(me.Hand, "Mox Opal"))
	}
}

func TestF035GhalmaConjuresThenMakesAMyr(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Ghalma the Shaper", "Legendary Creature — Elephant Artificer", f035Ghalma, false)
	effectstest.DeclareAttack(t, g, opp.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if f035Conjured(me.Hand, "Tempered Steel") != 1 {
		t.Errorf("%d conjured Tempered Steel, want 1", f035Conjured(me.Hand, "Tempered Steel"))
	}
	if n := len(f035Named(g, me.ID, "Myr")); n != 1 {
		t.Errorf("%d Myr tokens, want 1", n)
	}
}

func TestF035HexgoldSledgeMakesARebelAndConjuresAGaveleer(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Hexgold Sledge", "Artifact — Equipment", f035Sledge)
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f035Named(g, me.ID, "Goblin Gaveleer")); n != 1 {
		t.Fatalf("%d Goblin Gaveleers on the battlefield, want 1", n)
	}
	rebels := f035Named(g, me.ID, "Rebel")
	if len(rebels) != 1 {
		t.Fatalf("%d Rebel tokens, want 1", len(rebels))
	}
	if got := effectstest.EffectivePower(t, g, rebels[0].InstanceID); got != 3 {
		t.Errorf("the equipped Rebel has power %d, want 3 (2/2 and +1/+0)", got)
	}
}

func TestF035NettlingHostNeedsCorruption(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Nettling Host", TypeLine: "Creature — Phyrexian Horror", OracleID: f035Host, Owner: me.ID, Controller: me.ID})
	opp.Poison = 2
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with only two poison counters")
	}
	opp.Poison = 3
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f035Conjured(me.Hand, "Nettlecyst") != 1 {
		t.Errorf("%d conjured Nettlecysts, want 1", f035Conjured(me.Hand, "Nettlecyst"))
	}
	if me.Graveyard.Contains(id) || !g.Exile.Contains(id) {
		t.Error("the Host was not exiled from the graveyard as the cost")
	}
}

func TestF035PhyrexianScrapyard(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	yards := make([]uuid.UUID, 3)
	for i := range yards {
		yards[i] = effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Scrapyard", "Land", f035Scrapyard, false)
	}
	discard := effectstest.EoHand(me, "Discard Me", "Sorcery")
	for _, c := range []string{"C", "C", "C"} {
		me.ManaPool.AddMana(game.ManaToken{Color: c})
	}
	if err := g.ActivateCatalogAbility(me.ID, yards[0], 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{discard}}); err != nil {
		t.Fatalf("first ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f035Conjured(me.Hand, "Phyrexian Scrapyard") != 1 || !me.Graveyard.Contains(discard) {
		t.Errorf("conjured %d Scrapyards, discarded %v", f035Conjured(me.Hand, "Phyrexian Scrapyard"), me.Graveyard.Contains(discard))
	}
	// The second: three Scrapyards sacrificed, the activating one among them.
	effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepPostcombatMain)
	if err := g.ActivateCatalogAbility(me.ID, yards[1], 1, game.ActivateAbilityParams{SacrificeIDs: yards[:2]}); err == nil {
		t.Fatal("sacrificed only two lands")
	}
	extra := effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Scrapyard", "Land", f035Scrapyard, false)
	wrong := effectstest.PushCatalogPermanent(g, me.ID, "Some Other Land", "Land", "", false)
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	if err := g.ActivateCatalogAbility(me.ID, yards[1], 1, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{yards[0], yards[2], wrong}}); err == nil {
		t.Fatal("sacrificed a land with another name")
	}
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	if err := g.ActivateCatalogAbility(me.ID, yards[1], 1, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{yards[0], yards[2], extra}}); err != nil {
		t.Fatalf("second ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f035Named(g, me.ID, "Soul of New Phyrexia")); n != 1 {
		t.Errorf("%d Souls of New Phyrexia on the battlefield, want 1", n)
	}
	for _, id := range []uuid.UUID{yards[0], yards[2], extra} {
		if g.Battlefield.Contains(id) {
			t.Error("a Scrapyard was not sacrificed")
		}
	}
}

func TestF035DarksteelHydraEntersWithXOilAndConjuresTwo(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Darksteel Hydra", TypeLine: "Artifact Creature — Phyrexian Hydra", ManaCost: "{X}{W}{B}{G}", OracleID: f035Hydra, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: 3}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, id, effects.OilCounter); got != 3 {
		t.Fatalf("%d oil counters, want 3", got)
	}
	if got := effectstest.EffectivePower(t, g, id); got != 6 {
		t.Errorf("power %d, want 6", got)
	}
	if f035Conjured(me.Hand, "Darksteel Ingot") != 1 || f035Conjured(me.Hand, "Darksteel Plate") != 1 {
		t.Errorf("conjured %d Ingot and %d Plate, want 1 each", f035Conjured(me.Hand, "Darksteel Ingot"), f035Conjured(me.Hand, "Darksteel Plate"))
	}
}

func TestF035GravenArchfiendConjuresAPactOnlyIfItsCostWasPaid(t *testing.T) {
	for _, paid := range []bool{false, true} {
		g, me, _ := effectstest.EoTable(t)
		victim := effectstest.PushVanillaCreature(g, me.ID, "Fodder", 1, 1)
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Graven Archfiend", TypeLine: "Artifact Creature — Gargoyle Demon", ManaCost: "{3}{B}{B}", OracleID: f035Archfiend, Owner: me.ID, Controller: me.ID})
		params := game.CastSpellParams{}
		if paid {
			params = game.CastSpellParams{OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{victim}}
		}
		if err := g.CastSpell(me.ID, id, params); err != nil {
			t.Fatalf("paid=%v: cast: %v", paid, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		got := len(f035Named(g, me.ID, "Demonic Pact"))
		if (paid && got != 1) || (!paid && got != 0) {
			t.Errorf("paid=%v: %d Demonic Pacts on the battlefield", paid, got)
		}
		if paid && g.Battlefield.Contains(victim) {
			t.Error("the sacrifice was not made")
		}
	}
}

func TestF035GravenArchfiendRefusesADemonSacrifice(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	demon := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Imp", TypeLine: "Creature — Demon", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Graven Archfiend", TypeLine: "Artifact Creature — Gargoyle Demon", ManaCost: "{3}{B}{B}", OracleID: f035Archfiend, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{demon}}); err == nil {
		t.Error("a Demon was accepted as the non-Demon sacrifice")
	}
}

func TestF035SyndicateRecruiterMillsFourThenChecksFiveManaValues(t *testing.T) {
	for _, tc := range []struct {
		name  string
		costs []string
		want  int
	}{
		{"five different", []string{"{1}", "{2}", "{3}", "{4}"}, 1},
		{"too few different", []string{"{1}", "{1}", "{2}", "{2}"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _ := effectstest.EoTable(t)
			// A land already in the graveyard is mana value 0.
			land := game.NewCard("Old Land", me.ID)
			land.TypeLine = "Land"
			me.Graveyard.PushTop(land)
			for i := len(tc.costs) - 1; i >= 0; i-- {
				c := game.NewCard("Milled", me.ID)
				c.TypeLine = "Sorcery"
				c.ManaCost = tc.costs[i]
				me.Library.PushTop(c)
			}
			effectstest.EnterFromHand(t, g, me.ID, "Syndicate Recruiter", "Creature — Vampire Rogue", f035Recruiter)
			effectstest.PassPriorityAroundTable(t, g)
			if got := f035Conjured(me.Hand, "Dig Up the Body"); got != tc.want {
				t.Errorf("%d conjured Dig Up the Body, want %d", got, tc.want)
			}
		})
	}
}

func TestF035CorpseweaverProdigy(t *testing.T) {
	t.Run("opposing creatures are exiled instead of dying", func(t *testing.T) {
		g, me, opp := effectstest.EoTable(t)
		effectstest.PushCatalogPermanent(g, me.ID, "Corpseweaver Prodigy", "Creature — Treefolk Warlock", f035Corpse, false)
		theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
		mine := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
		effectstest.KillCreature(t, g, opp.ID, theirs)
		effectstest.KillCreature(t, g, me.ID, mine)
		if !g.Exile.Contains(theirs) || opp.Graveyard.Contains(theirs) {
			t.Error("their creature did not go to exile")
		}
		if !me.Graveyard.Contains(mine) {
			t.Error("my own creature was exiled")
		}
	})
	t.Run("infusion conjures into the graveyard only after gaining life", func(t *testing.T) {
		for _, gained := range []bool{false, true} {
			g, me, _ := effectstest.EoTable(t)
			effectstest.PushCatalogPermanent(g, me.ID, "Corpseweaver Prodigy", "Creature — Treefolk Warlock", f035Corpse, false)
			if gained {
				g.WithWriteLock(func() {
					if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 2); err != nil {
						t.Fatal(err)
					}
				})
			}
			effectstest.AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepPostcombatMain)
			effectstest.PassPriorityAroundTable(t, g)
			want := 0
			if gained {
				want = 1
			}
			if got := f035Conjured(me.Graveyard, "Bridge from Below"); got != want {
				t.Errorf("gained=%v: %d conjured Bridges in the graveyard, want %d", gained, got, want)
			}
		}
	})
}

func TestF035CrescendoConductorBecomesPreparedWhenYouConjure(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	conductor := effectstest.PreparationCard(me.ID, f035Conductor, []string{"reach"},
		game.Face{Name: "Crescendo Conductor", TypeLine: "Creature — Orc Sorcerer", ManaCost: "{1}{R}", Colors: []string{"R"}, Power: 2, Toughness: 2},
		game.Face{Name: "Boltwave", TypeLine: "Sorcery", ManaCost: "{R}", Colors: []string{"R"}})
	id := effectstest.PushBattlefieldCardWithTimestamp(g, conductor)
	if c, _ := effectstest.BattlefieldCard(g, id); c.Prepared {
		t.Fatal("prepared before anything was conjured")
	}
	// Someone else's conjure does nothing.
	effectstest.EnterFromHand(t, g, opp.ID, "Quicksilver Lapidary", "Creature — Phyrexian Artificer", f035Lapidary)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, id); c.Prepared {
		t.Fatal("an opponent's conjure prepared it")
	}
	// A two-card conjure of mine is one trigger.
	hyd := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: hyd, Name: "Darksteel Hydra", TypeLine: "Artifact Creature — Phyrexian Hydra", ManaCost: "{X}{W}{B}{G}", OracleID: f035Hydra, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, hyd, game.CastSpellParams{XValue: 1}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, id); !c.Prepared {
		t.Error("conjuring two cards did not prepare it")
	}
}
