package testss82v

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// schemes_gap7_f218_test.go — the scheme cards of GAP7 batch f218 (seam S7-19,
// ADR 0231, #6479), played through the real entry: the archenemy's precombat
// main phase sets the top scheme in motion (CR 904.9).

var (
	f218Mistake   = effectstest.SchemeFixture{Oracle: "bbfc5f40-5415-42be-bdf1-2409177d4133", Name: "Your Mistake Is My Triumph"}
	f218Nightmare = effectstest.SchemeFixture{Oracle: "d7d6f6e0-70c7-4623-bccc-bf0f73e0513d", Name: "Your Nightmares Are Delicious"}
	f218Face      = effectstest.SchemeFixture{Oracle: "d13e0d5a-d56e-4e55-8729-8715742e67f3", Name: "Your Own Face Mocks You"}
	f218Plans     = effectstest.SchemeFixture{Oracle: "c8e9c6f8-81b6-413e-a7ae-a9fed19f4fa5", Name: "Your Plans Mean Nothing"}
	f218Display   = effectstest.SchemeFixture{Oracle: "156107a0-1657-4d04-904c-f8d19df32ff8", Name: "A Display of My Dark Power"}
	f218Smolder   = effectstest.SchemeFixture{Oracle: "d088db7e-c36a-4a7e-9c57-0b50e743782a", Name: "All Shall Smolder in My Wake"}
	f218GoodTime  = effectstest.SchemeFixture{Oracle: "402ba90d-6c41-49ee-ab50-7f0a466f66fe", Name: "All in Good Time"}
	f218Molten    = effectstest.SchemeFixture{Oracle: "b4b56a27-3c7c-49b4-9dea-1122853cc0fb", Name: "Approach My Molten Realm"}
	f218Dance     = effectstest.SchemeFixture{Oracle: "06549c83-0777-44c7-baca-b167b650b714", Name: "Dance, Pathetic Marionette"}
	f218Embrace   = effectstest.SchemeFixture{Oracle: "4fe9b57c-7743-46b5-b811-9766925e8bdf", Name: "Embrace My Diabolical Vision"}
)

func TestF218SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f218Mistake, f218Nightmare, f218Face, f218Plans, f218Display,
		f218Smolder, f218GoodTime, f218Molten, f218Dance, f218Embrace} {
		s, ok := effects.Lookup(fx.Oracle)
		if !ok {
			t.Errorf("%s is not registered", fx.Name)
			continue
		}
		if s.Name != fx.Name || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 {
			t.Errorf("%s: name %q completeness %v caveats %v; want Full with none", fx.Name, s.Name, s.Completeness, s.Caveats)
		}
	}
}

func f218Opp(g *game.Game, arch *game.Player, n int) *game.Player {
	return g.Seats[(arch.Seat+n)%len(g.Seats)]
}

// f218Resolve passes priority until the set-in-motion ability has resolved.
func f218Resolve(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

func f218Hand(p *game.Player, n int) {
	p.Hand.Cards = p.Hand.Cards[:n]
}

// --- Your Mistake Is My Triumph ---------------------------------------------

func TestF218MistakeMillsEveryoneAndPutsAPermanentCardOntoTheBattlefield(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Mistake)
	var bears []uuid.UUID
	var sorceries []uuid.UUID
	for n := range 4 {
		p := f218Opp(g, arch, n)
		sorceries = append(sorceries, effectstest.SeedLibraryTop(p, "Spent Spell", "Sorcery", "{1}"))
		sorceries = append(sorceries, effectstest.SeedLibraryTop(p, "Spent Spell", "Sorcery", "{1}"))
		bears = append(bears, effectstest.SeedLibraryTop(p, "Milled Bear", "Creature — Bear", "{1}{G}"))
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for i := range 4 {
		if !f218Opp(g, arch, i).Graveyard.Contains(bears[i]) {
			t.Fatalf("seat %d did not mill three cards", i)
		}
	}
	pick := effectstest.ChooseCardsChoiceFor(g, arch.ID)
	if pick == nil {
		t.Fatal("no choose-cards prompt for the archenemy")
	}
	if err := g.ResolveChooseCards(pick.ID, arch.ID, []uuid.UUID{sorceries[0]}); err == nil {
		t.Fatal("a nonpermanent card was accepted")
	}
	effectstest.AnswerChooseCards(t, g, arch.ID, bears[2])
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bears[2]) {
		t.Fatal("the chosen milled card did not enter the battlefield")
	}
	if c := effectstest.BattlefieldCardFor(g, bears[2]); c == nil || c.Controller != arch.ID {
		t.Error("the card entered under another player's control")
	}
	if !f218Opp(g, arch, 1).Graveyard.Contains(bears[1]) {
		t.Error("an unchosen card left its graveyard")
	}
}

// --- Your Nightmares Are Delicious ------------------------------------------

func TestF218NightmaresMakesEachOpponentDiscardTheDifference(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Nightmare)
	o1, o2, o3 := f218Opp(g, arch, 1), f218Opp(g, arch, 2), f218Opp(g, arch, 3)
	for _, p := range []*game.Player{o1, o2, o3} {
		f218Hand(p, 7)
	}
	f218Hand(o3, 5)
	handBefore := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var picks [3][]uuid.UUID
	for i, p := range []*game.Player{o1, o2} {
		for _, c := range p.Hand.Cards[:2] {
			picks[i] = append(picks[i], c.InstanceID)
		}
		effectstest.AnswerChooseCards(t, g, p.ID, picks[i]...)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if o1.Hand.Size() != 5 || o2.Hand.Size() != 5 || o3.Hand.Size() != 5 {
		t.Errorf("hands %d/%d/%d, want 5 each", o1.Hand.Size(), o2.Hand.Size(), o3.Hand.Size())
	}
	if arch.Hand.Size() != handBefore {
		t.Errorf("the archenemy's hand went from %d to %d; four cards were discarded so they draw nothing", handBefore, arch.Hand.Size())
	}
}

func TestF218NightmaresDrawsThreeWhenFewerThanThreeWereDiscarded(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Nightmare)
	for n := 1; n < 4; n++ {
		f218Hand(f218Opp(g, arch, n), 5)
	}
	f218Hand(f218Opp(g, arch, 1), 7)
	before := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	o1 := f218Opp(g, arch, 1)
	effectstest.AnswerChooseCards(t, g, o1.ID, o1.Hand.Cards[0].InstanceID, o1.Hand.Cards[1].InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := arch.Hand.Size() - before; got < 3 {
		t.Errorf("the archenemy drew %d cards, want three (two were discarded)", got)
	}
}

func TestF218NightmaresWithNobodyOverFiveStillDrawsThree(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Nightmare)
	for n := 1; n < 4; n++ {
		f218Hand(f218Opp(g, arch, n), 5)
	}
	before := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := arch.Hand.Size() - before; got < 3 {
		t.Errorf("the archenemy drew %d cards, want three", got)
	}
}

// --- Your Own Face Mocks You ------------------------------------------------

func f218Tokens(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == name {
			n++
		}
	}
	return n
}

func TestF218FaceCopiesTwoCreaturesAndNothingElse(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Face)
	a := effectstest.B12Creature(g, f218Opp(g, arch, 1).ID, "Big Wurm", "Creature — Wurm", 5, 5)
	b := effectstest.B12Creature(g, f218Opp(g, arch, 2).ID, "Tiny Mouse", "Creature — Mouse", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerTriggerTargets(t, g, arch.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if f218Tokens(g, "Big Wurm") != 1 || f218Tokens(g, "Tiny Mouse") != 1 || f218Tokens(g, "Scarecrow") != 0 {
		t.Errorf("tokens: wurm %d mouse %d scarecrow %d, want 1 1 0", f218Tokens(g, "Big Wurm"), f218Tokens(g, "Tiny Mouse"), f218Tokens(g, "Scarecrow"))
	}
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller != arch.ID {
			t.Errorf("token %s is controlled by another player", c.Name)
		}
	}
}

func TestF218FaceWithOneTargetAddsOneScarecrow(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Face)
	a := effectstest.B12Creature(g, f218Opp(g, arch, 1).ID, "Big Wurm", "Creature — Wurm", 5, 5)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerTriggerTargets(t, g, arch.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	if f218Tokens(g, "Big Wurm") != 1 || f218Tokens(g, "Scarecrow") != 1 {
		t.Errorf("tokens: wurm %d scarecrow %d, want 1 1", f218Tokens(g, "Big Wurm"), f218Tokens(g, "Scarecrow"))
	}
}

func TestF218FaceWithNoTargetMakesTwoScarecrows(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Face)
	effectstest.B12Creature(g, f218Opp(g, arch, 1).ID, "Big Wurm", "Creature — Wurm", 5, 5)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerTriggerTargets(t, g, arch.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if f218Tokens(g, "Scarecrow") != 2 || f218Tokens(g, "Big Wurm") != 0 {
		t.Errorf("%d Scarecrows and %d copies, want 2 and 0", f218Tokens(g, "Scarecrow"), f218Tokens(g, "Big Wurm"))
	}
}

func TestF218FaceWithNoCreatureAtAllMakesTwoScarecrows(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Face)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if f218Tokens(g, "Scarecrow") != 2 {
		t.Errorf("%d Scarecrows, want 2", f218Tokens(g, "Scarecrow"))
	}
	_ = arch
}

// --- Your Plans Mean Nothing ------------------------------------------------

func TestF218PlansDiscardsTargetedHandsAndDrawsForOpponents(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Plans)
	o1, o2 := f218Opp(g, arch, 1), f218Opp(g, arch, 2)
	f218Hand(o1, 7)
	f218Hand(o2, 7)
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestPickTarget(g, arch.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTargets(pick.ID, arch.ID, []game.TargetRef{
		{Kind: game.TargetPlayer, ID: arch.ID}, {Kind: game.TargetPlayer, ID: o1.ID}}); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if o1.Hand.Size() != 6 {
		t.Errorf("the targeted opponent has %d cards, want 6 (discarded seven, drew six)", o1.Hand.Size())
	}
	if o2.Hand.Size() != 7 {
		t.Errorf("the untargeted opponent has %d cards, want 7 (unchanged)", o2.Hand.Size())
	}
	if arch.Hand.Size() != 7 {
		t.Errorf("the archenemy has %d cards, want 7 (discarded their hand, drew seven)", arch.Hand.Size())
	}
}

func TestF218PlansWithoutTargetingYourselfDrawsYouNothing(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Plans)
	o1 := f218Opp(g, arch, 1)
	f218Hand(o1, 1)
	before := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, o1.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if o1.Hand.Size() != 0 {
		t.Errorf("the opponent has %d cards, want 0 (discarded one, drew none)", o1.Hand.Size())
	}
	if arch.Hand.Size() != before {
		t.Errorf("the archenemy's hand changed from %d to %d", before, arch.Hand.Size())
	}
}

// --- A Display of My Dark Power ---------------------------------------------

func TestF218DisplayDoublesEveryPlayersLandsUntilYourNextTurn(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Display)
	opp := f218Opp(g, arch, 1)
	mine := effectstest.SeedLand(g, arch.ID, "Forest", "Basic Land — Forest", "")
	theirs := effectstest.SeedLand(g, opp.ID, "Island", "Basic Land — Island", "")
	later := effectstest.SeedLand(g, opp.ID, "Plains", "Basic Land — Plains", "")
	f218Resolve(t, g)
	effectstest.TapForMana(t, g, arch.ID, mine)
	if got := effectstest.SortedPool(arch); !reflect.DeepEqual(got, []string{"G", "G"}) {
		t.Fatalf("the archenemy's Forest made %v, want {G}{G}", got)
	}
	effectstest.TapForMana(t, g, opp.ID, theirs)
	if got := effectstest.SortedPool(opp); !reflect.DeepEqual(got, []string{"U", "U"}) {
		t.Fatalf("an opponent's Island made %v, want {U}{U} (that player adds the mana)", got)
	}
	// It lasts past this turn, to the archenemy's next turn.
	effectstest.EndTurn(t, g)
	effectstest.TapForMana(t, g, opp.ID, later)
	if got := effectstest.SortedPool(opp); !reflect.DeepEqual(got, []string{"W", "W"}) {
		t.Fatalf("on the next player's turn the Plains made %v, want {W}{W}", got)
	}
	for range len(g.Seats) - 1 {
		effectstest.EndTurn(t, g)
	}
	g.WithWriteLock(func() {
		for _, dt := range g.DelayedTriggers {
			if dt != nil && dt.ManaAdds == game.ManaAddsOneOfTheTypesProduced {
				t.Error("the mana trigger outlasted the archenemy's next turn beginning")
			}
		}
	})
}

// --- All Shall Smolder in My Wake -------------------------------------------

func TestF218SmolderDestroysOneOfEachKind(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Smolder)
	opp := f218Opp(g, arch, 1)
	art := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	ench := effectstest.B12Permanent(g, f218Opp(g, arch, 2).ID, "Aura of Doom", "Enchantment")
	land := effectstest.B12Permanent(g, opp.ID, "Odd Land", "Land")
	basic := effectstest.B12Permanent(g, opp.ID, "Plains", "Basic Land — Plains")
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{art, ench, land} {
		ch := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget)
		if ch == nil {
			t.Fatal("no target prompt for the next clause")
		}
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(id)); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{art, ench, land} {
		if g.Battlefield.Contains(id) {
			t.Errorf("%v survived", id)
		}
	}
	if !g.Battlefield.Contains(basic) {
		t.Error("the basic land was destroyed")
	}
}

// --- All in Good Time -------------------------------------------------------

func TestF218GoodTimeTakesAnExtraTurnWithNoScheme(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218GoodTime)
	f218Resolve(t, g)
	if effectstest.CountEvents(g, game.EventSetInMotion) != 1 {
		t.Fatalf("%d schemes set in motion on the first turn, want 1", effectstest.CountEvents(g, game.EventSetInMotion))
	}
	effectstest.EndTurn(t, g)
	effectstest.AssertTurnOf(t, g, arch.Seat, true, "the extra turn")
	effectstest.AdvanceToMain(t, g)
	if effectstest.CountEvents(g, game.EventSetInMotion) != 1 {
		t.Error("a scheme was set in motion in the extra turn")
	}
	for range len(g.Seats) {
		effectstest.EndTurn(t, g)
	}
	effectstest.AssertTurnOf(t, g, arch.Seat, false, "the archenemy's next turn")
	effectstest.AdvanceToMain(t, g)
	if effectstest.CountEvents(g, game.EventSetInMotion) != 2 {
		t.Errorf("%d schemes set in motion after the next normal turn began, want 2", effectstest.CountEvents(g, game.EventSetInMotion))
	}
}

func TestF218GoodTimeRefusesAnEffectsSetInMotionToo(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218GoodTime)
	f218Resolve(t, g)
	effectstest.EndTurn(t, g)
	effectstest.AssertTurnOf(t, g, arch.Seat, true, "the extra turn")
	var set bool
	g.WithWriteLock(func() { set = g.SetSchemeInMotionForEffect(arch.ID) })
	if set {
		t.Error("an effect set a scheme in motion during the extra turn")
	}
}

// --- Approach My Molten Realm -----------------------------------------------

func TestF218MoltenRealmDoublesDamageUntilYourNextTurn(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Molten)
	opp := f218Opp(g, arch, 1)
	other := f218Opp(g, arch, 2)
	f218Resolve(t, g)
	src := effectstest.B12Creature(g, other.ID, "Pinger", "Creature — Bear", 1, 1)
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(src, opp.ID, 3); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if opp.Life != 34 {
		t.Errorf("3 damage left the player at %d, want 34 (doubled)", opp.Life)
	}
	effectstest.EndTurn(t, g)
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(src, other.ID, 2); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if other.Life != 36 {
		t.Errorf("on the next turn 2 damage left the player at %d, want 36 (still doubled)", other.Life)
	}
	for range len(g.Seats) - 1 {
		effectstest.EndTurn(t, g)
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(src, opp.ID, 1); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if opp.Life != 33 {
		t.Errorf("after the archenemy's next turn began 1 damage left the player at %d, want 33", opp.Life)
	}
}

// --- Dance, Pathetic Marionette ---------------------------------------------

func TestF218DancePutsOneRevealedCreatureOntoTheBattlefieldAndTheRestInGraveyards(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Dance)
	o1, o2, o3 := f218Opp(g, arch, 1), f218Opp(g, arch, 2), f218Opp(g, arch, 3)
	bear1 := effectstest.SeedLibraryTop(o1, "Bear One", "Creature — Bear", "{1}{G}")
	land1 := effectstest.SeedLibraryTop(o1, "Top Land", "Land", "")
	bear2 := effectstest.SeedLibraryTop(o2, "Bear Two", "Creature — Bear", "{2}{G}")
	bear3 := effectstest.SeedLibraryTop(o3, "Bear Three", "Creature — Bear", "{3}{G}")
	spell3 := effectstest.SeedLibraryTop(o3, "Top Spell", "Instant", "{U}")
	below := o2.Library.Cards[len(o2.Library.Cards)-2].InstanceID
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, arch.ID)
	if pick == nil {
		t.Fatal("no choose-cards prompt")
	}
	if err := g.ResolveChooseCards(pick.ID, arch.ID, []uuid.UUID{land1}); err == nil {
		t.Fatal("a revealed noncreature card was accepted")
	}
	effectstest.AnswerChooseCards(t, g, arch.ID, bear2)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, bear2); c == nil || c.Controller != arch.ID {
		t.Fatal("the chosen creature is not on the battlefield under the archenemy's control")
	}
	for _, id := range []uuid.UUID{bear1, bear3} {
		if g.Battlefield.Contains(id) {
			t.Errorf("an unchosen creature %v entered", id)
		}
	}
	if !o1.Graveyard.Contains(bear1) || !o1.Graveyard.Contains(land1) || !o3.Graveyard.Contains(spell3) || !o3.Graveyard.Contains(bear3) {
		t.Error("the other revealed cards are not in their owners' graveyards")
	}
	if !o2.Library.Contains(below) {
		t.Error("an unrevealed card left its library")
	}
}

// --- Embrace My Diabolical Vision -------------------------------------------

func TestF218EmbraceWheelsAndDrawsSevenThenFour(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f218Embrace)
	var gy []uuid.UUID
	for n := range 4 {
		p := f218Opp(g, arch, n)
		id := uuid.New()
		p.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Spent", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		gy = append(gy, id)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for n := range 4 {
		p := f218Opp(g, arch, n)
		want := 4
		if n == 0 {
			want = 7
		}
		if p.Hand.Size() != want {
			t.Errorf("seat %d has %d cards, want %d", n, p.Hand.Size(), want)
		}
		if p.Graveyard.Size() != 0 {
			t.Errorf("seat %d's graveyard has %d cards, want 0", n, p.Graveyard.Size())
		}
	}
	_ = gy
}
