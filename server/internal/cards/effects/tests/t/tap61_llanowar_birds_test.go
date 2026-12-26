package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tap61_llanowar_birds_test.go — #8486 (tap61): under Llanowar ("All
// creatures have '{T}: Add {G}{G}.'") a mana creature's granted row is
// planned like its own row, since the creature is tapped for mana either
// way; a creature with no mana row of its own stays last (ADR 0093
// Decision 6). Ordering only (#1212).

var tap61Llanowar = effectstest.PlaneFixture{Oracle: "11b3fcb2-0b66-4d8b-8e66-a21a5da1c1f5", Name: "Llanowar", TypeLine: "Plane — Dominaria"}

const tap61BirdsOracle = "d3a0b660-358c-41bd-9cd2-41fbf3491b1a"

func tap61LlanowarCast(t *testing.T, creature game.Card, lands []string, cost string, held []string) map[string]bool {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, tap61Llanowar)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	names := map[uuid.UUID]string{}
	creature.InstanceID, creature.Owner, creature.Controller = uuid.New(), me.ID, me.ID
	g.Battlefield.PushTop(creature)
	names[creature.InstanceID] = creature.Name
	for _, l := range lands {
		id := uuid.New()
		g.Battlefield.PushTop(game.Card{InstanceID: id, Name: l, TypeLine: "Basic Land — " + l, Owner: me.ID, Controller: me.ID})
		names[id] = l
	}
	g.BumpLayerVersionForTest()
	for _, h := range held {
		effectstest.PushHandCardWithManaCost(me, "Held "+h, "Instant", h)
	}
	spell := effectstest.PushHandCardWithManaCost(me, "Probe Sorcery", "Sorcery", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of %s: %v", cost, err)
	}
	tapped := map[string]bool{}
	for _, c := range g.Battlefield.Cards {
		if c.Tapped && names[c.InstanceID] != "" {
			tapped[names[c.InstanceID]] = true
		}
	}
	return tapped
}

// The issue's first board: Birds of Paradise, a Forest and an Island pay
// {G}{G} beside a held {G}. Birds alone pays through Llanowar's {G}{G}
// and the Forest stays for the held card.
func TestTap61LlanowarBirdsPaysGGAlone(t *testing.T) {
	birds := game.Card{Name: "Birds of Paradise", TypeLine: "Creature — Bird", OracleID: tap61BirdsOracle, Power: 0, Toughness: 1}
	tapped := tap61LlanowarCast(t, birds, []string{"Forest", "Island"}, "{G}{G}", []string{"{G}"})
	if len(tapped) != 1 || !tapped["Birds of Paradise"] {
		t.Fatalf("tapped %v, want Birds of Paradise alone (Llanowar's {G}{G}), keeping the Forest for the held {G}", tapped)
	}
}

// The guard: a creature with no mana row of its own keeps the last-resort
// tier, so Grizzly Bears under Llanowar stays untapped while a Forest pays.
func TestTap61LlanowarBearsStayLast(t *testing.T) {
	bears := game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	tapped := tap61LlanowarCast(t, bears, []string{"Forest"}, "{G}", nil)
	if len(tapped) != 1 || !tapped["Forest"] {
		t.Fatalf("tapped %v, want the Forest: a creature's granted mana is a last resort when it has no row of its own", tapped)
	}
}
