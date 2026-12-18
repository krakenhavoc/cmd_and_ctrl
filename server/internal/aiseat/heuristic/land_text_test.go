package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_text_test.go pins #6900 (Config.LandDropReadsText): the land drop
// reads Exotic Orchard's colours, City of Brass's damage and Bojuka Bog's
// exile off the lands' rows.

func noLandText() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.LandDropReadsText = false
	return heuristic.NewWithConfig(cfg)
}

func opponentLand(id, name, produced string) protocol.CardView {
	return land(id, 1, func(c *protocol.CardView) {
		c.Name, c.TypeLine = name, "Basic Land — "+name
		c.ManaAbilities = []protocol.ManaAbilityView{tapsFor(produced)}
	})
}

// judged-62464427-157-s2: Watery Grave down, a hand of green spells, and
// an opponent's Forest. Exotic Orchard makes the green; Scrubland makes
// two colours the hand barely asks for, and is offered first.
func TestExoticOrchardMakesTheOpponentsGreen(t *testing.T) {
	orchard := namedLand(cardID(2), "Exotic Orchard", "Land", protocol.ManaAbilityView{
		Index: 0, TapCost: true, Label: "Add one mana of any color an opponent's land could produce",
	})
	lands := []protocol.CardView{
		namedLand(cardID(1), "Scrubland", "Land — Plains Swamp", tapsFor("{W|B}")),
		orchard,
	}
	spells := []protocol.CardView{
		spell(cardID(3), 0, "Sylvan Library", "{1}{G}"),
		creature(cardID(4), 0, "Birds of Paradise", 0, 1, withCost("{G}")),
	}
	bf := []protocol.CardView{
		namedLand(cardID(5), "Watery Grave", "Land — Island Swamp", tapsFor("{U|B}")),
		opponentLand(cardID(900), "Forest", "{G}"),
	}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Exotic Orchard" {
		t.Fatalf("played %s; want Exotic Orchard for the green", got)
	}
	if got := chooseLand(t, noLandText(), lands, spells, bf); got != "Scrubland" {
		t.Fatalf("with LandDropReadsText off played %s; Scrubland was the old answer", got)
	}
	// With no opponent's land making green, the Orchard has nothing to copy.
	if got := chooseLand(t, heuristic.New(), lands, spells, bf[:1]); got != "Scrubland" {
		t.Fatalf("with no opposing Forest played %s; want Scrubland", got)
	}
}

// judged-2fa3b649-966-s3: an Esper hand with every colour already made.
// City of Brass deals 1 damage whenever it is tapped and is offered first.
func TestCityOfBrassWaitsWhenAnIslandCoversTheColours(t *testing.T) {
	city := namedLand(cardID(1), "City of Brass", "Land", tapsFor("{W|U|B|R|G}"))
	city.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to you"}}
	lands := []protocol.CardView{
		city,
		namedLand(cardID(2), "Island", "Basic Land — Island", tapsFor("{U}")),
	}
	spells := []protocol.CardView{
		spell(cardID(3), 0, "Esper Charm", "{W}{U}{B}"),
		spell(cardID(4), 0, "Counterspell", "{U}{U}"),
	}
	bf := []protocol.CardView{
		namedLand(cardID(5), "Plains", "Basic Land — Plains", tapsFor("{W}")),
		namedLand(cardID(6), "Island", "Basic Land — Island", tapsFor("{U}")),
		namedLand(cardID(7), "Swamp", "Basic Land — Swamp", tapsFor("{B}")),
	}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Island" {
		t.Fatalf("played %s; want the painless Island", got)
	}
	if got := chooseLand(t, noLandText(), lands, spells, bf); got != "City of Brass" {
		t.Fatalf("with LandDropReadsText off played %s; City of Brass was the old answer", got)
	}
	// A painland's coloured row says the same in its label.
	wastes := namedLand(cardID(1), "Adarkar Wastes", "Land",
		protocol.ManaAbilityView{Index: 0, TapCost: true, Produced: "{C}"},
		protocol.ManaAbilityView{Index: 1, TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}. This land deals 1 damage to you."})
	if got := chooseLand(t, heuristic.New(), []protocol.CardView{wastes, lands[1]}, spells, bf); got != "Island" {
		t.Fatalf("played %s; want the Island over the painland", got)
	}
}

// judged-da4e49c6-799-s2: an opponent has Sheoldred in the graveyard.
// The Swamp would unlock a spell this turn; Bojuka Bog exiles Sheoldred.
func TestBojukaBogExilesAReanimationTarget(t *testing.T) {
	bog := namedLand(cardID(2), "Bojuka Bog", "Land", tapsFor("{B}"))
	bog.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	bog.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile target player's graveyard"}}
	swamp := namedLand(cardID(1), "Swamp", "Basic Land — Swamp", tapsFor("{B}"))
	swamp.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	sheoldred := creature(cardID(900), 1, "Sheoldred, the Apocalypse", 4, 5, withCost("{2}{B}{B}"))
	choose := func(p *heuristic.Policy, yard []protocol.CardView) string {
		t.Helper()
		hand := []protocol.CardView{swamp, bog, spell(cardID(3), 0, "Damnable Pact", "{1}{B}{B}")}
		v := newView([]protocol.PlayerView{
			newSeat(0, withHand(hand...)),
			newSeat(1, func(s *protocol.PlayerView) { s.Graveyard.Cards = yard }),
		}, withBattlefield(
			namedLand(cardID(5), "Swamp", "Basic Land — Swamp", tapsFor("{B}")),
			namedLand(cardID(6), "Island", "Basic Land — Island", tapsFor("{U}")),
		), withTurn(5, 0, "precombat_main"))
		in := input(0, v, passMove(0), landMove(t, 0, swamp.InstanceID), landMove(t, 0, bog.InstanceID))
		d := decide(t, p, in)
		return []string{"pass", "Swamp", "Bojuka Bog"}[d.Index]
	}
	yard := []protocol.CardView{sheoldred}
	if got := choose(heuristic.New(), yard); got != "Bojuka Bog" {
		t.Fatalf("played %s; want Bojuka Bog on Sheoldred", got)
	}
	if got := choose(noLandText(), yard); got != "Swamp" {
		t.Fatalf("with LandDropReadsText off played %s; the Swamp was the old answer", got)
	}
	if got := choose(heuristic.New(), nil); got != "Swamp" {
		t.Fatalf("with an empty graveyard played %s; want the Swamp", got)
	}
}
