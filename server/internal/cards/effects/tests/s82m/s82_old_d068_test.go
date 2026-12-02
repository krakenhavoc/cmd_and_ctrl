package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d068_test.go — GAP5 batch d068 (Darksteel, #5605): each test plays
// the real catalog entry through the real cast, activation and trigger paths.
// Tanglewalker is not part of this batch (see the commit message).

const (
	oldD068Surestrike = "bf09b97b-9387-4b94-a3fc-00080881f052"
	oldD068Synod      = "b93383ea-0206-43c4-908e-f424ef4523c3"
	oldD068Tears      = "564ffd21-bffb-488d-a496-cca29f344cdc"
	oldD068Wolf       = "e1fcab73-8a23-43ae-9d8b-9601ffa8663e"
	oldD068Dissector  = "6702fcdb-0b06-4b17-966a-3c5e033c3341"
	oldD068Unforge    = "fa360a9d-3cff-4833-9ce2-b2f53d26127f"
	oldD068Vex        = "fd6ba826-e7b1-4375-8aaf-c3cd3dc7ba07"
	oldD068Boar       = "4641e86f-5370-4b25-bd76-07bea856c032"
	oldD068Wand       = "b4931b44-815e-40b5-b239-682d350f3347"
	oldD068Cancel     = "7d00fb28-ea6c-49a9-b4af-ffb38860a9a7"
)

func TestOldD068CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD068Surestrike: "Surestrike Trident", oldD068Synod: "Synod Artificer", oldD068Tears: "Tears of Rage",
		oldD068Wolf: "Tel-Jilad Wolf", oldD068Dissector: "Thought Dissector", oldD068Unforge: "Unforge",
		oldD068Vex: "Vex", oldD068Boar: "Vulshok War Boar", oldD068Wand: "Wand of the Elements",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- Tears of Rage ---

func TestOldD068TearsOfRagePumpsEveryAttackerByTheirCountThenSacrificesThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 3, 3)
	home := effectstest.B12Creature(g, me.ID, "Bear C", "Creature — Bear", 2, 2)
	// Not during the declare attackers step: refused.
	effectstest.AdvanceToMain(t, g)
	early := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: early, Name: "Tears of Rage", TypeLine: "Instant", OracleID: oldD068Tears, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, early, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("Tears of Rage was cast in the main phase")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{a, b} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	if err := g.CastSpell(me.ID, early, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("Tears of Rage during the declare attackers step: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, a); p != 4 {
		t.Errorf("attacker A has power %d, want 2 + 2", p)
	}
	if p := effectstest.EffectivePower(t, g, b); p != 5 {
		t.Errorf("attacker B has power %d, want 3 + 2", p)
	}
	if p := effectstest.EffectivePower(t, g, home); p != 2 {
		t.Errorf("the creature that stayed home has power %d, want 2", p)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.MonSettle(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("an attacking creature survived to the end step")
	}
	if !g.Battlefield.Contains(home) {
		t.Error("the creature that did not attack was sacrificed")
	}
	if opp.Life != 40-9 {
		t.Errorf("the opponent is at %d, want the 4 + 5 combat damage dealt (31)", opp.Life)
	}
}

// --- Wand of the Elements ---

func TestOldD068WandMakesAnElementalForAnIslandOrAMountain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	wand := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Wand of the Elements", OracleID: oldD068Wand, TypeLine: "Artifact"})
	island := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	mountain := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	if err := g.ActivateCatalogAbility(me.ID, wand, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{mountain}}); err == nil {
		t.Fatal("a Mountain paid for the Island ability")
	}
	effectstest.ApaActivate(t, g, me, wand, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{island}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(island) {
		t.Fatal("the Island was not sacrificed")
	}
	count := func(power int, flying bool, color string) int {
		n := 0
		g.ReadSnapshot(func() {
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Elemental") && c.Power == power &&
					c.HasColorWord(color) && effectstest.EffectiveHasKeyword(&c, "flying") == flying {
					n++
				}
			}
		})
		return n
	}
	if got := count(2, true, "U"); got != 1 {
		t.Errorf("%d blue 2/2 flying Elementals, want 1", got)
	}
	// The Wand is tapped now; untap it for the second ability.
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, wand).Tapped = false })
	effectstest.ApaActivate(t, g, me, wand, 1, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{mountain}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := count(3, false, "R"); got != 1 {
		t.Errorf("%d red 3/3 Elementals, want 1", got)
	}
}

// --- Tel-Jilad Wolf ---

func TestOldD068WolfGetsPlusThreeWhenAnArtifactCreatureBlocksIt(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		want           int
	}{
		{"an artifact creature", "Artifact Creature — Golem", 5},
		{"a nonartifact creature", "Creature — Bear", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			wolf := effectstest.B12Push(g, me.ID, "Tel-Jilad Wolf", "Creature — Wolf", oldD068Wolf, 2, 2)
			blocker := effectstest.B12Creature(g, opp.ID, "Blocker", tc.typeLine, 1, 6)
			effectstest.Mrd3BlockedBy(t, g, opp.ID, wolf, blocker)
			effectstest.PassPriorityAroundTable(t, g)
			if p := effectstest.EffectivePower(t, g, wolf); p != tc.want {
				t.Errorf("the Wolf has power %d, want %d", p, tc.want)
			}
		})
	}
}

// --- Vulshok War Boar ---

func TestOldD068BoarIsSacrificedUnlessYouSacrificeAnArtifact(t *testing.T) {
	for _, tc := range []struct {
		name      string
		artifacts int
		answer    int // -1: not asked
		wantBoar  bool
	}{
		{"no artifact to give", 0, -1, false},
		{"sacrifices an artifact", 2, 0, true},
		{"sacrifices the Boar instead", 1, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			var rocks []uuid.UUID
			for i := 0; i < tc.artifacts; i++ {
				rocks = append(rocks, effectstest.B12Permanent(g, me.ID, "Rock", "Artifact"))
			}
			boar := effectstest.CastAndResolveCreature(t, g, "Vulshok War Boar", "Creature — Boar Beast", oldD068Boar)
			effectstest.PassPriorityAroundTable(t, g)
			if tc.answer >= 0 {
				effectstest.AnswerOptionPick(t, g, me.ID, tc.answer)
				if tc.answer == 0 {
					effectstest.AnswerChooseCards(t, g, me.ID, rocks[0])
				}
				effectstest.PassPriorityAroundTable(t, g)
			}
			if got := g.Battlefield.Contains(boar); got != tc.wantBoar {
				t.Errorf("the Boar is on the battlefield: %v, want %v", got, tc.wantBoar)
			}
			if tc.answer == 0 && g.Battlefield.Contains(rocks[0]) {
				t.Error("the chosen artifact was not sacrificed")
			}
		})
	}
}

// --- Surestrike Trident ---

func TestOldD068TridentGivesFirstStrikeAndAPowerDamageAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	trident := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Surestrike Trident", OracleID: oldD068Surestrike, TypeLine: "Artifact — Equipment"})
	bearer := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bearer", "", 3, 3))
	foe := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("Foe", "", 2, 2))
	effectstest.ApaMana(me, "C", "C", "C", "C")
	effectstest.ApaActivate(t, g, me, trident, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bearer)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bearer, "first strike") {
		t.Fatal("the equipped creature does not have first strike")
	}
	if err := g.ActivateCatalogAbility(me.ID, bearer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(foe)}); err == nil {
		t.Fatal("a creature was a legal target for the granted ability")
	}
	effectstest.ApaActivate(t, g, me, bearer, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 37 {
		t.Errorf("the opponent is at %d, want 37 (damage equal to the bearer's power 3)", opp.Life)
	}
	if !effectstest.ApaLive(g, bearer).Tapped {
		t.Error("the equipped creature did not tap as part of the cost")
	}
	if got := effectstest.ApaLive(g, trident).AttachedTo.ID; got != uuid.Nil {
		t.Error("the Trident is still attached after it was unattached as a cost")
	}
	if effectstest.HasEffectiveKeyword(t, g, bearer, "first strike") {
		t.Error("the creature kept first strike after the Trident came off")
	}
}

// --- Unforge ---

func TestOldD068UnforgeDestroysEquipmentAndHurtsItsHostOnlyWhenAttached(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 2, 3)
	worn := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Worn Sword", TypeLine: "Artifact — Equipment"})
	loose := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Loose Sword", TypeLine: "Artifact — Equipment"})
	artifact := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, worn).AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
	})
	if err := effectstest.CastCatalogSpellErr(t, g, "Unforge", "Instant", oldD068Unforge, effectstest.CardRefs(artifact)); err == nil {
		t.Fatal("a non-Equipment artifact was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Unforge", "Instant", oldD068Unforge, effectstest.CardRefs(loose))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(loose) {
		t.Error("the unattached Equipment was not destroyed")
	}
	if got := effectstest.ApaLive(g, host).DamageMarked; got != 0 {
		t.Errorf("a creature was dealt %d damage though the Equipment was attached to nothing", got)
	}
	effectstest.CastCatalogSpell(t, g, "Unforge", "Instant", oldD068Unforge, effectstest.CardRefs(worn))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(worn) {
		t.Error("the attached Equipment was not destroyed")
	}
	if got := effectstest.ApaLive(g, host).DamageMarked; got != 2 {
		t.Errorf("the host was dealt %d damage, want 2", got)
	}
}

// --- Synod Artificer ---

func TestOldD068SynodArtificerTapsAndUntapsXNoncreatureArtifacts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mage := effectstest.B12Push(g, me.ID, "Synod Artificer", "Creature — Vedalken Artificer", oldD068Synod, 1, 2)
	r1 := effectstest.B12Permanent(g, me.ID, "Rock 1", "Artifact")
	r2 := effectstest.B12Permanent(g, opp.ID, "Rock 2", "Artifact")
	golem := effectstest.B12Creature(g, opp.ID, "Golem", "Artifact Creature — Golem", 2, 2)
	effectstest.ApaMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, mage, 0, game.ActivateAbilityParams{Strict: true, XValue: 1, Targets: effectstest.CardRefs(golem)}); err == nil {
		t.Fatal("an artifact creature was a legal target")
	}
	effectstest.ApaActivate(t, g, me, mage, 0, game.ActivateAbilityParams{XValue: 2, Targets: effectstest.CardRefs(r1, r2)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.ApaLive(g, r1).Tapped || !effectstest.ApaLive(g, r2).Tapped {
		t.Fatal("the two target artifacts are not both tapped")
	}
	if effectstest.ApaLive(g, golem).Tapped {
		t.Error("an untargeted artifact creature was tapped")
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, mage).Tapped = false })
	effectstest.ApaMana(me, "C")
	effectstest.ApaActivate(t, g, me, mage, 1, game.ActivateAbilityParams{XValue: 1, Targets: effectstest.CardRefs(r2)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ApaLive(g, r2).Tapped {
		t.Error("the untap ability did not untap its target")
	}
	if !effectstest.ApaLive(g, r1).Tapped {
		t.Error("an untargeted artifact was untapped")
	}
}

// --- Vex ---

func TestOldD068VexCountersASpellAndItsControllerMayDraw(t *testing.T) {
	for _, draw := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		effectstest.AdvanceToMain(t, g)
		victim := effectstest.CastFromHandForTest(t, g, me, "Plain Instant", "Instant", "", "", game.CastSpellParams{})
		effectstest.FloatForTest(g, opp, "CU U")
		vex := effectstest.CastFromHandForTest(t, g, opp, "Vex", "Instant", "{2}{U}", oldD068Vex,
			game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(victim)})
		_ = vex
		before := len(me.Hand.Cards)
		oppBefore := len(opp.Hand.Cards)
		effectstest.PassPriorityAroundTable(t, g)
		if !me.Graveyard.Contains(victim) {
			t.Fatal("the targeted spell was not countered")
		}
		effectstest.AnswerMayChoice(t, g, me.ID, draw)
		effectstest.PassPriorityAroundTable(t, g)
		want := before
		if draw {
			want++
		}
		if len(me.Hand.Cards) != want {
			t.Errorf("draw=%v: the spell's controller has %d cards, want %d", draw, len(me.Hand.Cards), want)
		}
		if len(opp.Hand.Cards) != oppBefore {
			t.Errorf("draw=%v: the caster's hand changed", draw)
		}
	}
}

// --- Thought Dissector ---

func TestOldD068ThoughtDissectorStopsAtTheFirstArtifactAndTakesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	dissector := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Thought Dissector", OracleID: oldD068Dissector, TypeLine: "Artifact"})
	opp.Library.Cards = nil
	// Pushed to the bottom one after another, so the first is the top: two spells,
	// the artifact, then a card that must stay.
	first := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "First", TypeLine: "Sorcery"})
	second := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Second", TypeLine: "Sorcery"})
	prize := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Prize Rock", TypeLine: "Artifact"})
	below := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Below", TypeLine: "Sorcery"})
	effectstest.ApaMana(me, "C", "C", "C", "C", "C")
	effectstest.ApaActivate(t, g, me, dissector, 0, game.ActivateAbilityParams{XValue: 5, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(prize) {
		t.Fatal("the artifact card did not enter the battlefield")
	}
	if got := effectstest.ApaLive(g, prize).Controller; got != me.ID {
		t.Errorf("the artifact is controlled by %v, want the activator", got)
	}
	if g.Battlefield.Contains(dissector) {
		t.Error("the Dissector was not sacrificed after revealing an artifact")
	}
	if !opp.Graveyard.Contains(first) || !opp.Graveyard.Contains(second) {
		t.Error("the other revealed cards did not go to the graveyard")
	}
	if !effectstest.InLibrary(g, opp.ID, below) {
		t.Error("the card below the artifact was revealed")
	}
}

func TestOldD068ThoughtDissectorStopsAtXCardsWhenNoArtifactShowsUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	dissector := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Thought Dissector", OracleID: oldD068Dissector, TypeLine: "Artifact"})
	opp.Library.Cards = nil
	first := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "First", TypeLine: "Sorcery"})
	second := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Second", TypeLine: "Sorcery"})
	third := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Third", TypeLine: "Sorcery"})
	deep := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Deep Rock", TypeLine: "Artifact"})
	effectstest.ApaMana(me, "C", "C", "C")
	effectstest.ApaActivate(t, g, me, dissector, 0, game.ActivateAbilityParams{XValue: 3, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dissector) {
		t.Error("the Dissector was sacrificed though no artifact was revealed")
	}
	for name, id := range map[string]uuid.UUID{"First": first, "Second": second, "Third": third} {
		if !opp.Graveyard.Contains(id) {
			t.Errorf("%s was revealed and should be in the graveyard", name)
		}
	}
	if g.Battlefield.Contains(deep) || opp.Graveyard.Contains(deep) {
		t.Error("the fourth card was revealed with X = 3")
	}
}
