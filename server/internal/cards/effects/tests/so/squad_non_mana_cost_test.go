package testsso

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// squad_non_mana_cost_test.go — squad with a cost that is not only mana
// (#6084): Ruthless Radrat's "Squad—Exile four cards from your graveyard"
// and Thrill-Kill Disciple's "Squad—{1}, Discard a card". Each payment
// pays the card-shaped half again, through the cast path, the view and
// the bot enumerator.

const (
	squadRadratOracle   = "344671d1-8abf-4be1-93c9-ef917e88e6c9"
	squadDiscipleOracle = "7273118b-08af-41cd-a316-6bf61dc45b6c"
)

func TestSquadNonManaCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		squadRadratOracle:   "Ruthless Radrat",
		squadDiscipleOracle: "Thrill-Kill Disciple",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// squadGraveyard stocks my graveyard with n cards.
func squadGraveyard(p *game.Player, n int) []uuid.UUID {
	out := make([]uuid.UUID, 0, n)
	for range n {
		out = append(out, effectstest.GyCard(p, "Fodder", "Sorcery", "{1}", ""))
	}
	return out
}

// squadCastRadrat casts Ruthless Radrat from my hand, announcing squad
// `squads` times and naming `exile` to pay it.
func squadCastRadrat(t *testing.T, g *game.Game, squads int, exile []uuid.UUID) (uuid.UUID, error) {
	t.Helper()
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	id := effectstest.TmtB11Hand(g, me, "Ruthless Radrat", "Creature — Rat Mutant", squadRadratOracle, "{1}{B}{B}", 2, 2)
	effectstest.FloatMana(t, g, me, "{B}{B}{C}")
	paid := make([]int, squads)
	return id, g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, OptionalCosts: paid, ExileIDs: exile})
}

func TestRuthlessRadratSquadTwiceExilesEightAndMakesTwoCopies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	gy := squadGraveyard(me, 9)
	if _, err := squadCastRadrat(t, g, 2, gy[:8]); err != nil {
		t.Fatalf("cast with squad paid twice: %v", err)
	}
	for _, id := range gy[:8] {
		if !effectstest.InExile(g, id) {
			t.Fatalf("a named graveyard card was not exiled")
		}
	}
	if !effectstest.InGraveyard(me, gy[8]) {
		t.Error("the unnamed graveyard card left the graveyard")
	}
	effectstest.PassPriorityAroundTable(t, g)
	ids := effectstest.TmtB1Named(g, "Ruthless Radrat")
	if len(ids) != 3 {
		t.Fatalf("%d Ruthless Radrats, want the card and two token copies", len(ids))
	}
	tokens := 0
	for _, id := range ids {
		if effectstest.TmtB1Card(t, g, id).IsToken() {
			tokens++
		}
		effectstest.AssertKeywords(t, g, id, "menace")
	}
	if tokens != 2 {
		t.Errorf("%d tokens, want 2", tokens)
	}
}

func TestRuthlessRadratUnpaidSquadExilesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	squadGraveyard(me, 4)
	if _, err := squadCastRadrat(t, g, 0, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(effectstest.TmtB1Named(g, "Ruthless Radrat")); n != 1 {
		t.Errorf("%d Radrats, want 1", n)
	}
	if me.Graveyard.Size() != 4 {
		t.Errorf("graveyard holds %d, want 4", me.Graveyard.Size())
	}
}

// Each payment exiles exactly four: two payments with four cards, or one
// with eight, is refused, and nothing is exiled.
func TestRuthlessRadratSquadRefusesTheWrongCount(t *testing.T) {
	for _, tc := range []struct {
		name   string
		squads int
		exile  int
	}{
		{"two payments, four cards", 2, 4},
		{"one payment, eight cards", 1, 8},
		{"no payment, four cards", 0, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			gy := squadGraveyard(me, 8)
			if _, err := squadCastRadrat(t, g, tc.squads, gy[:tc.exile]); !errors.Is(err, game.ErrInvalidParam) {
				t.Fatalf("cast = %v, want ErrInvalidParam", err)
			}
			if me.Graveyard.Size() != 8 {
				t.Errorf("a refused cast exiled cards (graveyard %d)", me.Graveyard.Size())
			}
		})
	}
}

// squadCastDisciple casts Thrill-Kill Disciple from my hand, announcing
// squad `squads` times and discarding `discard` to pay it.
func squadCastDisciple(t *testing.T, g *game.Game, squads int, discard []uuid.UUID) (uuid.UUID, error) {
	t.Helper()
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	id := effectstest.TmtB11Hand(g, me, "Thrill-Kill Disciple", "Creature — Human Mercenary", squadDiscipleOracle, "{2}{R}", 3, 2)
	mana := "{R}{C}{C}"
	paid := make([]int, squads)
	for range squads {
		mana += "{C}"
	}
	effectstest.FloatMana(t, g, me, mana)
	return id, g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, OptionalCosts: paid, DiscardIDs: discard})
}

func squadHand(g *game.Game, p *game.Player, n int) []uuid.UUID {
	out := make([]uuid.UUID, 0, n)
	for range n {
		out = append(out, effectstest.HandCardOf(g, p, "Spare", "Sorcery", "{1}", ""))
	}
	return out
}

func TestThrillKillDiscipleSquadTwiceDiscardsTwoAndMakesTwoCopies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hand := squadHand(g, me, 3)
	if _, err := squadCastDisciple(t, g, 2, hand[:2]); err != nil {
		t.Fatalf("cast with squad paid twice: %v", err)
	}
	for _, id := range hand[:2] {
		if !effectstest.InGraveyard(me, id) {
			t.Fatal("a named hand card was not discarded")
		}
	}
	if !effectstest.InHand(me, hand[2]) {
		t.Error("the unnamed hand card was discarded")
	}
	effectstest.PassPriorityAroundTable(t, g)
	ids := effectstest.TmtB1Named(g, "Thrill-Kill Disciple")
	if len(ids) != 3 {
		t.Fatalf("%d Thrill-Kill Disciples, want the card and two token copies", len(ids))
	}
}

func TestThrillKillDiscipleSquadRefusesTheWrongDiscards(t *testing.T) {
	for _, tc := range []struct {
		name    string
		squads  int
		discard int
	}{
		{"two payments, one card", 2, 1},
		{"one payment, two cards", 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			hand := squadHand(g, me, 3)
			if _, err := squadCastDisciple(t, g, tc.squads, hand[:tc.discard]); err == nil {
				t.Fatal("the cast was accepted")
			}
			for _, id := range hand {
				if !effectstest.InHand(me, id) {
					t.Fatal("a refused cast discarded a card")
				}
			}
		})
	}
}

// "When this creature dies, create a Junk token" — the card and each copy.
func TestThrillKillDiscipleDiesMakesAJunk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hand := squadHand(g, me, 1)
	if _, err := squadCastDisciple(t, g, 1, hand); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	ids := effectstest.TmtB1Named(g, "Thrill-Kill Disciple")
	if len(ids) != 2 {
		t.Fatalf("%d Disciples, want 2", len(ids))
	}
	for _, id := range ids {
		effectstest.B27Kill(g, id)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(effectstest.TmtB1Named(g, "Junk")); n != 2 {
		t.Errorf("%d Junk tokens, want one per Disciple that died", n)
	}
}

// squadHandView is the viewer's own view of a card in their hand.
func squadHandView(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) protocol.CardView {
	t.Helper()
	v := protocol.ViewOfGameFor(g, p.ID.String())
	for _, s := range v.Seats {
		for _, c := range s.Hand.Cards {
			if c.InstanceID == id.String() {
				return c
			}
		}
	}
	t.Fatal("the card is not in the caster's hand view")
	return protocol.CardView{}
}

// The offer carries the per-payment exile and stops its stepper at what
// the graveyard covers (CR 118.3).
func TestRuthlessRadratViewCapsSquadAtTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	squadGraveyard(me, 9)
	id := effectstest.TmtB11Hand(g, me, "Ruthless Radrat", "Creature — Rat Mutant", squadRadratOracle, "{1}{B}{B}", 2, 2)
	c := squadHandView(t, g, me, id)
	if len(c.OptionalCosts) != 1 {
		t.Fatalf("optional_costs = %+v, want the squad offer", c.OptionalCosts)
	}
	o := c.OptionalCosts[0]
	if o.Key != effects.SquadKey || o.ExileCostN != 4 || len(o.ExileCostOptions) != 9 || o.MaxTimes != 2 {
		t.Errorf("squad offer = key %q, exile_cost_n %d, %d options, max_times %d; want squad, 4, 9, 2",
			o.Key, o.ExileCostN, len(o.ExileCostOptions), o.MaxTimes)
	}
	if o.CollectEvidence != 0 || o.EvidenceOptions != nil {
		t.Error("the squad exile is shipped as collect evidence")
	}
}

func TestThrillKillDiscipleViewCapsSquadAtTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	squadHand(g, me, 3)
	id := effectstest.TmtB11Hand(g, me, "Thrill-Kill Disciple", "Creature — Human Mercenary", squadDiscipleOracle, "{2}{R}", 3, 2)
	c := squadHandView(t, g, me, id)
	if len(c.OptionalCosts) != 1 {
		t.Fatalf("optional_costs = %+v, want the squad offer", c.OptionalCosts)
	}
	o := c.OptionalCosts[0]
	// Every hand card but the Disciple itself can pay one payment.
	want := min(me.Hand.Size()-1, 20)
	if o.DiscardCards != 1 || o.ManaCost != "{1}" || o.MaxTimes != want {
		t.Errorf("squad offer = discard_cards %d, mana %q, max_times %d; want 1, {1}, %d", o.DiscardCards, o.ManaCost, o.MaxTimes, want)
	}
	if want >= 20 {
		t.Fatalf("the hand holds %d cards; the test needs fewer than 21 to see the cap", me.Hand.Size())
	}
}

// The bot names four graveyard cards per payment, and offers no count the
// graveyard cannot cover.
func TestRuthlessRadratEnumeratorExilesFourPerPayment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	squadGraveyard(me, 9)
	id := effectstest.TmtB11Hand(g, me, "Ruthless Radrat", "Creature — Rat Mutant", squadRadratOracle, "{1}{B}{B}", 2, 2)
	effectstest.FillPoolColored(me, "B", 3)
	seen := map[int]bool{}
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != "cast_spell" || m.Source != id {
			continue
		}
		var p struct {
			OptionalCosts []int    `json:"optional_costs"`
			ExileIDs      []string `json:"exile_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if len(p.ExileIDs) != 4*len(p.OptionalCosts) {
			t.Errorf("a move pays squad %d times with %d cards", len(p.OptionalCosts), len(p.ExileIDs))
		}
		seen[len(p.OptionalCosts)] = true
	}
	if !seen[0] || !seen[1] || !seen[2] || seen[3] {
		t.Errorf("squad counts offered %v, want 0, 1 and 2 over a graveyard of nine", seen)
	}
}

// The bot discards one card per payment.
func TestThrillKillDiscipleEnumeratorDiscardsOnePerPayment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	id := effectstest.TmtB11Hand(g, me, "Thrill-Kill Disciple", "Creature — Human Mercenary", squadDiscipleOracle, "{2}{R}", 3, 2)
	effectstest.FillPoolColored(me, "R", 6)
	seen := map[int]bool{}
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != "cast_spell" || m.Source != id {
			continue
		}
		var p struct {
			OptionalCosts []int    `json:"optional_costs"`
			DiscardIDs    []string `json:"discard_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if len(p.DiscardIDs) != len(p.OptionalCosts) {
			t.Errorf("a move pays squad %d times with %d discards", len(p.OptionalCosts), len(p.DiscardIDs))
		}
		seen[len(p.OptionalCosts)] = true
	}
	if !seen[0] || !seen[2] {
		t.Errorf("squad counts offered %v, want the unpaid cast and a repeated one", seen)
	}
}

// Register holds a squad cost's card-shaped half to what the cast path
// sums per payment, and keeps every other card-shaped repeat refused.
func TestRegisterRefusesMalformedSquadCardCosts(t *testing.T) {
	both := effects.SquadDiscard("{1}", 1, 20)
	both.ExileCards = effects.ExileCardsFromGraveyard(4, "four cards", nil)
	landDiscard := effects.SquadDiscard("{1}", 1, 20)
	landDiscard.DiscardLand = true
	xExile := effects.SquadExileFromGraveyard(4, "four cards", 20)
	xExile.ExileCards = &game.ExileCost{Label: "X cards", From: game.ZoneGraveyard, CountFromX: true}
	sacrifice := effects.SquadDiscard("{1}", 1, 20)
	sacrifice.Sacrifice = effects.SacrificeCost("a creature", effects.Creature()).Sacrifice
	kicker := effects.Kicker("{1}")
	kicker.DiscardCards, kicker.Repeat = 1, 5
	for name, spec := range map[string]effects.Spec{
		"discard and exile": {OptionalCosts: []game.AdditionalCost{both}},
		"a land discard":    {OptionalCosts: []game.AdditionalCost{landDiscard}},
		"an X exile":        {OptionalCosts: []game.AdditionalCost{xExile}},
		"a sacrifice":       {OptionalCosts: []game.AdditionalCost{sacrifice}},
		"beside a mandatory exile": {
			AdditionalCost: effects.ExileFromGraveyardCost(2, "two cards", nil),
			OptionalCosts:  []game.AdditionalCost{effects.SquadExileFromGraveyard(4, "four cards", 20)},
		},
		"a repeated kicker discard": {OptionalCosts: []game.AdditionalCost{kicker}},
	} {
		spec.OracleID = uuid.NewString()
		spec.Name = "Malformed Squad (" + name + ")"
		spec.Triggered = []game.TriggeredAbility{effects.Squad(spec.Name)}
		if msg := effectstest.RegisterPanics(spec); msg == "" {
			t.Errorf("%s: Register accepted it", name)
		}
	}
}
