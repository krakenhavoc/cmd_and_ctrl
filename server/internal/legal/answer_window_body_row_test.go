package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const (
	oracleDereviBR     = "afa49a09-146f-4439-850e-dd1938c93cef"
	oracleAetherVialBR = "fc148e1e-dff0-448e-9f16-625341754356"
)

// answer_window_body_row_test.go: a row that puts an untapped creature
// onto the battlefield at instant speed is a blocker (ADR 0142, sweep
// ruling 7), so it stops its player while they are attacked, before
// blocks, and not when somebody else is attacked.
func TestAnswersNowPutCreatureRowsWhileAttacked(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source func(b *kindBoard) uuid.UUID
	}{
		{"Derevi in the command zone", func(b *kindBoard) uuid.UUID {
			lands(b.g, b.seat, "Forest", "Forest", 2)
			lands(b.g, b.seat, "Plains", "Plains", 1)
			lands(b.g, b.seat, "Island", "Island", 1)
			c := creature("Derevi, Empyrial Tactician", "{G}{W}{U}", 2, 3)
			c.InstanceID, c.OracleID = uuid.New(), oracleDereviBR
			c.Owner, c.Controller, c.IsCommander = b.seat.ID, b.seat.ID, true
			b.seat.Command.PushTop(c)
			return c.InstanceID
		}},
		{"Aether Vial", func(b *kindBoard) uuid.UUID {
			return battlefieldCard(b.g, b.seat, game.Card{Name: "Aether Vial", TypeLine: "Artifact", ManaCost: "{1}", OracleID: oracleAetherVialBR})
		}},
	} {
		for _, attacked := range []bool{true, false} {
			name := tc.name + ", another player attacked"
			if attacked {
				name = tc.name + ", you are attacked"
			}
			t.Run(name, func(t *testing.T) {
				b := newKindBoard(t, 1, false)
				source := tc.source(b)
				raider := battlefieldCard(b.g, b.active, creature("Raider", "{2}{R}", 3, 3))
				target := b.other.ID
				if attacked {
					target = b.seat.ID
				}
				b.attack(t, raider, target)
				givePriority(b.g, b.seat)
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), tc.name, source, legal.KindActivate, verdict(attacked))
			})
		}
	}
}
