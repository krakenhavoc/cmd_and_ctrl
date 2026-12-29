package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_you_draw_trig161_test.go — trig161's audit. The
// check reads a plain "whenever a player draws" row as more items of a
// batch that makes players draw (#8152), once for each card each drawer
// draws. It read every such row for every drawer: an opponent's On the
// Trail ("whenever you draw your second card each turn, you may put a
// land card from your hand onto the battlefield tapped") became an item
// of Skullclamp's draw, and its land entry a card move. So Sand Scout,
// which sees only cards put into a graveyard, asked beside Skullclamp
// and Pitiless Plunderer: "Sand Scout watches cards changing zones"
// (seed 161372, turns 11 and 12, six prompts). A row that sees only its
// controller's draws declares game.DrawWatch.YouDraw
// (effects.WhenYouDrawOnly), and the check reads it for its controller's
// draws only.

const (
	t161SandScout       = "ca9f9017-c952-4e89-b284-02396e6be0af"
	t161OnTheTrail      = "5a060788-a601-4c01-8341-73398b497a85"
	t161Skullclamp      = "65986c1b-8e51-4604-b685-d82fa7d1263a"
	t161PitilessPlunder = "a784481f-eccb-4112-bb38-04a659319660"
)

// t161DrawProbe reports whether row r, on a permanent seat 0 controls,
// matches a card drawn by `drawer` with any count of cards drawn this
// turn from one to six, on seat 0's turn or the drawer's, every player at
// max speed.
func t161DrawProbe(g *game.Game, key string, r game.TriggeredAbility, drawer *game.Player) bool {
	me := g.Seats[0]
	src := &game.Card{InstanceID: uuid.New(), Name: key, Owner: me.ID, Controller: me.ID, TypeLine: "Enchantment"}
	hit := false
	for _, active := range []int{0, seatIndex(g, drawer)} {
		for n := 1; n <= 6 && !hit; n++ {
			g.WithWriteLock(func() {
				g.Turn.ActiveSeat = active
				g.TurnTally.Players = map[uuid.UUID]game.PlayerTurnTally{}
				for _, p := range g.Seats {
					g.TurnTally.Players[p.ID] = game.PlayerTurnTally{CardsDrawn: n}
					p.Speed = game.MaxSpeed // a max speed row (Aether Syphon)
				}
				hit = r.AppliesTo(game.Event{Kind: game.EventDrawCard, Actor: drawer.ID}, src, game.Characteristic{}, g)
			})
		}
	}
	return hit
}

func seatIndex(g *game.Game, p *game.Player) int {
	for i, s := range g.Seats {
		if s == p {
			return i
		}
	}
	return 0
}

// watchesOnlyDraws: the row watches EventDrawCard and nothing else.
func watchesOnlyDraws(r game.TriggeredAbility) bool {
	return len(r.Watches) == 1 && r.Watches[0] == game.EventDrawCard
}

// t161OtherDrawers are the opponents whose draws the probe reads.
func t161OtherDrawers(g *game.Game) []*game.Player { return g.Seats[1:] }

// Every catalog row that watches only draws, matches its controller's
// draw and no other player's declares DrawWatch.YouDraw, so the check
// reads its filter.
func TestYouDrawOnlyRowsDeclareDrawWatch(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	missing := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.DrawWatch.YouDraw || r.AppliesTo == nil || !watchesOnlyDraws(r) {
				continue
			}
			other := false
			for _, p := range t161OtherDrawers(g) {
				other = other || t161DrawProbe(g, key, r, p)
			}
			if other || !t161DrawProbe(g, key, r, g.Seats[0]) {
				continue
			}
			missing++
			t.Errorf("%s row %d (%s) sees only its controller's draws but does not declare DrawWatch.YouDraw", key, i, r.Key)
		}
	}
	if missing > 0 {
		t.Logf("%d rows", missing)
	}
}

// Every row that declares DrawWatch.YouDraw matches no other player's
// draw, and matches one of its controller's, or the probe proves nothing
// for it.
func TestDrawWatchRowsMatchOnlyTheirControllersDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seen := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.DrawWatch.YouDraw {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: DrawWatch.YouDraw with no AppliesTo matches everything", key, i)
				continue
			}
			for _, p := range t161OtherDrawers(g) {
				if t161DrawProbe(g, key, r, p) {
					t.Errorf("%s row %d (%s) declares DrawWatch.YouDraw but matches another player's draw", key, i, r.Key)
				}
			}
			if !t161DrawProbe(g, key, r, g.Seats[0]) {
				t.Errorf("%s row %d (%s) declares DrawWatch.YouDraw but matches none of its controller's draws: the probe proves nothing for it", key, i, r.Key)
			}
		}
	}
	if seen < 20 {
		t.Errorf("%d DrawWatch.YouDraw rows, want the 20 or more of trig161", seen)
	}
}

const t161NivMizzetParun = "33666a98-812f-4892-9f8d-33e0cbecc340"

// t161ClampTable is my main phase: Pitiless Plunderer, a Golem wearing
// Skullclamp, Forests and Bears in both libraries, and the opponent's
// Sand Scout. watchers go on the battlefield under their controllers.
func t161ClampTable(t *testing.T, watchers func(g *game.Game, me, opp *game.Player)) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	for _, p := range []*game.Player{me, opp} {
		for i := 0; i < 3; i++ {
			effectstest.B02TopOfLibrary(p, "Library Bear", "Creature — Bear")
			effectstest.B02TopOfLibrary(p, "Library Forest", "Basic Land — Forest")
		}
	}
	effectstest.PushCatalogPermanent(g, opp.ID, "Sand Scout", "Creature — Human Scout", t161SandScout, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", t161PitilessPlunder, false)
	watchers(g, me, opp)
	golem := effectstest.PlainGolem(g, me.ID)
	effectstest.Cmdr2B19Attach(g, me.ID, golem, "Skullclamp", t161Skullclamp)
	return g, me, golem
}

// The seed 161372 batch: Skullclamp's draw and Pitiless Plunderer's
// Treasure, with an opponent's On the Trail and Sand Scout on the board.
// On the Trail sees only its controller's draws, so it makes no item of
// my draw, and nothing the batch does puts a card into a graveyard: no
// prompt. Before trig161 it asked "Sand Scout watches cards changing
// zones".
func TestOpponentsOnTheTrailIsNoItemOfMyDraw(t *testing.T) {
	g, me, golem := t161ClampTable(t, func(g *game.Game, _, opp *game.Player) {
		effectstest.PushCatalogPermanent(g, opp.ID, "On the Trail", "Enchantment", t161OnTheTrail, false)
	})
	hand := len(me.Hand.Cards)
	effectstest.KillCreature(t, g, me.ID, golem)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Skullclamp and Pitiless Plunderer beside an opponent's On the Trail asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := len(me.Hand.Cards); got != hand+2 {
		t.Errorf("hand %d → %d, want two cards drawn", hand, got)
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Treasure")); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

// My own On the Trail sees my second draw: its land can enter while the
// other item waits, so the batch still asks.
func TestMyOnTheTrailStillAsksBesideMyDraw(t *testing.T) {
	g, me, golem := t161ClampTable(t, func(g *game.Game, me, _ *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "On the Trail", "Enchantment", t161OnTheTrail, false)
	})
	effectstest.KillCreature(t, g, me.ID, golem)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Skullclamp and Pitiless Plunderer beside my own On the Trail did not ask")
	}
}

// An opponent's Niv-Mizzet, Parun ("whenever you draw a card, deal 1
// damage to any target") takes a target, so the check doesn't read it as
// an item: the reactor rule sets it aside, since only I draw. Before
// trig161 it asked "Niv-Mizzet, Parun watches cards being drawn".
func TestOpponentsNivMizzetDoesNotReactToMyDraw(t *testing.T) {
	g, me, golem := t161ClampTable(t, func(g *game.Game, _, opp *game.Player) {
		effectstest.PushCatalogPermanent(g, opp.ID, "Niv-Mizzet, Parun", "Legendary Creature — Dragon Wizard", t161NivMizzetParun, false)
	})
	effectstest.KillCreature(t, g, me.ID, golem)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Skullclamp and Pitiless Plunderer beside an opponent's Niv-Mizzet asked: %q", ch.TriggerOrderWhy)
	}
}

// My own Niv-Mizzet pings once for each card I draw, and a ping can kill
// a creature another item reads: still asks.
func TestMyNivMizzetStillAsksBesideMyDraw(t *testing.T) {
	g, me, golem := t161ClampTable(t, func(g *game.Game, me, _ *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Niv-Mizzet, Parun", "Legendary Creature — Dragon Wizard", t161NivMizzetParun, false)
	})
	effectstest.KillCreature(t, g, me.ID, golem)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Skullclamp and Pitiless Plunderer beside my own Niv-Mizzet did not ask")
	}
}
