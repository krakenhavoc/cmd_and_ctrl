package heuristic_test

import (
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_lands_fill_test.go pins Config.LookLandsFillOnce (#9814,
// look_lands_fill.go).

// landSurveil builds the bot's own surveil over shown, with the answers
// legal offers: keep all, all to the graveyard, each card alone to the
// graveyard, and, when cfg's ranking tells the cards apart, "keep the k
// best, the rest to graveyard" for each k (legal's rankedScryAnswers).
func landSurveil(t *testing.T, cfg heuristic.Config, hand, bf, shown []protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-surveil"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "surveil", Chooser: seatID(0).String(), Count: len(shown),
			Reason: "Surveil 4", Options: shown,
		}))
	in := input(0, v)
	in.View.Seats[0].Library = protocol.ZoneView{Kind: "library", Count: len(shown), Cards: shown}
	ids := func(cs []protocol.CardView) []string {
		out := []string{}
		for _, c := range cs {
			out = append(out, c.InstanceID)
		}
		return out
	}
	in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "keep all on top", map[string]any{"graveyard": []string{}, "top_order": ids(shown)}))
	in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "all to graveyard", map[string]any{"graveyard": ids(shown), "top_order": []string{}}))
	for i, c := range shown {
		rest := append(append([]protocol.CardView{}, shown[:i]...), shown[i+1:]...)
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, c.InstanceID+" to graveyard", map[string]any{"graveyard": []string{c.InstanceID}, "top_order": ids(rest)}))
	}
	order := heuristic.NewWithConfig(cfg).SearchOrder(in)
	if order == nil {
		return in
	}
	score := map[string]float64{}
	byScore := append([]protocol.CardView{}, shown...)
	for _, c := range shown {
		score[c.InstanceID] = order(legal.TargetCandidate{ID: uuid.MustParse(c.InstanceID)})
	}
	sort.SliceStable(byScore, func(i, j int) bool { return score[byScore[i].InstanceID] > score[byScore[j].InstanceID] })
	if score[byScore[0].InstanceID] == score[byScore[len(byScore)-1].InstanceID] {
		return in
	}
	for k := 1; k < len(byScore); k++ {
		label := "keep"
		for _, c := range byScore[:k] {
			label += " " + c.InstanceID
		}
		in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, label, ranked(t, "surveil", shown, byScore[:k]...)))
	}
	return in
}

// serenadeHand is heuristic2's hand in seed 14210600, round 8: Charnel
// Serenade ({4}{B}{B}) one mana and one {B} short on five sources.
func serenadeHand() []protocol.CardView {
	serenade := spell(cardID(20), 0, "Charnel Serenade", "{4}{B}{B}")
	serenade.TypeLine = "Sorcery"
	reclamation := spell(cardID(21), 0, "Phyrexian Reclamation", "{B}")
	reclamation.TypeLine = "Enchantment"
	lazav := creature(cardID(22), 0, "Lazav, the Multifarious", 1, 3)
	lazav.ManaCost = "{U}{B}"
	return []protocol.CardView{serenade, reclamation, lazav}
}

func islandsAndSwamp(islands, swamps int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < islands; i++ {
		out = append(out, basicLand(cardID(100+i), "Island", "Island", "{U}"))
	}
	for i := 0; i < swamps; i++ {
		out = append(out, basicLand(cardID(110+i), "Swamp", "Swamp", "{B}"))
	}
	return out
}

// Seed 14210600, round 8 (data142): Surveil 4 showed Swamp, Swamp, River
// of Tears and Labyrinth of Skophos to five sources and Charnel Serenade.
// The bot kept all four on top. One Swamp covers the Serenade: it keeps
// that one and bins the other three.
func TestASurveilKeepsOnlyTheLandTheHandNeeds(t *testing.T) {
	swamp1 := basicLand(cardID(1), "Swamp", "Swamp", "{B}")
	swamp2 := basicLand(cardID(2), "Swamp", "Swamp", "{B}")
	river := land(cardID(3), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "River of Tears", "Land"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
	})
	labyrinth := land(cardID(4), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Labyrinth of Skophos", "Land"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	})
	shown := []protocol.CardView{swamp1, swamp2, river, labyrinth}
	bf := islandsAndSwamp(4, 1)

	on := heuristic.DefaultConfig()
	in := landSurveil(t, on, serenadeHand(), bf, shown)
	want := "keep " + swamp1.InstanceID
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(on), in)); got != want {
		t.Errorf("chose %q, want %q: one Swamp on top, the rest binned", got, want)
	}

	off := heuristic.DefaultConfig()
	off.LookLandsFillOnce = false
	in = landSurveil(t, off, serenadeHand(), bf, shown)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "keep all on top" {
		t.Errorf("LookLandsFillOnce off chose %q, want all four kept (the window as logged)", got)
	}
}

// Four Islands and no {B} source: the Serenade is two mana and two {B}
// short. Of Swamp, Island, Swamp, Island it keeps the two Swamps, not the
// first two shown.
func TestASurveilKeepsTheLandsThatMakeTheMissingColour(t *testing.T) {
	swamp1 := basicLand(cardID(1), "Swamp", "Swamp", "{B}")
	island1 := basicLand(cardID(2), "Island", "Island", "{U}")
	swamp2 := basicLand(cardID(3), "Swamp", "Swamp", "{B}")
	island2 := basicLand(cardID(4), "Island", "Island", "{U}")
	shown := []protocol.CardView{swamp1, island1, swamp2, island2}
	on := heuristic.DefaultConfig()
	in := landSurveil(t, on, serenadeHand(), islandsAndSwamp(4, 0), shown)
	want := "keep " + swamp1.InstanceID + " " + swamp2.InstanceID
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(on), in)); got != want {
		t.Errorf("chose %q, want %q: both Swamps kept, both Islands binned", got, want)
	}
}

// Shown lands that don't fill the hand together change nothing: with
// three Islands out the Serenade is out of reach, two lands short of the
// colour and more than drawReach of mana, and nothing ranks the lands.
func TestASurveilOfLandsThatDoNotFillTheHandIsUnranked(t *testing.T) {
	shown := []protocol.CardView{
		basicLand(cardID(1), "Island", "Island", "{U}"),
		basicLand(cardID(2), "Island", "Island", "{U}"),
	}
	on := heuristic.DefaultConfig()
	hand := []protocol.CardView{serenadeHand()[0]}
	in := landSurveil(t, on, hand, islandsAndSwamp(1, 0), shown)
	for _, m := range in.Moves {
		if len(m.Label) > 5 && m.Label[:5] == "keep " && m.Label != "keep all on top" {
			t.Errorf("ranked answer %q offered for lands that don't fill the hand", m.Label)
		}
	}
}
