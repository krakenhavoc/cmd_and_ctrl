package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// curse_attacking_player_apnap_test.go — #7466. A Curse whose attack trigger
// does something for the attacking player is still controlled by the Curse's
// controller (CR 603.3a), so it goes on the stack with that player's batch,
// after the active player's triggers (CR 603.3b, APNAP). Before #7466 its
// Build handed the ability to the attacker, so the active player ordered it
// with their own attack triggers and it resolved after everyone else's.

// curseAttackerPart is the label of the item each Curse puts on the stack
// for an attack by a player other than its controller, by oracle ID.
var curseAttackerPart = map[string]string{
	effectstest.CurseOpulenceOracle:        "Curse of Opulence — create a Gold token; the attacking opponent does the same",
	"c6f76fa7-095e-4bfe-a38c-5c4531880880": "Curse of Verbosity — you draw a card; the attacking opponent does the same",
	"b6689782-08d8-48e1-a05d-cd040dfe85bc": "Curse of Bounty — untap all nonland permanents you control; the attacking opponent does the same",
	"6cbd36d9-de47-41b0-9ef4-a72ca01adccd": "Curse of Disturbance — create a 2/2 black Zombie; the attacking opponent does the same",
	"6d2eb412-e09b-4ab3-8653-b458e9f38eff": "Curse of Vitality — you gain 2 life; the attacking opponent does the same",
	"a242af4b-5de6-4961-b684-f4bd809977c6": "Curse of Chaos — the attacking player may discard a card; if they do, they draw a card",
	"dc66dbed-f979-4ad1-b5f9-08538886167f": "Curse of Shallow Graves — the attacking player may create a tapped 2/2 black Zombie",
	"0bbeb0ee-647b-43d3-91b3-6869d5ccb8b8": "Curse of Inertia — the attacking player may tap or untap target permanent",
	"e00f8d6b-5bb1-4625-9fa4-114cdc381bd4": "Curse of the Forsaken — the attacking creature's controller gains 1 life",
}

// TestACurseAttackingPlayerPartIsTheCurseControllersAndPlacedAfterTheActivePlayers
// — seat 0 (active) attacks seat 1, whom seat 2 has cursed. Seat 0 has a
// Curse of Vitality on seat 1 too, so it has a trigger of its own in the
// batch. Every item the third player's Curse puts on the stack is theirs,
// and sits above every item of the active player's (CR 603.3b).
func TestACurseAttackingPlayerPartIsTheCurseControllersAndPlacedAfterTheActivePlayers(t *testing.T) {
	for oracle, label := range curseAttackerPart {
		t.Run(label, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp, third := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)], g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
			curse := curseOnPlayer(g, third, opp, label, oracle)
			mine := curseOnPlayer(g, me, opp, "Curse of Vitality", "6d2eb412-e09b-4ab3-8653-b458e9f38eff")
			bear := curseTestBear(g, me, "Bear")
			curseTestBear(g, opp, "Their Bear") // something for Inertia to target
			effectstest.DeclareAttack(t, g, opp.ID, bear)
			if c := curseTargetPick(g); c != nil {
				// Curse of Inertia: the attacking player picks the target
				// (OfThatPlayersChoice), still before anything is placed.
				if c.Chooser != me.ID {
					t.Fatalf("Inertia's target is picked by %s, want the attacking player", c.Chooser)
				}
				if err := g.ResolvePickTarget(c.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
					t.Fatalf("ResolvePickTarget: %v", err)
				}
			}
			var part, apTop *game.StackItem
			for _, it := range g.StackMeta {
				if it == nil || it.Kind != game.StackItemTriggered {
					continue
				}
				if it.SourceCardID == curse && it.Label == label {
					part = it
				}
				if it.SourceCardID == mine && (apTop == nil || it.Seq > apTop.Seq) {
					apTop = it
				}
			}
			if part == nil || apTop == nil {
				t.Fatalf("on the stack: the attacking player's part %v, the active player's own trigger %v", part != nil, apTop != nil)
			}
			if part.Controller != third.ID {
				t.Errorf("the attacking player's part is controlled by %s, want the Curse's controller %s (CR 603.3a)", curseSeatOf(g, part.Controller), curseSeatOf(g, third.ID))
			}
			if part.Seq < apTop.Seq {
				t.Errorf("APNAP: the Curse's part (seq %d) is placed under the active player's trigger (seq %d)", part.Seq, apTop.Seq)
			}
		})
	}
}

// TestCurseOfOpulenceAttackerStillGetsTheGoldUnderTheCurseControllersAbility —
// the ability is the Curse controller's, the Gold is the attacker's.
func TestCurseOfOpulenceAttackerStillGetsTheGoldUnderTheCurseControllersAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)], g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	curseOnPlayer(g, third, opp, "Curse of Opulence", effectstest.CurseOpulenceOracle)
	bear := curseTestBear(g, me, "Bear")
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	golds := map[uuid.UUID]int{}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Gold" {
			golds[c.Controller]++
		}
	}
	if golds[me.ID] != 1 || golds[third.ID] != 1 || golds[opp.ID] != 0 {
		t.Errorf("Golds: attacker %d, Curse's controller %d, enchanted player %d; want 1, 1, 0", golds[me.ID], golds[third.ID], golds[opp.ID])
	}
}

func curseTargetPick(g *game.Game) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			return c
		}
	}
	return nil
}

func curseSeatOf(g *game.Game, id uuid.UUID) string {
	for i, p := range g.Seats {
		if p.ID == id {
			return "seat " + string(rune('0'+i))
		}
	}
	return id.String()
}

func curseOnPlayer(g *game.Game, owner, host *game.Player, name, oracle string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: effectstest.CurseAuraTypeLine, OracleID: oracle,
		Owner: owner.ID, Controller: owner.ID,
		AttachedTo: game.TargetRef{Kind: game.TargetPlayer, ID: host.ID},
	})
}

func curseTestBear(g *game.Game, owner *game.Player, name string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: effectstest.TestCreatureTypeLine,
		Power: 2, Toughness: 2, Owner: owner.ID, Controller: owner.ID,
	})
}
