package botarena_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_doom_test.go is #9176 on a real engine. An opponent casts Swords to
// Plowshares at the bot's Winter, Cursed Rider (ward—pay 2 life), and the
// bot has Viscera Seer ("Sacrifice a creature: Scry 1"). While the ward
// trigger is on the stack Winter is not dying yet; once the ward is paid
// and the Swords is still there, it is.
func TestAWardedCreatureIsNotDyingUntilTheWardIsPaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	mySeat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	me, active := g.Seats[mySeat], g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Viscera Seer", "Creature — Vampire Wizard", oracleSeerArena, false)
	winter := effectstest.PushCatalogPermanent(g, me.ID, "Winter, Cursed Rider", "Legendary Creature — Human Warlock", "343833c1-19fd-4e8f-b82e-0f20903caaff", false)
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == winter {
			c.Power, c.Toughness, c.ManaCost = 3, 2, "{U}{B}"
		}
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
	}
	swords := uuid.New()
	active.Hand.PushTop(game.Card{InstanceID: swords, Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}",
		OracleID: oracleSwordsArena, Owner: active.ID, Controller: active.ID})
	if err := g.CastSpell(active.ID, swords, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: winter}}}); err != nil {
		t.Fatal(err)
	}
	myPriority := func() protocol.GameView {
		t.Helper()
		for i := 0; i < 4 && g.Turn.PriorityHolder != mySeat; i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		if g.Turn.PriorityHolder != mySeat {
			t.Fatal("the bot never got priority")
		}
		return protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String())
	}
	sacrifices := func(view protocol.GameView, on bool) (bool, string) {
		t.Helper()
		cfg := heuristic.DefaultConfig()
		cfg.DoomWaitsForWard = on
		pol := heuristic.NewWithConfig(cfg)
		in := aiseat.Input{View: view, Seat: me.ID}
		in.Moves = legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
		d, err := pol.Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		m := in.Moves[d.Index]
		return m.Kind == legal.KindActivate && strings.Contains(string(m.Params), winter.String()), m.Label + " — " + d.Reason
	}

	view := myPriority()
	if n := len(view.StackItems); n != 2 || view.StackItems[1].CountersItem != swords.String() || view.StackItems[1].CountersSpell != "" {
		t.Fatalf("the ward trigger does not name the Swords: %+v", view.StackItems)
	}
	if sacs, got := sacrifices(view, false); !sacs {
		t.Fatalf("with DoomWaitsForWard off the bot kept Winter (%s); the test no longer shows #9176", got)
	}
	if sacs, got := sacrifices(view, true); sacs {
		t.Errorf("the bot sacrificed Winter with its ward trigger still to resolve: %s", got)
	}

	// Everyone passes, the ward resolves, and its price is paid.
	for i := 0; i < len(g.Seats) && len(g.PendingChoices) == 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.PendingChoices) != 1 {
		t.Fatalf("%d choices pending, want the ward's payment", len(g.PendingChoices))
	}
	if err := g.ResolveConfirm(g.PendingChoices[0].ID, active.ID, true); err != nil {
		t.Fatal(err)
	}
	view = myPriority()
	if len(view.StackItems) != 1 {
		t.Fatalf("stack %+v, want the Swords alone", view.StackItems)
	}
	if sacs, got := sacrifices(view, true); !sacs {
		t.Errorf("with the ward paid the bot kept Winter for the Swords: %s", got)
	}
}
