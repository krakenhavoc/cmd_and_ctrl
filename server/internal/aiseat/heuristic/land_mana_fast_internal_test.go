package heuristic

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_mana_fast_internal_test.go — #10286: manaAfterLands is the mana
// the land rules read off a copied board before, unit for unit. The two
// copies below are the old code, kept here as the reference.

// refWithUntappedLand is st with land on the battlefield, the bot's and
// untapped: the mana it would have after the drop.
func (st *state) refWithUntappedLand(land *protocol.CardView) *state {
	view := *st.view
	view.Battlefield.Cards = append(append([]protocol.CardView(nil), st.view.Battlefield.Cards...), *land)
	added := &view.Battlefield.Cards[len(view.Battlefield.Cards)-1]
	added.Controller, added.Tapped = st.me, false
	added.SummoningSick = isCreature(added) && !hasKeyword(added, "haste")
	future := *st
	future.view = &view
	return &future
}

// refNextTurnWith is the bot's state at its next main phase for the spend
// search: every permanent it controls untapped and no longer summoning
// sick, plus lands, untapped.
func (st *state) refNextTurnWith(lands ...*protocol.CardView) *state {
	view := *st.view
	view.Battlefield.Cards = append([]protocol.CardView(nil), st.view.Battlefield.Cards...)
	for i := range view.Battlefield.Cards {
		c := &view.Battlefield.Cards[i]
		if c.Controller == st.me {
			c.Tapped, c.SummoningSick = false, false
		}
	}
	future := *st
	future.view = &view
	for _, l := range lands {
		if l != nil {
			future = *future.refWithUntappedLand(l)
		}
	}
	return &future
}

// randomManaCard is a permanent or hand card of a random kind: a land, a
// mana creature or a rock, the bot's or the opponent's, tapped, sick,
// hasty, with plain, filter, painland or trigger-mana rows.
func randomManaCard(r *rand.Rand, id string) protocol.CardView {
	types := []string{"Basic Land — Forest", "Land", "Creature — Elf Druid", "Artifact", "Land Creature — Forest Dryad", "Creature — Human"}
	produced := []string{"{G}", "{U}", "{C}", "{W}{W}", "{C}{C}", "{B}", "{R}"}
	c := protocol.CardView{
		InstanceID: id, Name: id, TypeLine: types[r.IntN(len(types))],
		Controller: []string{"me", "me", "them"}[r.IntN(3)], Owner: "me",
		Tapped: r.IntN(3) == 0, SummoningSick: r.IntN(3) == 0, ActivatesAsThoughHaste: r.IntN(6) == 0,
	}
	if r.IntN(4) == 0 {
		c.Abilities = []string{"Haste"}
	}
	for range r.IntN(3) {
		ab := protocol.ManaAbilityView{TapCost: r.IntN(8) != 0, Produced: produced[r.IntN(len(produced))]}
		switch r.IntN(6) {
		case 0:
			ab.ManaCost = "{1}"
		case 1:
			ab.LifeCost = 1
		case 2:
			ab.TriggerAdds = "{G}"
		}
		c.ManaAbilities = append(c.ManaAbilities, ab)
	}
	return c
}

// TestManaAfterLandsIsTheCopiedBoards: on random boards and models, the
// mana after no land, one or two, now and next turn, is what the copied
// board's manaAvailable made.
func TestManaAfterLandsIsTheCopiedBoards(t *testing.T) {
	seed := uint64(time.Now().UnixNano())
	t.Logf("seed %d", seed)
	r := rand.New(rand.NewPCG(seed, 10286))
	for trial := range 3000 {
		view := &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me"}, {ID: "them"}}}
		if r.IntN(3) == 0 {
			view.Seats[0].ManaPool = []protocol.ManaPoolRun{{Color: "G", Count: 1 + r.IntN(2)}}
		}
		for i := range r.IntN(30) {
			view.Battlefield.Cards = append(view.Battlefield.Cards, randomManaCard(r, "p"+string(rune('a'+i))))
		}
		st := &state{me: "me", view: view, seat: &view.Seats[0]}
		mm := manaModel{filterLands: r.IntN(2) == 0, triggerMana: r.IntN(2) == 0, noCreatures: r.IntN(4) == 0, tagSources: r.IntN(3) == 0}
		if len(view.Battlefield.Cards) > 0 && r.IntN(3) == 0 {
			mm.skip = map[string]bool{view.Battlefield.Cards[r.IntN(len(view.Battlefield.Cards))].InstanceID: true}
		}
		a, b := randomManaCard(r, "landA"), randomManaCard(r, "landB")
		if r.IntN(4) == 0 {
			mm.skip = map[string]bool{"landA": true}
		}
		for _, ls := range [][]*protocol.CardView{nil, {&a}, {&a, &b}, {&a, nil}} {
			now := st
			for _, l := range ls {
				if l != nil {
					now = now.refWithUntappedLand(l)
				}
			}
			if want, got := now.manaAvailable(mm), st.manaAfterLands(mm, false, ls...); !slices.Equal(want, got) {
				t.Fatalf("trial %d, %d lands now: %v, want %v", trial, len(ls), got, want)
			}
			if want, got := st.refNextTurnWith(ls...).manaAvailable(mm), st.manaAfterLands(mm, true, ls...); !slices.Equal(want, got) {
				t.Fatalf("trial %d, %d lands next turn: %v, want %v", trial, len(ls), got, want)
			}
		}
	}
}
