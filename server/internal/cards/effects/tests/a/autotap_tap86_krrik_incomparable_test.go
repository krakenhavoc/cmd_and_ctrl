package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap86_krrik_incomparable_test.go — tap86, #9283. Under K'rrik, Son
// of Yawgmoth, a life claim smaller than the cost's life-payable symbols
// leaves the engine to pick which are struck (PhyrexianLifePlan). #9258
// strikes the narrowest first; two symbols neither of which is narrower,
// {B/R} and {W/B}, went in printed order whatever the lands could pay.
// The cast, the move list and the auto-tap preview now pick a strike the
// untapped sources fund, and of those one that keeps the held cards.

const (
	tap86EvilBorosCharmOracle = "b5c2b47a-3686-4d51-b9fc-c4a3be55f449"
	tap86TropicalOracle       = "74b7fe23-5d3a-4092-8d78-7c0eba8f6f73"
	tap86KarplusanOracle      = "bd912666-f37f-4767-af6f-9e6d0fcccacf"
	tap86TaigaOracle          = "22e3cf1d-3559-4ce1-954c-8dc815342979"
)

// tap86KrrikBoard is tap84Board with the named lands, duals and painlands
// included.
func tap86KrrikBoard(t *testing.T, lands ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := tap84Board(t, true)
	oracles := map[string][2]string{
		"Tropical Island":  {"Land — Forest Island", tap86TropicalOracle},
		"Karplusan Forest": {"Land", tap86KarplusanOracle},
		"Taiga":            {"Land — Mountain Forest", tap86TaigaOracle},
		"Scrubland":        {"Land — Plains Swamp", tap84ScrublandOracle},
	}
	var ids []uuid.UUID
	for _, n := range lands {
		if o, ok := oracles[n]; ok {
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, n, o[0], o[1], false))
			continue
		}
		ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, n, "Basic Land — "+n, "", false))
	}
	return g, me, ids
}

// tap86Charm casts Evil Boros Charm {B/R}{W/B} for its Spirit mode, claiming
// one symbol by life.
func tap86Charm(g *game.Game, me *game.Player) (uuid.UUID, error) {
	charm := effectstest.HandCardOf(g, me, "Evil Boros Charm", "Instant", "{B/R}{W/B}", tap86EvilBorosCharmOracle)
	return charm, g.CastSpell(me.ID, charm, game.CastSpellParams{Strict: true, AutoTap: true, PhyrexianLife: 1, Modes: []int{2}})
}

// Island, Tropical Island and Karplusan Forest: nothing pays {W/B}, so it is
// the one struck, and Karplusan's {R} pays the {B/R}.
func TestKrrikIncomparableStrikeLeavesWhatTheLandsPay(t *testing.T) {
	g, me, lands := tap86KrrikBoard(t, "Island", "Tropical Island", "Karplusan Forest")
	if _, err := tap86Charm(g, me); err != nil {
		t.Fatalf("Evil Boros Charm claiming one symbol: %v", err)
	}
	assertTapped(t, g, lands[2], true, "Karplusan Forest")
	if me.Life != 20-game.PhyrexianLifePerSymbol-1 {
		t.Errorf("life = %d, want %d (2 for the symbol, 1 for Karplusan's {R})", me.Life, 20-game.PhyrexianLifePerSymbol-1)
	}
}

// The move list offers that cast at one symbol of life.
func TestKrrikIncomparableStrikeIsOfferedAtOneSymbol(t *testing.T) {
	g, me, _ := tap86KrrikBoard(t, "Island", "Tropical Island", "Karplusan Forest")
	charm := effectstest.HandCardOf(g, me, "Evil Boros Charm", "Instant", "{B/R}{W/B}", tap86EvilBorosCharmOracle)
	if got := tap84LeastLife(g, me, charm); got != game.PhyrexianLifePerSymbol {
		t.Errorf("least Phyrexian life offered = %d, want %d", got, game.PhyrexianLifePerSymbol)
	}
}

// Taiga, Scrubland and a Mountain beside a held {B}: either strike is paid,
// but striking the {W/B} lets the Mountain pay the {B/R} and keeps Scrubland
// for the held card.
func TestKrrikIncomparableStrikeKeepsScrublandForAHeldB(t *testing.T) {
	g, me, lands := tap86KrrikBoard(t, "Taiga", "Scrubland", "Mountain")
	g.WithWriteLock(func() { effectstest.HandSpell(me, "Held Black Sorcery", "Sorcery", "{B}") })
	if _, err := tap86Charm(g, me); err != nil {
		t.Fatalf("Evil Boros Charm claiming one symbol: %v", err)
	}
	assertTapped(t, g, lands[1], false, "Scrubland")
}

// Guard: with a Plains and a Mountain either strike pays, and nothing held:
// the printed order stands ({B/R} struck, the Plains pays the {W/B}).
func TestKrrikIncomparableStrikeKeepsPrintedOrderWhenBothPay(t *testing.T) {
	g, me, lands := tap86KrrikBoard(t, "Plains", "Mountain")
	if _, err := tap86Charm(g, me); err != nil {
		t.Fatalf("Evil Boros Charm claiming one symbol: %v", err)
	}
	assertTapped(t, g, lands[0], true, "the Plains")
	assertTapped(t, g, lands[1], false, "the Mountain")
}
