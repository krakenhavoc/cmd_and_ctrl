package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Morningtide gap batch d061 (S82 OLD, #5592).

const (
	oldD061Gorger    = "42a7daf1-59a9-4e85-a664-47061758e748"
	oldD061Tracer    = "532ff38d-bf52-4e99-bf1c-254074e4d625"
	oldD061Pie       = "bb4107f8-817c-43b2-b64c-f3b4c64eb3f0"
	oldD061Slabs     = "b8780f7b-3093-4509-9cb9-afa9c5f218fa"
	oldD061Sunflare  = "0391691f-6708-481a-93a5-6677e6fa2ff3"
	oldD061Exemplar  = "bb9ed5c8-0437-4705-9133-9863786e6af8"
	oldD061Revenge   = "0a0be326-643f-449f-a7ff-13b5ae569f20"
	oldD061Ash       = "4c0fa2f9-721e-45ac-ad74-68ad2523c658"
	oldD061Armaments = "a671f8ca-1177-4511-9d51-ca4ff12a5104"
)

func TestOldD061CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD061Gorger: "Sensation Gorger", oldD061Tracer: "Sigil Tracer", oldD061Pie: "Squeaking Pie Grubfellows",
		oldD061Slabs: "Stomping Slabs", oldD061Sunflare: "Sunflare Shaman", oldD061Exemplar: "Supreme Exemplar",
		oldD061Revenge: "Titan's Revenge", oldD061Ash: "Unstoppable Ash", oldD061Armaments: "Veteran's Armaments",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD061Kinship runs my upkeep with `top` seeded on my library and returns the
// reveal prompt, nil when the kinship look did not offer one.
func oldD061Kinship(t *testing.T, g *game.Game, me *game.Player, top, topType string) *game.PendingChoice {
	t.Helper()
	effectstest.SeedLibraryTop(me, top, topType, "{G}")
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	return effectstest.LatestChooseCardsFor(g, me.ID)
}

func oldD061Reveal(t *testing.T, g *game.Game, me *game.Player, p *game.PendingChoice) {
	t.Helper()
	if p == nil || len(p.ChooseCards) != 1 {
		t.Fatalf("no reveal offer: %+v", p)
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{p.ChooseCards[0]}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldD061KinshipOffersNothingForACardThatSharesNoType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Squeaking Pie Grubfellows", "Creature — Goblin Shaman", oldD061Pie, 3, 2)
	opp := g.Seats[1]
	oldB071Hand(opp, game.Card{Name: "Card A", TypeLine: "Sorcery"})
	if p := oldD061Kinship(t, g, me, "Bear", "Creature — Bear"); p != nil {
		t.Errorf("offered a reveal for a card with no shared type: %+v", p)
	}
	if opp.Graveyard.Size() != 0 || effectstest.LatestChooseCardsFor(g, opp.ID) != nil {
		t.Error("an opponent was made to discard without a reveal")
	}
}

func TestOldD061KinshipCanBeDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Squeaking Pie Grubfellows", "Creature — Goblin Shaman", oldD061Pie, 3, 2)
	opp := g.Seats[1]
	p := oldD061Kinship(t, g, me, "Goblin Scout", "Creature — Goblin Scout")
	if p == nil {
		t.Fatal("no offer")
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Size() != 0 || effectstest.LatestChooseCardsFor(g, opp.ID) != nil {
		t.Error("an opponent was made to discard though the card was not revealed")
	}
}

func TestOldD061GorgerWheelsEveryoneToFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Sensation Gorger", "Creature — Goblin Shaman", oldD061Gorger, 2, 2)
	for _, p := range g.Seats {
		for i := 0; i < 6; i++ {
			effectstest.SeedLibraryTop(p, "Filler", "Creature — Bear", "{G}")
		}
	}
	oldD061Reveal(t, g, me, oldD061Kinship(t, g, me, "Goblin", "Creature — Goblin"))
	for i, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if p.Hand.Size() != 4 {
			t.Errorf("seat %d holds %d cards, want 4", i, p.Hand.Size())
		}
	}
}

func TestOldD061PieMakesEachOpponentDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	opp := g.Seats[1]
	effectstest.B12Push(g, me.ID, "Squeaking Pie Grubfellows", "Creature — Goblin Shaman", oldD061Pie, 3, 2)
	oldB071Hand(opp, game.Card{Name: "Card A", TypeLine: "Sorcery"})
	oldB071Hand(opp, game.Card{Name: "Card B", TypeLine: "Sorcery"})
	oldD061Reveal(t, g, me, oldD061Kinship(t, g, me, "Goblin", "Creature — Goblin"))
	c := effectstest.LatestChooseCardsFor(g, opp.ID)
	if c == nil {
		t.Fatal("the opponent was not asked to discard")
	}
	hand, grave := opp.Hand.Size(), opp.Graveyard.Size()
	if err := g.ResolveChooseCards(c.ID, opp.ID, []uuid.UUID{c.ChooseCards[0]}); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if opp.Hand.Size() != hand-1 || opp.Graveyard.Size() != grave+1 {
		t.Errorf("opponent hand %d, graveyard %d, want %d and %d", opp.Hand.Size(), opp.Graveyard.Size(), hand-1, grave+1)
	}
}

func TestOldD061SunflareShamanHurtsTheTargetAndItselfForTheElementalsInYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sun := effectstest.B12Push(g, me.ID, "Sunflare Shaman", "Creature — Elemental Shaman", oldD061Sunflare, 2, 4)
	oldB071Grave(me, game.Card{Name: "Fire Elemental", TypeLine: "Creature — Elemental"})
	oldB071Grave(me, game.Card{Name: "Another Elemental", TypeLine: "Creature — Elemental"})
	oldB071Grave(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear"})
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{R}{R}")
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, sun, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-2)
	}
	if c := effectstest.FindBattlefieldCardByID(g, sun); c == nil || c.DamageMarked != 2 {
		t.Errorf("the Shaman: %+v, want 2 damage on it", c)
	}
}

func TestOldD061SupremeExemplarIsSacrificedWithoutAnotherElemental(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.CastCatalogSpell(t, g, "Supreme Exemplar", "Creature — Elemental", oldD061Exemplar, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardByID(g, id); c != nil {
		t.Errorf("the Exemplar stayed with no Elemental to exile: %+v", c)
	}
	if !me.Graveyard.Contains(id) {
		t.Error("the Exemplar is not in the graveyard")
	}
}

func TestOldD061SupremeExemplarExilesAnElementalAndReturnsItWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	elem := effectstest.B12Push(g, me.ID, "Sprite", "Creature — Elemental", "", 1, 1)
	id := effectstest.CastCatalogSpell(t, g, "Supreme Exemplar", "Creature — Elemental", oldD061Exemplar, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCardsFor(g, me.ID)
	if p == nil {
		t.Fatal("no champion prompt")
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{elem}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardByID(g, id) == nil || !g.Exile.Contains(elem) {
		t.Fatal("the Exemplar did not stay with the Elemental exiled")
	}
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(id) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldByName(g, "Sprite") == uuid.Nil {
		t.Errorf("the championed Elemental did not return; exile has it: %v, exemplar on bf %v", g.Exile.Contains(elem), effectstest.FindBattlefieldCardByID(g, id) != nil)
	}
}

func TestOldD061UnstoppableAshChampionsATreefolkOrAWarrior(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	warrior := effectstest.B12Push(g, me.ID, "Hill Warrior", "Creature — Human Warrior", "", 2, 2)
	id := effectstest.CastCatalogSpell(t, g, "Unstoppable Ash", "Creature — Treefolk Warrior", oldD061Ash, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCardsFor(g, me.ID)
	if p == nil || len(p.ChooseCards) != 1 || p.ChooseCards[0] != warrior {
		t.Fatalf("champion offered %+v, want only the Warrior", p)
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{warrior}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardByID(g, id) == nil || !g.Exile.Contains(warrior) {
		t.Error("the Ash did not stay with the Warrior exiled")
	}
}

func TestOldD061SigilTracerCopiesASpellByTappingTwoWizards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tracer := effectstest.B12Push(g, me.ID, "Sigil Tracer", "Creature — Merfolk Wizard", oldD061Tracer, 2, 2)
	wiz := effectstest.B12Push(g, me.ID, "Apprentice", "Creature — Human Wizard", "", 1, 1)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	bolt := effectstest.CastCopyTarget(t, g, me, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	effectstest.AddPool(t, g, me.ID, "{C}{U}")
	if err := g.ActivateCatalogAbility(me.ID, tracer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bolt), TapIDs: []uuid.UUID{bear, wiz}}); err == nil {
		t.Fatal("tapped a Bear as one of the two Wizards")
	}
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, tracer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bolt), TapIDs: []uuid.UUID{tracer, wiz}}); err != nil {
		t.Fatalf("copy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 3; i++ {
		if p := effectstest.CopyPromptFor(g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 6 {
		t.Errorf("the opponent lost %d, want 6 (the bolt and its copy)", got)
	}
}

func oldD061RunRevenge(t *testing.T, mine, theirs string, wantHand bool) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	oldB456TopCard(me, "My Card", mine)
	oldB456TopCard(opp, "Their Card", theirs)
	id := oldB071Hand(me, game.Card{Name: "Titan's Revenge", TypeLine: "Sorcery", ManaCost: "{X}{R}{R}", OracleID: oldD061Revenge})
	effectstest.FloatMana(t, g, me, "{R}{R}{R}{R}")
	life := opp.Life
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	oldB456Clash(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("opponent life %d -> %d, want -2", life, opp.Life)
	}
	if got := me.Hand.Contains(id); got != wantHand {
		t.Errorf("Titan's Revenge in hand: %v, want %v (graveyard %v)", got, wantHand, me.Graveyard.Contains(id))
	}
}

func TestOldD061TitansRevengeReturnsToHandOnlyOnAWonClash(t *testing.T) {
	oldD061RunRevenge(t, "{3}{R}{R}", "{U}", true)
	oldD061RunRevenge(t, "{U}", "{3}{R}{R}", false)
}

func oldD061RunSlabs(t *testing.T, seedNamesake bool) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 9; i++ {
		effectstest.SeedLibraryTop(me, "Filler", "Creature — Bear", "{G}")
	}
	if seedNamesake {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Stomping Slabs", TypeLine: "Sorcery", ManaCost: "{2}{R}", Owner: me.ID, Controller: me.ID})
	}
	size := me.Library.Size()
	id := oldB071Hand(me, game.Card{Name: "Stomping Slabs", TypeLine: "Sorcery", ManaCost: "{2}{R}", OracleID: oldD061Slabs})
	effectstest.FloatMana(t, g, me, "{R}{R}{R}")
	life := opp.Life
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePutInLibrary, me.ID); c != nil {
		if err := g.ResolvePutInLibrary(c.ID, me.ID, c.ScryCards, nil); err != nil {
			t.Fatalf("order the pile: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	} else {
		t.Fatalf("the pile was not offered for ordering: %+v", g.PendingChoices)
	}
	if me.Library.Size() != size {
		t.Errorf("library %d cards, want %d: the seven revealed cards go to the bottom", me.Library.Size(), size)
	}
	if seedNamesake {
		if opp.Life != life-7 {
			t.Errorf("opponent life %d -> %d, want -7 for the namesake", life, opp.Life)
		}
		if bottom := me.Library.Cards[0]; bottom.Name == "Filler" && me.Library.Size() > 0 {
			// the bottom seven include the namesake somewhere
			found := false
			for i := 0; i < 7; i++ {
				if me.Library.Cards[i].Name == "Stomping Slabs" {
					found = true
				}
			}
			if !found {
				t.Error("the namesake is not among the seven cards on the bottom")
			}
		}
	} else if opp.Life != life {
		t.Errorf("opponent life %d -> %d, want no damage without the namesake", life, opp.Life)
	}
}

func TestOldD061StompingSlabsBottomsSevenAndOnlyBurnsForItsNamesake(t *testing.T) {
	oldD061RunSlabs(t, false)
	oldD061RunSlabs(t, true)
}

func TestOldD061VeteransArmamentsAttachesToAnEnteringSoldier(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	eq := effectstest.B12Push(g, me.ID, "Veteran's Armaments", "Kindred Artifact — Soldier Equipment", oldD061Armaments, 0, 0)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, eq, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Log("equip with no creature offered")
	}
	soldier := effectstest.EnterFromHand(t, g, me.ID, "Footman", "Creature — Human Soldier", "")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	card := effectstest.FindBattlefieldCardByID(g, eq)
	if card == nil || card.AttachedTo.ID != soldier {
		t.Fatalf("the Equipment is not attached to the Soldier: %+v", card)
	}
}

func TestOldD061VeteransArmamentsGrantsAPumpPerAttackingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	me := g.Seats[0]
	eq := effectstest.B12Push(g, me.ID, "Veteran's Armaments", "Kindred Artifact — Soldier Equipment", oldD061Armaments, 0, 0)
	a := effectstest.B12Push(g, me.ID, "Footman", "Creature — Human Soldier", "", 1, 1)
	b := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(eq, game.TargetRef{Kind: game.TargetCard, ID: a}); err != nil {
			t.Errorf("attach: %v", err)
		}
	})
	effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, a); p != 3 || tough != 3 {
		t.Errorf("the equipped Soldier is %d/%d, want 3/3 (+2/+2 for two attackers)", p, tough)
	}
	if p, tough := effectstest.PtOf(t, g, b); p != 2 || tough != 2 {
		t.Errorf("the other attacker is %d/%d, want 2/2", p, tough)
	}
}
