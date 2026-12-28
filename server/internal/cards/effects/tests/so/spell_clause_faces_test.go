package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// spell_clause_faces_test.go: "a spell with mana value N or less" on a free
// cast describes the spell, so it is judged on the face being cast
// (CR 601.3e, 709.3a, 712.11c, 715.3a), never on the front of the card that
// was exiled. Each card here used to compare the front face only.

const (
	chandraHopesBeacon = "53231b31-fb3c-4b30-bfe9-0ee8e754247b"
	jelevaOracle       = "a014f283-c531-415c-ac00-e6773ea5d64d"
)

// instantCreatureMDFC is an uncatalogued modal DFC: a mana value 1 instant
// front and a mana value 7 creature back.
func instantCreatureMDFC(owner uuid.UUID) game.Card {
	return effectstest.MdfcCard(owner, "", game.LayoutModalDFC,
		game.Face{Name: "Fixture Spark", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}},
		game.Face{Name: "Fixture Titan", TypeLine: "Creature — Giant", ManaCost: "{5}{R}{R}", Colors: []string{"R"}, Power: 7, Toughness: 7})
}

// cheapFrontCostlyBack is the Valki, God of Lies // Tibalt, Cosmic Impostor
// shape: a mana value 2 creature front and a mana value 7 planeswalker back.
func cheapFrontCostlyBack(owner uuid.UUID) game.Card {
	return effectstest.MdfcCard(owner, "", game.LayoutModalDFC,
		game.Face{Name: "Fixture Valki", TypeLine: "Legendary Creature — God", ManaCost: "{1}{B}", Colors: []string{"B"}, Power: 2, Toughness: 1},
		game.Face{Name: "Fixture Tibalt", TypeLine: "Legendary Planeswalker — Tibalt", ManaCost: "{5}{B}{R}", Colors: []string{"B", "R"}, StartingLoyalty: 5})
}

// creatureFrontArtifactBack is the Tergrid, God of Fright // Tergrid's
// Lantern shape.
func creatureFrontArtifactBack(owner uuid.UUID) game.Card {
	return effectstest.MdfcCard(owner, "", game.LayoutModalDFC,
		game.Face{Name: "Fixture God", TypeLine: "Legendary Creature — God", ManaCost: "{2}{B}", Colors: []string{"B"}, Power: 4, Toughness: 5},
		game.Face{Name: "Fixture Lantern", TypeLine: "Legendary Artifact", ManaCost: "{1}{B}", Colors: []string{"B"}})
}

// clauseTable is a catalog table in the active player's main phase.
func clauseTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// onlyFaceCasts checks that the open offer casts id as face `yes`, and
// refuses face `no`.
func onlyFaceCasts(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, no, yes int, targets ...game.TargetRef) {
	t.Helper()
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, id)
	params := func(face int) game.CastSpellParams {
		p := game.CastSpellParams{Face: face, Strict: true, Targets: targets}
		if me.Graveyard.Contains(id) {
			p.AlternativeCost = game.AltCostKeyGrantedCost
		}
		return p
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, id, params(no)); err == nil {
		spell, _ := effectstest.StackCardOf(g, id)
		t.Fatalf("%s (mana value %d) was cast free", spell.Name, spell.ManaValue())
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, id, params(yes)); err != nil {
		t.Fatalf("free cast as face %d: %v", yes, err)
	}
	if spell, ok := effectstest.StackCardOf(g, id); !ok || spell.ActiveFace != yes {
		t.Fatalf("on the stack: %+v, want face %d", spell, yes)
	}
}

// clauseRashmi resolves Rashmi's trigger with `artifacts` artifacts and the
// Treasure, over the given top card of an opponent's library.
func clauseRashmi(t *testing.T, artifacts int, card func(owner uuid.UUID) game.Card) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, opp := clauseTable(t)
	effectstest.B12Push(g, me.ID, "Rashmi and Ragavan", "Legendary Creature — Elf Monkey", "bdef246c-cf66-40a1-aae4-a591846e73ca", 2, 4)
	for i := 0; i < artifacts; i++ {
		effectstest.B12Permanent(g, me.ID, "Trinket", "Artifact")
	}
	c := card(opp.ID)
	g.WithWriteLock(func() { opp.Library.PushTop(c) })
	effectstest.CastCatalogSpell(t, g, "First Spell", "Sorcery", "", nil)
	effectstest.PickPlayerTarget(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, c.InstanceID
}

func TestRashmiCastsFreeOnlyAFaceBelowTheArtifactCount(t *testing.T) {
	g, me, _, id := clauseRashmi(t, 2, cheapFrontCostlyBack)
	onlyFaceCasts(t, g, me, id, 1, 0)
}

// Bonecrusher Giant's mana value is 3, Stomp's is 2: with three artifacts
// only Stomp may be cast free (CR 715.3a).
func TestRashmiOffersAnAdventureBelowTheArtifactCount(t *testing.T) {
	g, me, opp, id := clauseRashmi(t, 2, effectstest.BonecrusherGiant)
	onlyFaceCasts(t, g, me, id, 0, 1, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
}

// clauseRyan attacks with a power 2 Ryan over the given top card.
func clauseRyan(t *testing.T, card func(owner uuid.UUID) game.Card) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ryan := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Ryan Sinclair", OracleID: "6c06e2d5-1473-4ce6-bcf6-10dfbbe5f801",
		TypeLine: "Legendary Creature — Human", Power: 2, Toughness: 2})
	c := card(me.ID)
	g.WithWriteLock(func() { me.Library.PushTop(c) })
	effectstest.DeclareAttack(t, g, opp.ID, ryan)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, c.InstanceID
}

func TestRyanSinclairCastsFreeOnlyAFaceWithinHisPower(t *testing.T) {
	g, me, _, id := clauseRyan(t, cheapFrontCostlyBack)
	onlyFaceCasts(t, g, me, id, 1, 0)
}

func TestRyanSinclairOffersAnAdventureWithinHisPower(t *testing.T) {
	g, me, opp, id := clauseRyan(t, effectstest.BonecrusherGiant)
	onlyFaceCasts(t, g, me, id, 0, 1, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
}

// clauseSplit is an uncatalogued split card of two halves.
func clauseSplit(owner uuid.UUID, left, right game.Face) game.Card {
	c := game.Card{InstanceID: uuid.New(), Layout: game.LayoutSplit, Owner: owner, Controller: owner, Faces: []game.Face{left, right}}
	c.SettleImported()
	return c
}

// A split card's mana value is both halves' in exile (CR 709.4b), and the
// half cast is the spell (CR 709.3a). Kaho's X finds the half, and only it.
func TestKahoCastsTheHalfWhoseManaValueIsX(t *testing.T) {
	g, me, _ := clauseTable(t)
	kaho := effectstest.PushCatalogPermanent(g, me.ID, "Kaho, Minamo Historian", "Legendary Creature — Human Wizard",
		"395a7bd6-7c2d-448e-842c-ca53256d7008", false)
	split := clauseSplit(me.ID,
		game.Face{Name: "Fixture Small", TypeLine: "Instant", ManaCost: "{1}{R}", Colors: []string{"R"}},
		game.Face{Name: "Fixture Large", TypeLine: "Instant", ManaCost: "{4}{U}", Colors: []string{"U"}})
	id := split.InstanceID
	clauseExiledWith(g, kaho, split)
	if err := effectstest.RavB2Activate(t, g, me.ID, kaho, 0, game.ActivateAbilityParams{XValue: 2}, "C", "C"); err != nil {
		t.Fatalf("activate with X=2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	onlyFaceCasts(t, g, me, id, 1, 0)
}

// Collected Conjuring: "sorcery spells with mana value 3 or less".
func TestCollectedConjuringJudgesTheFaceCast(t *testing.T) {
	for _, tc := range []struct {
		name    string
		card    func(owner uuid.UUID) game.Card
		no, yes int
	}{
		{"modal DFC with an expensive back", func(o uuid.UUID) game.Card {
			return effectstest.MdfcCard(o, "", game.LayoutModalDFC,
				game.Face{Name: "Fixture Lesson", TypeLine: "Sorcery", ManaCost: "{1}{R}", Colors: []string{"R"}},
				game.Face{Name: "Fixture Titan", TypeLine: "Creature — Giant", ManaCost: "{5}{R}{R}", Colors: []string{"R"}, Power: 7, Toughness: 7})
		}, 1, 0},
		{"split card with a cheap sorcery half", func(o uuid.UUID) game.Card {
			return clauseSplit(o,
				game.Face{Name: "Fixture Big", TypeLine: "Sorcery", ManaCost: "{4}{R}", Colors: []string{"R"}},
				game.Face{Name: "Fixture Little", TypeLine: "Sorcery", ManaCost: "{1}{G}", Colors: []string{"G"}})
		}, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _ := clauseTable(t)
			card := tc.card(me.ID)
			g.WithWriteLock(func() { me.Library.PushTop(card) })
			effectstest.CastCatalogSpell(t, g, "Collected Conjuring", "Sorcery", "a0a79e9e-38cb-45d8-a7ec-7cf10ef7e5fc", nil)
			effectstest.PassPriorityAroundTable(t, g)
			onlyFaceCasts(t, g, me, card.InstanceID, tc.no, tc.yes)
		})
	}
}

// Spectral Arcanist: "an instant or sorcery spell with mana value less than
// or equal to the number of Spirits you control from a graveyard". With two
// Spirits, Bonecrusher Giant in a graveyard is a creature card and Stomp a
// mana value 2 instant spell.
func TestSpectralArcanistOffersAnAdventure(t *testing.T) {
	g, me, opp := clauseTable(t)
	giant := effectstest.BonecrusherGiant(me.ID)
	g.WithWriteLock(func() { me.Graveyard.PushTop(giant) })
	effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Ghost", TypeLine: "Creature — Spirit", Power: 1, Toughness: 1})
	effectstest.CastFromHandAndResolve(t, g, me, game.Card{InstanceID: uuid.New(), Name: "Spectral Arcanist",
		TypeLine: "Creature — Spirit Wizard", OracleID: "aba60536-ffbd-480c-8e8f-9639bdc53d4b", ManaCost: "{3}{U}",
		Power: 3, Toughness: 2, Colors: []string{"U"}, Owner: me.ID, Controller: me.ID})
	onlyFaceCasts(t, g, me, giant.InstanceID, 0, 1, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
}

// An instant // creature modal DFC is an instant card in the graveyard, and
// its creature face is not an instant or sorcery spell (CR 712.11c).
func TestSpectralArcanistDoesNotCastACreatureBackFace(t *testing.T) {
	g, me, _ := clauseTable(t)
	card := instantCreatureMDFC(me.ID)
	g.WithWriteLock(func() { me.Graveyard.PushTop(card) })
	effectstest.CastFromHandAndResolve(t, g, me, game.Card{InstanceID: uuid.New(), Name: "Spectral Arcanist",
		TypeLine: "Creature — Spirit Wizard", OracleID: "aba60536-ffbd-480c-8e8f-9639bdc53d4b", ManaCost: "{3}{U}",
		Power: 3, Toughness: 2, Colors: []string{"U"}, Owner: me.ID, Controller: me.ID})
	onlyFaceCasts(t, g, me, card.InstanceID, 1, 0)
}

// Chandra, Hope's Beacon +1: "you may cast an instant or sorcery spell from
// among those exiled cards" is Stomp, never Bonecrusher Giant.
func TestChandraHopesBeaconOffersAnAdventure(t *testing.T) {
	g, me, opp := clauseTable(t)
	w := effectstest.PushCatalogPermanent(g, me.ID, "Chandra, Hope's Beacon", "Legendary Planeswalker — Chandra", chandraHopesBeacon, false)
	giant := effectstest.BonecrusherGiant(me.ID)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == w {
				g.Battlefield.Cards[i].Counters = map[string]int{game.CounterLoyalty: 5}
			}
		}
		me.Library.PushTop(giant)
	})
	effectstest.B16Activate(t, g, me.ID, w, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatForTest(g, me, "RRR")
	target := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	if err := g.CastSpell(me.ID, giant.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Fatal("Bonecrusher Giant was cast as an instant or sorcery spell")
	}
	if err := g.CastSpell(me.ID, giant.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true, Face: 1, Targets: target}); err != nil {
		t.Fatalf("cast Stomp from among the exiled cards: %v", err)
	}
}

// clauseExiledWith exiles card, linked to the permanent `source`.
func clauseExiledWith(g *game.Game, source uuid.UUID, card game.Card) {
	g.WithWriteLock(func() {
		src, _ := g.LookupCardForEffect(source)
		card.ExiledWith = game.PermissionCardRef{ID: source, Epoch: src.ObjectEpoch}
		g.Exile.PushTop(card)
	})
}

// Jeleva: "you may cast an instant or sorcery spell from among cards exiled
// with Jeleva without paying its mana cost".
func TestJelevaOffersAnAdventureAndNoCreatureFace(t *testing.T) {
	for _, tc := range []struct {
		name    string
		card    func(owner uuid.UUID) game.Card
		no, yes int
	}{
		{"Bonecrusher Giant", effectstest.BonecrusherGiant, 0, 1},
		{"instant // creature modal DFC", instantCreatureMDFC, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			jeleva := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Jeleva, Nephalia's Scourge", OracleID: jelevaOracle,
				TypeLine: "Legendary Creature — Vampire Wizard", Power: 1, Toughness: 3})
			card := tc.card(me.ID)
			clauseExiledWith(g, jeleva, card)
			effectstest.DeclareAttack(t, g, opp.ID, jeleva)
			effectstest.PassPriorityAroundTable(t, g)
			var targets []game.TargetRef
			if card.Layout == game.LayoutAdventure {
				targets = []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
			}
			onlyFaceCasts(t, g, me, card.InstanceID, tc.no, tc.yes, targets...)
		})
	}
}

// Idol of Endurance: "you may cast a creature spell from among cards exiled
// with this artifact" is Bonecrusher Giant, never Stomp.
func TestIdolOfEnduranceDoesNotCastAnAdventure(t *testing.T) {
	g, me, opp := clauseTable(t)
	idol := effectstest.PushCatalogPermanent(g, me.ID, "Idol of Endurance", "Artifact", "6b946317-8a66-41b7-b902-308784d69b90", false)
	giant := effectstest.BonecrusherGiant(me.ID)
	clauseExiledWith(g, idol, giant)
	effectstest.FloatForTest(g, me, "WW")
	if err := g.ActivateCatalogAbility(me.ID, idol, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, giant.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true, Face: 1,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
		t.Fatal("Stomp was cast free as a creature spell")
	}
	if err := g.CastSpell(me.ID, giant.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast Bonecrusher Giant free: %v", err)
	}
}

// Sunbird's Invocation, X = 2: Stomp is a spell with mana value 2.
func TestSunbirdsInvocationOffersAnAdventure(t *testing.T) {
	g, me, opp := clauseTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Sunbird's Invocation", "Enchantment", effectstest.SunbirdsInvocationOracle, false)
	giant := effectstest.BonecrusherGiant(me.ID)
	g.WithWriteLock(func() { me.Library.PushTop(giant) })
	effectstest.CastSpellWithCost(t, g, "Two Drop", "Sorcery", "", "{1}{R}", nil)
	effectstest.PassPriorityUntilChoice(t, g)
	onlyFaceCasts(t, g, me, giant.InstanceID, 0, 1, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
}

// Chiss-Goria: "you may cast an artifact spell from among them" is the
// artifact back face of a creature card (CR 712.11c).
func TestChissGoriaOffersAnArtifactBackFace(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	chiss := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Chiss-Goria, Forge Tyrant", OracleID: "3f4d1ae1-d5c6-4afb-94c8-8e0ae4891501",
		TypeLine: "Legendary Creature — Dragon", Power: 5, Toughness: 4})
	card := creatureFrontArtifactBack(me.ID)
	g.WithWriteLock(func() { me.Library.PushTop(card) })
	effectstest.DeclareAttack(t, g, opp.ID, chiss)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.FloatForTest(g, me, "BBB")
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Fatal("the creature front was cast as an artifact spell")
	}
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true, Face: 1}); err != nil {
		t.Fatalf("cast the artifact back face: %v", err)
	}
}

// Kylox's Voltstrider: "you may cast an instant or sorcery spell from among
// cards exiled with it", paying for it.
func TestKyloxsVoltstriderCastsOnlyTheInstantFace(t *testing.T) {
	for _, tc := range []struct {
		name    string
		card    func(owner uuid.UUID) game.Card
		no, yes int
	}{
		{"Bonecrusher Giant", effectstest.BonecrusherGiant, 0, 1},
		{"instant // creature modal DFC", instantCreatureMDFC, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			car := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Kylox's Voltstrider", OracleID: "e7b746c8-1b32-42ed-8328-4e16274209d8",
				TypeLine: "Artifact Creature — Vehicle", Power: 4, Toughness: 4})
			card := tc.card(me.ID)
			clauseExiledWith(g, car, card)
			effectstest.DeclareAttack(t, g, opp.ID, car)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPaidCast, card.InstanceID)
			effectstest.FloatForTest(g, me, "RRRRRRR")
			target := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
			if err := effectstest.CastThroughResolutionCast(t, g, me.ID, card.InstanceID, game.CastSpellParams{Face: tc.no, Strict: true}); err == nil {
				t.Fatalf("face %d, not an instant or sorcery, was cast", tc.no)
			}
			p := game.CastSpellParams{Face: tc.yes, Strict: true}
			if card.Layout == game.LayoutAdventure {
				p.Targets = target
			}
			if err := effectstest.CastThroughResolutionCast(t, g, me.ID, card.InstanceID, p); err != nil {
				t.Fatalf("cast face %d: %v", tc.yes, err)
			}
		})
	}
}

// Boiling Rock Rioter: "an Ally spell" is the Ally face, whichever side of
// the card it is.
func TestBoilingRockRioterCastsOnlyTheAllyFace(t *testing.T) {
	ally := game.Face{Name: "Fixture Ally", TypeLine: "Creature — Human Ally", ManaCost: "{R}", Colors: []string{"R"}, Power: 1, Toughness: 1}
	bear := game.Face{Name: "Fixture Bear", TypeLine: "Creature — Bear", ManaCost: "{R}", Colors: []string{"R"}, Power: 2, Toughness: 2}
	for allyFace, faces := range [][2]game.Face{{ally, bear}, {bear, ally}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		rioter := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Boiling Rock Rioter", OracleID: "5193172c-9024-409e-bd9e-0387971d65fe",
			TypeLine: "Creature — Human Rogue Ally", Power: 3, Toughness: 3})
		card := effectstest.MdfcCard(me.ID, "", game.LayoutModalDFC, faces[0], faces[1])
		clauseExiledWith(g, rioter, card)
		effectstest.DeclareAttack(t, g, opp.ID, rioter)
		effectstest.PassPriorityAroundTable(t, g)
		fire := effectstest.PendingItemLabelled(g, "Boiling Rock Rioter — firebending 1", rioter)
		if fire == nil {
			t.Fatal("no firebending trigger")
		}
		effectstest.AnswerTriggerOrderResolvingFirst(t, g, fire.ID)
		effectstest.PassPriorityAroundTable(t, g)
		cast := func(face int) error {
			return g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true, Face: face})
		}
		if err := cast(1 - allyFace); err == nil {
			t.Errorf("Ally on face %d: the Bear was cast as an Ally spell", allyFace)
			continue
		}
		if err := cast(allyFace); err != nil {
			t.Errorf("Ally on face %d: cast it: %v", allyFace, err)
		}
	}
}

// Dragon-Kami's Egg: a hatching card whose back face is the creature may be
// cast as that creature.
func TestDragonKamisEggOffersACreatureBackFace(t *testing.T) {
	g, me, opp := clauseTable(t)
	egg := effectstest.PushCatalogPermanent(g, me.ID, "Dragon-Kami's Egg", "Enchantment Creature — Egg", "c3a46eb3-38d9-4f47-9b71-26c9ea7ef1ce#1", false)
	card := instantCreatureMDFC(me.ID)
	card.Counters = map[string]int{effects.CounterHatching: 1}
	g.WithWriteLock(func() { g.Exile.PushTop(card) })
	effectstest.KillCreature(t, g, me.ID, egg)
	g.RunStateChecksForTest()
	ask := effectstest.AwaitTriggerPrompt(t, g, me.ID)
	if err := g.ResolveTriggerPrompt(ask.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	onlyFaceCasts(t, g, me, card.InstanceID, 0, 1, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
}

// Chandra, Dressed to Kill's -7: "you may cast red spells from among them".
func TestChandraDressedToKillCastsOnlyTheRedFace(t *testing.T) {
	red := game.Face{Name: "Fixture Red", TypeLine: "Creature — Bear", ManaCost: "{R}", Colors: []string{"R"}, Power: 1, Toughness: 1}
	blue := game.Face{Name: "Fixture Blue", TypeLine: "Creature — Bear", ManaCost: "{U}", Colors: []string{"U"}, Power: 1, Toughness: 1}
	for redFace, faces := range [][2]game.Face{{red, blue}, {blue, red}} {
		g, me, _ := clauseTable(t)
		chandra := effectstest.PushCatalogPermanent(g, me.ID, "Chandra, Dressed to Kill", "Legendary Planeswalker — Chandra", "4686f776-2055-470c-bd99-7c4bb32902c0", false)
		g.WithWriteLock(func() { _ = g.AddCounterForEffect(chandra, game.CounterLoyalty, 7) })
		card := effectstest.MdfcCard(me.ID, "", game.LayoutModalDFC, faces[0], faces[1])
		g.WithWriteLock(func() { me.Library.PushTop(card) })
		effectstest.B16Activate(t, g, me.ID, chandra, 2, game.ActivateAbilityParams{})
		effectstest.FloatForTest(g, me, "RU")
		cast := func(face int) error {
			return g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true, Face: face})
		}
		if err := cast(1 - redFace); err == nil {
			t.Errorf("red on face %d: the blue face was cast as a red spell", redFace)
			continue
		}
		if err := cast(redFace); err != nil {
			t.Errorf("red on face %d: cast it: %v", redFace, err)
		}
	}
}
