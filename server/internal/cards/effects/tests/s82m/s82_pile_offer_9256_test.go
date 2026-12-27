package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// s82_pile_offer_9256_test.go — #9256: the chosen pile's lands and spells
// are played and cast while Brilliant Ultimatum resolves, in any order, or not
// at all. #9151: a card with a land face is played as any of them.

func buSorcery(name string) game.Card {
	return game.Card{Name: name, TypeLine: "Sorcery", ManaCost: "{4}"}
}

func buLand(name string) game.Card {
	return game.Card{Name: name, TypeLine: "Basic Land — Forest"}
}

func buPathway() game.Card {
	return effectstest.MdfcCard(uuid.Nil, "", game.LayoutModalDFC,
		game.Face{Name: "Test Branch", TypeLine: "Land"}, game.Face{Name: "Test Boulder", TypeLine: "Land"})
}

func buSpellLand() game.Card {
	return effectstest.MdfcCard(uuid.Nil, "", game.LayoutModalDFC,
		game.Face{Name: "Test Restoration", TypeLine: "Sorcery", ManaCost: "{4}{U}{U}{U}"}, game.Face{Name: "Test Shore", TypeLine: "Land"})
}

type buTable struct {
	g   *game.Game
	me  *game.Player
	ids []uuid.UUID
}

// newBU resolves Brilliant Ultimatum over `pile` (up to five cards, the rest
// fillers in the other pile) up to the offer, with `played` lands already
// played this turn.
func newBU(t *testing.T, played int, pile ...game.Card) *buTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	cards := slices.Clone(pile)
	for len(cards) < 5 {
		cards = append(cards, buSorcery("Other Pile"))
	}
	ids := b518Seed(me, cards...)
	effectstest.CastCatalogSpell(t, g, "Brilliant Ultimatum", "Sorcery", b518Ultimate, nil)
	g.WithWriteLock(func() { g.LandsPlayedThisTurn = map[uuid.UUID]int{me.ID: played} })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	split := effectstest.LatestRevealPickFor(g, opp.ID)
	if split == nil {
		t.Fatalf("no split: %+v", g.PendingChoices)
	}
	if err := g.ResolveRevealPick(split.ID, opp.ID, ids[:len(pile)]); err != nil {
		t.Fatalf("split: %v", err)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	return &buTable{g: g, me: me, ids: ids}
}

func (b *buTable) offer(t *testing.T, want ...uuid.UUID) *game.PendingChoice {
	t.Helper()
	c := effectstest.MustResolutionCastOffer(t, b.g, b.me.ID, "play_or_free", want...)
	if len(c.DiscardOptions) != len(want) {
		t.Fatalf("offered %d cards, want %d", len(c.DiscardOptions), len(want))
	}
	if c.Reason != "Brilliant Ultimatum" || c.DeclineLabel != "Leave it in exile" {
		t.Errorf("offer = %+v", c)
	}
	return c
}

func (b *buTable) take(t *testing.T, id uuid.UUID, face int) {
	t.Helper()
	if err := effectstest.CastThroughResolutionCast(t, b.g, b.me.ID, id, game.CastSpellParams{Face: face}); err != nil {
		t.Fatalf("take: %v", err)
	}
}

func (b *buTable) restore(t *testing.T) {
	t.Helper()
	b.g = effectstest.RestoreRoundTrip(t, b.g, true)
	b.me = b.g.PlayerByIDForEffect(b.me.ID)
}

// over checks the offer is closed and none of ids can be played later.
func (b *buTable) over(t *testing.T, ids ...uuid.UUID) {
	t.Helper()
	noLaterPlay(t, b.g, b.me, game.ZoneExile, ids...)
}

// noLaterPlay checks no prompt or permission is left, and that the cards sit
// in zone with no cast or play of them open.
func noLaterPlay(t *testing.T, g *game.Game, me *game.Player, zone game.ZoneKind, ids ...uuid.UUID) {
	t.Helper()
	if g.ResolutionPaused() || len(g.PendingChoices) != 0 {
		t.Fatalf("still open: %+v", g.PendingChoices)
	}
	if len(me.CastPermissions) != 0 {
		t.Errorf("a permission lingers: %+v", me.CastPermissions)
	}
	for _, id := range ids {
		if z := effectstest.ZoneOfCard(g, id); z != zone {
			t.Errorf("the card is in %v, want %v", z, zone)
		}
		for _, m := range legal.EnumerateFor(g, me.ID) {
			if m.Source == id {
				t.Errorf("a move over a declined card: %q", m.Label)
			}
		}
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: string(zone), Strict: true}); err == nil {
			t.Error("a declined card was still played")
		}
	}
}

func (b *buTable) landPlays(id uuid.UUID) int {
	n := 0
	for _, m := range legal.EnumerateFor(b.g, b.me.ID) {
		if m.Source == id && m.Kind == legal.KindLand {
			n++
		}
	}
	return n
}

func TestBrilliantUltimatumPlaysAndCastsInAnyOrder(t *testing.T) {
	for name, order := range map[string][]int{
		"land first":   {2, 0, 1},
		"land last":    {1, 0, 2},
		"land between": {0, 2, 1},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBU(t, 0, buSorcery("One"), buSorcery("Two"), buLand("Forest"))
			left := slices.Clone(b.ids[:3])
			var cast []uuid.UUID
			for _, i := range order {
				b.offer(t, left...)
				b.restore(t)
				b.take(t, b.ids[i], 0)
				left = slices.DeleteFunc(left, func(id uuid.UUID) bool { return id == b.ids[i] })
				if i < 2 {
					cast = append(cast, b.ids[i])
				}
			}
			b.over(t)
			if _, ok := effectstest.CardOnBattlefield(b.g, b.ids[2]); !ok {
				t.Error("the land was not played")
			}
			// The last spell cast is on top.
			var stack []uuid.UUID
			for _, c := range b.g.Stack.Cards {
				stack = append(stack, c.InstanceID)
			}
			if !slices.Equal(stack, cast) {
				t.Errorf("stack %v, want %v", stack, cast)
			}
			for _, id := range cast {
				effectstest.CastInsideTheResolution(t, b.g, id)
			}
			if got := b.g.LandsPlayedThisTurnFor(b.me.ID); got != 1 {
				t.Errorf("%d lands played, want 1", got)
			}
		})
	}
}

func TestBrilliantUltimatumDeclinedCardsCannotBePlayedLater(t *testing.T) {
	b := newBU(t, 0, buSorcery("One"), buSorcery("Two"), buLand("Forest"))
	b.offer(t, b.ids[:3]...)
	effectstest.DeclineResolutionCast(t, b.g, b.me.ID)
	b.over(t, b.ids...)

	b = newBU(t, 0, buSorcery("One"), buSorcery("Two"), buLand("Forest"))
	b.take(t, b.ids[0], 0)
	effectstest.DeclineResolutionCast(t, b.g, b.me.ID)
	b.over(t, b.ids[1:]...)
}

func TestBrilliantUltimatumPlaysEitherLandFace(t *testing.T) {
	for face := range 2 {
		b := newBU(t, 0, buPathway(), buSorcery("One"))
		b.offer(t, b.ids[:2]...)
		if n := b.landPlays(b.ids[0]); n != 2 {
			t.Fatalf("%d land plays offered, want one for each face", n)
		}
		b.restore(t)
		b.take(t, b.ids[0], face)
		if land, ok := effectstest.CardOnBattlefield(b.g, b.ids[0]); !ok || land.ActiveFace != face {
			t.Fatalf("on the battlefield %v: %+v, want face %d", ok, land, face)
		}
		b.offer(t, b.ids[1])
	}
}

func TestBrilliantUltimatumOffersASpellAndLandCardAsBoth(t *testing.T) {
	b := newBU(t, 0, buSpellLand())
	b.offer(t, b.ids[0])
	b.take(t, b.ids[0], 0)
	if spell, ok := effectstest.StackCardOf(b.g, b.ids[0]); !ok || spell.IsLand() {
		t.Fatalf("on the stack %v: %+v", ok, spell)
	}
	b.over(t)

	b = newBU(t, 0, buSpellLand())
	b.take(t, b.ids[0], 1)
	if land, ok := effectstest.CardOnBattlefield(b.g, b.ids[0]); !ok || land.Name != "Test Shore" {
		t.Fatalf("on the battlefield %v: %+v", ok, land)
	}
	b.over(t)
}

func TestBrilliantUltimatumTakesOneLandPerLandDrop(t *testing.T) {
	b := newBU(t, 0, buLand("Forest"), buPathway(), buSpellLand())
	b.take(t, b.ids[0], 0)
	b.offer(t, b.ids[2]) // the other land is gone, the spell stays
	if n := b.landPlays(b.ids[2]); n != 0 {
		t.Errorf("%d land plays with no land drop left", n)
	}
	if err := effectstest.CastThroughResolutionCast(t, b.g, b.me.ID, b.ids[2], game.CastSpellParams{Face: 1}); err == nil {
		t.Fatal("a second land was played")
	}
	effectstest.DeclineResolutionCast(t, b.g, b.me.ID)
	b.over(t, b.ids[1:]...)
}

// The land drop is spent by a land whose own entry still waits on "pay 2 life".
func TestBrilliantUltimatumCountsALandStillEntering(t *testing.T) {
	b := newBU(t, 0, game.Card{Name: "Steam Vents", TypeLine: "Land — Island Mountain", OracleID: "17039058-822d-409f-938c-b727a366ba63"},
		buLand("Forest"), buSorcery("One"))
	b.take(t, b.ids[0], 0)
	if b.g.Battlefield.Contains(b.ids[0]) {
		t.Fatal("setup: the entry did not pause")
	}
	b.offer(t, b.ids[2])
	b.restore(t)
	if n := b.landPlays(b.ids[1]) + b.landPlays(b.ids[0]); n != 0 {
		t.Errorf("%d land plays while the first is entering", n)
	}
}

// No land drop left as it resolves: only the spells are offered, and a pile of
// lands alone asks nothing.
func TestBrilliantUltimatumWithNoLandDropLeft(t *testing.T) {
	b := newBU(t, 1, buLand("Forest"), buSorcery("One"))
	b.offer(t, b.ids[1])
	effectstest.DeclineResolutionCast(t, b.g, b.me.ID)
	b.over(t, b.ids[:2]...)

	b = newBU(t, 1, buLand("Forest"), buPathway())
	b.over(t, b.ids[:2]...)
}

// A game saved by the old code: its rest-of-turn permission still casts.
func TestBrilliantUltimatumPermissionSavedByTheOldCodeStillCasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	spell := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: spell, Name: "One", TypeLine: "Sorcery", ManaCost: "{4}", Owner: me.ID, Controller: me.ID})
		g.GrantCastPermissionOverCardForEffect(spell, game.CastPermission{Player: me.ID, Zone: game.ZoneExile, Cost: "{0}",
			Timing: game.TimingFlash, CastOnly: true, Label: "Brilliant Ultimatum — cast One without paying its mana cost"})
	})
	g = effectstest.RestoreRoundTrip(t, g, true)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{FromZone: string(game.ZoneExile), Strict: true}); err != nil {
		t.Errorf("the saved permission no longer casts: %v", err)
	}
}
