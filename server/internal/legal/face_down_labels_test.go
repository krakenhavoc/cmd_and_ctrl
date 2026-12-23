package legal_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_down_labels_test.go — #7407, CR 708.5. A face-down permanent's
// name is its controller's to look at, so a move label offered to any
// other seat must not carry it: the view hides it (name "",
// face_down), and the label travels to the same seat as its
// legal_moves. The case: judged38, seed 1381303, turn 16, where seat 1
// was offered "Block Nature's Lore with Kynaios and Tiro of Meletis"
// against a manifested Nature's Lore.

// faceDownCard puts a manifested card on p's battlefield that only p
// may look at, the way the engine leaves one (ADR 0069 decision 6).
func faceDownCard(g *game.Game, p *game.Player, name, typeLine string) uuid.UUID {
	id := battlefieldCard(g, p, game.Card{Name: name, TypeLine: typeLine})
	c := &g.Battlefield.Cards[len(g.Battlefield.Cards)-1]
	if c.InstanceID != id {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				c = &g.Battlefield.Cards[i]
			}
		}
	}
	c.FaceDown = true
	c.FaceDownKind = game.FaceDownManifested
	c.KnownBy = map[uuid.UUID]bool{p.ID: true}
	return id
}

func labelsNaming(moves []legal.Move, name string) []string {
	var out []string
	for _, m := range moves {
		if strings.Contains(m.Label, name) {
			out = append(out, m.Label)
		}
	}
	return out
}

func TestABlockAtAFaceDownAttackerDoesNotNameIt(t *testing.T) {
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	def := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(me)
	clearHand(def)
	hidden := faceDownCard(g, me, "Nature's Lore", "Sorcery")
	freshCreature(g, def, "Kami of the Crescent Moon")
	advanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(hidden, def.ID); err != nil {
		t.Fatal(err)
	}
	advanceTo(t, g, game.StepDeclareBlockers)

	moves := legal.EnumerateFor(g, def.ID)
	dispatchAll(t, g, def.ID, moves)
	if leaked := labelsNaming(moves, "Nature's Lore"); len(leaked) > 0 {
		t.Fatalf("the defender's labels name the face-down attacker: %v", leaked)
	}
	want := "Block a face-down creature with Kami of the Crescent Moon"
	if got := labelsNaming(moves, want); len(got) != 1 {
		t.Fatalf("want one %q, got %v", want, labels(moves))
	}
}

func TestARequiredBlockAtAFaceDownAttackerDoesNotNameIt(t *testing.T) {
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	def := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(me)
	clearHand(def)
	hidden := faceDownCard(g, me, "Nature's Lore", "Sorcery")
	lure(t, g, hidden)
	freshCreature(g, def, "Wall One")
	freshCreature(g, def, "Wall Two")
	advanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(hidden, def.ID); err != nil {
		t.Fatal(err)
	}
	advanceTo(t, g, game.StepDeclareBlockers)

	moves := legal.EnumerateFor(g, def.ID)
	if leaked := labelsNaming(moves, "Nature's Lore"); len(leaked) > 0 {
		t.Fatalf("the defender's labels name the face-down attacker: %v", leaked)
	}
	if got := labelsNaming(moves, "Block as required: a face-down creature with"); len(got) != 1 {
		t.Fatalf("want one required block at the face-down creature, got %v", labels(moves))
	}
}

func TestATargetedCastAtAFaceDownCreatureDoesNotNameIt(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	clearHand(active)
	bolt := handCard(active, game.Card{
		Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}",
		Colors: []string{"R"}, OracleID: oracleLightningBolt,
	})
	battlefieldCard(g, active, basic("Mountain", "Mountain"))
	faceDownCard(g, opp, "Nature's Lore", "Sorcery")
	advanceTo(t, g, game.StepPrecombatMain)

	moves := legal.EnumerateFor(g, active.ID)
	dispatchAll(t, g, active.ID, moves)
	if leaked := labelsNaming(moves, "Nature's Lore"); len(leaked) > 0 {
		t.Fatalf("the caster's labels name the opponent's face-down creature: %v", leaked)
	}
	n := 0
	for _, m := range moves {
		if m.Source == bolt && strings.Contains(m.Label, "targeting a face-down creature") {
			n++
		}
	}
	if n == 0 {
		t.Fatalf("no Bolt at the face-down creature, labelled as one: %v", labels(moves))
	}
}

// TestTheControllerStillSeesItsFaceDownAttackersName: the controller
// may look at its own face-down permanent (CR 708.5), so its attack is
// labelled with the name, as the view shows it.
func TestTheControllerStillSeesItsFaceDownAttackersName(t *testing.T) {
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	clearHand(me)
	faceDownCard(g, me, "Nature's Lore", "Sorcery")
	advanceTo(t, g, game.StepDeclareAttackers)
	if got := labelsNaming(legal.EnumerateFor(g, me.ID), "with Nature's Lore"); len(got) == 0 {
		t.Fatal("the controller's attack lost its own card's name")
	}
}

// TestADamageSplitDoesNotNameAFaceDownBlocker: the attacker dividing
// damage among blockers (CR 510.1c) is told what takes it, and a
// face-down blocker it may not look at is the public object.
func TestADamageSplitDoesNotNameAFaceDownBlocker(t *testing.T) {
	g, me, ids := blockedCombat(t, 6, 6, nil, [][2]int{{2, 2}, {3, 3}})
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == ids[0] {
			c.Name = "Nature's Lore"
			c.TypeLine = "Sorcery"
			c.FaceDown = true
			c.FaceDownKind = game.FaceDownManifested
			c.KnownBy = map[uuid.UUID]bool{c.Controller: true}
		}
	}
	moves := assignmentMoves(t, g, me)
	if leaked := labelsNaming(moves, "Nature's Lore"); len(leaked) > 0 {
		t.Fatalf("the attacker's damage splits name the face-down blocker: %v", leaked)
	}
	if got := labelsNaming(moves, "to a face-down creature"); len(got) == 0 {
		t.Fatalf("no split names the face-down blocker as one: %v", labels(moves))
	}
}

// noSeatReads fails when any seat but `looker` is sent name, in its whole
// view (prompts, stack, log) or in a move label.
func noSeatReads(t *testing.T, g *game.Game, looker uuid.UUID, name, when string) {
	t.Helper()
	for _, p := range g.Seats {
		if p.ID == looker {
			continue
		}
		raw, err := json.Marshal(protocol.ViewOfGameFor(g, p.ID.String()))
		if err != nil {
			t.Fatal(err)
		}
		if s := string(raw); strings.Contains(s, name) {
			i := strings.Index(s, name)
			t.Errorf("%s: %s's view names the face-down card: …%s…", when, p.Name, s[max(0, i-120):min(len(s), i+80)])
		}
		if leaked := labelsNaming(legal.EnumerateFor(g, p.ID), name); len(leaked) > 0 {
			t.Errorf("%s: %s's labels name the face-down card: %v", when, p.Name, leaked)
		}
	}
}

// promptSaying is the pending prompt whose text contains want.
func promptSaying(t *testing.T, g *game.Game, want string) {
	t.Helper()
	var got []string
	for i := 0; i < 2*len(g.Seats) && len(g.PendingChoices) == 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range g.PendingChoices {
		if strings.Contains(c.Reason, want) {
			return
		}
		got = append(got, string(c.Kind)+": "+c.Reason)
	}
	t.Fatalf("no prompt says %q, got %v", want, got)
}

// TestACopyPromptDoesNotNameAFaceDownCreature: Clone may copy an opponent's
// face-down creature, and its picker shows that one as a back.
func TestACopyPromptDoesNotNameAFaceDownCreature(t *testing.T) {
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(me)
	clearHand(opp)
	mine := faceDownCard(g, me, "Dark Ritual", "Instant")
	theirs := faceDownCard(g, opp, "Nature's Lore", "Sorcery")
	g.QueueChoiceForEffect(game.PendingChoice{Kind: game.PendingChoiceCopyTarget, Chooser: me.ID, Reason: "Clone", CopyOptions: []uuid.UUID{mine, theirs}})
	noSeatReads(t, g, opp.ID, "Nature's Lore", "copy prompt")
	moves := legal.EnumerateFor(g, me.ID)
	if got := labelsNaming(moves, "copy a face-down creature"); len(got) != 1 {
		t.Errorf("want one copy of a face-down creature, got %v", labels(moves))
	}
	if got := labelsNaming(moves, "copy Dark Ritual"); len(got) != 1 {
		t.Errorf("the chooser's own face-down creature lost its name: %v", labels(moves))
	}
}

// A prompt's text is sent to every seat, so it never names a face-down
// permanent, whoever is asked. Three real cards: one that names its target,
// one that names an attacker, and one that asks about a creature entering.
func TestAPromptDoesNotNameAFaceDownPermanent(t *testing.T) {
	const name = "Nature's Lore"
	table := func(t *testing.T) (*game.Game, *game.Player, *game.Player) {
		g := newTable(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		for _, p := range g.Seats {
			clearHand(p)
		}
		return g, me, opp
	}
	t.Run("Withdraw", func(t *testing.T) {
		g, me, opp := table(t)
		other := freshCreature(g, opp, "Bear")
		hidden := faceDownCard(g, opp, name, "Sorcery")
		spell := handCard(me, game.Card{Name: "Withdraw", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: "626882c5-15a8-43ea-ab08-33a7e949c88c"})
		advanceTo(t, g, game.StepPrecombatMain)
		if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: []game.TargetRef{
			{Kind: game.TargetCard, ID: other}, {Kind: game.TargetCard, ID: hidden},
		}}); err != nil {
			t.Fatal(err)
		}
		noSeatReads(t, g, opp.ID, name, "on the stack")
		promptSaying(t, g, "pay {1}, or a face-down creature returns")
		noSeatReads(t, g, opp.ID, name, "prompt")
	})
	t.Run("Raging River", func(t *testing.T) {
		g, me, opp := table(t)
		battlefieldCard(g, me, game.Card{Name: "Raging River", TypeLine: "Enchantment", OracleID: "a2310312-6e1e-4e34-a351-9aef499a810f"})
		hidden := faceDownCard(g, me, name, "Sorcery")
		freshCreature(g, opp, "Bear")
		advanceTo(t, g, game.StepDeclareAttackers)
		if err := g.DeclareAttacker(hidden, opp.ID); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 12; i++ {
			noSeatReads(t, g, me.ID, name, "piles")
			if len(g.PendingChoices) > 0 {
				c := g.PendingChoices[0]
				if strings.Contains(c.Reason, `"right" for a face-down creature`) {
					return
				}
				m := legal.EnumerateFor(g, c.Chooser)[0]
				if err := actions.Dispatch(g, actions.Action{Type: actions.Type(m.Type), Player: m.Player, Caller: c.Chooser, Params: m.Params}); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		t.Fatal("Raging River never asked about the attacker")
	})
	t.Run("Charismatic Conqueror", func(t *testing.T) {
		g, me, opp := table(t)
		battlefieldCard(g, opp, game.Card{Name: "Charismatic Conqueror", TypeLine: "Creature — Vampire Soldier", Power: 2, Toughness: 2, OracleID: "3dcc35f3-74dc-46a8-8aa9-3411189f0547"})
		advanceTo(t, g, game.StepPrecombatMain)
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		if _, err := g.ManifestForEffect(me.ID); err != nil {
			t.Fatal(err)
		}
		promptSaying(t, g, "tap a face-down creature?")
		noSeatReads(t, g, me.ID, name, "prompt")
	})
}
