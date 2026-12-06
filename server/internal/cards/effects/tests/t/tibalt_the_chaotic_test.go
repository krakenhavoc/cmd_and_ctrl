package testst

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tibalt the Chaotic (S82 #6479, batch f255): each loyalty ability casts a
// copy of one of three named cards chosen at random, during its resolution,
// paying the copy's mana cost, and the player must cast it if able.

const f255Tibalt = "f8e4f19a-c224-4e42-b80b-69fa12d46c12"

func f255Cards() []game.Card {
	mk := func(name, oracle, cost, tl string) game.Card {
		return game.Card{Name: name, OracleID: oracle, ManaCost: cost, TypeLine: tl, Colors: []string{"R"}}
	}
	return []game.Card{
		mk("Ignorant Bliss", "9cf12838-64fe-49c9-9181-e0f6118c0bf6", "{1}{R}", "Instant"),
		mk("Crack the Earth", "eb107601-f4ff-4504-9e3f-3de63b0d9e6b", "{R}", "Sorcery — Arcane"),
		mk("Blazing Volley", "3656338d-ca08-465b-b09a-d8d8d1196eec", "{R}", "Sorcery"),
		mk("Seething Song", "64bf8929-f5f2-4d50-8667-13b1d007bcfc", "{2}{R}", "Instant"),
		mk("Dance with Devils", "caeb508a-c1fd-45b5-a14e-e0ac7321c9a9", "{3}{R}", "Instant"),
		mk("Flamebreak", "9e608ace-2844-419b-9204-9054127557b2", "{R}{R}{R}", "Sorcery"),
		mk("Hellion Eruption", "e1894a57-0faa-4e0d-8ab9-e4785f0457a4", "{5}{R}", "Sorcery"),
		mk("Insurrection", "7f7c204f-be1a-47e4-91c6-ba6f906d9012", "{5}{R}{R}{R}", "Sorcery"),
		mk("Warp World", "50a228a2-c8b6-4416-b0ab-417926a9b9b6", "{5}{R}{R}{R}", "Sorcery"),
	}
}

func f255Table(t *testing.T, loyalty int) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	prev := game.OutsideCollection
	game.OutsideCollection = effectstest.TestCollection{Cards: f255Cards()}
	t.Cleanup(func() { game.OutsideCollection = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	walker := effectstest.S82Walker(g, me.ID, "Tibalt the Chaotic", f255Tibalt, loyalty)
	effectstest.AdvanceToMain(t, g)
	return g, me, walker
}

func f255Copies(me *game.Player) []game.Card {
	var out []game.Card
	for _, c := range me.SideboardCards() {
		if c.CardCopy {
			out = append(out, c)
		}
	}
	return out
}

func TestF255TibaltIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(f255Tibalt)
	if !ok || spec.Name != "Tibalt the Chaotic" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("%+v %v", spec, ok)
	}
	for _, c := range f255Cards() {
		if _, ok := effects.Lookup(c.OracleID); !ok {
			t.Errorf("%s is not a catalog card, so Tibalt could not play its copy", c.Name)
		}
	}
}

// Each ability offers a copy of one of its own three names, over several
// seeds every name turns up, the offer is a required paid cast, and the cast
// copy resolves.
func TestF255TibaltAbilitiesOfferACopyOfTheirOwnCards(t *testing.T) {
	lists := [][]string{
		{"Ignorant Bliss", "Crack the Earth", "Blazing Volley"},
		{"Seething Song", "Dance with Devils", "Flamebreak"},
		{"Hellion Eruption", "Insurrection", "Warp World"},
	}
	loyalty := []int{4, 4, 6}
	for idx, names := range lists {
		seen := map[string]bool{}
		for range 40 {
			g, me, walker := f255Table(t, loyalty[idx])
			effectstest.S82Activate(t, g, me.ID, walker, idx, game.ActivateAbilityParams{})
			effectstest.PassPriorityAroundTable(t, g)
			copies := f255Copies(me)
			if len(copies) != 1 {
				t.Fatalf("ability %d: %d copies offered, want 1", idx, len(copies))
			}
			if !slices.Contains(names, copies[0].Name) {
				t.Fatalf("ability %d offered %q, not one of %v", idx, copies[0].Name, names)
			}
			seen[copies[0].Name] = true
			offer := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPaidCast, copies[0].InstanceID)
			if !offer.MustCast {
				t.Fatal("the offer is a may, not a must")
			}
		}
		if len(seen) != 3 {
			t.Errorf("ability %d: 40 activations offered only %v", idx, seen)
		}
	}
}

// +1 → loyalty 5; the copy is cast through the prompt for its own mana cost,
// and refused when the pool cannot pay it.
func TestF255TibaltPlusOneCastsThePaidCopy(t *testing.T) {
	g, me, walker := f255Table(t, 4)
	effectstest.S82Activate(t, g, me.ID, walker, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, walker); got != 5 {
		t.Errorf("loyalty %d, want 5", got)
	}
	copies := f255Copies(me)
	if len(copies) != 1 {
		t.Fatalf("%d copies, want 1", len(copies))
	}
	id := copies[0].InstanceID
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("the copy was cast with no mana: its cost was not paid")
	}
	effectstest.FillPoolColored(me, "R", 2)
	if err := g.ResolvePendingChoice(effectstest.ResolutionCastOfferFor(g, me.ID).ID, me.ID, nil); !errors.Is(err, game.ErrResolutionCastRequired) {
		t.Fatalf("declining a castable copy: %v, want ErrResolutionCastRequired", err)
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the copy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(f255Copies(me)) != 0 {
		t.Error("the copy is still outside the game after it was cast")
	}
}

// −3 and −6 spend their loyalty; −6 needs six.
func TestF255TibaltMinusAbilitiesCostLoyalty(t *testing.T) {
	g, me, walker := f255Table(t, 4)
	effectstest.S82Activate(t, g, me.ID, walker, 1, game.ActivateAbilityParams{})
	if got := effectstest.LoyaltyOf(g, walker); got != 1 {
		t.Errorf("loyalty %d after −3, want 1", got)
	}
	g2, me2, walker2 := f255Table(t, 5)
	if err := g2.ActivateCatalogAbility(me2.ID, walker2, 2, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("−6 was activated with 5 loyalty")
	}
}

// "If able": with no mana for any of the −6 copies the cast is impossible, so
// the decline is the only answer, and the copy is gone with the turn.
func TestF255TibaltCopyThatCannotBePaidIsDeclinedAndCeasesToExist(t *testing.T) {
	g, me, walker := f255Table(t, 6)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.S82Activate(t, g, me.ID, walker, 2, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil {
		t.Fatal("no offer for the copy")
	}
	if err := g.ResolvePendingChoice(offer.ID, me.ID, nil); err != nil {
		t.Fatalf("declining an unpayable copy: %v", err)
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if n := len(f255Copies(me)); n != 0 {
		t.Errorf("%d copies left outside the game after the turn", n)
	}
}
