package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// block_refusals_move_test.go — #9652: a creature moved off a menace
// attacker. The stamp says what the block would be refused for once the
// partner it leaves behind is out, and the actions the client then sends
// are accepted.
func TestABlockerCanBeMovedOffAMenaceAttacker(t *testing.T) {
	g := threeSeatsInDeclareAttackers(t)
	active := g.Seats[g.Turn.ActiveSeat]
	def := g.Seats[(g.Turn.ActiveSeat+1)%3]
	push := func(owner *game.Player, name string, keywords ...string) uuid.UUID {
		id := uuid.New()
		g.Battlefield.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: "Creature — Bear",
			Power: 2, Toughness: 2, Owner: owner.ID, Controller: owner.ID,
			Keywords: keywords,
		})
		return id
	}
	brute := push(active, "Menace Bear", "menace")
	other := push(active, "Other Menace Bear", "menace")
	plain := push(active, "Plain Bear")
	one, two, three := push(def, "One"), push(def, "Two"), push(def, "Three")
	for _, a := range []uuid.UUID{brute, other, plain} {
		if err := g.DeclareAttacker(a, def.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	refusal := func(blocker, attacker uuid.UUID) (BlockRefusalView, bool) {
		for _, c := range ViewOfGame(g).Battlefield.Cards {
			if c.InstanceID != blocker.String() {
				continue
			}
			for _, r := range c.BlockRefusals {
				if r.Attacker == attacker.String() {
					return r, true
				}
			}
		}
		return BlockRefusalView{}, false
	}

	if err := g.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: one, Attacker: brute}, {Blocker: two, Attacker: brute},
	}); err != nil {
		t.Fatal(err)
	}
	if r, ok := refusal(one, plain); ok {
		t.Errorf("the plain attacker is refused: %+v", r)
	}
	// Another menace attacker is refused for its own count, not the
	// count of the one being left.
	r, ok := refusal(one, other)
	if !ok || r.Reason != string(game.BlockReasonTooFewBlockers) {
		t.Fatalf("the other menace attacker: %+v (refused %v), want too_few_blockers", r, ok)
	}
	if want := "Other Menace Bear can't be blocked by fewer than two creatures."; r.Message != want {
		t.Errorf("message %q, want %q", r.Message, want)
	}

	// What the client sends for the move: both out, then the new block.
	for _, id := range []uuid.UUID{one, two} {
		if err := g.RemoveFromCombat(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.DeclareBlocker(one, plain); err != nil {
		t.Fatalf("the move: %v", err)
	}

	// With a third blocker the block left behind is still big enough, so
	// nothing is taken out and the plain re-point is legal as it is.
	if err := g.RemoveFromCombat(one); err != nil {
		t.Fatal(err)
	}
	if err := g.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: one, Attacker: brute}, {Blocker: two, Attacker: brute}, {Blocker: three, Attacker: brute},
	}); err != nil {
		t.Fatal(err)
	}
	if r, ok := refusal(one, plain); ok {
		t.Errorf("with blockers to spare the plain attacker is refused: %+v", r)
	}
	if err := g.DeclareBlocker(one, plain); err != nil {
		t.Errorf("the re-point with blockers to spare: %v", err)
	}
}
