package legal

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7005: one cast move's keep-lock probes plan the payment once for the
// base and once per priced group, and a cast's wish is not neutral, so
// the pass memo (#6736) never answered them: every probe walked the
// battlefield again. They now share one gather of the cast's sources
// (game.NewCastManaSourceMemo). These tests compare the lock lists, and
// every other move, with and without it.

func keepLand(name, sub string) game.Card {
	return game.Card{Name: name, TypeLine: "Basic Land — " + sub}
}

func keepElf() game.Card {
	return game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: 1, Toughness: 1,
		ManaAbilities: []game.ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "{T}: Add {G}"}}}
}

func keepSignet() game.Card {
	return game.Card{Name: "Izzet Signet", TypeLine: "Artifact", ManaCost: "{2}",
		ManaAbilities: []game.ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}", Label: "{1}, {T}: Add {U}{R}"}}}
}

func keepPainland() game.Card {
	return game.Card{Name: "Shivan Reef", TypeLine: "Land", ManaAbilities: []game.ManaAbilityShape{
		{TapCost: true, Produced: "{C}", Label: "{T}: Add {C}"},
		{TapCost: true, Produced: "{U|R}", LifeCost: 1, Label: "{T}: Add {U} or {R}. Shivan Reef deals 1 damage to you"},
	}}
}

func keepSpell(name, cost, typeLine string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

// keepWideBoard is a wide board for the active seat: `per` each of five
// basics, Treasures, mana Elves, Signets and painlands, and a hand of
// casts of every shape (coloured, generic, X).
func keepWideBoard(tb testing.TB, per int) (*game.Game, *game.Player) {
	tb.Helper()
	g, put := memoTable(tb)
	me := g.Seats[g.Turn.ActiveSeat]
	for i := range per {
		put(me, keepLand("Forest", "Forest"))
		put(me, keepLand("Island", "Island"))
		put(me, keepLand("Mountain", "Mountain"))
		put(me, keepLand("Swamp", "Swamp"))
		put(me, keepLand("Plains", "Plains"))
		put(me, memoTreasure())
		put(me, keepElf())
		put(me, keepSignet())
		put(me, keepPainland())
		put(me, memoSquirrel())
		put(g.Seats[(g.Turn.ActiveSeat+1+i%3)%4], memoSquirrel())
	}
	for _, c := range []game.Card{
		keepSpell("Grizzly Bears", "{1}{G}", "Creature — Bear"),
		keepSpell("Counterspell", "{U}{U}", "Instant"),
		keepSpell("Fireball", "{X}{R}", "Sorcery"),
		keepSpell("Mind Stone", "{2}", "Artifact"),
		keepSpell("Prismatic Strands", "{2}{W}{W}", "Instant"),
		keepSpell("Kokusho", "{5}{B}{B}", "Legendary Creature — Dragon Spirit"),
		keepSpell("Expansion", "{U/R}{U/R}", "Instant"),
		keepSpell("Ulamog", "{10}", "Legendary Creature — Eldrazi"),
	} {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		c.KnownBy = map[uuid.UUID]bool{me.ID: true}
		me.Hand.PushTop(c)
	}
	return g, me
}

// keepPrice prices every untapped source the seat controls: a spread of
// prices, ties included (a group locks whole or not at all), and a few at
// zero, from a hash of the source and the cast so each cast sees its own.
func keepPrice(cast ManaKeepCast, c TargetCandidate) float64 {
	h := fnv.New32a()
	h.Write(cast.Spell[:])
	h.Write(c.ID[:])
	v := h.Sum32() % 9
	if v < 2 {
		return 0
	}
	return float64(v) / 4
}

func enumerateKeep(tb testing.TB, g *game.Game, seat uuid.UUID, castMemo bool) []Move {
	tb.Helper()
	var out []Move
	g.ReadSnapshot(func() {
		e := newEnumerator(g, seat, Options{KeepManaSources: keepPrice}.withDefaults())
		if e == nil {
			tb.Fatalf("no enumerator for the seat")
		}
		e.noCastMemo = !castMemo
		e.run()
		out = e.out
	})
	return out
}

func lockLists(tb testing.TB, moves []Move) map[string][]string {
	tb.Helper()
	out := map[string][]string{}
	for i, m := range moves {
		if m.Type != TypeCastSpell {
			continue
		}
		var p struct {
			LockedSources []string `json:"locked_sources"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			tb.Fatal(err)
		}
		out[fmt.Sprintf("%d %s", i, m.Label)] = p.LockedSources
	}
	return out
}

// The cast memo changes no lock list and no move, on a wide board and on
// a narrow one where each exclusion decides affordability.
func TestKeepLocksCastMemoChangesNoLock(t *testing.T) {
	for _, per := range []int{1, 2, 6} {
		t.Run(fmt.Sprintf("per=%d", per), func(t *testing.T) {
			g, me := keepWideBoard(t, per)
			with := enumerateKeep(t, g, me.ID, true)
			without := enumerateKeep(t, g, me.ID, false)
			lw, lo := lockLists(t, with), lockLists(t, without)
			locked := 0
			for _, l := range lw {
				locked += len(l)
			}
			if locked == 0 {
				t.Fatalf("no cast locked anything; the test proves nothing (%v)", lw)
			}
			if !reflect.DeepEqual(lw, lo) {
				t.Fatalf("the cast memo changed the locks:\nwith    %v\nwithout %v", lw, lo)
			}
			if !reflect.DeepEqual(with, without) {
				t.Fatalf("the cast memo changed the moves:\nwith    %v\nwithout %v", moveLabels(with), moveLabels(without))
			}
		})
	}
}

// BenchmarkKeepLocksWideBoard times one enumeration with the keep hook on
// the wide board: "castmemo" is #7005, "nocastmemo" the probes before it.
func BenchmarkKeepLocksWideBoard(b *testing.B) {
	for _, per := range []int{4, 6} {
		g, me := keepWideBoard(b, per)
		for _, memo := range []bool{true, false} {
			name := fmt.Sprintf("permanents=%d/castmemo", len(g.Battlefield.Cards))
			if !memo {
				name = fmt.Sprintf("permanents=%d/nocastmemo", len(g.Battlefield.Cards))
			}
			b.Run(name, func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					_ = enumerateKeep(b, g, me.ID, memo)
				}
			})
		}
	}
}
