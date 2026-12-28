package testsex

import (
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// five_seat_clauses_9687_test.go — #9687: "for each opponent" and "for each
// player" reach every seat of a table larger than four.

// table9687 is a started table of `seats` in the active player's main phase,
// with one Bear for each seat, by seat owner. Five seats play Star.
func table9687(t *testing.T, seats int) (*game.Game, map[uuid.UUID]uuid.UUID) {
	t.Helper()
	g := game.NewGame()
	if star := seats == game.StarSeats; star {
		if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Star: &star}); err != nil {
			t.Fatalf("UpdateSettings: %v", err)
		}
	}
	for i := range seats {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for i := range g.Seats { // hands are kept in turn order
		if err := g.KeepHand(g.Seats[(g.Turn.ActiveSeat+i)%seats].ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	effectstest.AdvanceToMain(t, g)
	bears := map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		bears[p.ID] = effectstest.PushVanillaCreature(g, p.ID, "Bear", 2, 2)
	}
	return g, bears
}

// Every helper has a clause for each of a Star seat's four opponents.
func TestPerSeatClausesReachAFourthOpponent(t *testing.T) {
	g, bears := table9687(t, game.StarSeats)
	me := g.Seats[g.Turn.ActiveSeat]
	graves, lands := map[uuid.UUID]uuid.UUID{}, map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		graves[p.ID], lands[p.ID] = uuid.New(), uuid.New()
		g.WithWriteLock(func() {
			p.Graveyard.PushTop(game.Card{InstanceID: graves[p.ID], Name: "Dead Bear", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID})
			g.Battlefield.PushTop(game.Card{InstanceID: lands[p.ID], Name: "Forest", TypeLine: "Basic Land — Forest", Owner: p.ID, Controller: p.ID})
		})
	}
	guff, _ := effects.Lookup("7ff7af5f-e4e3-40af-8882-756564bfa479")
	for name, c := range map[string]struct {
		spec *game.TargetSpec
		want map[uuid.UUID]uuid.UUID
		mine bool
	}{
		"up to one":             {effects.PerOpponentClauses(game.MaxOpponents, "creature", effects.Creature()), bears, false},
		"required":              {effects.PerOpponentRequiredClauses("creature", effects.Creature()), bears, false},
		"graveyard":             {effects.PerOpponentGraveyardClauses("creature card", effects.Creature()), graves, false},
		"The Dead Shall Serve":  {effects.F221OpponentGraveyardCreatureClauses(), graves, false},
		"Unexplained Absence":   {effects.Cmdr2S38SeatClauses(), bears, true},
		"Vault 13":              {effects.Gap110PerPlayerClauses("creature", effects.Creature()), bears, true},
		"Turf War":              {effects.S82SNC22SeatLands(), lands, true},
		"Afterlife":             {effects.CmdrB13PerPlayerGraveyardClauses("creature", effects.Creature()), graves, true},
		"Guff Rewrites History": {guff.Targets, bears, true},
	} {
		got := map[uuid.UUID]int{}
		for i := 0; i < c.spec.ClauseCount(); i++ {
			cards := g.SpecCandidatesForEffect(me.ID, c.spec.Clause(i)).Cards
			if len(cards) > 1 {
				t.Errorf("%s: clause %d reaches %d cards, want one player's", name, i, len(cards))
			}
			for _, id := range cards {
				got[id]++
			}
		}
		for _, p := range g.Seats {
			want := 1
			if p.ID == me.ID && !c.mine {
				want = 0
			}
			if got[c.want[p.ID]] != want {
				t.Errorf("%s: %d clauses reach seat %d's card, want %d", name, got[c.want[p.ID]], p.Seat, want)
			}
		}
	}
}

// No card keeps a list of its own that stops at the third opponent.
func TestNoCatalogStatementStopsAtTheThirdOpponent(t *testing.T) {
	seen := 0
	check := func(name string, spec *game.TargetSpec) {
		if spec == nil {
			return
		}
		third, fourth := false, false
		for i := 0; i < spec.ClauseCount(); i++ {
			l := spec.Clause(i).Label
			third = third || strings.Contains(l, " third o") || strings.Contains(l, " third player") || strings.Contains(l, "(player 4 ") || strings.Contains(l, "opponent 3 from")
			fourth = fourth || strings.Contains(l, " fourth o") || strings.Contains(l, " fourth player") || strings.Contains(l, "(player 5 ") || strings.Contains(l, "opponent 4 from")
		}
		if third {
			seen++
			if !fourth {
				t.Errorf("%s has a clause for a third opponent and none for a fourth", name)
			}
		}
	}
	for _, s := range effects.All() {
		check(s.Name, s.Targets)
		for _, a := range s.Triggered {
			check(s.Name, a.Targets)
		}
		for _, a := range s.Activated {
			check(s.Name, a.Targets)
		}
		if s.Modes != nil {
			for _, o := range s.Modes.Options {
				check(s.Name, o.Targets)
			}
		}
	}
	if seen < 35 {
		t.Errorf("found %d such statements; the search has gone blind", seen)
	}
}

// Riptide Gearhulk and Haytham Kenway at a Star table take one permanent
// from each of the four opponents.
func TestEntersTriggersTakeOneFromEachOfFourOpponents(t *testing.T) {
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"Riptide Gearhulk", "Artifact Creature — Construct", oracleByName9687(t, "Riptide Gearhulk")},
		{"Haytham Kenway", "Legendary Creature — Human Knight", oracleByName9687(t, "Haytham Kenway")},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, bears := table9687(t, game.StarSeats)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.RfdCast(t, g, c.name, c.typeLine, c.oracle, 3, 3)
			for k := 1; k < len(g.Seats); k++ {
				effectstest.PickCard(t, g, me.ID, bears[g.Seats[(me.Seat+k)%len(g.Seats)].ID])
			}
			if effectstest.LatestPickTarget(g, me.ID) != nil {
				t.Error("a clause with no opponent asked for a target")
			}
			effectstest.PassPriorityAroundTable(t, g)
			for p, b := range bears {
				if g.Battlefield.Contains(b) != (p == me.ID) {
					t.Errorf("the creature of %s: on the battlefield %v", g.PlayerByIDForEffect(p).Name, p != me.ID)
				}
			}
		})
	}
}

// The Ur-Sphinx mills all five players, then offers a cast from each pile.
func TestUrSphinxReachesAFifthPlayer(t *testing.T) {
	g, _ := table9687(t, game.StarSeats)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(me.Seat+2)%len(g.Seats)]
	for _, p := range g.Seats {
		p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Runeclaw Bear", ManaCost: "{1}{G}", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID})
	}
	ur := effectstest.PushCatalogPermanent(g, me.ID, "The Ur-Sphinx", "Legendary Creature — Sphinx Avatar", effectstest.UrSphinxOracle, false)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(ur, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Graveyard.Size() != 1 {
			t.Errorf("%s milled %d cards, want 1", p.Name, p.Graveyard.Size())
		}
	}
	offers := 0
	for ; offers < 9; offers++ {
		if offers == len(g.Seats)-1 { // the fifth player's pile, across a deploy
			g = effectstest.RestoreThroughJSON(t, g)
		}
		offer := effectstest.ResolutionCastOfferFor(g, me.ID)
		if offer == nil {
			break
		}
		if err := effectstest.CastThroughResolutionCast(t, g, me.ID, offer.DiscardOptions[0], game.CastSpellParams{}); err != nil {
			t.Fatalf("cast a milled card: %v", err)
		}
	}
	if offers != len(g.Seats) {
		t.Errorf("%d offers, want one for each of the %d players", offers, len(g.Seats))
	}
}

// Over the Top puts the fifth player's cards onto the battlefield too.
func TestOverTheTopReachesAFifthPlayer(t *testing.T) {
	g, _ := table9687(t, game.StarSeats)
	tops := map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats { // each controls one nonland Bear, so reveals one card
		id := uuid.New()
		tops[p.ID] = id
		p.Library.PushTop(game.Card{InstanceID: id, Name: "Relic", TypeLine: "Artifact", Owner: p.ID, Controller: p.ID})
	}
	effectstest.CastCatalogSpell(t, g, "Over the Top", "Sorcery", oracleByName9687(t, "Over the Top"), nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if !g.Battlefield.Contains(tops[p.ID]) {
			t.Errorf("%s's revealed permanent isn't on the battlefield", p.Name)
		}
	}
}

// A required "for each …, target" trigger asks only for the players there
// are: with an empty seat's clause taken as required, CR 603.3d dropped the
// whole ability at every table smaller than the list.
func TestRequiredPerPlayerTriggersWorkAtEveryTableSize(t *testing.T) {
	for _, seats := range []int{2, 3, 4, game.StarSeats} {
		t.Run(strconv.Itoa(seats), func(t *testing.T) {
			pickFrom := func(g *game.Game, me *game.Player, from int, cards map[uuid.UUID]uuid.UUID) {
				for k := from; k < seats; k++ {
					effectstest.PickCard(t, g, me.ID, cards[g.Seats[(me.Seat+k)%seats].ID])
				}
				if effectstest.LatestPickTarget(g, me.ID) != nil {
					t.Error("an empty seat's clause asked for a target")
				}
				effectstest.PassPriorityAroundTable(t, g)
			}

			g, bears := table9687(t, seats)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.RfdCast(t, g, "Frenzied Gorespawn", "Creature — Horror", oracleByName9687(t, "Frenzied Gorespawn"), 3, 3)
			pickFrom(g, me, 1, bears)
			for p, b := range bears {
				if c, _ := g.LookupCardForEffect(b); c.IsGoadedBy(me.ID) != (p != me.ID) {
					t.Errorf("Frenzied Gorespawn: a Bear goaded = %v, want %v", p == me.ID, p != me.ID)
				}
			}

			g, _ = table9687(t, seats)
			me = g.Seats[g.Turn.ActiveSeat]
			lands := map[uuid.UUID]uuid.UUID{}
			for _, p := range g.Seats {
				lands[p.ID] = effectstest.B12Permanent(g, p.ID, "Forest", "Basic Land — Forest")
			}
			effectstest.CastCatalogSpell(t, g, "Turf War", "Enchantment", oracleByName9687(t, "Turf War"), nil)
			effectstest.PassPriorityAroundTable(t, g)
			pickFrom(g, me, 0, lands)
			for _, l := range lands {
				if c, _ := g.LookupCardForEffect(l); c.Counters["contested"] != 1 {
					t.Errorf("Turf War: a chosen land has %d contested counters, want 1", c.Counters["contested"])
				}
			}

			g, bears = table9687(t, seats)
			me = g.Seats[g.Turn.ActiveSeat]
			vae := effectstest.PushCatalogPermanent(g, me.ID, "Vaevictis Asmadi, the Dire", "Legendary Creature — Elder Dragon", oracleByName9687(t, "Vaevictis Asmadi, the Dire"), false)
			effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
			if err := g.DeclareAttacker(vae, g.Seats[(me.Seat+1)%seats].ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			effectstest.LockInAttacks(t, g)
			pickFrom(g, me, 0, bears)
			for _, b := range bears {
				if g.Battlefield.Contains(b) {
					t.Error("Vaevictis Asmadi: a chosen Bear was not sacrificed")
				}
			}
		})
	}
}

// Sylvan Primordial's ruling: an opponent with nothing legal is skipped, and
// each of the others must still be targeted (#9738).
func TestSylvanPrimordialSkipsAnOpponentWithNothingToTarget(t *testing.T) {
	for _, empty := range []int{1, 2, 3} {
		g, _ := table9687(t, 4)
		me := g.Seats[g.Turn.ActiveSeat]
		var rocks []uuid.UUID
		for k := 1; k < 4; k++ {
			if k != empty {
				rocks = append(rocks, effectstest.PushCatalogPermanent(g, g.Seats[(me.Seat+k)%4].ID, "Rock", "Artifact", "", false))
			}
		}
		effectstest.CastCatalogSpell(t, g, "Sylvan Primordial", "Creature — Avatar", oracleByName9687(t, "Sylvan Primordial"), nil)
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range rocks {
			p := effectstest.LatestPickTarget(g, me.ID)
			if p == nil {
				t.Fatalf("opponent %d has only creatures: no target prompt for the others", empty)
			}
			if p.PickTargetMin != 1 {
				t.Errorf("opponent %d has only creatures: a target the others must give is optional", empty)
			}
			effectstest.PickCard(t, g, me.ID, id)
		}
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range rocks {
			if g.Battlefield.Contains(id) {
				t.Errorf("opponent %d has only creatures: another opponent's Rock survived", empty)
			}
		}
		if effectstest.ChkB1OpenSearch(g) == nil {
			t.Errorf("opponent %d has only creatures: no Forest search", empty)
		}
	}
}

// Vaevictis Asmadi's ruling is the opposite: a player with no permanents
// takes the ability off the stack.
func TestVaevictisDoesNothingWhenAPlayerHasNoPermanents(t *testing.T) {
	g, bears := table9687(t, 4)
	me := g.Seats[g.Turn.ActiveSeat]
	bare := g.Seats[(me.Seat+3)%4]
	g.WithWriteLock(func() { g.Battlefield.Remove(bears[bare.ID]) })
	vae := effectstest.PushCatalogPermanent(g, me.ID, "Vaevictis Asmadi, the Dire", "Legendary Creature — Elder Dragon", oracleByName9687(t, "Vaevictis Asmadi, the Dire"), false)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(vae, g.Seats[(me.Seat+1)%4].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil || len(g.StackMeta) != 0 {
		t.Error("the ability is asking for targets or on the stack, want it removed")
	}
}

func oracleByName9687(t *testing.T, name string) string {
	t.Helper()
	for _, s := range effects.All() {
		if s.Name == name {
			return s.OracleID
		}
	}
	t.Fatalf("%s is not registered", name)
	return ""
}
