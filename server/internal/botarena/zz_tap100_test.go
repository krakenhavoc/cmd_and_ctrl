package botarena

// zz_tap100_test.go — tap100's driver (NEVER MERGE): every spell of every
// precon deck, auto-paid on boards dealt from that deck's own lands and
// mana rocks, through game.Tap100ProbeCast.

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestTap100Probe(t *testing.T) {
	path := os.Getenv("TAP100_DUMP")
	if path == "" {
		t.Skip("TAP100_DUMP")
	}
	boards, _ := strconv.Atoi(os.Getenv("TAP100_BOARDS"))
	if boards == 0 {
		boards = 3
	}
	only := os.Getenv("TAP100_DECKS")
	idx := cards.NewIndex()
	if _, err := idx.Load(path); err != nil {
		t.Fatal(err)
	}
	out, _ := os.Create(os.Getenv("TAP100_OUT"))
	defer out.Close()
	tot := map[string]int{}
	for di, d := range PreconDecks() {
		if only != "" && !strings.Contains(only, d.ID) {
			continue
		}
		list, err := CuratedDeck(idx, d.ID)
		if err != nil {
			t.Fatal(err)
		}
		var lands, rocks, spells []game.Card
		var commanders []game.Card
		for _, c := range list {
			ic, _ := idx.FindByName(c.Name)
			switch {
			case c.IsCommander:
				commanders = append(commanders, c)
			case strings.Contains(c.TypeLine, "Land"):
				lands = append(lands, c)
			default:
				spells = append(spells, c)
				if !strings.Contains(c.TypeLine, "Instant") && !strings.Contains(c.TypeLine, "Sorcery") &&
					strings.Contains(ic.OracleText, "{T}: Add") && len(ic.ManaCost) <= 12 {
					rocks = append(rocks, c)
				}
			}
		}
		for b := 0; b < boards; b++ {
			r := rand.New(rand.NewSource(int64(100000 + di*100 + b)))
			nl := 5 + r.Intn(3)
			nr := r.Intn(3)
			pl := r.Perm(len(lands))
			pr := r.Perm(len(rocks))
			ps := r.Perm(len(spells))
			var board []game.Card
			for i := 0; i < nl && i < len(pl); i++ {
				board = append(board, lands[pl[i]])
			}
			for i := 0; i < nr && i < len(pr); i++ {
				board = append(board, rocks[pr[i]])
			}
			var hand []game.Card
			for i := 0; i < 3; i++ {
				hand = append(hand, spells[ps[i]])
			}
			if os.Getenv("TAP100_LANDDROP") != "" && nl < len(pl) {
				hand = append(hand, lands[pl[nl]])
			}
			heldNames := map[string]bool{}
			for _, h := range hand {
				heldNames[h.Name] = true
			}
			for _, sp := range spells {
				if heldNames[sp.Name] {
					continue
				}
				onBoard := false
				for _, bc := range board {
					if bc.Name == sp.Name {
						onBoard = true
					}
				}
				if onBoard {
					continue
				}
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				effectstest.AdvanceToMain(t, g)
				g.WithWriteLock(func() {
					me.Hand.Cards = nil
					for _, c := range commanders {
						c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
						me.Command.PushTop(c)
					}
					for _, c := range hand {
						c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
						me.Hand.PushTop(c)
					}
				})
				for _, c := range board {
					tap100Push(g, me.ID, c)
				}
				var castID uuid.UUID
				g.WithWriteLock(func() {
					c := sp
					c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
					castID = c.InstanceID
					me.Hand.PushTop(c)
				})
				rec, status := game.Tap100ProbeCast(g, me.ID, castID)
				tot[status]++
				if rec != nil {
					fmt.Fprintf(out, "%s board %d: %s\n", d.ID, b, rec)
				}
			}
		}
		t.Logf("%s done %v", d.ID, tot)
	}
	t.Logf("totals %v", tot)
}

func tap100Push(g *game.Game, owner uuid.UUID, c game.Card) {
	id := uuid.New()
	c.InstanceID, c.Owner, c.Controller = id, owner, owner
	g.Battlefield.PushTop(c)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventZoneMove, CardID: id, OldZone: game.ZoneHand, NewZone: game.ZoneBattlefield})
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].SummonedThisTurn = false
				g.Battlefield.Cards[i].Tapped = false
			}
		}
	})
}
