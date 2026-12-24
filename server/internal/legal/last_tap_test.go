package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// last_tap_test.go is #7542 (the owner's decision of 2026-12-23): at the
// end step of the player whose turn comes just before the seat's, with an
// empty stack, an untargeted {T} ability that gives up nothing but the tap
// and mana answers now, because the permanent untaps first thing in the
// seat's turn. Everywhere else, and for every other price, the row keeps
// the class it had.

var (
	thermoAlchemist = game.Card{Name: "Thermo-Alchemist", TypeLine: "Creature — Human Shaman", ManaCost: "{1}{R}", Power: 0, Toughness: 3,
		OracleID: "228fbae1-423e-461d-b8c3-55786938a3cb"}
	mindStone = game.Card{Name: "Mind Stone", TypeLine: "Artifact", ManaCost: "{2}", OracleID: "c97361b5-af16-4a7b-af85-a429dbaf4ad2"}
)

func catalogArtifact(name, typeLine, oracle string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, OracleID: oracle, Power: 2, Toughness: 2}
}

// lastTapBoard is newKindBoard(offset) with the seat holding `cards`, five
// basics and one land card in hand. At offset 1 the seat's turn is next.
func lastTapBoard(t *testing.T, offset int, cards ...game.Card) (*kindBoard, []uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, offset, false)
	for _, n := range []string{"Plains", "Island", "Island", "Mountain", "Forest"} {
		lands(b.g, b.seat, n, n, 1)
	}
	handCard(b.seat, basic("Forest", "Forest"))
	ids := make([]uuid.UUID, len(cards))
	for i, c := range cards {
		ids[i] = battlefieldCard(b.g, b.seat, c)
	}
	return b, ids
}

func (b *kindBoard) movesAt(t *testing.T, step game.Step) []legal.Move {
	t.Helper()
	advanceTo(t, b.g, step)
	givePriority(b.g, b.seat)
	return legal.EnumerateFor(b.g, b.seat.ID)
}

// TestAnswersNowLastTapWindow is where Thermo-Alchemist's ping answers:
// the end step before the seat's turn, and no other window. Mind Stone's
// sacrifice, the row the issue compares it with, answers in none.
func TestAnswersNowLastTapWindow(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
		step   game.Step
		setup  func(*testing.T, *kindBoard)
		want   *bool
	}{
		{"the end step of the player before the seat", 1, game.StepEnd, nil, verdict(true)},
		{"the end step two players before the seat", 2, game.StepEnd, nil, nil},
		{"the end step three players before the seat", 3, game.StepEnd, nil, nil},
		{"the seat's own end step", 0, game.StepEnd, nil, nil},
		{"the postcombat main of the player before the seat", 1, game.StepPostcombatMain, nil, nil},
		{"the upkeep of the player before the seat", 1, game.StepUpkeep, nil, nil},
		{"that end step with an opponent's spell on the stack", 1, game.StepEnd, func(_ *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
		}, nil},
		{"the player between them has left the game", 2, game.StepEnd, func(t *testing.T, b *kindBoard) {
			if err := b.g.Concede(b.other.ID); err != nil {
				t.Fatalf("Concede: %v", err)
			}
		}, verdict(true)},
		{"another player takes an extra turn first", 1, game.StepEnd, func(_ *testing.T, b *kindBoard) {
			b.g.WithWriteLock(func() { b.g.TakeExtraTurnsForEffect(b.active.ID, uuid.Nil, 1) })
		}, nil},
		{"the seat takes an extra turn next", 3, game.StepEnd, func(_ *testing.T, b *kindBoard) {
			b.g.WithWriteLock(func() { b.g.TakeExtraTurnsForEffect(b.seat.ID, uuid.Nil, 1) })
		}, verdict(true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, ids := lastTapBoard(t, tc.offset, thermoAlchemist, mindStone)
			advanceTo(t, b.g, tc.step)
			if tc.setup != nil {
				tc.setup(t, b)
			}
			moves := b.movesAt(t, tc.step)
			wantVerdict(t, moves, "Thermo-Alchemist", ids[0], legal.KindActivate, tc.want)
			wantVerdict(t, moves, "Mind Stone", ids[1], legal.KindActivate, nil)
		})
	}
}

// tapRow is a {T} relic with one run-time row.
func tapRow(name string, cost game.AbilityCost, p game.Purpose) game.Card {
	return game.Card{
		Name: name, TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label: name, Cost: cost, Purpose: p,
			Effect: func(*game.Game, *game.StackItem) error { return nil },
		}},
	}
}

// TestAnswersNowLastTapRows is which rows answer at that end step.
func TestAnswersNowLastTapRows(t *testing.T) {
	tap := game.AbilityCost{Tap: true}
	value := game.Purpose{Answers: game.AnswerValue}
	yes, no := verdict(true), verdict(false)
	walker := catalogArtifact("Hangarback Walker", "Artifact Creature — Construct", "dde55256-5259-44e7-a267-fca45a7f0d04")
	marvel := catalogArtifact("Aetherworks Marvel", "Legendary Artifact", "470ec98e-120c-446d-ade6-7d80aa836b55")
	for _, tc := range []struct {
		name string
		card game.Card
		want *bool
	}{
		{"Thermo-Alchemist", thermoAlchemist, yes},
		{"Sinister Starfish", catalogArtifact("Sinister Starfish", "Creature — Starfish", "58321467-41d6-4419-bcb2-cd3e60f677b3"), yes},
		{"Krenko, Mob Boss makes tokens", catalogArtifact("Krenko, Mob Boss", "Legendary Creature — Goblin Warrior", "68418069-f615-40ef-ae0d-764192acae00"), yes},
		{"Hangarback Walker, {1} and {T} for a counter", walker, yes},
		{"Steel Overseer, a pump with no amount", catalogArtifact("Steel Overseer", "Artifact Creature — Construct", "986ae327-f433-4c58-93dc-afc544b9bfcb"), yes},
		{"Walking Atlas with a land in hand", catalogArtifact("Walking Atlas", "Artifact Creature — Construct", "855a4837-7fc8-4b97-afbd-daa88e322c89"), yes},

		// The price is more than the tap.
		{"Mind Stone sacrifices itself", mindStone, nil},
		{"Evolving Wilds sacrifices itself", catalogArtifact("Evolving Wilds", "Land", "a75445d3-1303-4bb5-89ad-26ea93fecd48"), nil},
		{"Aetherworks Marvel pays energy", marvel, nil},
		{"a row that pays life", tapRow("Pay 2 life", game.AbilityCost{Tap: true, Life: 2}, value), nil},
		{"a row that discards a card", tapRow("Discard a card", game.AbilityCost{Tap: true, DiscardCards: &game.DiscardCost{N: 1, Label: "a card"}}, value), nil},
		{"a row that exiles itself", tapRow("Exile this", game.AbilityCost{Tap: true, ExileSelf: true}, value), nil},
		{"a row that does not tap", tapRow("Free", game.AbilityCost{}, value), nil},

		// The effect is not kept, or is judged by another kind.
		{"Bident of Thassa makes creatures attack this turn", catalogArtifact("Bident of Thassa", "Legendary Enchantment Artifact", "e1afaef7-9fa3-4662-a95f-adfb0da9fd11"), no},
		{"a pump until end of turn", tapRow("+1/+1", tap, game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}}), no},
		{"a prevent row", tapRow("Prevent", tap, game.Purpose{Answers: game.AnswerPrevent}), no},
		{"a row that declares nothing", tapRow("Unknown", tap, game.Purpose{}), nil},

		// A targeted row keeps its class.
		{"Merfolk Sovereign targets a Merfolk", catalogArtifact("Merfolk Sovereign", "Creature — Merfolk Noble", "16aba9af-7a12-4c3d-87eb-06278921cb7c"), no},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, ids := lastTapBoard(t, 1, tc.card)
			var err error
			b.g.WithWriteLock(func() { err = b.g.AddPlayerCounterForEffect(b.seat.ID, game.CounterEnergy, 6) })
			if err != nil {
				t.Fatalf("AddPlayerCounterForEffect: %v", err)
			}
			moves := b.movesAt(t, game.StepEnd)
			wantVerdict(t, moves, tc.name, ids[0], legal.KindActivate, tc.want)
		})
	}
}

// TestAnswersNowLastTapNothingToDo is the rows the declaration already
// says would do nothing: Walking Atlas with no land in hand, and Currency
// Converter's second row with no card exiled with it. Its first row, a
// draw and a discard for {2} and {T}, answers either way.
func TestAnswersNowLastTapNothingToDo(t *testing.T) {
	atlas := catalogArtifact("Walking Atlas", "Artifact Creature — Construct", "855a4837-7fc8-4b97-afbd-daa88e322c89")
	b, ids := lastTapBoard(t, 1, atlas)
	clearHand(b.seat)
	wantVerdict(t, b.movesAt(t, game.StepEnd), "Walking Atlas, no land in hand", ids[0], legal.KindActivate, nil)

	exiler := tapRow("Return the exiled card", game.AbilityCost{Tap: true}, game.Purpose{Answers: game.AnswerValue, NeedsExiledCard: true})
	for _, exiled := range []bool{false, true} {
		b, ids := lastTapBoard(t, 1, exiler)
		want := (*bool)(nil)
		if exiled {
			want = verdict(true)
			b.g.WithWriteLock(func() {
				for _, c := range b.g.Battlefield.Cards {
					if c.InstanceID == ids[0] {
						b.g.Exile.PushTop(game.Card{InstanceID: uuid.New(), Name: "Exiled", TypeLine: "Instant",
							Owner: b.seat.ID, Controller: b.seat.ID, ExiledWith: game.ObjectRefOf(c)})
					}
				}
			})
		}
		wantVerdict(t, b.movesAt(t, game.StepEnd), "a row over an exiled card", ids[0], legal.KindActivate, want)
	}
}

// TestAnswersNowLastTapUntaps: a permanent that won't untap in the seat's
// next untap step loses more than a tap that comes back, so its row keeps
// its class. A marker for another player's untap step says nothing.
func TestAnswersNowLastTapUntaps(t *testing.T) {
	for _, tc := range []struct {
		name string
		skip func(*kindBoard) uuid.UUID
		want *bool
	}{
		{"its controller's next untap step", func(*kindBoard) uuid.UUID { return uuid.Nil }, nil},
		{"the seat's next untap step", func(b *kindBoard) uuid.UUID { return b.seat.ID }, nil},
		{"another player's untap step", func(b *kindBoard) uuid.UUID { return b.other.ID }, verdict(true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, ids := lastTapBoard(t, 1, thermoAlchemist)
			advanceTo(t, b.g, game.StepEnd)
			b.g.WithWriteLock(func() {
				for i := range b.g.Battlefield.Cards {
					if c := &b.g.Battlefield.Cards[i]; c.InstanceID == ids[0] {
						c.NextUntapSkips = []game.UntapSkip{{Player: tc.skip(b)}}
					}
				}
			})
			wantVerdict(t, b.movesAt(t, game.StepEnd), "Thermo-Alchemist", ids[0], legal.KindActivate, tc.want)
		})
	}
}
