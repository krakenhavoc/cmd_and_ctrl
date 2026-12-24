package botarena_test

import (
	"context"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// unused_rows_live_test.go — #6665: the twelve rows the sweep found almost
// never used, each on a board where the row is right and on one where it is
// wrong. The engine offers the moves and the catalog's own declaration
// reaches the heuristic, so a row that loses its Purpose fails here; the
// tests in aiseat/heuristic hand-write their views.

// liveCard is a permanent or a card in hand with its live catalog rows.
func liveCard(name, typeLine, cost, oracleID string, power, toughness int) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracleID,
		Power: power, Toughness: toughness}
}

func colored(c game.Card, colors ...string) game.Card {
	c.Colors = colors
	return c
}

func tapped(c game.Card) game.Card {
	c.Tapped = true
	return c
}

func times(n int, c game.Card) []game.Card {
	out := make([]game.Card, n)
	for i := range out {
		out[i] = c
	}
	return out
}

func counters(c game.Card, kind string, n int) game.Card {
	c.Counters = map[string]int{kind: n}
	return c
}

// liveBoard is what liveWindow puts on the table.
type liveBoard struct {
	step      game.Step
	mine, opp []game.Card // battlefield; opp is the next seat's
	hand      []game.Card
	oppHands  int         // cards in each opponent's hand
	exiled    []game.Card // the next seat's cards, in exile
	oppLife   int
}

// liveWindow is the active seat's own turn at b.step on a real engine.
func liveWindow(t *testing.T, b liveBoard) aiseat.Input {
	t.Helper()
	g := game.NewGame()
	for _, seat := range []string{"A", "B", "C", "D"} {
		deck := []game.Card{game.NewCommander("Commander "+seat, uuid.Nil)}
		for range 60 {
			deck = append(deck, game.NewCard("Filler "+seat, uuid.Nil))
		}
		if _, err := g.AddPlayer("Seat"+seat, deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 40 && g.Turn.Step != b.step; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Turn.Step != b.step {
		t.Fatalf("the turn never reached %s", b.step)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	own := func(c game.Card, p *game.Player) game.Card {
		c.InstanceID, c.Owner, c.Controller, c.KnownBy = uuid.New(), p.ID, p.ID, map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		return c
	}
	for _, p := range g.Seats {
		p.Hand.Cards = nil
		if p != me {
			for range b.oppHands {
				p.Hand.PushTop(own(game.Card{Name: "Held card"}, p))
			}
			if b.oppLife != 0 {
				p.Life = b.oppLife
			}
		}
	}
	for _, c := range b.mine {
		g.Battlefield.PushTop(own(c, me))
	}
	for _, c := range b.opp {
		g.Battlefield.PushTop(own(c, next))
	}
	for _, c := range b.hand {
		me.Hand.PushTop(own(c, me))
	}
	for _, c := range b.exiled {
		g.Exile.PushTop(own(c, next))
	}
	return aiseat.Input{
		View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID,
		Moves: legal.EnumerateFor(g, me.ID),
	}
}

// onlyRow is in with the moves cut to the pass and those whose label starts
// with prefix, so the choice is the row against doing nothing.
func onlyRow(t *testing.T, in aiseat.Input, prefix string) aiseat.Input {
	t.Helper()
	var moves []legal.Move
	offered := false
	for _, m := range in.Moves {
		row := strings.HasPrefix(m.Label, prefix)
		offered = offered || row
		if row || m.Kind == legal.KindPass {
			moves = append(moves, m)
		}
	}
	if !offered {
		var got []string
		for _, m := range in.Moves {
			got = append(got, m.Label)
		}
		t.Fatalf("the engine never offers %q; it offers %q", prefix, got)
	}
	in.Moves = moves
	return in
}

func logPrices(t *testing.T, in aiseat.Input) {
	t.Helper()
	for i, c := range heuristic.New().Rank(context.Background(), in) {
		if i < 4 {
			t.Logf("%6.2f %s (%s)", c.Value, in.Moves[c.Index].Label, c.Reason)
		}
	}
}

func TestUnusedRowsOnLiveBoards(t *testing.T) {
	land := func(name, sub string) game.Card { return liveCard(name, "Basic Land — "+sub, "", "", 0, 0) }
	plains, island, swamp, forest := land("Plains", "Plains"), land("Island", "Island"), land("Swamp", "Swamp"), land("Forest", "Forest")
	treasure := effects.TreasureToken()
	bear := colored(liveCard("Bear", "Creature — Bear", "{1}{G}", "", 2, 2), "G")
	wall := colored(liveCard("Wall", "Creature — Wall", "{2}{G}", "", 0, 7), "G")
	enforcer := liveCard("Enforcer", "Artifact Creature — Myr", "{7}", "", 4, 4)
	colossus := colored(liveCard("Colossus", "Creature — Wurm", "{8}{G}{G}", "", 10, 10), "G")
	dearSpell := colored(liveCard("Dear Spell", "Sorcery", "{4}{B}{B}{B}", "", 0, 0), "B")

	mondrak := colored(liveCard("Mondrak, Glory Dominus", "Legendary Creature — Phyrexian Horror", "{2}{W}{W}", "fe83087d-c6c1-40be-9295-baaa1c6b2db1", 4, 4), "W")
	pilferer := colored(liveCard("Ghostly Pilferer", "Creature — Spirit Rogue", "{1}{U}", "fe168bf1-f626-460c-890b-1ce758af01fc", 2, 1), "U")
	eladamri := colored(liveCard("Eladamri, Korvecdal", "Legendary Creature — Elf Warrior", "{1}{G}{G}", "9aff3d55-e25d-4f06-a783-c3aa9eb9fd50", 3, 3), "G")
	falconer := colored(liveCard("Abzan Falconer", "Creature — Human Soldier", "{2}{W}", "8b972819-507a-40a9-ab1f-1a674ea56083", 2, 3), "W")
	doll := colored(liveCard("Twitching Doll", "Artifact Creature — Spider Toy", "{1}{G}", "fd6e1967-237a-41f6-bbf4-2c869f9447c8", 2, 2), "G")
	voidwalker := colored(liveCard("Dauthi Voidwalker", "Creature — Dauthi Rogue", "{B}{B}", "f1c2dbe2-fbe0-4058-bdf1-91d1b1832786", 3, 2), "B")
	loamspeaker := colored(liveCard("Llanowar Loamspeaker", "Creature — Elf Druid", "{1}{G}", "08377424-619e-48ae-bc3c-fb199cd77cf9", 1, 3), "G")
	forgemaster := liveCard("Kuldotha Forgemaster", "Artifact Creature — Construct", "{5}", "b0f99367-4313-4bb1-a9fd-7711bc4ce40e", 3, 5)
	leyline := colored(liveCard("Leyline of Abundance", "Enchantment", "{2}{G}{G}", "1197a595-3afc-4f18-b868-bbb096771922", 0, 0), "G")
	alliance := colored(liveCard("Chivalric Alliance", "Enchantment", "{1}{W}", "9b8d9236-0452-4509-aca4-a53a399fff85", 0, 0), "W")
	tinybones := colored(liveCard("Tinybones, Bauble Burglar", "Legendary Creature — Skeleton Rogue", "{1}{B}", "fd335b2f-e6a2-45ac-949e-a67278b21cb6", 1, 3), "B")
	staff := colored(liveCard("Staff of the Storyteller", "Artifact", "{1}{W}", "0c4e2c90-c17b-42cc-b4d7-cf75970fbe90", 0, 0), "W")

	with := func(groups ...[]game.Card) []game.Card {
		var out []game.Card
		for _, g := range groups {
			out = append(out, g...)
		}
		return out
	}
	one := func(cs ...game.Card) []game.Card { return cs }
	const pre, post = game.StepPrecombatMain, game.StepPostcombatMain

	for _, tc := range []struct {
		name, row string
		board     liveBoard
		use       bool
	}{
		// Sacrificing two permanents for the counter is right only against
		// removal (heuristic's survive_save_test.go has that window), so an
		// empty stack is the wrong board.
		{"Mondrak with nothing to answer", "Mondrak, Glory Dominus: {1}{W/P}{W/P}", liveBoard{step: post, mine: with(one(mondrak), times(2, treasure), times(4, plains))}, false},

		{"Pilferer for the kill", "Ghostly Pilferer: Discard a card", liveBoard{step: pre, mine: with(one(pilferer), times(3, island)), opp: one(wall), hand: one(swamp), oppLife: 2}, true},
		{"Pilferer after combat", "Ghostly Pilferer: Discard a card", liveBoard{step: post, mine: with(one(pilferer), times(3, island)), opp: one(wall), hand: one(swamp)}, false},

		{"Eladamri with a ten-drop in hand", "Eladamri, Korvecdal: {G}, {T}", liveBoard{step: post, mine: with(one(eladamri), times(2, bear), times(3, forest)), hand: one(colossus)}, true},
		{"Eladamri with no creature in hand", "Eladamri, Korvecdal: {G}, {T}", liveBoard{step: post, mine: with(one(eladamri), times(2, bear), times(3, forest)), hand: one(dearSpell)}, false},

		{"Falconer after combat", "Abzan Falconer: Outlast", liveBoard{step: post, mine: with(one(falconer), times(4, plains))}, true},
		{"Falconer with an open attack", "Abzan Falconer: Outlast", liveBoard{step: pre, mine: with(one(falconer), times(4, plains)), oppLife: 2}, false},

		{"Doll with three nest counters", "Twitching Doll: {T}, Sacrifice", liveBoard{step: post, mine: with(one(counters(doll, "nest", 3)), times(3, forest))}, true},
		{"Doll with none", "Twitching Doll: {T}, Sacrifice", liveBoard{step: post, mine: with(one(doll), times(3, forest))}, false},

		{"Voidwalker with a ten-drop exiled", "Dauthi Voidwalker: {T}, Sacrifice", liveBoard{step: post, mine: with(one(voidwalker), times(3, swamp)), exiled: one(counters(colossus, "void", 1))}, true},
		{"Voidwalker with a bear exiled", "Dauthi Voidwalker: {T}, Sacrifice", liveBoard{step: post, mine: with(one(voidwalker), times(3, swamp)), exiled: one(counters(bear, "void", 1))}, false},

		{"Loamspeaker into open boards", "Llanowar Loamspeaker: {T}: Target land", liveBoard{step: pre, mine: with(one(loamspeaker), times(6, forest))}, true},
		{"Loamspeaker after combat", "Llanowar Loamspeaker: {T}: Target land", liveBoard{step: post, mine: with(one(loamspeaker), times(6, forest))}, false},

		{"Forgemaster with three Treasures", "Kuldotha Forgemaster: {T}, Sacrifice", liveBoard{step: post, mine: with(one(forgemaster), times(3, treasure), times(5, island))}, true},
		{"Forgemaster with three 4/4s", "Kuldotha Forgemaster: {T}, Sacrifice", liveBoard{step: post, mine: with(one(forgemaster), times(3, enforcer), times(5, island))}, false},

		{"Leyline with four creatures", "Leyline of Abundance: {6}{G}{G}", liveBoard{step: post, mine: with(one(leyline), times(4, bear), times(8, forest))}, true},
		{"Leyline with none", "Leyline of Abundance: {6}{G}{G}", liveBoard{step: post, mine: with(one(leyline), times(8, forest))}, false},

		{"Alliance with a spare land", "Chivalric Alliance: {2}, Discard", liveBoard{step: post, mine: with(one(alliance), times(8, plains)), hand: one(plains)}, true},
		{"Alliance with a dear spell", "Chivalric Alliance: {2}, Discard", liveBoard{step: post, mine: with(one(alliance), times(8, swamp)), hand: one(dearSpell)}, false},

		{"Tinybones against full hands", "Tinybones, Bauble Burglar: {3}{B}", liveBoard{step: post, mine: with(one(tinybones), times(5, swamp)), oppHands: 4}, true},
		{"Tinybones against empty hands", "Tinybones, Bauble Burglar: {3}{B}", liveBoard{step: post, mine: with(one(tinybones), times(5, swamp))}, false},

		{"Staff with a story counter", "Staff of the Storyteller: {W}, {T}", liveBoard{step: post, mine: with(one(counters(staff, "story", 1)), times(3, plains))}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := onlyRow(t, liveWindow(t, tc.board), tc.row)
			logPrices(t, in)
			if got := pickedLabel(t, in); strings.HasPrefix(got, tc.row) != tc.use {
				t.Errorf("the heuristic chose %q; want the row used: %v", got, tc.use)
			}
			// The two rows whose flat price already cleared passing on
			// their right board: the declaration is what stops them on
			// the wrong one.
			flat := strings.HasPrefix(tc.name, "Loamspeaker") || strings.HasPrefix(tc.name, "Leyline")
			if tc.use && !flat {
				if got := pickedLabel(t, stripRowPurposes(in)); strings.HasPrefix(got, tc.row) {
					t.Errorf("with nothing declared the heuristic still chose %q: the board shows nothing", got)
				}
			}
		})
	}
	// With no story counter the Staff's cost can't be paid.
	for _, m := range liveWindow(t, liveBoard{step: post, mine: with(one(staff), times(3, plains))}).Moves {
		if strings.HasPrefix(m.Label, "Staff of the Storyteller: {W}") {
			t.Errorf("the engine offers %q with no story counter", m.Label)
		}
	}
}

// #6665: Ugin, the Spirit Dragon's −X (Config.PriceColoredSweeps) on seven
// more boards than ugin_minus_x_test.go's: nothing colored to take, and a
// token army, which X=0 exiles.
func TestUginExilesWhatXReaches(t *testing.T) {
	ugin := counters(liveCard("Ugin, the Spirit Dragon", "Legendary Planeswalker — Ugin", "{8}", "eecb3047-a563-441a-9175-200421981ac3", 0, 0), "loyalty", 7)
	four := colored(liveCard("Baneslayer", "Creature — Angel", "{2}{W}{W}", "", 5, 5), "W")
	five := colored(liveCard("Titan", "Creature — Giant", "{3}{R}{R}", "", 6, 6), "R")
	golem := liveCard("Golem", "Artifact Creature — Golem", "{4}", "", 5, 5)
	soldier := colored(liveCard("Soldier", "Token Creature — Soldier", "", "", 1, 1), "W")
	const minusX = "Ugin, the Spirit Dragon: −X"
	// xOf is the X a −X move announces: none is written at X=0.
	xOf := func(label string) (x int, used bool) {
		if !strings.HasPrefix(label, minusX) {
			return 0, false
		}
		if _, n, ok := strings.Cut(label, " for X="); ok {
			x, _ = strconv.Atoi(n)
		}
		return x, true
	}
	for _, tc := range []struct {
		name      string
		mine, opp []game.Card
		x         int // -1 for a pass
	}{
		{"nothing on the table", nil, nil, -1},
		{"only colorless creatures", nil, times(3, golem), -1},
		{"only the bot's own creatures", times(2, four), nil, -1},
		{"three of mana value 4", nil, times(3, four), 4},
		{"three of mana value 4 among golems", nil, append(times(3, four), golem, golem), 4},
		{"three of mana value 5", nil, times(3, five), 5},
		{"a token army", nil, times(8, soldier), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := onlyRow(t, liveWindow(t, liveBoard{step: game.StepPrecombatMain, mine: append([]game.Card{ugin}, tc.mine...), opp: tc.opp}), minusX)
			logPrices(t, in)
			got := pickedLabel(t, in)
			x, used := xOf(got)
			if used != (tc.x >= 0) || (used && x != tc.x) {
				t.Errorf("the heuristic chose %q (X=%d, used %v); want X=%d", got, x, used, tc.x)
			}
		})
	}
}
