package testsex

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// first_officer_rank_test.go — First Officer (Rank) (S82 seam S10-04, #6479),
// played from its real catalog entry against the real Navigator (Rank).

const (
	firstOfficerOracle = "6291b9e4-333a-42f5-8d0f-af77f67b8a42"
	firstOfficerNav    = "0bb7c0fe-985f-4734-ae39-aa33e1a036e0"
)

type firstOfficerRanks struct{}

func (firstOfficerRanks) RankCards() []game.Card {
	return []game.Card{
		{Name: "First Officer (Rank)", TypeLine: "Rank", OracleID: firstOfficerOracle},
		{Name: "Navigator (Rank)", TypeLine: "Rank", OracleID: firstOfficerNav},
	}
}

// Executive Authority: the First Officer's owner draws an opening hand of
// eight and has a maximum hand size of eight; the other seat seven and seven.
func TestFirstOfficerExecutiveAuthority(t *testing.T) {
	prev := game.RankCards
	game.RankCards = firstOfficerRanks{}
	t.Cleanup(func() { game.RankCards = prev })
	g := game.NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Ranks: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := range 2 {
		deck := make([]game.Card, 30)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(4, 9))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		r, ok := g.RankOf(p.ID)
		if !ok {
			t.Fatalf("seat %d has no rank", p.Seat)
		}
		want := game.OpeningHandSize
		if r.OracleID == firstOfficerOracle {
			want = 8
		}
		if p.Hand.Size() != want {
			t.Errorf("%s's owner was dealt %d, want %d", r.Name, p.Hand.Size(), want)
		}
		var max int
		g.WithWriteLock(func() { max = g.EffectiveMaxHandSizeLocked(p) })
		if (want == 8 && max != 8) || (want != 8 && max != game.DefaultMaxHandSize) {
			t.Errorf("%s's owner has maximum hand size %d", r.Name, max)
		}
	}
}

// rankRowsFor is the activated rows of `owner`'s rank in `viewer`'s view.
func rankRowsFor(g *game.Game, viewer, owner uuid.UUID) []protocol.ActivatedAbilityView {
	v := protocol.ViewOfGameFor(g, viewer.String())
	for _, s := range v.Seats {
		if s.ID == owner.String() && s.Rank != nil {
			return s.Rank.ZoneAbilities
		}
	}
	return nil
}

// Second in Command (owner answer Q23's reading): once this turn, as though
// its activator controlled it, another player's rank ability, even one its
// owner has already activated; the activator pays and is its "you"; the
// permission is spent by the activation, and no other seat gets one.
func TestFirstOfficerSecondInCommand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	fo := effectstest.GiveRank(t, g, me, firstOfficerOracle)
	nav := effectstest.GiveRank(t, g, opp, firstOfficerNav)

	// The Navigator's owner activates Hyper Thrusters on their own turn.
	effectstest.AdvanceToMainOf(t, g, 1)
	theirBear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(opp, "U")
	effectstest.B16Activate(t, g, opp.ID, nav, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirBear}}})
	effectstest.PassPriorityAroundTable(t, g)

	effectstest.AdvanceToMainOf(t, g, 0)
	myBear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: myBear}}}
	effectstest.B06AddMana(me, "U")
	if err := g.ActivateCatalogAbility(me.ID, nav, 0, params); err == nil {
		t.Fatal("another player's rank ability was activated with no permission")
	}
	if effectstest.ActOffersActivationFrom(g, me.ID, nav) || len(rankRowsFor(g, me.ID, opp.ID)) != 0 {
		t.Fatal("another player's rank ability is offered with no permission")
	}

	effectstest.B06AddMana(me, "C", "C")
	effectstest.B16Activate(t, g, me.ID, fo, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.ActOffersActivationFrom(g, me.ID, nav) {
		t.Error("the enumerator does not offer the Navigator's ability to the permitted seat")
	}
	if effectstest.ActOffersActivationFrom(g, other.ID, nav) {
		t.Error("the enumerator offers the Navigator's ability to a seat with no permission")
	}
	rows := rankRowsFor(g, me.ID, opp.ID)
	if len(rows) != 1 || rows[0].OnceUsed {
		t.Errorf("the permitted seat's view of the Navigator's rows: %+v", rows)
	}
	if len(rankRowsFor(g, other.ID, opp.ID)) != 0 {
		t.Error("a seat with no permission sees the Navigator's rows")
	}

	effectstest.B16Activate(t, g, me.ID, nav, 0, params)
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, myBear)
	if c.Counters[game.CounterFlying] != 1 {
		t.Errorf("my Bear has %d flying counters, want 1", c.Counters[game.CounterFlying])
	}
	effectstest.B06AddMana(me, "U")
	if err := g.ActivateCatalogAbility(me.ID, nav, 0, params); err == nil {
		t.Error("the permission was used twice")
	}
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, fo, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("Second in Command was activated twice")
	}
}

// The permission ends with the turn.
func TestFirstOfficerPermissionEndsWithTheTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fo := effectstest.GiveRank(t, g, me, firstOfficerOracle)
	nav := effectstest.GiveRank(t, g, opp, firstOfficerNav)
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "C", "C")
	effectstest.B16Activate(t, g, me.ID, fo, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "U")
	if !effectstest.ActOffersActivationFrom(g, me.ID, nav) {
		t.Fatal("the permission did not open the Navigator's ability")
	}
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.B06AddMana(me, "U")
	if effectstest.ActOffersActivationFrom(g, me.ID, nav) {
		t.Error("the permission outlived its turn")
	}
}
