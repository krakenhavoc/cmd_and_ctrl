package testsp

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	guildmarkOracle    = "68936cc2-f063-4d7e-a319-d55659a22919"
	guildedLotusOracle = "7ee002da-e8ee-4245-a6b8-9b9ada194cd2"
)

// Pledge as Guildmark enters: the controller picks one of the ten guilds
// and joins it; the mana ability then offers only that guild's colours.
func TestGuildmarkPledgesAsItEntersAndAddsAGuildColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mark := effectstest.EnterFromHand(t, g, me.ID, "Guildmark", "Artifact", guildmarkOracle)
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatal("pledge asks which guild to join as Guildmark enters")
	}
	if len(c.PickOptions) != 10 {
		t.Fatalf("pledge offers %d guilds, want the ten two-colored guilds", len(c.PickOptions))
	}
	izzet := -1
	for i, o := range c.PickOptions {
		if o.Label == "Izzet (blue and red)" {
			izzet = i
		}
	}
	if err := g.ResolveOptionPick(c.ID, me.ID, izzet); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	if got := g.GuildForEffect(me.ID); got != "UR" {
		t.Fatalf("guild = %q, want UR", got)
	}
	if err := g.ActivateManaAbility(me.ID, mark, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	pick := effectstest.RiderLatestManaPick(g, me.ID)
	if pick == nil {
		t.Fatal("the guild's two colours are a choice")
	}
	opts := slices.Clone(pick.ColorOptions)
	slices.Sort(opts)
	if !slices.Equal(opts, []string{"R", "U"}) {
		t.Fatalf("colour options = %v, want U and R", pick.ColorOptions)
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "R"); err != nil {
		t.Fatalf("ResolveManaChoice: %v", err)
	}
	if me.ManaPool.Total() != 1 || me.ManaPool.Units()[0].Color != "R" {
		t.Fatalf("pool = %v, want {R}", me.ManaPool)
	}
}

// "If you haven't already this game": a player already in a guild is not
// asked again, and a second pledge permanent keeps the first guild.
// Guilded Lotus adds three mana of the guild's colours.
func TestGuildedLotusDoesNotPledgeAgainAndAddsThreeGuildMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.EnterFromHand(t, g, me.ID, "Guildmark", "Artifact", guildmarkOracle)
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatal("the first pledge asks")
	}
	if err := g.ResolveOptionPick(c.ID, me.ID, 0); err != nil { // Azorius
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	lotus := effectstest.EnterFromHand(t, g, me.ID, "Guilded Lotus", "Artifact", guildedLotusOracle)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a player already in a guild has pledged this game and is not asked again")
	}
	if got := g.GuildForEffect(me.ID); got != "WU" {
		t.Fatalf("guild = %q, want WU", got)
	}
	if err := g.ActivateManaAbility(me.ID, lotus, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	for _, color := range []string{"W", "U", "U"} {
		pick := effectstest.RiderLatestManaPick(g, me.ID)
		if pick == nil {
			t.Fatalf("pool = %v: a guild-colour pick is still owed", me.ManaPool)
		}
		if slices.Contains(pick.ColorOptions, "B") || slices.Contains(pick.ColorOptions, "R") || slices.Contains(pick.ColorOptions, "G") {
			t.Fatalf("colour options = %v, want only W and U", pick.ColorOptions)
		}
		if err := g.ResolveManaChoice(pick.ID, me.ID, color); err != nil {
			t.Fatalf("ResolveManaChoice: %v", err)
		}
	}
	if me.ManaPool.Total() != 3 {
		t.Fatalf("pool = %v, want three mana", me.ManaPool)
	}
}

// A player in no guild (the pledge prompt left unanswered as a different
// player controls the lotus) adds no mana.
func TestGuildedLotusWithNoGuildAddsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lotus := effectstest.PushCatalogPermanent(g, me.ID, "Guilded Lotus", "Artifact", guildedLotusOracle, false)
	effectstest.AdvanceToMain(t, g)
	_ = g.ActivateManaAbility(me.ID, lotus, 0, game.ManaAbilityParams{})
	if me.ManaPool.Total() != 0 || effectstest.RiderLatestManaPick(g, me.ID) != nil {
		t.Fatalf("pool = %v: with no guild the lotus adds no mana", me.ManaPool)
	}
}
