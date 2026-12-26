package botarena_test

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// winter_smallest_set_test.go is #8408 (bot159, seed 1590000 turn 8):
// Winter, Cynical Opportunist's end-step exile was offered one prefix of
// the graveyard per size, so the bot exiled fourteen cards, Sakura-Tribe
// Elder, Putrefy and Toxic Deluge among them, to put Metamorphosis Fanatic,
// the thirteenth card down. Four cards hold four card types and Fanatic.

// winterYard is the graveyard of that turn, oldest first, as the prompt
// listed it.
var winterYard = []game.Card{
	{Name: "Sakura-Tribe Elder", TypeLine: "Creature — Snake Shaman", ManaCost: "{1}{G}", Power: 1, Toughness: 1},
	{Name: "Toxic Deluge", TypeLine: "Sorcery", ManaCost: "{2}{B}"},
	{Name: "Tear Asunder", TypeLine: "Instant", ManaCost: "{1}{G}"},
	{Name: "Tainted Wood", TypeLine: "Land"},
	{Name: "Elvish Mystic", TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: 1, Toughness: 1},
	{Name: "Putrefy", TypeLine: "Instant", ManaCost: "{1}{B}{G}"},
	{Name: "Forest", TypeLine: "Basic Land — Forest"},
	{Name: "Gnarlwood Dryad", TypeLine: "Creature — Dryad Horror", ManaCost: "{G}", Power: 1, Toughness: 1},
	{Name: "Arcane Signet", TypeLine: "Artifact", ManaCost: "{2}"},
	{Name: "Swamp", TypeLine: "Basic Land — Swamp"},
	{Name: "Obsessive Skinner", TypeLine: "Creature — Human Rogue", ManaCost: "{B}", Power: 1, Toughness: 1},
	{Name: "Convert to Slime", TypeLine: "Instant", ManaCost: "{4}{B}{G}"},
	{Name: "Temple of Malady", TypeLine: "Land"},
	{Name: "Metamorphosis Fanatic", TypeLine: "Creature — Human Cleric", ManaCost: "{4}{B}{B}", Power: 4, Toughness: 4},
	{Name: "Forest", TypeLine: "Basic Land — Forest"},
	{Name: "Swamp", TypeLine: "Basic Land — Swamp"},
	{Name: "Swamp", TypeLine: "Basic Land — Swamp"},
	{Name: "Forest", TypeLine: "Basic Land — Forest"},
	{Name: "Forest", TypeLine: "Basic Land — Forest"},
	{Name: "Swamp", TypeLine: "Basic Land — Swamp"},
}

// winterTable is the bot's Winter on the battlefield and the prompt open.
func winterTable(t *testing.T) (*game.Game, *game.Player, map[uuid.UUID]string) {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := 0; j < 20; j++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(84, 8))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	me := g.Seats[g.Turn.ActiveSeat]
	known := func(c *game.Card) {
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
	}
	winter := game.Card{InstanceID: uuid.New(), Name: "Winter, Cynical Opportunist", TypeLine: "Legendary Creature — Human Warlock",
		ManaCost: "{2}{B}{G}", Power: 2, Toughness: 5, Owner: me.ID, Controller: me.ID}
	known(&winter)
	g.Battlefield.PushTop(winter)
	names := map[uuid.UUID]string{}
	var ids []uuid.UUID
	for _, c := range winterYard {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		known(&c)
		me.Graveyard.PushTop(c)
		ids = append(ids, c.InstanceID)
		names[c.InstanceID] = c.Name
	}
	key := "test/8408-winter-" + uuid.NewString()
	then := game.RegisterChooseCardsThenRule(key, effects.Cmdr2S29FourCardTypes, func(*game.Game, game.CardsChosen) error { return nil })
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser: me.ID, FromPlayer: me.ID, Source: winter.InstanceID,
			Question: "Winter, Cynical Opportunist — you may exile any number of cards " + heuristic.WinterExileQuestionSuffix,
			Cards:    ids, Min: 0, Max: 0, Zone: game.ZoneGraveyard, LiveZone: game.ZoneGraveyard, ThenKey: then,
		})
	})
	return g, me, names
}

// winterPick is the set the policy exiles, by name.
func winterPick(t *testing.T, cfg heuristic.Config) []string {
	t.Helper()
	g, me, names := winterTable(t)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	pol := heuristic.NewWithConfig(cfg)
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{
		OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets(), SmallestSetPerCard: pol.SmallestSetPerCard(),
	})
	in.Moves = moves
	d, err := pol.Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if d.Index < 0 || d.Index >= len(moves) {
		t.Fatalf("decision %d out of %d moves: %s", d.Index, len(moves), d.Reason)
	}
	var p struct {
		CardIDs []string `json:"card_ids"`
	}
	if err := json.Unmarshal(moves[d.Index].Params, &p); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, id := range p.CardIDs {
		out = append(out, names[uuid.MustParse(id)])
	}
	return out
}

func TestWinterExilesTheSmallestSetHoldingFanatic(t *testing.T) {
	got := winterPick(t, heuristic.DefaultConfig())
	if !slices.Contains(got, "Metamorphosis Fanatic") || len(got) > 4 {
		t.Errorf("Winter exiled %d cards %v; want at most four holding Metamorphosis Fanatic", len(got), got)
	}
	off := heuristic.DefaultConfig()
	off.SmallestSetPerCard = false
	if got := winterPick(t, off); slices.Contains(got, "Metamorphosis Fanatic") && len(got) <= 4 {
		t.Errorf("with SmallestSetPerCard off Winter exiled %v; the fixture no longer shows the prefix offer", got)
	}
}
