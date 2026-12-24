package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_pick_test.go — #7566: a card a search puts into the bot's
// graveyard is priced by what it does once it is there.

// konradCards is Syr Konrad as the catalog declares it since #7566: his
// row also pays on a creature card put into a graveyard from the library.
func konradCards(id string) protocol.CardView {
	c := konradOthers(id)
	c.AbilityRows[0].Purpose.DeathPayoffCreatureCards = true
	return c
}

var reanimateBack = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true}}}

// searchToYard is a search_library prompt into seat 0's graveyard, one
// answer per option, the Syr Konrad deck's shape: the bot's lands and
// what else is on its battlefield.
func searchToYard(t *testing.T, reason string, yard, hand, bf []protocol.CardView, opts ...protocol.CardView) aiseat.Input {
	t.Helper()
	seat := newSeat(0, withHand(hand...))
	seat.Graveyard.Cards, seat.Graveyard.Count = yard, len(yard)
	ch := libraryChoice("entomb", reason, 1, 1, opts...)
	ch.Kind = "search_library"
	return pickOne(t, seat, append(islands(5), bf...), "end", ch)
}

// The live table's window (#7566): Syr Konrad on the battlefield, a
// Reanimate in hand and a big body already in the graveyard. Before the
// fix every creature in the library priced at nothing over that body, so
// the five-mana sorcery listed first was taken.
func TestEntombTakesTheBestReanimationTargetBesideSyrKonrad(t *testing.T) {
	sorc := sorcery(cardID(1), 0, "Crippling Fear", "{2}{B}{B}{B}", nil)
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2, withCost("{1}{G}"))
	fatty := creature(cardID(3), 0, "Massacre Wurm", 6, 5, withCost("{3}{B}{B}{B}"))
	yard := []protocol.CardView{creature(cardID(20), 0, "Griselbrand", 7, 7, withCost("{4}{B}{B}{B}{B}"), withAbilities("flying", "lifelink"))}
	hand := []protocol.CardView{sorcery(cardID(21), 0, "Reanimate", "{B}", reanimateBack)}
	in := searchToYard(t, "Entomb — put a card into your graveyard", yard, hand, []protocol.CardView{konradCards(cardID(22))}, sorc, bear, fatty)
	checkPick(t, in, heuristic.New(), "take Massacre Wurm")
	checkPick(t, in, withConfig(func(c *heuristic.Config) { c.GraveyardPickByUse = false }), "take Crippling Fear")

	// With an empty graveyard the best body is still the pick, and with
	// nothing to reanimate at all Syr Konrad still makes any creature
	// card beat the sorcery.
	in = searchToYard(t, "Entomb — put a card into your graveyard", nil, nil, []protocol.CardView{konradCards(cardID(22))}, sorc, bear, fatty)
	checkPick(t, in, heuristic.New(), "take Massacre Wurm")
}

// A reanimation spell the search itself shows in the library makes a
// return soon, which is worth more than a creature with no plan behind it.
func TestEntombSeesTheReanimationInTheLibrary(t *testing.T) {
	sorc := sorcery(cardID(1), 0, "Crippling Fear", "{2}{B}{B}{B}", nil)
	fatty := creature(cardID(3), 0, "Massacre Wurm", 6, 5, withCost("{3}{B}{B}{B}"))
	animate := sorcery(cardID(4), 0, "Animate Dead", "{1}{B}", reanimateBack)
	yard := []protocol.CardView{creature(cardID(20), 0, "Griselbrand", 7, 7, withCost("{4}{B}{B}{B}{B}"), withAbilities("flying", "lifelink"))}
	in := searchToYard(t, "Entomb — put a card into your graveyard", yard, nil, nil, sorc, animate, fatty)
	checkPick(t, in, heuristic.New(), "take Massacre Wurm")
}

// With a flashback bomb and nothing that reanimates, Entomb takes the
// flashback card over a body it can't return and a sorcery that does
// nothing there.
func TestEntombTakesTheFlashbackCardWithoutReanimation(t *testing.T) {
	sorc := sorcery(cardID(1), 0, "Crippling Fear", "{2}{B}{B}{B}", nil)
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2, withCost("{1}{G}"))
	bomb := sorcery(cardID(3), 0, "Army of the Damned", "{5}{B}{B}{B}", &protocol.PurposeView{Tokens: 13, CreatureTokens: 13})
	bomb.CastsFromGraveyard = true
	in := searchToYard(t, "Entomb — put a card into your graveyard", nil, nil, nil, sorc, bear, bomb)
	checkPick(t, in, heuristic.New(), "take Army of the Damned")

	// A creature with an ability that works from the graveyard (unearth)
	// beats one without.
	plain := creature(cardID(4), 0, "Hill Giant", 3, 3, withCost("{3}{R}"))
	unearth := creature(cardID(5), 0, "Hellspark Elemental", 3, 1, withCost("{1}{R}"))
	unearth.GraveyardUses = 1
	in = searchToYard(t, "Entomb — put a card into your graveyard", nil, nil, nil, sorc, plain, unearth)
	checkPick(t, in, heuristic.New(), "take Hellspark Elemental")
	checkPick(t, in, withConfig(func(c *heuristic.Config) { c.GraveyardPickByUse = false }), "take Hill Giant")
}

// Buried Alive's three picks follow the same pricing: with an Animate Dead
// in hand and Griselbrand already in the graveyard, the three best bodies,
// not the first three listed.
func TestBuriedAliveTakesTheThreeBestTargets(t *testing.T) {
	c := []protocol.CardView{
		creature(cardID(1), 0, "Llanowar Elves", 1, 1, withCost("{G}")),
		creature(cardID(2), 0, "Grizzly Bears", 2, 2, withCost("{1}{G}")),
		creature(cardID(3), 0, "Massacre Wurm", 6, 5, withCost("{3}{B}{B}{B}")),
		creature(cardID(4), 0, "Archon of Cruelty", 6, 6, withCost("{6}{B}{B}"), withAbilities("flying")),
		creature(cardID(5), 0, "Hill Giant", 3, 3, withCost("{3}{R}")),
	}
	yard := []protocol.CardView{creature(cardID(20), 0, "Griselbrand", 7, 7, withCost("{4}{B}{B}{B}{B}"), withAbilities("flying", "lifelink"))}
	seat := newSeat(0, withHand(sorcery(cardID(21), 0, "Animate Dead", "{1}{B}", reanimateBack)))
	seat.Graveyard.Cards, seat.Graveyard.Count = yard, len(yard)
	ch := libraryChoice("buried", "Buried Alive — put up to three creature cards into your graveyard", 0, 3, c...)
	ch.Kind = "search_library"
	in := input(0, newView([]protocol.PlayerView{seat, newSeat(1)}, withBattlefield(append(islands(5), konradCards(cardID(22)))...), withTurn(8, 0, "end"), withChoice(ch)))
	for a := range c {
		for b := a + 1; b < len(c); b++ {
			for d := b + 1; d < len(c); d++ {
				label := "take " + c[a].Name + ", " + c[b].Name + ", " + c[d].Name
				in.Moves = append(in.Moves, choiceMove(t, 0, ch.ID, label, ids(c[a].InstanceID, c[b].InstanceID, c[d].InstanceID)))
			}
		}
	}
	checkPick(t, in, heuristic.New(), "take Massacre Wurm, Archon of Cruelty, Hill Giant")
	checkPick(t, in, withConfig(func(c *heuristic.Config) { c.GraveyardPickByUse = false }), "take Llanowar Elves, Grizzly Bears, Massacre Wurm")
}

func TestGraveyardPickByUseIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().GraveyardPickByUse {
		t.Error("DefaultConfig: GraveyardPickByUse is off")
	}
	if heuristic.BaselineConfig().GraveyardPickByUse {
		t.Error("BaselineConfig: GraveyardPickByUse is on")
	}
}
