package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f139_cards_test.go — S82 GAP7 batch f139 (#6479): the specialized
// Jaheira and Karlach cards (seam S7-07).

const (
	f139JaheiraEmissary = "e63f78a6-3e38-4904-ae76-b2447e4dae3c"
	f139JaheiraHeroic   = "2ec14744-e633-4939-8047-7db447059fe8"
	f139JaheiraInsight  = "ba4721ba-a14d-43f0-9ee8-619e3f93666a"
	f139JaheiraMerciful = "115d153e-4bdc-4fd6-81f8-0d77db7f657a"
	f139JaheiraRuthless = "5d86f79f-9982-4c89-ad8b-4d59fd76c940"
	f139JaheiraStirring = "1551e394-da71-460b-8878-812eb60506a6"
	f139Karlach         = "f40ddd57-ad75-477c-bfe6-1b0ca68b88b6"
	f139KarlachBerserk  = "3c6f7139-f09b-42fa-add0-1f6f53b7e61f"
	f139KarlachGuardian = "8dc48c0b-6531-482f-be80-d1101922a7c1"
	f139KarlachPunisher = "2dfc72ed-d2d4-4f89-a459-39d06839a257"
	f139KarlachSpell    = "7a24b1ed-962b-42a6-b4dd-2979523050ff"
	f139KarlachZealot   = "bffd6043-6bc6-4125-8df0-1c49e1a189cd"
)

func TestF139EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f139JaheiraEmissary: "Jaheira, Harper Emissary", f139JaheiraHeroic: "Jaheira, Heroic Harper",
		f139JaheiraInsight: "Jaheira, Insightful Harper", f139JaheiraMerciful: "Jaheira, Merciful Harper",
		f139JaheiraRuthless: "Jaheira, Ruthless Harper", f139JaheiraStirring: "Jaheira, Stirring Harper",
		f139Karlach: "Karlach, Raging Tiefling", f139KarlachBerserk: "Karlach, Tiefling Berserker",
		f139KarlachGuardian: "Karlach, Tiefling Guardian", f139KarlachPunisher: "Karlach, Tiefling Punisher",
		f139KarlachSpell: "Karlach, Tiefling Spellrager", f139KarlachZealot: "Karlach, Tiefling Zealot",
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

func f139Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f139Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	if z := g.FindCardZoneForEffect(id); z != nil {
		return z.Kind
	}
	return ""
}

func f139Specialize(g *game.Game, id uuid.UUID, color string) bool {
	var ok bool
	g.WithWriteLock(func() { ok = g.SpecializeForEffect(id, color) })
	return ok
}

// f139Jaheira puts Jaheira, Harper Emissary on the battlefield, an artifact
// and two bears, specializes it by `color` and answers the trigger's targets.
func f139Jaheira(t *testing.T, color string, answer ...func(artifact, bear1, bear2 uuid.UUID) []uuid.UUID) (g *game.Game, me, opp *game.Player, jaheira, artifact, bear1, bear2 uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me = g.Seats[g.Turn.ActiveSeat]
	opp = g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	jaheira = effectstest.ApcB1Push(g, me.ID, "Jaheira, Harper Emissary", "Legendary Creature — Human Elf Druid", f139JaheiraEmissary, "{1}{G}", 2, 3)
	artifact = effectstest.B12Permanent(g, opp.ID, "Trinket", "Artifact")
	bear1 = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	bear2 = effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	if !f139Specialize(g, jaheira, color) {
		t.Fatalf("Jaheira did not specialize by %s", color)
	}
	if len(answer) > 0 {
		ids := answer[0](artifact, bear1, bear2)
		pick := effectstest.LatestPickTarget(g, me.ID)
		if pick == nil {
			t.Fatal("no pick_target prompt")
		}
		if err := g.ResolvePickTargets(pick.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: ids[0], Slot: 0}}); err != nil {
			t.Fatalf("ResolvePickTargets slot 0: %v", err)
		}
		var refs []game.TargetRef
		for _, id := range ids[1:] {
			refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: id, Slot: 1})
		}
		pick = effectstest.LatestPickTarget(g, me.ID)
		if pick == nil {
			t.Fatal("no second pick_target prompt")
		}
		if err := g.ResolvePickTargets(pick.ID, me.ID, refs); err != nil {
			t.Fatalf("ResolvePickTargets slot 1: %v", err)
		}
	} else if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets(t, g, me.ID, artifact)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return
}

func TestF139HeroicJaheiraDestroysAndPutsCountersOnUpToTwoOtherCreatures(t *testing.T) {
	g, _, _, jaheira, artifact, bear1, bear2 := f139Jaheira(t, "W", func(a, b1, b2 uuid.UUID) []uuid.UUID { return []uuid.UUID{a, b1, b2} })
	if c := f139Card(g, jaheira); c.Name != "Jaheira, Heroic Harper" {
		t.Fatalf("Jaheira is %q", c.Name)
	}
	if f139Zone(g, artifact) != game.ZoneGraveyard {
		t.Errorf("the artifact is in %q, want the graveyard", f139Zone(g, artifact))
	}
	for _, id := range []uuid.UUID{bear1, bear2} {
		if n := f139Card(g, id).Counters[game.CounterPlusOne]; n != 1 {
			t.Errorf("a creature has %d +1/+1 counters, want 1", n)
		}
	}
	if n := f139Card(g, jaheira).Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("Jaheira put a counter on herself: %d", n)
	}
}

func TestF139MercifulRuthlessAndInsightfulJaheira(t *testing.T) {
	g, me, _, _, artifact, _, _ := f139Jaheira(t, "G")
	_ = g
	if f139Zone(g, artifact) != game.ZoneGraveyard {
		t.Errorf("Merciful: the artifact is in %q", f139Zone(g, artifact))
	}
	if me.Life != 44 {
		t.Errorf("Merciful: life %d, want 44", me.Life)
	}
	g2, _, opp2, _, _, _, _ := f139Jaheira(t, "B")
	_ = g2
	if opp2.Life != 37 {
		t.Errorf("Ruthless: the opponent is at %d, want 37", opp2.Life)
	}
	// Insightful asks for a scry, even with nothing to destroy.
	g3 := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g3)
	me3 := g3.Seats[g3.Turn.ActiveSeat]
	j := effectstest.ApcB1Push(g3, me3.ID, "Jaheira, Harper Emissary", "Legendary Creature — Human Elf Druid", f139JaheiraEmissary, "{1}{G}", 2, 3)
	if !f139Specialize(g3, j, "U") {
		t.Fatal("no specialize")
	}
	effectstest.PassPriorityAroundTable(t, g3)
	if len(g3.PendingChoices) == 0 {
		t.Error("Insightful Jaheira did not scry")
	}
}

func TestF139StirringJaheiraBoonGivesTheNextCreatureSpellPlusOneAndHaste(t *testing.T) {
	g, me, _, _, _, _, _ := f139Jaheira(t, "R")
	if me.Emblems == nil || len(me.Emblems.Cards) != 1 {
		t.Fatalf("boons: %v", me.Emblems)
	}
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Test Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, id)
	if c.CurrentPower() != 3 || !game.HasKeyword(&c, "haste") {
		t.Errorf("the creature is %d/%d haste=%v, want 3/2 with haste", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "haste"))
	}
	if me.Emblems != nil && len(me.Emblems.Cards) != 0 {
		t.Errorf("the one-time boon is still there: %d", len(me.Emblems.Cards))
	}
}

// --- Karlach -----------------------------------------------------------------

func f139KarlachBoard(t *testing.T, color string) (g *game.Game, me, opp *game.Player, karlach, foe, ally uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me = g.Seats[g.Turn.ActiveSeat]
	opp = g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	karlach = effectstest.ApcB1Push(g, me.ID, "Karlach, Raging Tiefling", "Legendary Creature — Tiefling Barbarian", f139Karlach, "{1}{R}", 2, 2)
	foe = effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	ally = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if !f139Specialize(g, karlach, color) {
		t.Fatalf("Karlach did not specialize by %s", color)
	}
	return
}

func TestF139BerserkerKarlachMakesATargetCreatureUnableToBlock(t *testing.T) {
	g, me, _, _, foe, _ := f139KarlachBoard(t, "R")
	effectstest.AnswerTriggerTargets(t, g, me.ID, foe)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, foe); c.Effective().Restrictions&game.CantBlock == 0 {
		t.Error("the target can still block")
	}
}

func TestF139GuardianKarlachGivesAnotherCreatureFourFour(t *testing.T) {
	g, me, _, karlach, _, ally := f139KarlachBoard(t, "G")
	effectstest.AnswerTriggerTargets(t, g, me.ID, ally)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, ally); c.CurrentPower() != 6 || c.CurrentToughness() != 6 {
		t.Errorf("the ally is %d/%d, want 6/6", c.CurrentPower(), c.CurrentToughness())
	}
	if c := effectstest.LayeredCard(t, g, karlach); c.CurrentPower() != 4 {
		t.Errorf("Karlach herself is %d power, want 4", c.CurrentPower())
	}
}

func TestF139ZealotKarlachMakesAKnightAndPumpsYourCreatures(t *testing.T) {
	g, me, _, _, foe, ally := f139KarlachBoard(t, "W")
	effectstest.PassPriorityAroundTable(t, g)
	var knight game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Knight" && c.Controller == me.ID {
			knight = c
		}
	}
	if knight.InstanceID == uuid.Nil {
		t.Fatal("no Knight token")
	}
	kc := effectstest.LayeredCard(t, g, knight.InstanceID)
	if kc.CurrentPower() != 3 || !game.HasKeyword(&kc, "haste") {
		t.Errorf("the Knight is %d/%d haste=%v, want 3/3 with haste", kc.CurrentPower(), kc.CurrentToughness(), game.HasKeyword(&kc, "haste"))
	}
	if c := effectstest.LayeredCard(t, g, ally); c.CurrentPower() != 3 || !game.HasKeyword(&c, "haste") {
		t.Errorf("the ally is %d/%d haste=%v", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "haste"))
	}
	if c := effectstest.LayeredCard(t, g, foe); c.CurrentPower() != 3 {
		t.Errorf("an opponent's creature changed: power %d", c.CurrentPower())
	}
}

func TestF139SpellragerKarlachSeeksAFreeCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Library.Cards = nil
	bolt := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: bolt, Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Big Burn", TypeLine: "Sorcery", ManaCost: "{4}{R}", Owner: me.ID, Controller: me.ID})
	karlach := effectstest.ApcB1Push(g, me.ID, "Karlach, Raging Tiefling", "Legendary Creature — Tiefling Barbarian", f139Karlach, "{1}{R}", 2, 2)
	if !f139Specialize(g, karlach, "U") {
		t.Fatal("no specialize")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f139Zone(g, bolt) != game.ZoneHand {
		t.Fatalf("the seeked instant is in %q, want the hand", f139Zone(g, bolt))
	}
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedCost}); err != nil {
		t.Errorf("the seeked card could not be cast for free: %v", err)
	}
}

func TestF139PunisherKarlachSacrificeDrawsTwoAndDrains(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g, me, opp, _, _, ally := f139KarlachBoard(t, "B")
		hand, life := len(me.Hand.Cards), opp.Life
		var offer *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePayUnless && c.Chooser == me.ID {
				offer = c
			}
		}
		if offer == nil {
			effectstest.PassPriorityAroundTable(t, g)
			for _, c := range g.PendingChoices {
				if c != nil && c.Kind == game.PendingChoicePayUnless && c.Chooser == me.ID {
					offer = c
				}
			}
		}
		if offer == nil {
			t.Fatal("Punisher Karlach did not offer the sacrifice with creatures to sacrifice")
		}
		var err error
		if pay {
			err = g.ResolvePayUnlessWithCards(offer.ID, me.ID, true, []uuid.UUID{ally})
		} else {
			err = g.ResolvePayUnless(offer.ID, me.ID, false)
		}
		if err != nil {
			t.Fatalf("answer: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			if g.Battlefield.Contains(ally) || len(me.Hand.Cards) != hand+2 || opp.Life != life-2 {
				t.Errorf("paid: ally on battlefield %v, hand %d -> %d, opponent %d -> %d", g.Battlefield.Contains(ally), hand, len(me.Hand.Cards), life, opp.Life)
			}
		} else if !g.Battlefield.Contains(ally) || len(me.Hand.Cards) != hand || opp.Life != life {
			t.Errorf("declined: something happened (hand %d -> %d, opponent %d -> %d)", hand, len(me.Hand.Cards), life, opp.Life)
		}
	}
}

// Specialize works from the graveyard, and the specialized Karlach returns
// with "can't block".
func TestF139KarlachSpecializesFromTheGraveyardAndComesBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	k := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: k, Name: "Karlach, Raging Tiefling", TypeLine: "Legendary Creature — Tiefling Barbarian", OracleID: f139Karlach,
		ManaCost: "{1}{R}", Power: 2, Toughness: 2, Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
	discard := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Red Card", TypeLine: "Sorcery", ManaCost: "{R}", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
	effectstest.FillPool(me, 6)
	if err := g.ActivateCatalogAbility(me.ID, k, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err != nil {
		t.Fatalf("specialize from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f139Zone(g, k) != game.ZoneBattlefield {
		t.Fatalf("Karlach is in %q, want the battlefield", f139Zone(g, k))
	}
	c := effectstest.LayeredCard(t, g, k)
	if c.Name != "Karlach, Tiefling Berserker" || c.CurrentPower() != 4 {
		t.Errorf("she is %q %d/%d", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	if c.Effective().Restrictions&game.CantBlock == 0 {
		t.Error("the returned Karlach can block")
	}
}
