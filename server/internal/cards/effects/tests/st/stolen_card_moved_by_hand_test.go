package testsst

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A stolen permanent that leaves the battlefield is a card with no controller
// (CR 108.4), its owner's to move, and a new object if it comes back (CR
// 400.7): the control effect does not follow it.

type stolenTable struct {
	t          *testing.T
	g          *game.Game
	me, thief  *game.Player
	bear       uuid.UUID
	hand, play game.ZoneRef
}

func newStolenTable(t *testing.T) *stolenTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	b := &stolenTable{t: t, g: g, me: g.Seats[0], thief: g.Seats[1]}
	b.hand = game.ZoneRef{Kind: game.ZoneHand, Owner: b.me.ID}
	b.play = game.ZoneRef{Kind: game.ZoneBattlefield}
	b.bear = effectstest.B12Creature(g, b.me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if !g.GainControlForEffect(uuid.Nil, b.bear, b.thief.ID, game.IndefiniteDuration(), "stolen") {
			t.Fatal("not stolen")
		}
	})
	b.controlled(b.thief, "stolen")
	return b
}

func (b *stolenTable) controlled(want *game.Player, why string) {
	b.t.Helper()
	b.g.RunStateChecksForTest()
	c, ok := effectstest.BattlefieldCard(b.g, b.bear)
	if !ok || c.Controller != want.ID {
		b.t.Fatalf("%s: on the battlefield %v, controlled by %v, want %v", why, ok, c.Controller, want.ID)
	}
}

// move sends the move_card action as p.
func (b *stolenTable) move(p *game.Player, src, dst game.ZoneRef) error {
	b.t.Helper()
	ref := func(z game.ZoneRef) map[string]string {
		out := map[string]string{"kind": string(z.Kind)}
		if z.Owner != uuid.Nil {
			out["owner"] = z.Owner.String()
		}
		return out
	}
	raw, err := json.Marshal(map[string]any{"src": ref(src), "dst": ref(dst), "instance_id": b.bear.String()})
	if err != nil {
		b.t.Fatal(err)
	}
	return actions.Dispatch(b.g, actions.Action{Type: actions.TypeMoveCard, Player: p.ID, Caller: p.ID, Params: raw})
}

// The thief may still move the permanent; once it is in its owner's hand it is
// the owner's card, and comes back under the owner's control, tapped by the
// thief's Authority of the Consuls.
func TestStolenPermanentMovedByHandReturnsToItsOwner(t *testing.T) {
	b := newStolenTable(t)
	effectstest.SeedReplacementPermanent(b.g, effectstest.AuthorityOfTheConsulsOracle, "Authority of the Consuls", b.thief.ID)
	if err := b.move(b.me, b.play, b.hand); !errors.Is(err, game.ErrCardCallerMismatch) {
		t.Fatalf("the owner moved the thief's permanent: %v", err)
	}
	if err := b.move(b.thief, b.play, b.hand); err != nil {
		t.Fatalf("the thief moves the permanent: %v", err)
	}
	if err := b.move(b.thief, b.hand, b.play); !errors.Is(err, game.ErrCardCallerMismatch) {
		t.Fatalf("the thief moved a card in another player's hand: %v", err)
	}
	if err := b.move(b.me, b.hand, b.play); err != nil {
		t.Fatalf("the owner moves the card from the hand: %v", err)
	}
	b.controlled(b.me, "back on the battlefield")
	if c, _ := effectstest.BattlefieldCard(b.g, b.bear); !c.Tapped {
		t.Error("it entered as an opponent's creature and is not tapped")
	}
}

// The same card from each other zone it can have gone to by a rule or an
// effect.
func TestStolenPermanentReturnedByHandFromAnyZone(t *testing.T) {
	for name, leave := range map[string]func(g *game.Game, id uuid.UUID) error{
		"graveyard": func(g *game.Game, id uuid.UUID) error { return g.DestroyPermanentForEffect(id) },
		"exile":     func(g *game.Game, id uuid.UUID) error { return g.ExileCardForEffect(id) },
	} {
		t.Run(name, func(t *testing.T) {
			b := newStolenTable(t)
			b.g.WithWriteLock(func() {
				if err := leave(b.g, b.bear); err != nil {
					t.Fatal(err)
				}
			})
			from := game.ZoneRef{Kind: game.ZoneKind(name)}
			if name == "graveyard" {
				from.Owner = b.me.ID
			}
			if err := b.move(b.me, from, b.play); err != nil {
				t.Fatalf("the owner moves the card: %v", err)
			}
			b.controlled(b.me, "back on the battlefield")
		})
	}
}

// What a manual move must not touch: a permanent moved within the battlefield
// stays its controller's, and a spell moved off the stack is its caster's,
// whoever owns the card.
func TestManualMoveKeepsAPlayersControl(t *testing.T) {
	b := newStolenTable(t)
	if err := b.move(b.thief, b.play, b.play); err != nil {
		t.Fatal(err)
	}
	b.controlled(b.thief, "moved within the battlefield")

	b = newStolenTable(t)
	spell := uuid.New()
	b.g.WithWriteLock(func() {
		b.g.Exile.PushTop(game.Card{InstanceID: spell, Name: "Taken Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: b.thief.ID, Controller: b.thief.ID})
		if err := b.g.ExileCardWithPermissionForEffect(spell, game.CastPermission{Player: b.me.ID, Duration: game.IndefiniteDuration(), Label: "cast it"}); err != nil {
			t.Fatal(err)
		}
	})
	if err := b.g.CastSpell(b.me.ID, spell, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Fatal(err)
	}
	if err := b.g.MoveCardByID(game.ZoneRef{Kind: game.ZoneStack}, b.play, spell); err != nil {
		t.Fatal(err)
	}
	b.bear = spell
	b.controlled(b.me, "a spell put onto the battlefield by hand")
}
