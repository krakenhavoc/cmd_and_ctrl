package boardtext_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// detailView is Bo attacking Ann and a third seat, with commander damage,
// a spell on the stack and a choice owed.
func detailView() *protocol.GameView {
	v := view()
	v.Seats = append(v.Seats, protocol.PlayerView{ID: "c", Name: "Cy", Seat: 2, Life: 12})
	v.Turn.Step, v.Turn.ActiveSeat = "declare_blockers", 1
	v.Monarch, v.DayNight = "c", "night"
	v.Seats[0].CommanderDamage = map[string]int{"cmd": 14, "gone": 3, "none": 0}
	v.Seats[0].Library.Cards = []protocol.CardView{{InstanceID: "l1", Name: "Buried"}, {InstanceID: "l2"}, {InstanceID: "l3", Name: "Second"}, {InstanceID: "l4", Name: "First"}}
	v.Seats[0].Hand.Cards = []protocol.CardView{{Name: "Colossus", ManaCost: "{7}", TypeLine: "Creature — Golem", Power: 9, Toughness: 8}, {Name: "Goyf", TypeLine: "Creature — Lhurgoyf"}}
	v.Seats[1].LandDropsPerTurn, v.Seats[1].LandsPlayedThisTurn = 1, 1
	v.Seats[1].Hand.Cards = []protocol.CardView{{InstanceID: "h1", Name: "Wrath of God"}}
	v.Seats[2].Command.Cards = []protocol.CardView{{InstanceID: "cy", Name: "Krenko", ManaCost: "{2}{R}{R}", Owner: "c"}}
	v.Seats[2].CommanderCasts = map[string]int{"cy": 2}
	tap := []protocol.ManaAbilityView{{TapCost: true}}
	v.Battlefield.Cards = []protocol.CardView{
		{InstanceID: "cmd", Name: "Atraxa", Controller: "b", Owner: "b", TypeLine: "Creature", Power: 4, Toughness: 4, Abilities: []string{"flying"}, AttackingTarget: "a", AttackingTargetKind: "player", IsCommander: true},
		{InstanceID: "ox", Name: "Ox", Controller: "b", TypeLine: "Creature", Power: 6, Toughness: 6, AttackingTarget: "a", AttackingTargetKind: "player"},
		{InstanceID: "r1", Name: "Rat", Controller: "b", TypeLine: "Creature", Power: 1, Toughness: 1, AttackingTarget: "pw", AttackingTargetKind: "planeswalker", DefendingPlayer: "c", Goaders: []string{"a"}},
		{InstanceID: "pw", Name: "Jace", Controller: "c", TypeLine: "Planeswalker", Counters: map[string]int{"loyalty": 3}},
		{InstanceID: "wall", Name: "Wall", Controller: "a", TypeLine: "Creature", Toughness: 5, BlockingTarget: "ox", Restrictions: []string{"cant_attack"}},
		{InstanceID: "f1", Name: "Forest", Controller: "a", TypeLine: "Basic Land — Forest", ManaAbilities: tap},
		{InstanceID: "f2", Name: "Forest", Controller: "a", TypeLine: "Basic Land — Forest", ManaAbilities: tap, Tapped: true},
		{InstanceID: "elf", Name: "Elf", Controller: "a", TypeLine: "Creature", Power: 1, Toughness: 1, ManaAbilities: tap, SummoningSick: true},
	}
	v.StackItems = []protocol.StackItemView{{ID: "s", Kind: "triggered", Controller: "b", Label: "Atraxa trigger",
		AbilityText: "At the beginning of your end step,\nproliferate.", XValue: 3, CantBeCountered: true}}
	v.PendingChoices = []protocol.PendingChoiceView{{ID: "q", Kind: "confirm", Chooser: "a"}}
	return v
}

func TestDetailSaysWhatADecisionTurnsOn(t *testing.T) {
	got := boardtext.Render(detailView(), "a", boardtext.Options{Detail: true})
	for _, want := range []string{
		" — monarch: Cy — night\n",
		"  commander damage taken: 14 from Atraxa (Bo's), 3 from a commander you can't see now (21 from one commander loses the game)\n",
		"  attacking Ann (YOU) (40 life): Atraxa 4/4 (flying); Ox 6/6 blocked by Wall 0/5 — total power with no blocker: 4\n",
		"  attacking Jace (defended by Cy): Rat 1/1 — total power with no blocker: 1\n",
		"Rat 1/1 (attacking Jace (defended by Cy), goaded by Ann (YOU))",
		"Wall 0/5 (blocking Ox, can't attack)",
		"  status: untapped mana sources 1 of 3; creatures 2, total power 1\n",
		"  status: land drops used 1 of 1; creatures 3, total power 11\n",
		"  command zone: Krenko {2}{R}{R} (cast from here 2 time(s): commander tax {4})\n",
		"  your hand: Colossus {7} — Creature — Golem 9/8; Goyf — Creature — Lhurgoyf\n",
		"  cards you know in their hand: Wrath of God\n",
		// The run from the top stops at the card the seat doesn't know.
		"  known top of library (next draw first): First, Second\n",
		"Atraxa trigger — triggered, controlled by Bo (X = 3; can't be countered) — text: At the beginning of your end step, proliferate.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "Buried") {
		t.Errorf("a card below an unknown one is given a place:\n%s", got)
	}
	// A reader that cuts from the end must reach the seats first.
	seats := strings.Index(got, "\nAnn (YOU) — ")
	for _, h := range []string{"\nSTACK", "\nCOMBAT", "\nYOU OWE A CHOICE"} {
		if i := strings.Index(got, h); i < 0 || i > seats {
			t.Errorf("%q is not above the seats:\n%s", h, got)
		}
	}
}

func TestDetailReadsTheTablesOwnCommanderDamage(t *testing.T) {
	v := detailView()
	v.Settings = &protocol.TableSettingsView{CommanderDamage: 15}
	if got := boardtext.Render(v, "a", boardtext.Options{Detail: true}); !strings.Contains(got, "(15 from one commander loses the game)") {
		t.Errorf("the table's own number is not read:\n%s", got)
	}
}

// The bot's prompt is held byte for byte: none of this reaches it.
func TestWithoutDetailTheBotsTextCarriesNoneOfIt(t *testing.T) {
	got := boardtext.Render(detailView(), "a", boardtext.Options{})
	for _, no := range []string{"commander damage", "COMBAT", "monarch", "status:", "goaded", "command zone", "Wrath of God", "known top", "text:", "9/8"} {
		if strings.Contains(got, no) {
			t.Errorf("the bot's text carries %q:\n%s", no, got)
		}
	}
	if !strings.Contains(got, "Ox 6/6 (attacking)") || !strings.Contains(got, "Wall 0/5 (blocking)") {
		t.Errorf("the bot's combat flags changed:\n%s", got)
	}
}

func TestExileIsListedOnlyWhenAsked(t *testing.T) {
	v := detailView()
	v.Exile.Cards = []protocol.CardView{{InstanceID: "x", Name: "Path Target", Owner: "b"}, {InstanceID: "y", Owner: "b", FaceDown: true}}
	if got := boardtext.Render(v, "a", boardtext.Options{Detail: true}); strings.Contains(got, "Path Target") {
		t.Errorf("exile listed unasked:\n%s", got)
	}
	if got := boardtext.Render(v, "a", boardtext.Options{Detail: true, Exile: true}); !strings.Contains(got, "  exile: Path Target, a face-down card\n") {
		t.Errorf("exile missing or a hidden card named:\n%s", got)
	}
}
