package testsp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// phenomenon_investigators_bot_test.go — #7952: the heuristic bot on the real cards'
// own prompts. Each word wins on a board of its own, and with
// Config.PriceNamedOptions off the first word is always taken.

const (
	namedPalaceSiegeOracle    = "4d819d35-5cd3-48f1-a77a-b7c3ff82c62e"
	namedElvishVisionary      = "c6a3a882-a127-4590-93d7-679ef4313efe"
	namedOutpostSiegeOracle   = "ebb24fc7-dc71-4712-8c2a-b5920f78e55d"
	namedInvestigatorsTypeStr = "Creature — Human Detective"
)

func namedOptionsOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceNamedOptions = false
	return heuristic.NewWithConfig(cfg)
}

// namedAnswer is the payload the policy answers the open prompt with.
func namedAnswer(t *testing.T, g *game.Game, seat uuid.UUID, p *heuristic.Policy) (idx int, cards []string) {
	t.Helper()
	// Everything on the battlefield and in a graveyard is public, which the
	// push helpers don't record.
	g.WithWriteLock(func() {
		known := func(cards []game.Card) {
			for i := range cards {
				if cards[i].KnownBy == nil {
					cards[i].KnownBy = map[uuid.UUID]bool{}
				}
				for _, s := range g.Seats {
					cards[i].KnownBy[s.ID] = true
				}
				if cards[i].OracleID == phenomenonInvestigatorsOracle {
					cards[i].ManaCost, cards[i].Power, cards[i].Toughness = "{2}{U}{B}", 3, 4
				}
			}
		}
		known(g.Battlefield.Cards)
		for _, s := range g.Seats {
			known(s.Graveyard.Cards)
			known(s.Hand.Cards)
		}
	})
	g.BumpLayerVersionForTest()
	in := aiseat.Input{
		View: protocol.FilterViewFor(protocol.ViewOfGame(g), seat.String()), Seat: seat,
		Moves: legal.EnumerateFor(g, seat),
	}
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if d.Index < 0 || d.Index >= len(in.Moves) {
		t.Fatalf("no move chosen: %+v", d)
	}
	var ans struct {
		OptionIndex *int     `json:"option_index"`
		CardIDs     []string `json:"card_ids"`
	}
	if err := json.Unmarshal(in.Moves[d.Index].Params, &ans); err != nil {
		t.Fatal(err)
	}
	if ans.OptionIndex != nil {
		idx = *ans.OptionIndex
	}
	return idx, ans.CardIDs
}

// namedPush puts a printed permanent on the battlefield.
func namedPush(g *game.Game, owner uuid.UUID, name, typeLine, cost, oracle string, power, toughness int) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, owner, name, typeLine, oracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
				c.ManaCost, c.Power, c.Toughness = cost, power, toughness
			}
		}
	})
	return id
}

// namedTable is the active seat's table with an empty hand and n Forests.
func namedTable(t *testing.T, lands int) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	for i := 0; i < lands; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	}
	return g, me
}

func namedCast(t *testing.T, g *game.Game, name, typeLine, oracle string) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceOptionPick) == nil {
		t.Fatalf("%s asked nothing", name)
	}
}

func namedWant(t *testing.T, g *game.Game, me *game.Player, want, off int) {
	t.Helper()
	if got, _ := namedAnswer(t, g, me.ID, heuristic.New()); got != want {
		t.Errorf("the bot took option %d, want %d", got, want)
	}
	if got, _ := namedAnswer(t, g, me.ID, namedOptionsOff()); got != off {
		t.Errorf("with the switch off the bot took option %d, want %d", got, off)
	}
}

// Four nontoken creatures the bot can't cast again next turn: Believe.
func TestTheBotChoosesBelieveWithCreaturesToTrade(t *testing.T) {
	g, me := namedTable(t, 5)
	for i := 0; i < 4; i++ {
		namedPush(g, me.ID, "Hill Giant", "Creature — Giant", "{3}{R}", "", 3, 3)
	}
	namedCast(t, g, "Phenomenon Investigators", namedInvestigatorsTypeStr, phenomenonInvestigatorsOracle)
	namedWant(t, g, me, 0, 0)
}

// Tokens make no Horror, and Elvish Visionary replays for spare mana:
// Doubt.
func TestTheBotChoosesDoubtWithACheapPermanentToReplay(t *testing.T) {
	g, me := namedTable(t, 8)
	namedPush(g, me.ID, "Elvish Visionary", "Creature — Elf Shaman", "{1}{G}", namedElvishVisionary, 1, 1)
	for i := 0; i < 6; i++ {
		namedPush(g, me.ID, "Saproling", "Token Creature — Saproling", "", "", 1, 1)
	}
	namedCast(t, g, "Phenomenon Investigators", namedInvestigatorsTypeStr, phenomenonInvestigatorsOracle)
	namedWant(t, g, me, 1, 0)
}

// Palace Siege: Dragons over an empty graveyard, Khans over a full one.
func TestTheBotChoosesPalaceSiegeByItsGraveyard(t *testing.T) {
	g, me := namedTable(t, 8)
	namedCast(t, g, "Palace Siege", "Enchantment", namedPalaceSiegeOracle)
	namedWant(t, g, me, 1, 0)

	g, me = namedTable(t, 12)
	for i := 0; i < 5; i++ {
		c := game.Card{InstanceID: uuid.New(), Name: "Craw Wurm", TypeLine: "Creature — Wurm", ManaCost: "{4}{G}{G}",
			Power: 6, Toughness: 4, Owner: me.ID, Controller: me.ID}
		g.WithWriteLock(func() { me.Graveyard.PushTop(c) })
	}
	namedCast(t, g, "Palace Siege", "Enchantment", namedPalaceSiegeOracle)
	namedWant(t, g, me, 0, 0)
}

// Outpost Siege's rows declare nothing, so the first word stands.
func TestTheBotKeepsTheFirstWordItCannotPrice(t *testing.T) {
	g, me := namedTable(t, 5)
	namedCast(t, g, "Outpost Siege", "Enchantment", namedOutpostSiegeOracle)
	namedWant(t, g, me, 0, 0)
}

// doubtPrompt runs Doubt's end step to its prompt.
func doubtPrompt(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID) == nil {
		t.Fatalf("Doubt asked nothing: %+v", g.PendingChoices)
	}
}

// Doubt's own prompt: the cheap permanent for a card, never the token or
// the big creature beside it, and nothing at all when only they are there.
func TestTheBotReturnsACheapPermanentToDoubt(t *testing.T) {
	g, me := namedTable(t, 8)
	pushPhenomenonInvestigators(g, me.ID, "Doubt")
	visionary := namedPush(g, me.ID, "Elvish Visionary", "Creature — Elf Shaman", "{1}{G}", namedElvishVisionary, 1, 1)
	namedPush(g, me.ID, "Craw Wurm", "Creature — Wurm", "{4}{G}{G}", "", 6, 4)
	doubtPrompt(t, g, me)
	if _, got := namedAnswer(t, g, me.ID, heuristic.New()); len(got) != 1 || got[0] != visionary.String() {
		t.Errorf("the bot returned %v, want Elvish Visionary %s", got, visionary)
	}
	if _, got := namedAnswer(t, g, me.ID, namedOptionsOff()); len(got) != 0 {
		t.Errorf("with the switch off the bot returned %v, want nothing", got)
	}
}

func TestTheBotKeepsWhatItCannotReplayFromDoubt(t *testing.T) {
	g, me := namedTable(t, 1)
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Hill Giant", TypeLine: "Creature — Giant", ManaCost: "{3}{R}",
			Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	})
	pushPhenomenonInvestigators(g, me.ID, "Doubt")
	namedPush(g, me.ID, "Craw Wurm", "Creature — Wurm", "{4}{G}{G}", "", 6, 4)
	doubtPrompt(t, g, me)
	if _, got := namedAnswer(t, g, me.ID, heuristic.New()); len(got) != 0 {
		t.Errorf("the bot returned %v, want nothing", got)
	}
}
