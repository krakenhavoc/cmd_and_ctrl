package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const spikeTournamentGrinderOracle = "004b2032-0d29-4361-b9c8-a3c0c7b63e2c"

// Oracle IDs the banned and restricted history lists (or not).
const (
	spikeBloodbraidOracle = "3f0c9466-5ab9-4205-a84f-b4b27b5a678e" // Modern 2013, unbanned 2018
	spikeSkullclampOracle = "65986c1b-8e51-4604-b685-d82fa7d1263a" // Standard 2004, Modern, Legacy
	spikeLlanowarOracle   = "68954295-54e3-4303-a6bc-fc4547a4e3a3" // never
)

func spikeOutsideCard(name, typeLine, oracle string) game.Card {
	c := effectstest.OutsideCard(name, typeLine)
	c.OracleID = oracle
	return c
}

// spikeGame seats a sideboard for seat 0 and puts Spike on its battlefield.
func spikeGame(t *testing.T, side ...game.Card) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewSideboardCatalogGame(t, 2, side...)
	spike := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Spike, Tournament Grinder", "Legendary Creature — Human Gamer", spikeTournamentGrinderOracle, true)
	return g, spike
}

func spikeActivate(t *testing.T, g *game.Game, spike uuid.UUID, life int) error {
	t.Helper()
	me := g.Seats[0]
	if life < 4 {
		effectstest.FillPoolColored(me, "B", 4-life)
	}
	return g.ActivateCatalogAbility(me.ID, spike, 0, game.ActivateAbilityParams{PhyrexianLife: life, Strict: true})
}

// The pick offers only cards the history lists: one banned once and
// unbanned since counts, one never banned does not. It is required
// ("reveal a card", no "may"), the card is revealed and goes to the hand.
func TestSpikeTakesACardThatHasBeenBannedOrRestricted(t *testing.T) {
	g, spike := spikeGame(t,
		spikeOutsideCard("Bloodbraid Elf", "Creature — Elf Berserker", spikeBloodbraidOracle),
		spikeOutsideCard("Skullclamp", "Artifact — Equipment", spikeSkullclampOracle),
		spikeOutsideCard("Llanowar Elves", "Creature — Elf Druid", spikeLlanowarOracle),
	)
	me, opp := g.Seats[0], g.Seats[1]
	if err := spikeActivate(t, g, spike, 0); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil || c.ChooseDestination != game.ChooseFromOutside {
		t.Fatalf("no outside pick: %+v", g.PendingChoices)
	}
	if got := effectstest.CandidateNames(g, c); !effectstest.EqualNames(got, []string{"Bloodbraid Elf", "Skullclamp"}) {
		t.Errorf("candidates %v, want the two cards the history lists", got)
	}
	if c.ChooseMin != 1 || c.ChooseMax != 1 {
		t.Errorf("pick bounds %d..%d, want exactly one (no may)", c.ChooseMin, c.ChooseMax)
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, nil); err == nil {
		t.Error("declining a required pick was accepted")
	}
	llanowar := effectstest.SideCardID(me, "Llanowar Elves")
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{llanowar}); err == nil {
		t.Error("a card never banned was accepted")
	}
	elf := effectstest.SideCardID(me, "Bloodbraid Elf")
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{elf}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HandHasID(me, elf) {
		t.Fatal("Bloodbraid Elf did not come into the hand")
	}
	for _, card := range me.Hand.Cards {
		if card.InstanceID == elf && !card.IsKnownTo(opp.ID) {
			t.Error("the card was not revealed")
		}
	}
	if !effectstest.EqualNames(effectstest.SideNamed(me), []string{"Skullclamp", "Llanowar Elves"}) {
		t.Errorf("sideboard %v after the take", effectstest.SideNamed(me))
	}
}

// With no card the history lists outside the game, nothing is asked.
func TestSpikeWithNoBannedCardOutsideAsksNothing(t *testing.T) {
	g, spike := spikeGame(t, spikeOutsideCard("Llanowar Elves", "Creature — Elf Druid", spikeLlanowarOracle))
	me := g.Seats[0]
	if err := spikeActivate(t, g, spike, 0); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestChooseCardsFor(g, me.ID); c != nil {
		t.Errorf("a pick was asked with nothing to choose: %+v", c)
	}
	if len(me.SideboardCards()) != 1 {
		t.Error("the sideboard changed")
	}
}

// A deck with no sideboard picks from the card database (ADR 0198), over
// the same filter: Lightning Bolt (banned in Historic, 2021) and Sol Ring
// (banned in Legacy, restricted in Vintage) are offered; Cultivate is not.
func TestSpikeWithNoSideboardPicksFromTheDatabase(t *testing.T) {
	effectstest.InstallTestCollection(t)
	g, spike := spikeGame(t)
	me := g.Seats[0]
	if err := spikeActivate(t, g, spike, 0); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestCollectionPickFor(g, me.ID)
	if pick == nil {
		t.Fatalf("no database pick: %+v", g.PendingChoices)
	}
	if !effectstest.EqualNames(pick.CollectionSuggestions, []string{"Lightning Bolt", "Sol Ring"}) {
		t.Errorf("suggestions %v, want Lightning Bolt and Sol Ring", pick.CollectionSuggestions)
	}
	if err := g.ResolveOutsideCollection(pick.ID, me.ID, []string{"Cultivate"}); err == nil {
		t.Error("Cultivate, never banned, was accepted")
	}
	if err := g.ResolveOutsideCollection(pick.ID, me.ID, []string{"Sol Ring"}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.HandCardNamed(me, "Sol Ring"); !ok {
		t.Error("Sol Ring did not come into the hand")
	}
}

// Every {B/P} is payable with 2 life: four of them cost 8 life and no
// mana. With neither the mana nor the life plan, the activation is
// refused.
func TestSpikePaysPhyrexianManaWithLife(t *testing.T) {
	g, spike := spikeGame(t, spikeOutsideCard("Skullclamp", "Artifact — Equipment", spikeSkullclampOracle))
	me := g.Seats[0]
	before := me.Life
	if err := spikeActivate(t, g, spike, 4); err != nil {
		t.Fatal(err)
	}
	if me.Life != before-8 {
		t.Errorf("life %d, want %d", me.Life, before-8)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestChooseCardsFor(g, me.ID); c == nil {
		t.Error("no pick after paying with life")
	}

	g2, spike2 := spikeGame(t)
	if err := g2.ActivateCatalogAbility(g2.Seats[0].ID, spike2, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the activation was accepted with no mana and no life plan")
	}
}
