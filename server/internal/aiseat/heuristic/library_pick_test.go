package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_pick_test.go — #7147: a pick is priced by where the card goes.

func islands(n int) []protocol.CardView {
	var bf []protocol.CardView
	for i := range n {
		bf = append(bf, manaLand(cardID(30+i), 0, "Island", "Basic Land — Island", "{U}"))
	}
	return bf
}

// pickOne is a choice window with one answer per option, named "take X".
func pickOne(t *testing.T, seat protocol.PlayerView, bf []protocol.CardView, step string, ch protocol.PendingChoiceView) aiseat.Input {
	t.Helper()
	in := input(0, newView([]protocol.PlayerView{seat, newSeat(1)}, withBattlefield(bf...), withTurn(8, 0, step), withChoice(ch)))
	for _, o := range ch.Options {
		in.Moves = append(in.Moves, choiceMove(t, 0, ch.ID, "take "+o.Name, ids(o.InstanceID)))
	}
	return in
}

func checkPick(t *testing.T, in aiseat.Input, p *heuristic.Policy, want string) {
	t.Helper()
	if got := chose(t, in, decide(t, p, in)); got != want {
		t.Errorf("the bot chose %q, want %q", got, want)
	}
}

// judged-ccc9443f-1845-s1: Dragonlord Ojutai's look with the bot's lands
// tapped and two more in hand takes the one-mana counter, not a ninth land.
func TestALookIntoHandTakesTheAnswerOverASpareLand(t *testing.T) {
	look := func(lands int, inHand ...protocol.CardView) aiseat.Input {
		bf := islands(lands)
		for i := range bf {
			bf[i].Tapped = true
		}
		flurry := spell(cardID(1), 0, "Flusterstorm", "{U}")
		path := manaLand(cardID(2), 0, "Path of Ancestry", "Land", "{W|U|B|R|G}")
		ch := libraryChoice("look", "Dragonlord Ojutai — put one of them into your hand", 1, 1, path, flurry)
		return pickOne(t, newSeat(0, withLibrary(path, flurry), withHand(inHand...)), bf, "combat_damage", ch)
	}
	spare := []protocol.CardView{manaLand(cardID(10), 0, "Island", "Basic Land — Island", "{U}"), manaLand(cardID(11), 0, "Island", "Basic Land — Island", "{U}")}
	checkPick(t, look(8, spare...), heuristic.New(), "take Flusterstorm")
	checkPick(t, look(8, spare...), withConfig(func(c *heuristic.Config) { c.LibraryPicksByHand = false }), "take Path of Ancestry")
	// With three lands and none in hand the land is still the pick.
	checkPick(t, look(3), heuristic.New(), "take Path of Ancestry")
}

// judged-c092321a-749-s0: with six sources and a land in hand, a rock is a
// spare too.
func TestALookIntoHandPassesASpareRock(t *testing.T) {
	rock := spell(cardID(1), 0, "Thought Vessel", "{2}")
	rock.TypeLine = "Artifact"
	rock.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}"}}
	counter := spell(cardID(2), 0, "Three Steps Ahead", "{U}")
	ch := libraryChoice("look", "Dragonlord Ojutai — put one of them into your hand", 1, 1, rock, counter)
	in := pickOne(t, newSeat(0, withLibrary(rock, counter), withHand(land(cardID(10), 0))), islands(6), "combat_damage", ch)
	checkPick(t, in, heuristic.New(), "take Three Steps Ahead")
	checkPick(t, in, withConfig(func(c *heuristic.Config) { c.LibraryPicksByHand, c.TutorReadsBoard = false, false }), "take Thought Vessel")
}

// judged-acd6d4dd-1164-s3: Entomb with Wurmcoil Engine already in the
// graveyard and nothing in hand that reanimates takes Dread Return, not the
// best body. With a Reanimate in hand and an empty graveyard it takes the
// body.
func TestEntombTakesWhatWorksInTheGraveyard(t *testing.T) {
	back := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true}}}
	belcher := creature(cardID(1), 0, "Plague Belcher", 5, 4, withCost("{2}{B}"))
	dread := sorcery(cardID(2), 0, "Dread Return", "{2}{B}{B}", back)
	dread.CastsFromGraveyard = true
	zombify := sorcery(cardID(3), 0, "Zombify", "{3}{B}", back)
	entomb := func(yard []protocol.CardView, hand ...protocol.CardView) aiseat.Input {
		seat := newSeat(0, withHand(hand...))
		seat.Graveyard.Cards, seat.Graveyard.Count = yard, len(yard)
		ch := libraryChoice("entomb", "Entomb — put a card into your graveyard", 1, 1, belcher, zombify, dread)
		ch.Kind = "search_library"
		return pickOne(t, seat, islands(4), "end", ch)
	}
	wurm := []protocol.CardView{creature(cardID(20), 0, "Wurmcoil Engine", 6, 6, withCost("{6}"), withAbilities("deathtouch", "lifelink"))}
	off := withConfig(func(c *heuristic.Config) { c.PriceGraveyardSearch = false })
	checkPick(t, entomb(wurm), heuristic.New(), "take Dread Return")
	checkPick(t, entomb(wurm), off, "take Plague Belcher")
	checkPick(t, entomb(nil, sorcery(cardID(4), 0, "Reanimate", "{B}", back)), heuristic.New(), "take Plague Belcher")
}

// judged-f5a4e379-1944-s0: a searched bounce land gives back the land drop
// the empty hand has nothing for. With the drop used it does not.
func TestASearchedBounceLandIsALandDrop(t *testing.T) {
	forest := manaLand(cardID(1), 0, "Forest", "Basic Land — Forest", "{G}")
	chamber := manaLand(cardID(2), 0, "Simic Growth Chamber", "Land", "{G}{U}")
	chamber.Purpose = &protocol.PurposeView{LandEntry: "tapped", ReturnsLandOnEntry: true}
	search := func(played int) aiseat.Input {
		seat := newSeat(0)
		seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, played
		ch := libraryChoice("promise", "Hour of Promise — choose up to two lands to put onto the battlefield tapped", 1, 1, forest, chamber)
		ch.Kind = "search_library"
		return pickOne(t, seat, islands(6), "precombat_main", ch)
	}
	checkPick(t, search(0), heuristic.New(), "take Simic Growth Chamber")
	checkPick(t, search(0), withConfig(func(c *heuristic.Config) { c.SearchBounceLand = false }), "take Forest")
	checkPick(t, search(1), heuristic.New(), "take Forest")
}

// judged-210186d2-530-s0: a creature with a mana cost can be turned face
// up, so it is manifested over a removal spell.
func TestManifestGivesUpACreatureBeforeAnAnswer(t *testing.T) {
	nelly := creature(cardID(1), 0, "Nelly Borca", 2, 4, withCost("{2}{R}{W}"), withAbilities("vigilance"))
	absence := spell(cardID(2), 0, "Unexplained Absence", "{3}")
	ch := handChoice("manifest", "Choose a card from your hand to manifest", 1, 1, absence, nelly)
	ch.ChooseDestination = "manifest"
	var bf []protocol.CardView
	for i, m := range []string{"{R}", "{R}", "{W}", "{W}", "{C}"} {
		bf = append(bf, manaLand(cardID(30+i), 0, "Land", "Land", m))
	}
	in := pickOne(t, newSeat(0, withHand(nelly, absence)), bf, "precombat_main", ch)
	checkPick(t, in, heuristic.New(), "take Nelly Borca")
	checkPick(t, in, withConfig(func(c *heuristic.Config) { c.ManifestKeepsCreature = false }), "take Unexplained Absence")
}
