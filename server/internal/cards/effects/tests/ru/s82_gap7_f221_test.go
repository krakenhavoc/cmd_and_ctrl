package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f221_test.go — the schemes of GAP7 batch f221 (Archenemy: Nicol
// Bolas; seam S7-19, ADR 0231, #6479). Each test plays the real entry: the
// archenemy's precombat main phase begins and the top scheme is set in motion
// (CR 904.9); its abilities work from the command zone.

var (
	f221Nothing   = effectstest.SchemeFixture{Oracle: "0d239f58-d71d-4fdc-823d-d61bb7762389", Name: "Nothing Can Stop Me Now", Ongoing: true}
	f221Blood     = effectstest.SchemeFixture{Oracle: "147895ee-c438-4ebb-bf3c-a5ab522fd3fc", Name: "Only Blood Ends Your Nightmares"}
	f221Realms    = effectstest.SchemeFixture{Oracle: "1b2b25fa-cf36-48ae-8731-20af8407b27f", Name: "Realms Befitting My Majesty"}
	f221Roots     = effectstest.SchemeFixture{Oracle: "16221a43-f6f7-4a76-93bc-cc3d3c367d75", Name: "Roots of All Evil"}
	f221Rotted    = effectstest.SchemeFixture{Oracle: "5056d7df-aebf-4a2b-b782-05a630302759", Name: "Rotted Ones, Lay Siege"}
	f221Surrender = effectstest.SchemeFixture{Oracle: "fafc6079-e6a7-40b9-bbfb-d78c9fc5fda2", Name: "Surrender Your Thoughts"}
	f221Dead      = effectstest.SchemeFixture{Oracle: "befbbcf1-b295-43f5-a4b6-f12ed505692c", Name: "The Dead Shall Serve"}
	f221Flammable = effectstest.SchemeFixture{Oracle: "7d85ea1a-04ac-4b24-a1d4-d8fdb6cfd0dd", Name: "The Fate of the Flammable"}
	f221Guardian  = effectstest.SchemeFixture{Oracle: "56050889-6486-4a13-a2a2-0516494c7814", Name: "The Iron Guardian Stirs"}
	f221Pieces    = effectstest.SchemeFixture{Oracle: "4cc50de7-be1c-4669-82f1-2de7725cbbeb", Name: "The Pieces Are Coming Together"}
)

func TestF221SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f221Nothing, f221Blood, f221Realms, f221Roots, f221Rotted,
		f221Surrender, f221Dead, f221Flammable, f221Guardian, f221Pieces} {
		spec, ok := effects.Lookup(fx.Oracle)
		if !ok {
			t.Errorf("%s is not registered", fx.Name)
			continue
		}
		if spec.Name != fx.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", fx.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f221InMotion(t *testing.T, fx effectstest.SchemeFixture) (*game.Game, *game.Player) {
	t.Helper()
	g, arch := effectstest.NewSchemeGame(t, fx)
	effectstest.AdvanceToMain(t, g)
	if !effectstest.SchemeFaceUp(g, arch, fx.Oracle) {
		t.Fatalf("%s was not set in motion as the precombat main phase began", fx.Name)
	}
	return g, arch
}

func f221Settle(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
}

func f221Opponents(g *game.Game, arch *game.Player) []*game.Player {
	var out []*game.Player
	for _, p := range g.Seats {
		if p.ID != arch.ID {
			out = append(out, p)
		}
	}
	return out
}

func f221Tokens(g *game.Game, name string, controller uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == name && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

// f221AnswerTargets answers every target prompt the archenemy gets.
func f221AnswerTargets(t *testing.T, g *game.Game, who uuid.UUID, card, player uuid.UUID) {
	t.Helper()
	for i := 0; i < 8; i++ {
		var c *game.PendingChoice
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoicePickTarget && pc.Chooser == who {
				c = pc
				break
			}
		}
		if c == nil {
			return
		}
		ref := game.TargetRef{Kind: game.TargetPlayer, ID: player}
		if len(c.PickTargetPlayers) == 0 {
			ref = game.TargetRef{Kind: game.TargetCard, ID: card}
		}
		if err := g.ResolvePickTarget(c.ID, who, ref); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
}

func f221AnswerOption(t *testing.T, g *game.Game, chooser uuid.UUID, label string) {
	t.Helper()
	c := effectstest.LatestOptionPickFor(g, chooser)
	if c == nil {
		t.Fatalf("no option pick for %s", chooser)
	}
	for i, opt := range c.PickOptions {
		if opt.Label == label {
			if err := g.ResolveOptionPick(c.ID, chooser, i); err != nil {
				t.Fatalf("ResolveOptionPick(%q): %v", label, err)
			}
			return
		}
	}
	t.Fatalf("no option %q offered", label)
}

// --- Nothing Can Stop Me Now ---------------------------------------------

func TestF221NothingCanStopMeNowPreventsOneFromOpponentsOnly(t *testing.T) {
	g, arch := f221InMotion(t, f221Nothing)
	f221Settle(t, g)
	opp := f221Opponents(g, arch)[0]
	theirs := effectstest.SeedBear(g, opp.ID)
	mine := effectstest.SeedBear(g, arch.ID)
	life := arch.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(theirs, arch.ID, 3); err != nil {
			t.Errorf("damage: %v", err)
		}
	})
	if got := life - arch.Life; got != 2 {
		t.Errorf("an opponent's source dealt %d, want 2 (3, prevent 1)", got)
	}
	life = arch.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(mine, arch.ID, 3); err != nil {
			t.Errorf("damage: %v", err)
		}
	})
	if got := life - arch.Life; got != 3 {
		t.Errorf("your own source dealt %d, want 3 (nothing prevented)", got)
	}
	// Damage to an opponent is not prevented.
	oLife := opp.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(theirs, opp.ID, 3); err != nil {
			t.Errorf("damage: %v", err)
		}
	})
	if got := oLife - opp.Life; got != 3 {
		t.Errorf("damage to an opponent was changed: %d", got)
	}
}

func TestF221NothingCanStopMeNowAbandonedAtEndStepAfterFiveDamage(t *testing.T) {
	g, arch := f221InMotion(t, f221Nothing)
	f221Settle(t, g)
	theirs := effectstest.SeedBear(g, f221Opponents(g, arch)[0].ID)
	// Two hits of 3 get through as 2 each: 4 damage dealt, under five.
	for range 2 {
		g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(theirs, arch.ID, 3) })
	}
	effectstest.AdvanceToEndStep(t, g)
	f221Settle(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f221Nothing.Oracle) {
		t.Fatal("abandoned with only 4 damage dealt")
	}
}

func TestF221NothingCanStopMeNowAbandonedWithFiveOrMoreDamage(t *testing.T) {
	g, arch := f221InMotion(t, f221Nothing)
	f221Settle(t, g)
	id := effectstest.SchemeID(g, arch, f221Nothing.Oracle)
	theirs := effectstest.SeedBear(g, f221Opponents(g, arch)[0].ID)
	for range 2 {
		g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(theirs, arch.ID, 4) })
	}
	// 3 + 3 = 6 damage dealt this turn: at the end step it is abandoned.
	effectstest.AdvanceToEndStep(t, g)
	f221Settle(t, g)
	if effectstest.SchemeFaceUp(g, arch, f221Nothing.Oracle) {
		t.Fatal("the scheme was not abandoned after 6 damage")
	}
	if bottom := arch.SchemeDeckCards(); len(bottom) == 0 || bottom[0].InstanceID != id {
		t.Error("the abandoned scheme is not on the bottom of the scheme deck")
	}
}

// --- Only Blood Ends Your Nightmares -------------------------------------

func TestF221OnlyBloodEdictThenDiscardForThoseWhoDidNot(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Blood)
	opps := f221Opponents(g, arch)
	a, b, c := opps[0], opps[1], opps[2]
	aBear := effectstest.SeedBear(g, a.ID)
	cBear := effectstest.SeedBear(g, c.ID)
	handB, handA := b.Hand.Size(), a.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	f221Settle(t, g)
	effectstest.AnswerSacrifice(t, g, a.ID, aBear)
	effectstest.AnswerSacrifice(t, g, c.ID, cBear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DiscardOwed(g, b.ID); got != 2 {
		t.Fatalf("the opponent with no creature owes %d discards, want 2", got)
	}
	effectstest.DiscardFromHand(t, g, b.ID)
	if g.Battlefield.Contains(aBear) || g.Battlefield.Contains(cBear) {
		t.Error("an opponent kept the creature they should have sacrificed")
	}
	if got := b.Hand.Size(); got != handB-2 {
		t.Errorf("the opponent with no creature: hand %d, want %d", got, handB-2)
	}
	if got := a.Hand.Size(); got != handA {
		t.Errorf("an opponent who sacrificed discarded: hand %d, want %d", got, handA)
	}
}

// --- Realms Befitting My Majesty -----------------------------------------

func TestF221RealmsBefittingMyMajestyFetchesTwoBasicsTapped(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Realms)
	effectstest.StapleLibraryCard(arch, "Basic Forest", "Basic Land — Forest")
	effectstest.StapleLibraryCard(arch, "Basic Island", "Basic Land — Island")
	effectstest.StapleLibraryCard(arch, "Basic Swamp", "Basic Land — Swamp")
	effectstest.AdvanceToMain(t, g)
	f221Settle(t, g)
	if effectstest.SearchChoiceFor(g, arch.ID) == nil {
		t.Fatal("no search prompt for the archenemy")
	}
	effectstest.AnswerSearchNamed(t, g, arch.ID, "Basic Forest", "Basic Island")
	f221Settle(t, g)
	got := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == arch.ID && c.IsLand() {
			got++
			if !c.Tapped {
				t.Errorf("%s entered untapped", c.Name)
			}
		}
	}
	if got != 2 {
		t.Fatalf("%d lands fetched, want 2", got)
	}
}

// --- Roots of All Evil ---------------------------------------------------

func TestF221RootsOfAllEvilFiveSaprolings(t *testing.T) {
	g, arch := f221InMotion(t, f221Roots)
	f221Settle(t, g)
	toks := f221Tokens(g, "Saproling", arch.ID)
	if len(toks) != 5 {
		t.Fatalf("%d Saprolings, want 5", len(toks))
	}
	for _, c := range toks {
		if c.Power != 1 || c.Toughness != 1 || !c.HasColor("G") {
			t.Errorf("Saproling %d/%d colours %v", c.Power, c.Toughness, c.Colors)
		}
	}
	if effectstest.SchemeFaceUp(g, arch, f221Roots.Oracle) {
		t.Error("the non-ongoing scheme stayed face up (CR 704.6e)")
	}
}

// --- Rotted Ones, Lay Siege ----------------------------------------------

// f221MustAttack is the player each requirement on the permanent `id` names.
func f221MustAttack(g *game.Game, id uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				for _, r := range c.Effective().AttackRequirements {
					if r.MustAttack != uuid.Nil {
						out = append(out, r.MustAttack)
					}
				}
			}
		}
	})
	return out
}

func TestF221RottedOnesZombieForEachOpponentMustAttackThemEachCombat(t *testing.T) {
	g, arch := f221InMotion(t, f221Rotted)
	f221Settle(t, g)
	zombies := f221Tokens(g, "Zombie", arch.ID)
	if len(zombies) != 3 {
		t.Fatalf("%d Zombies, want 3 (one per opponent)", len(zombies))
	}
	bound := map[uuid.UUID]bool{}
	for _, z := range zombies {
		if z.Power != 2 || z.Toughness != 2 || !z.HasColor("B") {
			t.Errorf("Zombie %d/%d colours %v", z.Power, z.Toughness, z.Colors)
		}
		who := f221MustAttack(g, z.InstanceID)
		if len(who) != 1 || who[0] == arch.ID {
			t.Fatalf("a Zombie is bound to %v, want exactly one opponent", who)
		}
		bound[who[0]] = true
	}
	if len(bound) != 3 {
		t.Errorf("the Zombies are bound to %d distinct opponents, want 3", len(bound))
	}
	// A turn later (no longer summoning sick) the archenemy cannot skip combat
	// "each combat" — this turn and every one after.
	effectstest.AdvanceToDeclareAttackersOf(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToDeclareAttackersOf(t, g, arch.Seat)
	g.WithWriteLock(func() {
		if g.AttackRequirementsUnmetForEffect() == nil {
			t.Error("the Zombies owe an attack on the archenemy's next turn but nothing says so")
		}
	})
	if got := f221MustAttack(g, zombies[0].InstanceID); len(got) != 1 {
		t.Errorf("the requirement did not last: %v", got)
	}
}

// --- Surrender Your Thoughts ---------------------------------------------

func TestF221SurrenderYourThoughtsSelfDiscardsFour(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Surrender)
	opps := f221Opponents(g, arch)
	effectstest.AdvanceToMain(t, g)
	f221AnswerTargets(t, g, arch.ID, uuid.Nil, opps[1].ID)
	f221Settle(t, g)
	hands := []int{opps[0].Hand.Size(), opps[1].Hand.Size(), opps[2].Hand.Size()}
	f221AnswerOption(t, g, opps[1].ID, "Self")
	if got := effectstest.DiscardOwed(g, opps[1].ID); got != 4 {
		t.Fatalf("the chooser owes %d discards, want 4", got)
	}
	effectstest.DiscardFromHand(t, g, opps[1].ID)
	if got := opps[1].Hand.Size(); got != hands[1]-4 {
		t.Errorf("the chooser's hand %d, want %d", got, hands[1]-4)
	}
	if opps[0].Hand.Size() != hands[0] || opps[2].Hand.Size() != hands[2] {
		t.Error("another opponent discarded after self was chosen")
	}
}

func TestF221SurrenderYourThoughtsOthersDiscardTwoEach(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Surrender)
	opps := f221Opponents(g, arch)
	effectstest.AdvanceToMain(t, g)
	f221AnswerTargets(t, g, arch.ID, uuid.Nil, opps[1].ID)
	f221Settle(t, g)
	hands := []int{opps[0].Hand.Size(), opps[1].Hand.Size(), opps[2].Hand.Size()}
	f221AnswerOption(t, g, opps[1].ID, "Others")
	for _, o := range []*game.Player{opps[0], opps[2]} {
		if got := effectstest.DiscardOwed(g, o.ID); got != 2 {
			t.Fatalf("an other opponent owes %d discards, want 2", got)
		}
		effectstest.DiscardFromHand(t, g, o.ID)
	}
	if opps[0].Hand.Size() != hands[0]-2 || opps[2].Hand.Size() != hands[2]-2 {
		t.Errorf("the other opponents' hands %d and %d, want %d and %d", opps[0].Hand.Size(), opps[2].Hand.Size(), hands[0]-2, hands[2]-2)
	}
	if opps[1].Hand.Size() != hands[1] {
		t.Error("the chooser discarded after choosing others")
	}
}

// --- The Fate of the Flammable -------------------------------------------

func TestF221TheFateOfTheFlammableSelfTakesSix(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Flammable)
	opps := f221Opponents(g, arch)
	effectstest.AdvanceToMain(t, g)
	f221AnswerTargets(t, g, arch.ID, uuid.Nil, opps[1].ID)
	f221Settle(t, g)
	lives := []int{opps[0].Life, opps[1].Life, opps[2].Life}
	f221AnswerOption(t, g, opps[1].ID, "Self")
	f221Settle(t, g)
	if opps[1].Life != lives[1]-6 {
		t.Errorf("the chooser's life %d, want %d", opps[1].Life, lives[1]-6)
	}
	if opps[0].Life != lives[0] || opps[2].Life != lives[2] {
		t.Error("another opponent took damage after self was chosen")
	}
}

func TestF221TheFateOfTheFlammableOthersTakeThreeEach(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Flammable)
	opps := f221Opponents(g, arch)
	effectstest.AdvanceToMain(t, g)
	f221AnswerTargets(t, g, arch.ID, uuid.Nil, opps[1].ID)
	f221Settle(t, g)
	lives := []int{opps[0].Life, opps[1].Life, opps[2].Life}
	f221AnswerOption(t, g, opps[1].ID, "Others")
	f221Settle(t, g)
	if opps[0].Life != lives[0]-3 || opps[2].Life != lives[2]-3 {
		t.Errorf("the other opponents' life %d and %d, want %d and %d", opps[0].Life, opps[2].Life, lives[0]-3, lives[2]-3)
	}
	if opps[1].Life != lives[1] || arch.Life < 1 {
		t.Error("the chooser took damage after choosing others")
	}
}

// --- The Dead Shall Serve ------------------------------------------------

func TestF221TheDeadShallServeReanimatesOnePerOpponentAndBindsThemToTheirOwners(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Dead)
	opps := f221Opponents(g, arch)
	ids := make([]uuid.UUID, len(opps))
	for i, o := range opps {
		ids[i] = effectstest.SeedGraveyardCreature(o, "Dead Ogre "+string(rune('A'+i)), "{3}{R}")
	}
	// A second creature card in the first opponent's graveyard stays put.
	spare := effectstest.SeedGraveyardCreature(opps[0], "Spare Ogre", "{3}{R}")
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 8; i++ {
		var c *game.PendingChoice
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoicePickTarget && pc.Chooser == arch.ID {
				c = pc
				break
			}
		}
		if c == nil {
			break
		}
		var pick []game.TargetRef
		for _, want := range ids {
			for _, offered := range c.PickTargetCards {
				if offered == want {
					pick = []game.TargetRef{{Kind: game.TargetCard, ID: want}}
				}
			}
		}
		if err := g.ResolvePickTargets(c.ID, arch.ID, pick); err != nil {
			t.Fatalf("ResolvePickTargets: %v", err)
		}
	}
	f221Settle(t, g)
	for i, id := range ids {
		var c *game.Card
		for j := range g.Battlefield.Cards {
			if g.Battlefield.Cards[j].InstanceID == id {
				c = &g.Battlefield.Cards[j]
			}
		}
		if c == nil {
			t.Fatalf("the creature from opponent %d's graveyard did not enter", i)
		}
		if c.Controller != arch.ID || c.Owner != opps[i].ID {
			t.Errorf("creature %d: controller %v owner %v, want the archenemy's control", i, c.Controller, c.Owner)
		}
		if got := f221MustAttack(g, id); len(got) != 1 || got[0] != opps[i].ID {
			t.Errorf("creature %d must attack %v, want its owner %v", i, got, opps[i].ID)
		}
	}
	if opps[0].Graveyard.Contains(spare) == false {
		t.Error("an untargeted creature card left the graveyard")
	}
}

func TestF221TheDeadShallServeUpToOneMayTargetNothing(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Dead)
	opps := f221Opponents(g, arch)
	id := effectstest.SeedGraveyardCreature(opps[0], "Dead Ogre", "{3}{R}")
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 8; i++ {
		var c *game.PendingChoice
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoicePickTarget && pc.Chooser == arch.ID {
				c = pc
				break
			}
		}
		if c == nil {
			break
		}
		if err := g.ResolvePickTargets(c.ID, arch.ID, nil); err != nil {
			t.Fatalf("declining a target: %v", err)
		}
	}
	f221Settle(t, g)
	if g.Battlefield.Contains(id) || !opps[0].Graveyard.Contains(id) {
		t.Error("a creature came back although no target was chosen")
	}
}

// --- The Iron Guardian Stirs ---------------------------------------------

func TestF221TheIronGuardianStirsCreatesAFourSixGolem(t *testing.T) {
	g, arch := f221InMotion(t, f221Guardian)
	f221Settle(t, g)
	golems := f221Tokens(g, "Golem", arch.ID)
	if len(golems) != 1 {
		t.Fatalf("%d Golems, want 1", len(golems))
	}
	c := golems[0]
	if c.Power != 4 || c.Toughness != 6 || len(c.Colors) != 0 || !c.IsArtifact() || !c.IsCreature() {
		t.Errorf("Golem %d/%d, colours %v, type %q", c.Power, c.Toughness, c.Colors, c.TypeLine)
	}
}

// --- The Pieces Are Coming Together --------------------------------------

func TestF221ThePiecesAreComingTogetherDrawsTwoAndDiscountsArtifactsForTheTurn(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f221Pieces)
	hand := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	f221Settle(t, g)
	// The draw step is behind us; only the scheme's two cards are new.
	if got := arch.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
	for range 2 {
		if got := effectstest.PriceInHand(t, g, arch, "Test Rock", "Artifact", "{3}"); got != 1 {
			t.Errorf("an artifact spell costs %d, want 1 ({2} less, every one this turn)", got)
		}
	}
	if got := effectstest.PriceInHand(t, g, arch, "Test Sorcery", "Sorcery", "{3}"); got != 3 {
		t.Errorf("a sorcery costs %d, want 3", got)
	}
}
