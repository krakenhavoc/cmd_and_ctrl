package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_booked_sibling_test.go — #6833, what #6778 left. The generic
// recruit takes a permanent's fuller mana ability, but the COLOURED pass
// can book the smaller one first. The permanent is then in the plan
// (#779), its fuller candidate cannot be recruited, and the plan comes
// up a mana short: the cast is refused and never offered.

const (
	testBookedFanatic = "test-6833-fanatic"
	testBookedCity    = "test-6833-city-of-brass"
)

func withBookedSiblingCatalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testBookedFanatic:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}", Label: "Add {G}"},
				{TapCost: true, Produced: "{G}{G}{G}{G}", Label: "Add {G}{G}{G}{G}"},
			}
		case testBookedCity:
			rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		}
		return nil
	})
}

// Fanatic of Rhonas books {G} for the {G} of {1}{G}{W} and City of Brass
// pays the {W}; the Fanatic's {G}{G}{G}{G} pays the {1} as well.
func TestAutoTapSwapsABookedSourceForItsFullerSibling(t *testing.T) {
	withBookedSiblingCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Fanatic of Rhonas", "Creature — Snake Druid", testBookedFanatic)
	pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testBookedCity)

	// The probe is asked before the card is in hand: a card in hand is
	// one the recruit's colour hold keeps mana for (#3604), and that is
	// not what this asks.
	var ok bool
	g.ReadSnapshot(func() {
		ok = g.AutoTapTopUpForEffectExcluding(p.ID, costFor(t, "{1}{G}{W}"), 0, ManaSpendContext{}, nil)
	})
	if !ok {
		t.Fatal("the affordability probe refuses {1}{G}{W} off Fanatic of Rhonas and City of Brass")
	}
	id := pushTypedCardToHandWithCost(p, "Selesnya Charm", "Instant", "{1}{G}{W}")
	if err := g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped {1}{G}{W}: %v", err)
	}
}

// With trigger mana a land's candidates are pinned per colour (ADR 0074
// amendment, item 4). The audit's boards (Bello, Bard of the Brambles
// with Copperline Gorge) had the coloured pass book the land's lone
// {R/G} candidate, stranding the [R,R] beside it. This is the swap on
// those candidates: the {R} booking moves onto the pinned sibling's own
// slot, its trigger slot is left free for the recruit, and the plan
// names the sibling.
func TestSwapMovesABookingOntoThePinnedTriggerSibling(t *testing.T) {
	land := uuid.New()
	lone := tapSource{CardID: land, Ref: "own:0", Slots: []ProducedManaEntry{{Options: []string{"R", "G"}}}}
	pinned := tapSource{CardID: land, Ref: "own:0", OneColor: "R", PinnedSlots: []string{"R"}, TriggerSlots: 1,
		Slots: []ProducedManaEntry{{Options: []string{"R"}}, {Options: []string{"R"}}}}
	other := tapSource{CardID: land, Ref: "own:0", OneColor: "G", PinnedSlots: []string{"G"}, TriggerSlots: 1,
		Slots: []ProducedManaEntry{{Options: []string{"G"}}, {Options: []string{"G"}}}}
	sources := []tapSource{lone, other, pinned}
	used := []bool{true, false, false}
	consumed := [][]bool{{true}, {false, false}, {false, false}}
	booked := [][]string{{"R"}, {"", ""}, {"", ""}}
	plan := tapPlan{lone.plannedEntry()}
	pain := spendBudget{}

	if !swapBookedForFullerSiblings(sources, used, consumed, booked, plan, &pain) {
		t.Fatal("no swap: the lone {R/G} booked for {R} stays, stranding the [R,R]")
	}
	if used[0] || used[1] || !used[2] {
		t.Errorf("used = %v, want only the [R,R] sibling", used)
	}
	if !consumed[2][0] || consumed[2][1] || booked[2][0] != "R" {
		t.Errorf("sibling slots consumed %v booked %v, want its own slot booked R and its trigger slot free", consumed[2], booked[2])
	}
	if consumed[0][0] || booked[0][0] != "" {
		t.Errorf("the lone candidate still holds its booking: %v %v", consumed[0], booked[0])
	}
	if plan[0].OneColor != "R" || len(plan[0].TriggerColors) != 1 {
		t.Errorf("plan entry = %+v, want the pinned [R,R] candidate", plan[0])
	}
}

// A sibling whose own slots cannot make the booked colour is not one:
// an own slot's booking never moves onto trigger mana, which may not
// pay an {S} or an {L} the source's own kinds did.
func TestSwapKeepsAnOwnBookingOffTriggerSlots(t *testing.T) {
	land := uuid.New()
	lone := tapSource{CardID: land, Slots: []ProducedManaEntry{{Options: []string{"R", "G"}}}}
	odd := tapSource{CardID: land, TriggerSlots: 1,
		Slots: []ProducedManaEntry{{Options: []string{"G"}}, {Options: []string{"R"}}}}
	sources := []tapSource{lone, odd}
	used := []bool{true, false}
	consumed := [][]bool{{true}, {false, false}}
	booked := [][]string{{"R"}, {"", ""}}
	pain := spendBudget{}
	if swapBookedForFullerSiblings(sources, used, consumed, booked, tapPlan{lone.plannedEntry()}, &pain) {
		t.Errorf("swapped an own-slot {R} booking onto a trigger slot: used %v consumed %v", used, consumed)
	}
}
