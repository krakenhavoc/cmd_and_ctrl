package heuristic_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_rock_test.go is #8224's Config.DiscardKeepsWantedRocks (data92,
// seed 9292502, round 1): Waffle Hovel's draw-two left heuristic3 nine
// cards at its first cleanup, on one land, and it threw away Orzhov Signet
// and Talisman of Hierarchy beside Metamorphosis Fanatic.

func wantedRock(id, name string) protocol.CardView {
	c := spell(id, 0, name, "{2}")
	c.TypeLine = "Artifact"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "own:0", Label: "Add one mana", TapCost: true, Produced: "{C}"}}
	return c
}

func permanentSpell(id, name, cost, typeLine string) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = typeLine
	return c
}

// wantedRockWindow is the 9292502 cleanup: one Swamp on the battlefield,
// and the nine-card hand. With `lands` more Swamps out, the rocks are no
// longer wanted.
func wantedRockWindow(lands int) (protocol.GameView, []protocol.CardView) {
	hand := []protocol.CardView{
		spell(cardID(1), 0, "Cemetery Tampering", "{2}{B}"),
		creature(cardID(2), 0, "Metamorphosis Fanatic", 4, 4, func(c *protocol.CardView) { c.ManaCost = "{4}{B}{B}" }),
		manaLand(cardID(3), 0, "Island", "Basic Land — Island", "{U}"),
		creature(cardID(4), 0, "Fate Unraveler", 3, 4, func(c *protocol.CardView) { c.ManaCost = "{3}{B}" }),
		wantedRock(cardID(5), "Orzhov Signet"),
		spell(cardID(6), 0, "Stroke of Midnight", "{2}{W}"),
		manaLand(cardID(7), 0, "Plains", "Basic Land — Plains", "{W}"),
		permanentSpell(cardID(8), "Black Market Connections", "{2}{B}", "Enchantment"),
		wantedRock(cardID(9), "Talisman of Hierarchy"),
	}
	bf := []protocol.CardView{manaLand(cardID(20), 0, "Swamp", "Basic Land — Swamp", "{B}")}
	for i := 0; i < lands; i++ {
		bf = append(bf, manaLand(cardID(21+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(1, 0, "cleanup"))
	return v, hand
}

// twoCheapestToKeep names the two hand cards p's discard order prices
// lowest: the two the cleanup throws away.
func twoCheapestToKeep(t *testing.T, p *heuristic.Policy, v protocol.GameView, hand []protocol.CardView) []string {
	t.Helper()
	order := p.DiscardPrice(input(0, v))
	if order == nil {
		t.Fatal("DiscardPrice is nil")
	}
	type priced struct {
		name string
		v    float64
	}
	var all []priced
	for i := range hand {
		all = append(all, priced{hand[i].Name, order(legal.TargetCandidate{ID: uuid.MustParse(hand[i].InstanceID)})})
	}
	slices.SortStableFunc(all, func(a, b priced) int {
		switch {
		case a.v < b.v:
			return -1
		case a.v > b.v:
			return 1
		}
		return 0
	})
	out := []string{all[0].name, all[1].name}
	slices.Sort(out)
	return out
}

func noWantedRocks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DiscardKeepsWantedRocks = false
	return heuristic.NewWithConfig(c)
}

func TestTheCleanupKeepsARockAtOneLand(t *testing.T) {
	v, hand := wantedRockWindow(0)
	if got := twoCheapestToKeep(t, noWantedRocks(), v, hand); !slices.Equal(got, []string{"Orzhov Signet", "Talisman of Hierarchy"}) {
		t.Fatalf("with DiscardKeepsWantedRocks off the two cheapest cards to keep are %v, want both rocks: the test shows nothing", got)
	}
	got := twoCheapestToKeep(t, heuristic.New(), v, hand)
	if slices.Contains(got, "Orzhov Signet") && slices.Contains(got, "Talisman of Hierarchy") {
		t.Errorf("at one land the cleanup throws away %v: both rocks again", got)
	}
	if !slices.Contains(got, "Metamorphosis Fanatic") {
		t.Errorf("at one land the cleanup throws away %v, want Metamorphosis Fanatic among them: six mana is the card furthest away", got)
	}
}

// Mind Stone's draw row doesn't make it any less a rock (9292502's
// heuristic0 threw it away beside Temple Altisaur): it keeps the floor a
// plain rock keeps.
func TestTheCleanupKeepsARockWithADrawRow(t *testing.T) {
	v, hand := wantedRockWindow(0)
	var stone, signet string
	for i := range hand {
		switch hand[i].Name {
		case "Talisman of Hierarchy":
			hand[i].Name = "Mind Stone"
			hand[i].AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{1}, {T}, Sacrifice Mind Stone: Draw a card."}}
			stone = hand[i].InstanceID
		case "Orzhov Signet":
			signet = hand[i].InstanceID
		}
	}
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Count: len(hand), Cards: hand}
	price := func(p *heuristic.Policy, id string) float64 {
		return p.DiscardPrice(input(0, v))(legal.TargetCandidate{ID: uuid.MustParse(id)})
	}
	on, off := heuristic.New(), noWantedRocks()
	if price(off, stone) >= price(on, stone) {
		t.Fatalf("Mind Stone keeps %.2f with DiscardKeepsWantedRocks off and %.2f on: want the floor to raise it", price(off, stone), price(on, stone))
	}
	if price(on, stone) < price(on, signet) {
		t.Errorf("Mind Stone keeps %.2f, Orzhov Signet %.2f: want the draw row to cost it nothing", price(on, stone), price(on, signet))
	}
}

// At five sources the bot has the mana it wants, and a rock keeps its
// board price.
func TestARockPastTheLandsWantedKeepsItsPrice(t *testing.T) {
	v, hand := wantedRockWindow(4)
	on, off := twoCheapestToKeep(t, heuristic.New(), v, hand), twoCheapestToKeep(t, noWantedRocks(), v, hand)
	if !slices.Equal(on, off) {
		t.Errorf("at five sources the cleanup throws away %v, %v with DiscardKeepsWantedRocks off", on, off)
	}
}

// With nothing in hand past its lands' reach, a rock brings nothing
// closer and keeps its board price.
func TestARockWithNothingToReachKeepsItsPrice(t *testing.T) {
	v, hand := wantedRockWindow(0)
	cheap := hand[:0:0]
	for _, c := range hand {
		if c.Name != "Metamorphosis Fanatic" && c.Name != "Fate Unraveler" {
			cheap = append(cheap, c)
		}
	}
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Count: len(cheap), Cards: cheap}
	on, off := twoCheapestToKeep(t, heuristic.New(), v, cheap), twoCheapestToKeep(t, noWantedRocks(), v, cheap)
	if !slices.Equal(on, off) {
		t.Errorf("with every card within three mana the cleanup throws away %v, %v with DiscardKeepsWantedRocks off", on, off)
	}
}
