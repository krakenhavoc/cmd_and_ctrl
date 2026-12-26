package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// replaced_value_test.go — #7119: an offer that replaces something the bot
// has is weighed against what it replaces.

func blindSwap() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceReplacedValue = false })
}

// A discover's free cast of a card with {X} in its cost has X = 0, and
// declining puts the card into hand. A card without {X}, and a cascade
// (whose decline loses the card), are still cast.
func TestDiscoverKeepsAnXSpellForALaterCast(t *testing.T) {
	const choiceID = "00000000-0000-4000-8000-000000000007"
	for _, tc := range []struct {
		name, keyword, cost, want string
		policy                    *heuristic.Policy
	}{
		{"discover, X spell", "discover", "{X}{W}{W}", "don't cast", heuristic.New()},
		{"switch off", "discover", "{X}{W}{W}", "cast it", blindSwap()},
		{"discover, no X", "discover", "{3}{W}{W}", "cast it", heuristic.New()},
		{"cascade, X spell", "cascade", "{X}{W}{W}", "cast it", heuristic.New()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hit := spell(cardID(9), 0, "March of the Canonized", tc.cost)
			hit.TypeLine = "Enchantment"
			v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withExile(hit), withTurn(9, 0, "precombat_main"),
				withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "resolution_cast", Chooser: seatID(0).String(),
					MayCastKeyword: tc.keyword, Options: []protocol.CardView{hit}}))
			cast := castMove(t, 0, hit.InstanceID, "cast it")
			cast.ResolutionCast = choiceID
			cast.Params = mustJSON(t, map[string]any{"instance_id": hit.InstanceID, "from_zone": "exile", "resolution_cast": choiceID})
			decline := choiceMove(t, 0, choiceID, "don't cast", map[string]any{})
			decline.AlwaysLegal, decline.ResolutionCast = true, choiceID
			in := input(0, v, cast, decline)
			if got := chose(t, in, decide(t, tc.policy, in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
		})
	}
}

// Life from the Loam is not dredged for a draw with two lands in hand and
// every land the bot wants in play; with no land in hand it is.
func TestDredgeForLandsLooksAtTheHand(t *testing.T) {
	loam := spell(cardID(9), 0, "Life from the Loam", "{1}{G}")
	loam.TypeLine, loam.TargetMode, loam.Dredge = "Sorcery", "card_in_graveyard", 3
	decision := func(p *heuristic.Policy, hand ...protocol.CardView) string {
		v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(loam), withLibraryCount(44), withHand(hand...)), newSeat(1)},
			withTurn(12, 0, "precombat_main"), withBattlefield(lands(16)...), withDredgeOffer(3, loam.InstanceID))
		in := input(0, v, yesNoMoves(t, dredgeChoiceID)...)
		return chose(t, in, decide(t, p, in))
	}
	full := []protocol.CardView{land(cardID(20), 0), land(cardID(21), 0), land(cardID(22), 0)}
	if got := decision(heuristic.New(), full...); got != "no" {
		t.Errorf("with three lands in hand: chose %q, want no", got)
	}
	if got := decision(blindSwap(), full...); got != "yes" {
		t.Errorf("switch off, with three lands in hand: chose %q, want yes", got)
	}
	if with, without := decision(heuristic.New()), decision(blindSwap()); with != without {
		t.Errorf("with no land in hand: chose %q, %q with the switch off: want the same", with, without)
	}
}

// Mimic Vat keeps the better imprint, and reads which exiled card is its
// own from `exiled_with`.
func TestImprintSwapKeepsTheBetterCard(t *testing.T) {
	const choiceID = "00000000-0000-4000-8000-000000000008"
	vat := artifact(cardID(1), 0, "Mimic Vat")
	big := creature(cardID(2), 0, "Regal Behemoth", 5, 5, keywords("trample"))
	small := creature(cardID(3), 0, "Kari Zev", 1, 3)
	other := creature(cardID(4), 1, "Exiled Dragon", 7, 7, keywords("flying"))
	marked := func(c protocol.CardView) protocol.CardView { c.ExiledWith = vat.InstanceID; return c }
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		exile  []protocol.CardView
		died   protocol.CardView
		want   string
	}{
		{"worse card died", heuristic.New(), []protocol.CardView{marked(big), other}, small, "no"},
		{"switch off", blindSwap(), []protocol.CardView{marked(big), other}, small, "yes"},
		{"better card died", heuristic.New(), []protocol.CardView{marked(small)}, big, "yes"},
		{"nothing imprinted", heuristic.New(), nil, small, "yes"},
		{"unmarked, the Vat's trigger exiled it", heuristic.New(), []protocol.CardView{big}, small, "no"},
		{"unmarked, two creatures in exile", heuristic.New(), []protocol.CardView{big, other}, small, "yes"},
		// #8458: an empty Vat beside an opponent's encored creature.
		{"unmarked, exiled by something else", heuristic.New(), []protocol.CardView{other}, small, "yes"},
		{"unmarked, exiled by something else, switch off", noImprintLog(), []protocol.CardView{other}, small, "no"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The Vat's trigger resolved in batch 7 and exiled big there;
			// other went to exile in batch 9 under its own ability.
			log := withLog(
				protocol.LogEvent{Seq: 1, Batch: 7, Kind: "resolve", CardID: vat.InstanceID},
				protocol.LogEvent{Seq: 2, Batch: 7, Kind: "zone", CardID: big.InstanceID, OldZone: "graveyard", NewZone: "exile"},
				protocol.LogEvent{Seq: 3, Batch: 9, Kind: "resolve", CardID: other.InstanceID},
				protocol.LogEvent{Seq: 4, Batch: 9, Kind: "zone", CardID: other.InstanceID, OldZone: "graveyard", NewZone: "exile"})
			v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(tc.died)), newSeat(1)}, withBattlefield(vat), withExile(tc.exile...), log,
				withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "trigger_prompt", Chooser: seatID(0).String(), Source: vat.InstanceID,
					AutoAnswerKey: "exile that card; if you do, return each other card exiled with this artifact to its owner's graveyard"}))
			in := input(0, v, yesNoMoves(t, choiceID)...)
			if got := chose(t, in, decide(t, tc.policy, in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
		})
	}
}

func noImprintLog() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ImprintNeedsItsExile = false
	return heuristic.NewWithConfig(c)
}
