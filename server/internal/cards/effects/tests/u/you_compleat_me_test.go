package testsu

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// you_compleat_me_test.go — You Compleat Me (Mystery Booster 2 playtest
// card), through the catalog and the real cast, activation and turn paths:
// the life total becomes 10, the maximum life total of 10 for the rest of
// the game (game/max_life.go), and the emblem's mana ability (game/
// player_mana_emblem.go) and upkeep trigger.

const youCompleatMeOracle = "01ac8323-28c5-4ab6-984c-5067aacb89c5"

func castYouCompleatMe(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "You Compleat Me", "Sorcery", youCompleatMeOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
}

func youCompleatMeEmblems(g *game.Game, player uuid.UUID) []game.EmblemView {
	var out []game.EmblemView
	g.ReadSnapshot(func() { out = g.EmblemsForPlayer(player) })
	return out
}

func youCompleatMeOffers(g *game.Game, player uuid.UUID) []game.PlayerManaAbilityOffer {
	var out []game.PlayerManaAbilityOffer
	g.ReadSnapshot(func() { out = g.PlayerManaAbilitiesLocked(player) })
	return out
}

func youCompleatMeGain(g *game.Game, player uuid.UUID, n int) {
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.New(), player, n) })
}

func TestYouCompleatMeSetsLifeToTenAndCapsIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	if me.Life <= 10 {
		t.Fatalf("starting life %d, want above 10", me.Life)
	}
	castYouCompleatMe(t, g)
	if me.Life != 10 {
		t.Fatalf("life %d after the sorcery, want 10 (CR 119.5)", me.Life)
	}
	if me.MaxLife != 10 || them.MaxLife != 0 {
		t.Fatalf("max life: mine %d (want 10), theirs %d (want none)", me.MaxLife, them.MaxLife)
	}
	if e := youCompleatMeEmblems(g, me.ID); len(e) != 1 || e[0].Label != "You Compleat Me emblem" {
		t.Fatalf("emblems = %+v, want the You Compleat Me emblem", e)
	}

	// A gain at the cap gains nothing: no life-gain event (CR 119.9).
	history := len(me.LifeHistory)
	youCompleatMeGain(g, me.ID, 5)
	if me.Life != 10 || len(me.LifeHistory) != history {
		t.Fatalf("a gain at the cap: life %d, history %d -> %d; want 10 and no change", me.Life, history, len(me.LifeHistory))
	}
	// Below the cap a gain raises the total only up to it.
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.New(), me.ID, -4) })
	youCompleatMeGain(g, me.ID, 7)
	if me.Life != 10 {
		t.Fatalf("6 life + 7: life %d, want 10", me.Life)
	}
	youCompleatMeGain(g, me.ID, -3)
	youCompleatMeGain(g, me.ID, 2)
	if me.Life != 9 {
		t.Fatalf("7 life + 2: life %d, want 9", me.Life)
	}
	// "your maximum life total": the opponent's gains are untouched.
	before := them.Life
	youCompleatMeGain(g, them.ID, 5)
	if them.Life != before+5 {
		t.Errorf("the opponent gained %d, want 5", them.Life-before)
	}

	// The cap is carried by an undo snapshot and a restore.
	if got := g.Clone().Seats[0].MaxLife; got != 10 {
		t.Errorf("clone max life %d, want 10", got)
	}
}

// At 10 or less the total is left alone, and the cap still applies. A
// second cast keeps the cap at 10 and gives a second emblem.
func TestYouCompleatMeAtLowLifeKeepsTheTotalAndStacksEmblems(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Life = 6 })
	castYouCompleatMe(t, g)
	if me.Life != 6 || me.MaxLife != 10 {
		t.Fatalf("life %d max %d, want 6 and 10", me.Life, me.MaxLife)
	}
	castYouCompleatMe(t, g)
	if me.MaxLife != 10 {
		t.Errorf("max life %d after a second cast, want 10", me.MaxLife)
	}
	if e := youCompleatMeEmblems(g, me.ID); len(e) != 2 {
		t.Errorf("%d emblems after two casts, want 2", len(e))
	}
	if o := youCompleatMeOffers(g, me.ID); len(o) != 2 {
		t.Errorf("%d mana abilities after two casts, want one per emblem", len(o))
	}
}

// "Pay 2 life: Add one mana of any color": a mana ability from the command
// zone, its colour named as it resolves; refused below 2 life (CR 119.4).
func TestYouCompleatMeEmblemPaysTwoLifeForAnyColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	castYouCompleatMe(t, g)
	offers := youCompleatMeOffers(g, me.ID)
	if len(offers) != 1 || offers[0].LifeCost != 2 || offers[0].Produced != "{W|U|B|R|G}" ||
		!offers[0].Payable || offers[0].Label != "You Compleat Me emblem" {
		t.Fatalf("offers = %+v, want one payable emblem ability: pay 2 life, any color", offers)
	}
	emblem := offers[0].Source
	if o := youCompleatMeOffers(g, them.ID); len(o) != 0 {
		t.Errorf("the opponent has %+v", o)
	}
	if err := g.ActivatePlayerManaAbility(them.ID, emblem); err == nil {
		t.Error("the opponent activated my emblem's ability")
	}

	if err := g.ActivatePlayerManaAbility(me.ID, emblem); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if me.Life != 8 {
		t.Fatalf("life %d after paying, want 8", me.Life)
	}
	pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
	if pick == nil || pick.Chooser != me.ID || len(pick.ColorOptions) != 5 {
		t.Fatalf("pick = %+v, want my choice of the five colours", pick)
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "G"); err != nil {
		t.Fatalf("name green: %v", err)
	}
	var green int
	g.ReadSnapshot(func() { green = me.ManaPool.CountColor("G") })
	if green != 1 {
		t.Fatalf("{G} floating %d, want 1", green)
	}

	// CR 119.4: at 1 life the ability can't be activated, and nothing is paid.
	g.WithWriteLock(func() { me.Life = 1 })
	if o := youCompleatMeOffers(g, me.ID); len(o) != 1 || o[0].Payable {
		t.Errorf("at 1 life the offer is %+v, want one unpayable", o)
	}
	if err := g.ActivatePlayerManaAbility(me.ID, emblem); !errors.Is(err, game.ErrInvalidParam) {
		t.Fatalf("at 1 life: err = %v, want ErrInvalidParam", err)
	}
	if me.Life != 1 || effectstest.PendingOfKind(g, game.PendingChoiceMana) != nil {
		t.Errorf("at 1 life something was paid or asked: life %d", me.Life)
	}
}

// "At the beginning of your upkeep, you draw a card and you lose 1 life":
// the emblem's trigger, on its owner's upkeep only.
func TestYouCompleatMeEmblemDrawsAndLosesOneAtYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	castYouCompleatMe(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 10 {
		t.Fatalf("an opponent's upkeep cost me life: %d", me.Life)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	hand := len(me.Hand.Cards)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 9 || len(me.Hand.Cards) != hand+1 {
		t.Fatalf("after my upkeep: life %d (want 9), hand %d (want %d)", me.Life, len(me.Hand.Cards), hand+1)
	}
}

// A strict cast is paid for: with no mana it is refused and nothing changes.
func TestYouCompleatMeStrictCastNeedsItsMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "You Compleat Me", TypeLine: "Sorcery", ManaCost: "{1}{B}{B}",
		OracleID: youCompleatMeOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AutoTap: true}); err == nil {
		t.Fatal("a strict cast with no mana went through")
	}
	if me.MaxLife != 0 || me.Life <= 10 {
		t.Errorf("a refused cast changed life %d / max %d", me.Life, me.MaxLife)
	}
}
