package teststo

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_may_pay_8508_test.go — #8508 (the data113 audit):
// "you may pay {1}. If you do, draw a card" (Mentor of the Meek) and "you
// may pay {1}{U}. If you do, create a token that's a copy of this creature"
// (Copy Catchers) were closures with no footprint. The payment is now a
// declared step (game.FootprintMayPayMana): the payer's mana, every
// permanent of theirs that makes mana, and the events of tapping for it.

type t8508Setup = func(t *testing.T, g *game.Game, me *game.Player)

// t8508Perms puts the named catalog permanents under me, each
// "Name|Type line", or an uncatalogued one for a basic land.
func t8508Perms(names ...string) t8508Setup {
	return func(t *testing.T, g *game.Game, me *game.Player) {
		for _, n := range names {
			name, typeLine, _ := strings.Cut(n, "|")
			if strings.HasPrefix(typeLine, "Basic Land") {
				effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, "", false)
				continue
			}
			pushByName(t, g, me, name, typeLine)
		}
	}
}

func t8508Lands(name string, n int) t8508Setup {
	var out []string
	for i := 0; i < n; i++ {
		out = append(out, name+"|Basic Land — "+name)
	}
	return t8508Perms(out...)
}

// t8508Enter puts the named creatures onto the battlefield under me at one
// time, with the rest of the board already there.
func t8508Enter(names []string, setups ...t8508Setup) func(*testing.T, game.TriggerOrderMode) *game.Game {
	return func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		t.Helper()
		g, me := t8508Table(t, mode)
		for _, s := range setups {
			s(t, g, me)
		}
		g.WithWriteLock(func() {
			var ids []uuid.UUID
			for _, n := range names {
				id := uuid.New()
				ids = append(ids, id)
				g.Battlefield.PushTop(game.Card{InstanceID: id, Name: n, TypeLine: "Creature — Bear", Power: 1, Toughness: 1,
					OracleID: effectstest.OracleByName(n), Owner: me.ID, Controller: me.ID})
			}
			for _, id := range ids {
				g.EmitEvent(game.Event{Kind: game.EventETB, CardID: id, Actor: me.ID})
			}
		})
		return g
	}
}

const (
	t8508Mentor = "Mentor of the Meek|Creature — Human Soldier"
	t8508Elas   = "Elas il-Kor, Sadistic Pilgrim|Legendary Creature — Phyrexian Kor Cleric"
)

// The issue's batch: the paid draw beside Elas il-Kor's life.
func TestMentorOfTheMeekBesideALifeGainDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	state := t8508SameBothWays(t, t8508Enter([]string{"Cub"}, t8508Perms(t8508Mentor, t8508Elas), t8508Lands("Plains", 2)))
	for _, want := range []string{"seat 0 life 41", "Plains under 0 1/1 damage 0 tapped true"} {
		if !strings.Contains(state, want) {
			t.Errorf("no %q in\n%s", want, state)
		}
	}
}

// Two creatures at once are two payments of one Mentor: the same two
// decisions in either order, with mana for both or for one.
func TestMentorOfTheMeekTwiceBesideALifeGainDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, lands := range []int{0, 1, 2} {
		t.Run(fmt.Sprint(lands), func(t *testing.T) {
			state := t8508SameBothWays(t, t8508Enter([]string{"Cub", "Kit"}, t8508Perms(t8508Mentor, t8508Elas), t8508Lands("Plains", lands)))
			if !strings.Contains(state, "seat 0 life 42") {
				t.Errorf("want both gains:\n%s", state)
			}
		})
	}
}

// Two Mentors and one Plains (#10333): the two payments want the same
// mana, but they are one offer queued twice to one player, so whichever
// goes first is paid and the other can't be, and the game is the same.
// Copies of one source-blind row don't ask (ADR 0018's #1968 and hundred
// and seventy-second amendments). Until #10333 this asked "mana".
func TestTwoMentorsOfTheMeekForOneManaDoNotAsk(t *testing.T) {
	state := t8508SameBothWays(t, t8508Enter([]string{"Cub"}, t8508Perms(t8508Mentor, t8508Mentor), t8508Lands("Plains", 1)))
	if !strings.Contains(state, "Plains under 0 1/1 damage 0 tapped true") {
		t.Errorf("want the Plains spent on one payment:\n%s", state)
	}
}

func TestMentorOfTheMeekStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	plains := t8508Lands("Plains", 1)
	mentorAndElas := t8508Perms(t8508Mentor, t8508Elas)
	for _, c := range []struct {
		name  string
		build func(*testing.T, game.TriggerOrderMode) *game.Game
		why   string
	}{
		// A card seen first can change whether to pay.
		{"beside a draw", t8508Enter([]string{"Cub"}, t8508Perms(t8508Mentor, "Guardian Project|Enchantment"), plains), ""},
		// A watcher of tapping: Verity Circle sees creatures tap.
		{"with a watcher of tapping", t8508Enter([]string{"Cub"}, mentorAndElas, plains, func(t *testing.T, g *game.Game, me *game.Player) {
			pushByName(t, g, g.Seats[1], "Verity Circle", "Enchantment")
		}), "Verity Circle watches"},
		// A triggered mana ability, and one that hurts.
		{"with Mana Flare", t8508Enter([]string{"Cub"}, mentorAndElas, plains, t8508Perms("Mana Flare|Enchantment")), "Mentor of the Meek"},
		// Mana that costs a permanent.
		{"with a Treasure", t8508Enter([]string{"Cub"}, mentorAndElas, plains, func(t *testing.T, g *game.Game, me *game.Player) {
			tok := effects.TreasureToken()
			tok.InstanceID, tok.Owner, tok.Controller = uuid.New(), me.ID, me.ID
			g.Battlefield.PushTop(tok)
		}), "Mentor of the Meek"},
		// {1} is never paid with life, but a grant to do so is on the board.
		{"with K'rrik", t8508Enter([]string{"Cub"}, mentorAndElas, plains, t8508Perms("K'rrik, Son of Yawgmoth|Legendary Creature — Phyrexian Horror Minion")), ""},
		// A counter on a creature that makes mana.
		{"beside a counter on a mana creature", t8508Enter([]string{"Llanowar Elves"}, t8508Perms(t8508Mentor, "Good-Fortune Unicorn|Creature — Unicorn")), "Llanowar Elves"},
		// Mana counted off the board follows any change.
		{"with Gaea's Cradle", t8508Enter([]string{"Cub"}, t8508Perms(t8508Mentor, "Good-Fortune Unicorn|Creature — Unicorn", "Gaea's Cradle|Legendary Land")), "mana"},
	} {
		t.Run(c.name, func(t *testing.T) { t8508Asks(t, c.why, c.build) })
	}
}

// t8508Surveils surveils once with the named permanents under me.
func t8508Surveils(setups ...t8508Setup) func(*testing.T, game.TriggerOrderMode) *game.Game {
	return func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		t.Helper()
		g, me := t8508Table(t, mode)
		for _, s := range setups {
			s(t, g, me)
		}
		g.WithWriteLock(func() {
			g.EmitEvent(game.Event{Kind: game.EventSurveil, Actor: me.ID, Amount: 1})
		})
		return g
	}
}

const (
	t8508Catchers = "Copy Catchers|Creature — Faerie"
	t8508Mirko    = "Mirko, Obsessive Theorist|Legendary Creature — Vampire Detective"
	t8508Snitch   = "Whispering Snitch|Creature — Vampire Rogue"
)

// The issue's batches: the paid copy beside Mirko's counter on itself and
// Whispering Snitch's drain.
func TestCopyCatchersBesideOtherSurveilTriggersDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, other := range []string{t8508Mirko, t8508Snitch} {
		t.Run(other, func(t *testing.T) {
			state := t8508SameBothWays(t, t8508Surveils(t8508Perms(t8508Catchers, other), t8508Lands("Island", 2)))
			if n := strings.Count(state, "Copy Catchers under 0"); n != 2 {
				t.Errorf("%d Copy Catchers, want the card and its token:\n%s", n, state)
			}
		})
	}
}

func TestCopyCatchersStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	islands := t8508Lands("Island", 2)
	for _, c := range []struct {
		name   string
		setups []t8508Setup
		why    string
	}{
		{"two of them, mana for one", []t8508Setup{t8508Perms(t8508Catchers, t8508Catchers), islands}, "decided as it resolves"},
		// Soul's Attendant's "you may" keeps it; Impact Tremors' fixed
		// damage commutes with the batch (#9791).
		{"with a watcher of creatures entering", []t8508Setup{t8508Perms(t8508Catchers, t8508Mirko, "Soul's Attendant|Creature — Human Cleric"), islands}, "Soul's Attendant watches"},
		// Whispering Snitch's damage reads what the layers make of it. A
		// static that grants an ability could follow what is tapped, and
		// the check can't tell.
		{"beside damage under a static that grants an ability", []t8508Setup{t8508Perms(t8508Catchers, t8508Snitch, "Asceticism|Enchantment"), islands}, "Asceticism"},
		// Bear's Companion enters too: its token could be mana by the time
		// the payment is asked for, as far as the footprint says.
		{"beside a permanent entering", []t8508Setup{t8508Perms(t8508Catchers), islands, func(t *testing.T, g *game.Game, me *game.Player) {
			bear := pushByName(t, g, me, "Bear's Companion", "Creature — Human Warrior")
			g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: bear, Actor: me.ID}) })
		}}, "mana"},
	} {
		t.Run(c.name, func(t *testing.T) { t8508Asks(t, c.why, t8508Surveils(c.setups...)) })
	}
}
