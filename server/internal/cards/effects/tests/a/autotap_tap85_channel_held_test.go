package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap85_channel_held_test.go — tap85: a land's channel ability
// in hand is held like any instant.
//
// The held-cards judge (ADR 0136) skips every land in hand, so a
// Sokenzan or a Boseiju held for its channel ability had no colours
// kept for it. A {1} from a Forest, a Swamp and an Island, beside a
// held {U} instant and Boseiju, tapped the Forest, where the Swamp pays
// and both stay payable. The boards are from tap85's probe.

const (
	tap85SokenzanOracle = "c5ee72d5-3a9e-4fe5-8802-3286ee612055"
	tap85BoseijuOracle  = "bf1341dd-41a3-49f6-87ec-63170dde4324"
)

// tap85Board deals `colours` as basics in that order, after this
// turn's land drop is spent, and returns their ids.
func tap85Board(t *testing.T, colours ...string) (*game.Game, *game.Player, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, opp := effectstest.SpendTable(t)
	effectstest.B31PlayLand(t, g, "Wastes", "Basic Land", "")
	names := map[string]string{"W": "Plains", "U": "Island", "B": "Swamp", "R": "Mountain", "G": "Forest"}
	var ids []uuid.UUID
	for _, c := range colours {
		ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, names[c], "Basic Land — "+names[c], "", false))
	}
	// The Wastes is not part of the test: tap it out of the way.
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == "Wastes" {
			g.Battlefield.Cards[i].Tapped = true
		}
	}
	return g, me, opp, ids
}

func tap85HoldLand(me *game.Player, name, oracle string) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Legendary Land", OracleID: oracle,
		Owner: me.ID, Controller: me.ID})
	return id
}

func tap85CountTapped(g *game.Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if c := effectstest.FindBattlefieldCardByID(g, id); c != nil && c.Tapped {
			n++
		}
	}
	return n
}

// tap85Case is one board: the basics in order, the spell's cost, an
// optional held instant's cost, and the channel land held.
type tap85Case struct {
	order        []string
	spell, held  string
	land, oracle string
	keep         string // the colour that must stay untapped
}

func tap85Run(t *testing.T, c tap85Case) {
	t.Helper()
	g, me, opp, ids := tap85Board(t, c.order...)
	effectstest.PushCatalogPermanent(g, opp.ID, "Opposing Relic", "Artifact", "", false)
	tap85HoldLand(me, c.land, c.oracle)
	if c.held != "" {
		effectstest.HandSpell(me, "Held instant", "Instant", c.held)
	}
	spell := effectstest.HandSpell(me, "Spell", "Sorcery", c.spell)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("%v %s: cast: %v", c.order, c.spell, err)
	}
	var keep []uuid.UUID
	for i, col := range c.order {
		if col == c.keep {
			keep = append(keep, ids[i])
		}
	}
	if tap85CountTapped(g, keep) == len(keep) {
		t.Errorf("%v: %s beside %s and %s tapped every %s source", c.order, c.spell, c.held, c.land, c.keep)
	}
}

const (
	tap85Boseiju  = "Boseiju, Who Endures"
	tap85Sokenzan = "Sokenzan, Crucible of Defiance"
)

// Boseiju's {G} is kept where a held instant needs another colour.
func TestAutoTapKeepsBoseijusChannelColour(t *testing.T) {
	for _, c := range []tap85Case{
		{[]string{"G", "B", "U"}, "{1}", "{U}", tap85Boseiju, tap85BoseijuOracle, "G"},
		{[]string{"G", "U", "R", "R"}, "{1}{R}", "{R}{R}", tap85Boseiju, tap85BoseijuOracle, "G"},
		{[]string{"G", "U", "W", "B"}, "{1}", "{B}", tap85Boseiju, tap85BoseijuOracle, "G"},
		{[]string{"G", "B", "U", "U", "R"}, "{1}{U}", "{U}", tap85Boseiju, tap85BoseijuOracle, "G"},
	} {
		tap85Run(t, c)
	}
}

// Sokenzan's {R} is kept beside a held {1}{G}.
func TestAutoTapKeepsSokenzansChannelColour(t *testing.T) {
	tap85Run(t, tap85Case{[]string{"R", "U", "G", "G", "W", "B"}, "{1}{G}", "{1}{G}", tap85Sokenzan, tap85SokenzanOracle, "R"})
}

// Guards, which pass both ways: the colour is kept where the board's
// colour spread already kept it, and a held instant is not given up for
// the channel where both can't be kept.
func TestAutoTapChannelGuards(t *testing.T) {
	tap85Run(t, tap85Case{[]string{"R", "U", "U", "U", "U", "U"}, "{1}{U}", "", tap85Sokenzan, tap85SokenzanOracle, "R"})
	tap85Run(t, tap85Case{[]string{"U", "U", "U", "G"}, "{1}{U}", "", tap85Boseiju, tap85BoseijuOracle, "G"})
	// Forest, Island, Island: after a {1} only one of a {U}{U} instant
	// and Boseiju's {1}{G} can stay, and the instant's Islands do.
	tap85Run(t, tap85Case{[]string{"G", "U", "U"}, "{1}", "{U}{U}", tap85Boseiju, tap85BoseijuOracle, "U"})
}

// With a land drop open the land is left to the land drop, as before:
// the cast is made and nothing is held for the channel.
func TestAutoTapLeavesAChannelLandToTheLandDrop(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	for _, n := range []string{"Forest", "Swamp", "Island"} {
		effectstest.PushCatalogPermanent(g, me.ID, n, "Basic Land — "+n, "", false)
	}
	effectstest.PushCatalogPermanent(g, opp.ID, "Opposing Relic", "Artifact", "", false)
	tap85HoldLand(me, tap85Boseiju, tap85BoseijuOracle)
	effectstest.HandSpell(me, "Held instant", "Instant", "{U}")
	spell := effectstest.HandSpell(me, "Spell", "Sorcery", "{1}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
}

// Paying for the channel itself doesn't hold it (#8166): Boseiju's
// {1}{G} from a Forest, an Island and a Swamp is paid, and the held {U}
// instant keeps its Island.
func TestAutoTapPaysBoseijusChannelWithoutHoldingIt(t *testing.T) {
	g, me, opp, ids := tap85Board(t, "G", "U", "B")
	effectstest.PushCatalogPermanent(g, opp.ID, "Opposing Relic", "Artifact", "", false)
	bos := tap85HoldLand(me, tap85Boseiju, tap85BoseijuOracle)
	effectstest.HandSpell(me, "Held instant", "Instant", "{U}")
	idx, _ := tap47Row(t, tap85BoseijuOracle, "Channel")
	var relic uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Opposing Relic" {
			relic = c.InstanceID
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, bos, idx, game.ActivateAbilityParams{Strict: true, AutoTap: true, Targets: effectstest.CardTarget(relic)}); err != nil {
		t.Fatalf("channel: %v", err)
	}
	assertTapped(t, g, ids[1], false, "the Island")
}
