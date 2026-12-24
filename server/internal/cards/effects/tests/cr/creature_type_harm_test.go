package testscr

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// creature_type_harm_test.go — #7757. A prompt whose source removes the
// creatures of the type named (game.Sweep.OfChosenType) is answered with
// the opponents' tribes, ranked by what naming each removes from them
// less what it removes from the chooser. Every other creature-type
// prompt keeps offering the chooser's own tribe.

const (
	harmExtinction       = "f3f01fe8-0a2c-4afa-94d2-268d27c0d252"
	harmTsabosDecree     = "4e0de4d9-7a30-4a2b-94ba-8239baad2a0a"
	harmKindredDominance = "ccaa44f2-96be-44e2-884f-c31baa3908d5"
)

// harmTypeAnswers is the creature types legal offers the seat, in order.
func harmTypeAnswers(t *testing.T, g *game.Game, seat uuid.UUID) []string {
	t.Helper()
	var out []string
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Type != legal.TypeResolveChoice {
			t.Fatalf("a seat owing a creature type was offered %q", m.Label)
		}
		out = append(out, m.Label[strings.LastIndex(m.Label, ": ")+2:])
	}
	if len(out) == 0 {
		t.Fatal("no answers offered")
	}
	return out
}

func TestExtinctionOffersTheOpponentsElvesToASeatWithNone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.PushTribalCreature(g, me.ID, "Goblin Guide", "Creature — Goblin Scout", 2, 2)
	for _, n := range []string{"Llanowar Elves", "Elvish Mystic", "Fyndhorn Elves"} {
		effectstest.PushTribalCreature(g, opp.ID, n, "Creature — Elf Druid", 1, 1)
	}
	effectstest.PushTribalCreature(g, other.ID, "Gravecrawler", "Creature — Zombie", 2, 1)
	effectstest.CastAndPause(t, g, "Extinction", "Sorcery", harmExtinction)

	got := harmTypeAnswers(t, g, me.ID)
	if got[0] != "Elf" && got[0] != "Druid" {
		t.Fatalf("answers = %v, want the opponents' Elves (or Druids, the same three) first", got)
	}
	for _, a := range got {
		if a == "Goblin" || a == "Scout" {
			t.Errorf("answers = %v: %s names the chooser's own creature, which Extinction would destroy", got, a)
		}
	}
	if !harmHas(got, "Zombie") {
		t.Errorf("answers = %v, want the other opponent's Zombie offered too", got)
	}
	effectstest.AnswerCreatureType(t, g, me.ID, got[0])
	if n := harmCreatures(g, opp.ID); n != 0 {
		t.Errorf("the opponent still has %d creatures after naming %s", n, got[0])
	}
	if n := harmCreatures(g, me.ID); n != 1 {
		t.Errorf("the chooser has %d creatures, want its Goblin kept", n)
	}
}

func TestExtinctionWeighsTheChoosersOwnCreaturesAgainstATribe(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushTribalCreature(g, me.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	effectstest.PushTribalCreature(g, me.ID, "Elvish Mystic", "Creature — Elf Druid", 1, 1)
	effectstest.PushTribalCreature(g, opp.ID, "Elvish Visionary", "Creature — Elf Shaman", 1, 1)
	effectstest.PushTribalCreature(g, opp.ID, "Gravecrawler", "Creature — Zombie", 2, 1)
	effectstest.CastAndPause(t, g, "Extinction", "Sorcery", harmExtinction)

	got := harmTypeAnswers(t, g, me.ID)
	// Shaman and Zombie each take one of theirs and none of the
	// chooser's; a harmless type takes nothing; Elf takes one of theirs
	// and two of the chooser's, so it comes last.
	if got[0] != "Shaman" || got[1] != "Zombie" {
		t.Fatalf("answers = %v, want Shaman and Zombie first", got)
	}
	if got[len(got)-1] != "Elf" || len(got) != 4 {
		t.Errorf("answers = %v, want a harmless type and then Elf last", got)
	}
}

func TestExtinctionOnABoardWithNoOpposingCreaturesNamesAHarmlessType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushTribalCreature(g, me.ID, "Goblin Guide", "Creature — Goblin Scout", 2, 2)
	effectstest.CastAndPause(t, g, "Extinction", "Sorcery", harmExtinction)

	got := harmTypeAnswers(t, g, me.ID)
	if len(got) != 1 || got[0] == "Goblin" || got[0] == "Scout" {
		t.Fatalf("answers = %v, want one type that destroys nothing", got)
	}
	effectstest.AnswerCreatureType(t, g, me.ID, got[0])
	if n := harmCreatures(g, me.ID); n != 1 {
		t.Errorf("the chooser lost its Goblin to its own Extinction naming %s", got[0])
	}
}

func TestTsabosDecreeOffersOnlyTheTargetPlayersTypes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.PushTribalCreature(g, opp.ID, "Llanowar Elves", "Creature — Elf Druid", 1, 1)
	for _, n := range []string{"Gravecrawler", "Diregraf Ghoul", "Carrion Feeder"} {
		effectstest.PushTribalCreature(g, other.ID, n, "Creature — Zombie", 2, 2)
	}
	effectstest.CastCatalogSpell(t, g, "Tsabo's Decree", "Instant", harmTsabosDecree, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceCreatureType) == nil {
		t.Fatal("Tsabo's Decree did not pause on a creature-type prompt")
	}

	got := harmTypeAnswers(t, g, me.ID)
	if got[0] != "Druid" && got[0] != "Elf" {
		t.Fatalf("answers = %v, want the target's Elf Druid first", got)
	}
	if harmHas(got, "Zombie") {
		t.Errorf("answers = %v: Zombie is another player's, which the Decree does not reach", got)
	}
}

func TestKindredDominanceStillOffersTheChoosersOwnTribe(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushTribalCreature(g, me.ID, "Goblin Guide", "Creature — Goblin Scout", 2, 2)
	for _, n := range []string{"Llanowar Elves", "Elvish Mystic"} {
		effectstest.PushTribalCreature(g, opp.ID, n, "Creature — Elf Druid", 1, 1)
	}
	effectstest.CastAndPause(t, g, "Kindred Dominance", "Sorcery", harmKindredDominance)

	got := harmTypeAnswers(t, g, me.ID)
	if got[0] != "Goblin" {
		t.Fatalf("answers = %v, want the chooser's Goblin first: Kindred Dominance spares the type named", got)
	}
}

func harmCreatures(g *game.Game, seat uuid.UUID) int {
	n := 0
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == seat && c.IsCreature() {
			n++
		}
	}
	return n
}

func harmHas(xs []string, x string) bool { return harmAt(xs, x) >= 0 }

func harmAt(xs []string, x string) int {
	for i, s := range xs {
		if s == x {
			return i
		}
	}
	return -1
}
