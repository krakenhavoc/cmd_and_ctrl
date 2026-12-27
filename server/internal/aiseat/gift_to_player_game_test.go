package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gift_to_player_game_test.go is #9157 through the production runner: the
// catalog's cards, the enumerator's targets and the engine's resolution. The
// board is the issue's: four seats, the bot on 30 life, a leader on 57 with
// the biggest creatures, and two seats on 31 and 30.

// giftResult is what the bot's precombat main phase gave each seat, indexed
// from the bot: 0 is the bot, 1 the leader.
type giftResult struct {
	life    [4]int   // life change
	tokens  [4]int   // tokens controlled
	drew    [4]int   // cards drawn
	aura    int      // the seat an Aura is on, -1 for none
	inHand  bool     // the card was not cast
	entered []string // the bot's other permanents that came down
}

type giftSetup struct {
	life        int // the bot's, 30 when zero
	card        game.Card
	land        string
	lands       int
	tappedLands int
	board       []game.Card // the bot's own permanents
	hand        []game.Card // and its other cards
}

// The switches that read what a card declares: #9157's for what any player
// may take, and the older one for a trigger's target.
func giftsOff(c *heuristic.Config)    { c.GiftsPickWhoGains = false }
func triggersOff(c *heuristic.Config) { c.PriceTriggerTargets = false }

// giftTurn plays the turn with today's heuristic, less what off turns off.
func giftTurn(t *testing.T, s giftSetup, off ...func(*heuristic.Config)) giftResult {
	t.Helper()
	room := newRoom(t, 4, 9157)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	var seats [4]*game.Player
	for i := range seats {
		seats[i] = g.Seats[(g.Turn.ActiveSeat+i)%4]
	}
	others := map[string]bool{}
	lives := [4]int{30, 57, 31, 30}
	if s.life != 0 {
		lives[0] = s.life
	}
	var library [4]int
	g.WithWriteLock(func() {
		for i, p := range seats {
			p.Hand.Cards, p.Command.Cards, p.Life = nil, nil, lives[i]
			library[i] = len(p.Library.Cards)
		}
		for i := range s.lands {
			seedBattlefield(g, seats[0], game.Card{Name: s.land, TypeLine: "Basic Land — " + s.land, Tapped: i < s.tappedLands})
		}
		for _, c := range s.board {
			seedBattlefield(g, seats[0], c)
		}
		seedBattlefield(g, seats[1], stealBear("Wurm", "{6}{G}", 7))
		seedBattlefield(g, seats[1], stealBear("Dragon", "{5}{R}", 6))
		seedBattlefield(g, seats[2], stealBear("Ogre", "{3}{R}", 4))
		seedBattlefield(g, seats[3], stealBear("Cub", "{1}{G}", 2))
		seedHand(g, seats[0], s.card)
		for _, c := range s.hand {
			others[c.Name] = true
			seedHand(g, seats[0], c)
		}
	})
	g.BumpLayerVersionForTest()

	cfg := heuristic.DefaultConfig()
	for _, f := range off {
		f(&cfg)
	}
	ctx := context.Background()
	var bots [4]*aiseat.Runner
	for i, p := range seats {
		c := heuristic.DefaultConfig()
		if i == 0 {
			c = cfg
		}
		bots[i] = aiseat.NewStepped(room, p.ID, heuristic.NewWithConfig(c), aiseat.Config{MaxActionsPerWake: 1}, testLogger())
	}
	for i := 0; i < 80 && g.Turn.Step == game.StepPrecombatMain; i++ {
		for _, b := range bots {
			if g.Turn.Step == game.StepPrecombatMain {
				b.Step(ctx)
			}
		}
	}
	if n := bots[0].Stats().Rejected; n != 0 {
		t.Errorf("the engine refused %d of the bot's moves", n)
	}
	r := giftResult{aura: -1}
	at := map[uuid.UUID]int{}
	for i, p := range seats {
		at[p.ID] = i
		r.life[i] = p.Life - lives[i]
		r.drew[i] = library[i] - len(p.Library.Cards)
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.IsToken() {
			r.tokens[at[c.Controller]]++
		}
		if c.Name == s.card.Name && c.AttachedTo.Kind == game.TargetPlayer {
			r.aura = at[c.AttachedTo.ID]
		}
		if others[c.Name] {
			r.entered = append(r.entered, c.Name)
		}
	}
	for _, c := range seats[0].Hand.Cards {
		r.inHand = r.inHand || c.Name == s.card.Name
	}
	return r
}

func giftCard(name, oracle, typeLine, cost string) game.Card {
	return game.Card{Name: name, OracleID: oracle, TypeLine: typeLine, ManaCost: cost}
}

// Phyrexian Arena is an upkeep trigger the catalog declares.
func upkeepEngine() game.Card {
	return giftCard("Phyrexian Arena", oraclePhyrexianArenaGift, "Enchantment", "{1}{B}{B}")
}

const oraclePhyrexianArenaGift = "ee579a32-a048-4335-b966-231ba731cdea"

func TestLifeForAnyPlayerGoesToTheBot(t *testing.T) {
	for name, s := range map[string]giftSetup{
		"Stream of Life": {card: giftCard("Stream of Life", "9eb2912d-2130-49f2-9529-b58fa5a97a15", "Sorcery", "{X}{G}"), land: "Forest", lands: 8},
		// Four creatures are on the board, so 8 life.
		"Congregate": {card: giftCard("Congregate", "d139294c-36bb-4a1e-800d-50c4a4ae9877", "Instant", "{3}{W}"), land: "Plains", lands: 4},
	} {
		t.Run(name, func(t *testing.T) {
			low := s
			low.life = 8
			if r := giftTurn(t, low); r.life[0] < 5 || r.life[1] > 0 || r.life[2] > 0 || r.life[3] > 0 {
				t.Errorf("at 8 life, life changed by %v; want the bot alone to gain", r.life)
			}
			// At 30 life those points are worth less than the card, so it
			// is held, as Natural Spring's printed 8 is.
			if r := giftTurn(t, s); !r.inHand {
				t.Errorf("at 30 life, life changed by %v; want the card held", r.life)
			}
			for _, s := range []giftSetup{low, s} {
				if r := giftTurn(t, s, giftsOff); r.life[1] <= 0 {
					t.Errorf("switch off, life changed by %v; want the leader to gain as before (the test shows no difference)", r.life)
				}
			}
		})
	}
}

func TestEarlyHarvestUntapsTheBotsLandsToCastMore(t *testing.T) {
	s := giftSetup{card: giftCard("Early Harvest", "32001382-3079-4bbe-8d86-05da654c0d1a", "Instant", "{1}{G}{G}"), land: "Forest", lands: 6, tappedLands: 3,
		hand: []game.Card{stealBear("Big Bear", "{4}{G}{G}", 6)}}
	if r := giftTurn(t, s); r.inHand || len(r.entered) != 1 {
		t.Errorf("Harvest in hand %v, cast %v; want the Bear cast off the untapped lands", r.inHand, r.entered)
	}
	if r := giftTurn(t, s, giftsOff); r.inHand || len(r.entered) != 0 {
		t.Errorf("switch off: Harvest in hand %v, cast %v; want it spent on the leader as before", r.inHand, r.entered)
	}
	s.hand = nil
	if r := giftTurn(t, s); !r.inHand {
		t.Error("cast with nothing to spend the mana on; want it held")
	}
}

func TestAnAuraThatHelpsItsPlayerGoesOnTheBot(t *testing.T) {
	for name, s := range map[string]giftSetup{
		"Paradox Haze": {card: giftCard("Paradox Haze", "daff0e7b-08f2-435f-97b9-9b000e94ffa8", "Enchantment — Aura", "{2}{U}"), land: "Island", lands: 3,
			board: []game.Card{upkeepEngine()}},
		"Shadow of the Second Sun": {card: giftCard("Shadow of the Second Sun", "2ee9d018-02c7-43e7-ba2e-95e36d8ac0e8", "Enchantment — Aura", "{4}{U}{U}"), land: "Island", lands: 6},
	} {
		t.Run(name, func(t *testing.T) {
			if r := giftTurn(t, s); r.aura != 0 {
				t.Errorf("on seat %d (in hand %v), want the bot", r.aura, r.inHand)
			}
			if r := giftTurn(t, s, giftsOff); r.aura != 1 {
				t.Errorf("switch off, on seat %d, want the leader as before", r.aura)
			}
		})
	}
}

// With no upkeep trigger of its own the bot keeps Paradox Haze.
func TestParadoxHazeIsHeldWithNoUpkeepToRepeat(t *testing.T) {
	s := giftSetup{card: giftCard("Paradox Haze", "daff0e7b-08f2-435f-97b9-9b000e94ffa8", "Enchantment — Aura", "{2}{U}"), land: "Island", lands: 3}
	if r := giftTurn(t, s); !r.inHand || r.aura != -1 {
		t.Errorf("on seat %d, in hand %v; want it held", r.aura, r.inHand)
	}
}

func TestAnOpponentsGiftStaysOffTheLeader(t *testing.T) {
	troll := giftSetup{card: giftCard("Hunted Troll", "1f789fcf-3df6-45a6-a732-9f43e33718d6", "Creature — Troll Warrior", "{2}{G}{G}"), land: "Forest", lands: 4}
	troll.card.Power, troll.card.Toughness = 8, 4
	adept := giftSetup{card: giftCard("Farsight Adept", "72b10cba-0f46-4b99-9634-e7173ac4c259", "Creature — Kor Wizard", "{2}{W}"), land: "Plains", lands: 3}
	adept.card.Power, adept.card.Toughness = 3, 3
	for name, tc := range map[string]struct {
		setup giftSetup
		got   func(giftResult) [4]int
		n     int
	}{
		"Hunted Troll":   {troll, func(r giftResult) [4]int { return r.tokens }, 4},
		"Farsight Adept": {adept, func(r giftResult) [4]int { return r.drew }, 1},
	} {
		t.Run(name, func(t *testing.T) {
			if got := tc.got(giftTurn(t, tc.setup)); got[1]+got[2] != 0 || got[3] != tc.n {
				t.Errorf("seats got %v; want %d at the seat with the least board", got, tc.n)
			}
			// The declaration alone keeps it off the leader, and #9157's
			// tie-break picks among the rest.
			if got := tc.got(giftTurn(t, tc.setup, giftsOff)); got[1] != 0 {
				t.Errorf("tie-break off, seats got %v; want none at the leader", got)
			}
			if got := tc.got(giftTurn(t, tc.setup, triggersOff)); got[1] != tc.n {
				t.Errorf("switch off, seats got %v; want the leader as before", got)
			}
		})
	}
}
