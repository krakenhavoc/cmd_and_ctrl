package boardtext_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func view() *protocol.GameView {
	v := &protocol.GameView{}
	v.Turn.Seq = 5
	v.Turn.Number = 3
	v.Turn.Step = "precombat_main"
	v.Turn.ActiveSeat = 0
	v.Turn.PriorityHolder = 0
	v.Seats = []protocol.PlayerView{{ID: "a", Name: "Ann", Seat: 0, Life: 40}, {ID: "b", Name: "Bo", Seat: 1, Life: 38}}
	v.Seats[0].Hand.Count = 1
	v.Seats[0].Hand.Cards = []protocol.CardView{{Name: "Odd Spell", ManaCost: "{1}{R}", TypeLine: "Sorcery", Unimplemented: true}}
	v.Battlefield.Cards = []protocol.CardView{{Name: "Odd Bear", Controller: "a", TypeLine: "Creature", Power: 2, Toughness: 2, Unimplemented: true}}
	return v
}

func TestRenderBotFlavourIsTerse(t *testing.T) {
	got := boardtext.Render(view(), "a", boardtext.Options{})
	for _, want := range []string{
		"TURN 5 (round 3) — precombat main — active player: Ann (YOU) — priority: Ann (YOU)\n",
		"Ann (YOU) — 40 life, 1 cards in hand, 0 in library\n",
		"  battlefield: Odd Bear 2/2 (unimplemented)\n",
		"  your hand: Odd Spell {1}{R} — Sorcery (unimplemented)\n",
		"Bo — 38 life, 0 cards in hand, 0 in library\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, boardtext.UnimplementedNote) {
		t.Error("the note must stay off unless asked for")
	}
}

// #2698 (CR 701.60): a suspected creature says so, beside the menace
// its ability list carries, so a model seat is told why it cannot block.
func TestRenderMarksASuspectedCreature(t *testing.T) {
	v := view()
	v.Battlefield.Cards = []protocol.CardView{{
		Name: "Barbed Servitor", Controller: "a", TypeLine: "Artifact Creature", Power: 2, Toughness: 2,
		Suspected: true, Abilities: []string{"indestructible", "menace"},
	}}
	got := boardtext.Render(v, "a", boardtext.Options{})
	if want := "  battlefield: Barbed Servitor 2/2 (suspected, indestructible menace)\n"; !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
}

// ADR 0129 §7: each seat's non-zero player counters follow its pool, in
// name order, so a model seat sees the energy it can pay.
func TestRenderPrintsPlayerCounters(t *testing.T) {
	v := view()
	v.Seats[0].ManaPool = protocol.ManaPoolOf("{G}")
	v.Seats[0].Counters = map[string]int{"poison": 2, "energy": 4, "rad": 0}
	got := boardtext.Render(v, "a", boardtext.Options{})
	if want := "Ann (YOU) — 40 life, 1 cards in hand, 0 in library, mana pool {G}, 4 energy, 2 poison\n"; !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
	if !strings.Contains(got, "Bo — 38 life, 0 cards in hand, 0 in library\n") {
		t.Errorf("a seat with no counters grew a counters phrase:\n%s", got)
	}
}

// ADR 0138 §8: a seat with speed says so after its counters, and max
// speed is named; a seat with none says nothing.
func TestRenderPrintsSpeed(t *testing.T) {
	v := view()
	v.Seats[0].Speed = 3
	v.Seats[1].Speed = 4
	got := boardtext.Render(v, "a", boardtext.Options{})
	if want := "Ann (YOU) — 40 life, 1 cards in hand, 0 in library, speed 3\n"; !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
	if want := "Bo — 38 life, 0 cards in hand, 0 in library, speed 4 (max speed)\n"; !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
	v.Seats[0].Speed, v.Seats[1].Speed = 0, 0
	if got := boardtext.Render(v, "a", boardtext.Options{}); strings.Contains(got, "speed") {
		t.Errorf("a seat with no speed grew a speed phrase:\n%s", got)
	}
}

// ADR 0129 §3: an energy payment the seat owes says how much, and a
// pay_amount prompt its bounds, the card's threshold and the unit.
func TestRenderEnergyPrompts(t *testing.T) {
	v := view()
	two := 2
	v.PendingChoices = []protocol.PendingChoiceView{
		{ID: "p1", Kind: "pay_unless", Chooser: "a", Reason: "Thriving Rhino — pay {E}{E}?", Count: 1, PayEnergy: &two},
		{ID: "p2", Kind: "pay_amount", Chooser: "a", Reason: "Harnessed Lightning", Count: 1,
			PayAmount: &protocol.PayAmountView{Min: 0, Max: 5, Goal: 3, Unit: "damage"}},
		{ID: "p3", Kind: "pay_amount", Chooser: "a", Reason: "Necrodominance", Count: 1,
			PayAmount: &protocol.PayAmountView{Min: 0, Max: 30, Goal: 3, Unit: "cards", Resource: "life"}},
		{ID: "p4", Kind: "pay_amount", Chooser: "a", Reason: "Volcano Hellion", Count: 1,
			PayAmount: &protocol.PayAmountView{Min: 0, Max: 1_000_000, NoMax: true, Goal: 4, Unit: "damage", Resource: "none", SelfDamage: true}},
	}
	got := boardtext.Render(v, "a", boardtext.Options{})
	for _, want := range []string{
		"YOU OWE A CHOICE: pay_unless — Thriving Rhino — pay {E}{E}? (pay 2 energy) (choose 1)\n",
		"YOU OWE A CHOICE: pay_amount — Harnessed Lightning (pay nothing, or 1 to 5 energy; 3 reaches the card's threshold; one energy is one point of damage)\n",
		"YOU OWE A CHOICE: pay_amount — Necrodominance (pay no life, or 1 to 30 life; 3 reaches the card's threshold; one life is one point of cards)\n",
		"YOU OWE A CHOICE: pay_amount — Volcano Hellion (choose a number, 0 or more; 4 reaches the card's threshold; you are dealt the same amount; each point is one point of damage)\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestRenderCompoundWardLifeCost(t *testing.T) {
	v := view()
	v.PendingChoices = []protocol.PendingChoiceView{{
		ID: "ward", Kind: "pay_unless", Chooser: "a", Reason: "Ward — pay {2}",
		PayCost: "{2}", LifeCost: 2,
	}}
	for _, blocked := range []bool{false, true} {
		v.PendingChoices[0].LifeCostUnpayable = blocked
		got := boardtext.Render(v, "a", boardtext.Options{})
		if !strings.Contains(got, "Ward — pay {2} (also pay 2 life)") {
			t.Fatalf("mandatory life payment missing: %s", got)
		}
		if strings.Contains(got, "life payment unavailable") != blocked {
			t.Fatalf("life payment availability missing: %s", got)
		}
	}
}

// #4613: a confirm that gives poison counters says so, so an agent seat reading
// the board alone does not take "Get 5 poison counters" for a free button.
func TestRenderConfirmPoisonCost(t *testing.T) {
	v := view()
	v.PendingChoices = []protocol.PendingChoiceView{{
		ID: "ward", Kind: "confirm", Chooser: "a", Reason: "Ward — get 5 poison counters, or it is countered",
		PoisonCost: 5,
	}}
	got := boardtext.Render(v, "a", boardtext.Options{})
	if !strings.Contains(got, "(accepting gives you 5 poison counters)") {
		t.Fatalf("the poison cost is missing: %s", got)
	}
}

// A stack item aimed at a card in a graveyard names it: agent seats read
// Animate Dead, Victimize and Eternal Witness as "targets: something".
func TestRenderNamesAGraveyardTarget(t *testing.T) {
	v := view()
	v.Seats[1].Graveyard.Cards = []protocol.CardView{{InstanceID: "gy-1", Name: "Blood Artist", Owner: "b"}}
	v.StackItems = []protocol.StackItemView{{
		ID: "s-1", Kind: "spell", Label: "Animate Dead", Controller: "a",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: "gy-1"}},
	}}
	got := boardtext.Render(v, "a", boardtext.Options{})
	if !strings.Contains(got, "targets: Blood Artist (in a graveyard)") {
		t.Fatalf("the graveyard target is not named: %s", got)
	}
}

// #3015: a trigger-order prompt says why it was asked, as the browser's
// prompt does. An agent seat saw only "Order your triggers (choose 2)".
func TestRenderSaysWhyTheTriggerOrderWasAsked(t *testing.T) {
	v := view()
	why := "The game can't yet compare Tireless Provisioner's trigger with the others, so it can't tell whether the order matters."
	v.PendingChoices = []protocol.PendingChoiceView{{
		ID: "order", Kind: "trigger_order", Chooser: "a", Reason: "Order your triggers", Count: 2,
		TriggerOrderWhy: why,
	}}
	got := boardtext.Render(v, "a", boardtext.Options{})
	if !strings.Contains(got, "Order your triggers ("+why+")") {
		t.Fatalf("the reason is missing: %s", got)
	}
}

// #2794: the MCP seat asks for each owed choice's id, the handle its
// legal_moves(choice) takes; the bot's prompt keeps the kind alone.
func TestRenderChoiceIDsOnlyWhenAsked(t *testing.T) {
	v := view()
	v.PendingChoices = []protocol.PendingChoiceView{{ID: "c-1", Kind: "search_library", Chooser: "a", Reason: "Circuitous Route", Count: 2}}
	if got := boardtext.Render(v, "a", boardtext.Options{ChoiceIDs: true}); !strings.Contains(got,
		"YOU OWE A CHOICE: search_library [id c-1] — Circuitous Route (choose 2)\n") {
		t.Errorf("no choice id:\n%s", got)
	}
	if got := boardtext.Render(v, "a", boardtext.Options{}); strings.Contains(got, "c-1") {
		t.Errorf("the bot's board printed the choice id:\n%s", got)
	}
}

func TestRenderEarlierPermanentChoicesFromFilteredView(t *testing.T) {
	v := view()
	v.Battlefield.Cards = []protocol.CardView{
		{InstanceID: "forest-id", Name: "Forest", Controller: "a", TypeLine: "Basic Land — Forest"},
		{
			InstanceID: "face-down-id", Name: "Hidden Assassin", Controller: "b",
			FaceDown: true, FaceDownKind: "morphed",
		},
	}
	v.PendingChoices = []protocol.PendingChoiceView{{
		Kind: "choose_cards", Chooser: "b", Reason: "Liliana, Dreadhorde General",
		EarlierChoices: []protocol.EarlierChoiceView{
			{PlayerID: "a", CardIDs: []string{"forest-id"}},
			{PlayerID: "b", CardIDs: []string{"face-down-id"}},
		},
	}}

	got := boardtext.Render(v, "b", boardtext.Options{})
	for _, want := range []string{
		"YOU OWE A CHOICE: choose_cards — Liliana, Dreadhorde General",
		"earlier choices: Ann chose Forest; Bo (YOU) chose a face-down 2/2 creature",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "Hidden Assassin") {
		t.Errorf("the filtered face-down card identity leaked into the prompt:\n%s", got)
	}
}

func TestRenderNoteUnimplementedForTheAgent(t *testing.T) {
	got := boardtext.Render(view(), "a", boardtext.Options{NoteUnimplemented: true})
	for _, want := range []string{
		"Odd Bear 2/2 (" + boardtext.UnimplementedNote + ")",
		"Odd Spell {1}{R} — Sorcery (" + boardtext.UnimplementedNote + ")",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestRenderCapsZones(t *testing.T) {
	v := view()
	for i := 0; i < 5; i++ {
		v.Seats[0].Graveyard.Cards = append(v.Seats[0].Graveyard.Cards, protocol.CardView{Name: "G"})
	}
	got := boardtext.Render(v, "a", boardtext.Options{MaxZoneCards: 2})
	if !strings.Contains(got, "  graveyard: G, G, … and 3 more\n") {
		t.Errorf("cap not applied:\n%s", got)
	}
}

// #2279: Number is the round; the log counts turns (Seq). The line prints
// both, labelled, and a view with no turn sequence says ROUND, not TURN.
func TestRenderLabelsTheRoundAndTheTurn(t *testing.T) {
	v := view()
	if got := boardtext.Render(v, "a", boardtext.Options{}); !strings.HasPrefix(got, "TURN 5 (round 3) — ") {
		t.Errorf("turn line: %q", strings.SplitN(got, "\n", 2)[0])
	}
	v.Turn.Seq = 0
	if got := boardtext.Render(v, "a", boardtext.Options{}); !strings.HasPrefix(got, "ROUND 3 — ") {
		t.Errorf("no sequence: %q", strings.SplitN(got, "\n", 2)[0])
	}
}

// #2390: CR 903.9b's commander question says when the commander is
// headed for a hand, which its Reason does not.
func TestRenderSaysWhereABouncedCommanderGoes(t *testing.T) {
	const note = "(if you say no it goes to your hand, where you can cast it without the commander tax)"
	for _, hand := range []bool{true, false} {
		v := view()
		v.PendingChoices = []protocol.PendingChoiceView{{
			ID: "c", Kind: "optional_replacement", Chooser: "a", Count: 1,
			Reason: "Send commander to command zone instead?", PlayableFromZone: hand,
		}}
		got := boardtext.Render(v, "a", boardtext.Options{})
		if strings.Contains(got, note) != hand {
			t.Errorf("headed for a hand %v: the note's presence is wrong in\n%s", hand, got)
		}
	}
}

// #2559: a seat under Memory Vessel's hand ban says so, and each seat
// lists the exiled cards it may play — the table's grants are public.
func TestRenderSaysWhoMayPlayFromExileAndAHandBan(t *testing.T) {
	v := view()
	v.Seats[0].CantPlayFromHand = "You can't play cards from your hand — Memory Vessel"
	v.Exile.Cards = []protocol.CardView{
		{Name: "Forest", Owner: "a", ExilePlay: &protocol.ExilePlayView{Player: "a"}},
		{Name: "Shock", Owner: "b", ExilePlay: &protocol.ExilePlayView{Player: "b"}},
		{Name: "Gone", Owner: "b"},
	}
	got := boardtext.Render(v, "a", boardtext.Options{})
	for _, want := range []string{
		"Ann (YOU) — 40 life, 1 cards in hand, 0 in library, CAN'T PLAY CARDS FROM HAND\n",
		"  may play from exile: Forest\n",
		"  may play from exile: Shock\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "Gone") {
		t.Errorf("an exiled card nobody may play was listed:\n%s", got)
	}
}

// #2792: the issue's board. Avenger, 23 identical Plants (one tapped),
// Zombies and lands. Nothing may vanish, and the Plants collapse.
func issueBoard() *protocol.GameView {
	v := view()
	var cs []protocol.CardView
	add := func(c protocol.CardView, n int) {
		c.Controller = "a"
		for i := 0; i < n; i++ {
			cs = append(cs, c)
		}
	}
	add(protocol.CardView{Name: "Field of the Dead", TypeLine: "Land", Tapped: true}, 1)
	add(protocol.CardView{Name: "Forest", TypeLine: "Basic Land — Forest", Tapped: true}, 6)
	add(protocol.CardView{Name: "Path of Ancestry", TypeLine: "Land", Tapped: true}, 1)
	add(protocol.CardView{Name: "Plant", TypeLine: "Token Creature — Plant", IsToken: true, Power: 4, Toughness: 5, Counters: map[string]int{"+1/+1": 4}}, 22)
	add(protocol.CardView{Name: "Plant", TypeLine: "Token Creature — Plant", IsToken: true, Power: 4, Toughness: 5, Tapped: true, Counters: map[string]int{"+1/+1": 4}}, 1)
	add(protocol.CardView{Name: "Avenger of Zendikar", TypeLine: "Creature — Elemental", Power: 5, Toughness: 5}, 1)
	add(protocol.CardView{Name: "Zombie", TypeLine: "Token Creature — Zombie", IsToken: true, Power: 2, Toughness: 2}, 5)
	add(protocol.CardView{Name: "Myriad Landscape", TypeLine: "Land"}, 1)
	v.Battlefield.Cards = cs
	return v
}

func TestBattlefieldGroupsIdenticalPermanents(t *testing.T) {
	got := boardtext.Render(issueBoard(), "a", boardtext.Options{})
	for _, want := range []string{
		"Plant 4/5 (4 +1/+1) x22",
		"Plant 4/5 (tapped, 4 +1/+1)", // tapped splits from the untapped group
		"Avenger of Zendikar 5/5",
		"Zombie 2/2 x5",
		"Forest (tapped) x6",
		"Myriad Landscape",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "more") || strings.Contains(got, "…") {
		t.Errorf("nothing should be cut at the default cap:\n%s", got)
	}
	t.Logf("%d bytes:\n%s", len(got), got)
}

func TestBattlefieldCountersSplitGroups(t *testing.T) {
	v := view()
	v.Battlefield.Cards = []protocol.CardView{
		{Name: "Bear", Controller: "a", TypeLine: "Creature", Power: 3, Toughness: 3, Counters: map[string]int{"+1/+1": 1}},
		{Name: "Bear", Controller: "a", TypeLine: "Creature", Power: 4, Toughness: 4, Counters: map[string]int{"+1/+1": 2}},
		{Name: "Bear", Controller: "a", TypeLine: "Creature", Power: 3, Toughness: 3, Counters: map[string]int{"+1/+1": 1}},
	}
	got := boardtext.Render(v, "a", boardtext.Options{})
	if !strings.Contains(got, "battlefield: Bear 3/3 (1 +1/+1) x2, Bear 4/4 (2 +1/+1)\n") {
		t.Errorf("counters did not split groups:\n%s", got)
	}
}

func TestBattlefieldCutKeepsDecisionsAndCountsTheRest(t *testing.T) {
	// 9 groups at cap 4: the creature and the three non-basic lands stay;
	// Forests, both Plant groups and the Zombies go, and are counted.
	got := boardtext.Render(issueBoard(), "a", boardtext.Options{MaxZoneCards: 4, MoreHint: " (see full)"})
	for _, want := range []string{"Avenger of Zendikar", "Field of the Dead", "Path of Ancestry", "Myriad Landscape"} {
		if !strings.Contains(got, want) {
			t.Errorf("%s was cut:\n%s", want, got)
		}
	}
	// 6 Forests + 22 + 1 Plants + 5 Zombies.
	if !strings.Contains(got, "… and 34 more (see full)\n") {
		t.Errorf("tail is not the exact count:\n%s", got)
	}
}

func TestBattlefieldCutPrefersNewestWithinAClass(t *testing.T) {
	v := view()
	v.Battlefield.Cards = []protocol.CardView{
		{Name: "Old Token", Controller: "a", TypeLine: "Token Creature", IsToken: true},
		{Name: "New Token", Controller: "a", TypeLine: "Token Creature", IsToken: true},
	}
	got := boardtext.Render(v, "a", boardtext.Options{MaxZoneCards: 1})
	if !strings.Contains(got, "battlefield: New Token 0/0, … and 1 more\n") {
		t.Errorf("newest arrival should survive:\n%s", got)
	}
}

// ADR 0187 §5, §7: an either payment names each way to pay, so a reader
// of the board alone (the MCP seat) sees what the one question offers,
// and which branch the seat can't make.
func TestRenderEitherPayment(t *testing.T) {
	v := view()
	v.PendingChoices = []protocol.PendingChoiceView{{
		ID: "w", Kind: "pay_unless", Chooser: "a", Reason: "Worms of the Earth — sacrifice two lands or take 5 damage?", Count: 1,
		PayEither: []protocol.PayOptionView{
			{Action: "sacrifice", Count: 2, Words: "sacrifice two lands", Payable: false},
			{Action: "damage", Count: 5, Words: "take 5 damage", Payable: true},
		},
	}}
	got := boardtext.Render(v, "a", boardtext.Options{})
	want := "(pay one of: sacrifice two lands (you can't); or take 5 damage) (choose 1)"
	if !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
}

// The context guard's option hides the names in an opponent's graveyard
// and keeps the count; the seat's own is untouched.
func TestOmitOpponentGraveyards(t *testing.T) {
	v := protocol.GameView{Seats: []protocol.PlayerView{
		{ID: "a", Name: "Me", Graveyard: protocol.ZoneView{Cards: []protocol.CardView{{Name: "Mine"}}}},
		{ID: "b", Name: "Them", Graveyard: protocol.ZoneView{Cards: []protocol.CardView{{Name: "Theirs"}, {Name: "Other"}}}},
		{ID: "c", Name: "Empty"},
	}}
	if got := boardtext.Render(&v, "a", boardtext.Options{}); !strings.Contains(got, "  graveyard: Theirs, Other\n") {
		t.Errorf("the default render lost an opponent's graveyard:\n%s", got)
	}
	got := boardtext.Render(&v, "a", boardtext.Options{OmitOpponentGraveyards: true})
	if !strings.Contains(got, "  graveyard: Mine\n") || !strings.Contains(got, "  graveyard: 2 cards, not listed\n") ||
		strings.Contains(got, "Theirs") || strings.Count(got, "graveyard:") != 2 {
		t.Errorf("render:\n%s", got)
	}
}
