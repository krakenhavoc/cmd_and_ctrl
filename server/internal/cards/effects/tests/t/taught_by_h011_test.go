package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// taught_by_h011_test.go — the Taught by cycle (S82 GAP9 seam S9-04, batch
// h011, #6479): Commander enchantments that follow a commander between the
// face-up zones, on the real engine.

const (
	h011Vito   = "bacc4fcc-9148-4744-a9d5-7114bec09798"
	h011Serra  = "2297d696-6873-43a2-8a97-c260a93e3b49"
	h011Bruce  = "c0d47f91-1eb2-4421-8293-e6158b2999f0"
	h011Narset = "e5c49707-17f7-442e-94a2-d928148cf365"
	h011Surrak = "f8ceb312-2d2d-4a9e-a58b-eb1ed74bb8aa"
)

func TestTaughtByCycleIsRegisteredFull(t *testing.T) {
	for _, id := range []string{h011Vito, h011Serra, h011Bruce, h011Narset, h011Surrak} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
		}
		if spec.Targets == nil || !spec.Targets.FollowsCommander {
			t.Errorf("%s: the enchant clause is not a Commander enchantment's", spec.Name)
		}
	}
}

// h011Commander puts a 2/2 commander creature card into p's command zone.
func h011Commander(g *game.Game, p *game.Player, name string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Command.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: "Legendary Creature — Human Wizard",
			ManaCost: "{1}", Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID, IsCommander: true,
		})
	})
	return id
}

func h011HandAura(g *game.Game, p *game.Player, oracle, name, cost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Enchantment — Aura", ManaCost: cost, OracleID: oracle, Owner: p.ID, Controller: p.ID})
	})
	return id
}

func h011Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for range 16 {
		if c := effectstest.CommanderReturnPromptFor(g, me); c != nil {
			return
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0 {
			return
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
}

func h011Aura(g *game.Game, id uuid.UUID) (game.Card, bool) {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c, true
		}
	}
	return game.Card{}, false
}

func h011Effective(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var out game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				out = c
			}
		}
	})
	return out
}

// Cast on the commander in the command zone, the Aura follows it onto the
// stack, the battlefield, the graveyard and back to the command zone, and
// buffs it only on the battlefield.
func TestTaughtByVitoFollowsTheCommanderBetweenFaceUpZones(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	cmdr := h011Commander(g, me, "Test Commander")
	aura := h011HandAura(g, me, h011Vito, "Taught by Vito", "{2}{B}")
	hand := me.Hand.Size()
	effectstest.B06AddMana(me, "B", "C", "C")
	if err := g.CastSpell(me.ID, aura, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: cmdr}}}); err != nil {
		t.Fatalf("cast on the commander in the command zone: %v", err)
	}
	h011Settle(t, g, me.ID)
	// The cast trigger drew a card; the Aura left the hand.
	if me.Hand.Size() != hand {
		t.Errorf("hand %d, want %d (Aura cast, one card drawn)", me.Hand.Size(), hand)
	}
	a, ok := h011Aura(g, aura)
	if !ok || !a.IsAttachedTo(cmdr) {
		t.Fatalf("the Aura is not on the battlefield attached to the commander in the command zone (on battlefield %v)", ok)
	}
	// Cast the commander: on the stack, then the battlefield, still enchanted.
	effectstest.B06AddMana(me, "C")
	if err := g.CastSpell(me.ID, cmdr, game.CastSpellParams{Strict: true, FromZone: "command"}); err != nil {
		t.Fatalf("cast the commander: %v", err)
	}
	g.RunStateChecksForTest()
	if a, ok := h011Aura(g, aura); !ok || !a.IsAttachedTo(cmdr) {
		t.Fatal("the Aura fell off while the commander was on the stack")
	}
	h011Settle(t, g, me.ID)
	if !g.Battlefield.Contains(cmdr) {
		t.Fatal("the commander did not resolve")
	}
	c := h011Effective(t, g, cmdr)
	if c.CurrentPower() != 3 || c.CurrentToughness() != 3 || !game.HasKeyword(&c, "lifelink") {
		t.Errorf("the enchanted commander is %d/%d lifelink %v, want 3/3 with lifelink", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "lifelink"))
	}
	// It dies: the Aura stays, attached to the card in the graveyard.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, cmdr); err != nil {
		t.Fatalf("move to graveyard: %v", err)
	}
	if p := effectstest.CommanderReturnPromptFor(g, me.ID); p != nil {
		effectstest.AnswerCommanderReturn(t, g, me.ID, false)
	}
	g.RunStateChecksForTest()
	if a, ok := h011Aura(g, aura); !ok || !a.IsAttachedTo(cmdr) || !me.Graveyard.Contains(cmdr) {
		t.Fatalf("the Aura did not stay attached to the commander in the graveyard (aura on battlefield %v)", ok)
	}
	// To the command zone: still attached.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneCommand, Owner: me.ID}, cmdr); err != nil {
		t.Fatalf("move to the command zone: %v", err)
	}
	g.RunStateChecksForTest()
	if a, ok := h011Aura(g, aura); !ok || !a.IsAttachedTo(cmdr) {
		t.Fatal("the Aura fell off when the commander went to the command zone")
	}
	// To a hand, a hidden zone: the Aura goes to the graveyard (CR 704.5m).
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneCommand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, cmdr); err != nil {
		t.Fatalf("move to hand: %v", err)
	}
	// CR 903.9b offers the command zone instead; the owner declines.
	if ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceOptionalReplacement); ask != nil {
		if err := g.ResolveOptionalReplacement(ask.ID, me.ID, false); err != nil {
			t.Fatalf("ResolveOptionalReplacement: %v", err)
		}
	}
	if !me.Hand.Contains(cmdr) {
		t.Fatal("the commander is not in the hand after the move")
	}
	g.RunStateChecksForTest()
	if _, ok := h011Aura(g, aura); ok {
		t.Error("the Aura stayed on the battlefield with its commander in a hand")
	}
	if !me.Graveyard.Contains(aura) {
		t.Error("the Aura is not in its owner's graveyard")
	}
}

func TestTaughtByEnchantsOnlyACommanderCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirCmdr := h011Commander(g, opp, "Their Commander")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirOnField := effectstest.B21Commander(g, opp.ID, "Their Other Commander", "Legendary Creature — Elf", 2, 2)
	aura := h011HandAura(g, me, h011Serra, "Taught by Serra", "{2}{W}")
	for _, tc := range []struct {
		what string
		id   uuid.UUID
		ok   bool
	}{
		{"a creature that is not a commander", bear, false},
		{"a commander in an opponent's command zone", theirCmdr, false},
		{"an opponent's commander creature on the battlefield", theirOnField, true},
	} {
		effectstest.B06AddMana(me, "W", "C", "C")
		err := g.CastSpell(me.ID, aura, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: tc.id}}})
		if (err == nil) != tc.ok {
			t.Fatalf("cast on %s: err %v, want ok %v", tc.what, err, tc.ok)
		}
	}
	h011Settle(t, g, me.ID)
	c := h011Effective(t, g, theirOnField)
	if !game.HasKeyword(&c, "flying") || !game.HasKeyword(&c, "vigilance") {
		t.Error("the enchanted commander does not have flying and vigilance")
	}
}

func TestTaughtByGrantsTheirAbilitiesOnTheBattlefield(t *testing.T) {
	for _, tc := range []struct {
		oracle, name, cost string
		mana               []string
		check              func(c game.Card) bool
	}{
		{h011Bruce, "Taught by Bruce Tarl", "{3}{R}", []string{"R", "C", "C", "C"}, func(c game.Card) bool {
			return game.HasKeyword(&c, "double strike") && game.HasKeyword(&c, "protection from Oxen")
		}},
		{h011Narset, "Taught by Narset", "{1}{U}", []string{"U", "C"}, func(c game.Card) bool { return game.HasKeyword(&c, "prowess") }},
		{h011Surrak, "Taught by Surrak", "{4}{G}", []string{"G", "C", "C", "C", "C"}, func(c game.Card) bool {
			return c.CurrentPower() == 4 && c.CurrentToughness() == 4 && game.HasKeyword(&c, "haste")
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		cmdr := effectstest.B21Commander(g, me.ID, "My Commander", "Legendary Creature — Human", 2, 2)
		aura := h011HandAura(g, me, tc.oracle, tc.name, tc.cost)
		effectstest.B06AddMana(me, tc.mana...)
		if err := g.CastSpell(me.ID, aura, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: cmdr}}}); err != nil {
			t.Fatalf("%s: cast: %v", tc.name, err)
		}
		h011Settle(t, g, me.ID)
		if c := h011Effective(t, g, cmdr); !tc.check(c) {
			t.Errorf("%s: the enchanted commander lacks the Aura's abilities (%d/%d %v)", tc.name, c.CurrentPower(), c.CurrentToughness(), c.Keywords)
		}
	}
}

// --- Don't Worry About It ---------------------------------------------------

const h011DontWorry = "ff57cf4a-be86-4ef6-9165-dc1e2324615e"

func TestDontWorryAboutItIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(h011DontWorry)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Don't Worry About It: registered %v", ok)
	}
}

// Enchant a card in your hand: it costs {1} less, and casting it copies it;
// then the Aura goes to the graveyard.
func TestDontWorryAboutItDiscountsAndCopiesTheEnchantedCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	aura := h011HandAura(g, me, h011DontWorry, "Don't Worry About It", "{1}{G}{U}")
	elk := effectstest.HandSpell(me, "Test Elk", "Creature — Elk", "{2}{G}")
	theirs := effectstest.HandSpell(opp, "Their Elk", "Creature — Elk", "{2}{G}")
	effectstest.B06AddMana(me, "G", "U", "C")
	// Not a card in another player's hand.
	if err := g.CastSpell(me.ID, aura, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}}); err == nil {
		t.Fatal("enchanted a card in an opponent's hand")
	}
	if err := g.CastSpell(me.ID, aura, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: elk}}}); err != nil {
		t.Fatalf("cast on a card in your hand: %v", err)
	}
	h011Settle(t, g, me.ID)
	a, ok := h011Aura(g, aura)
	if !ok || !a.IsAttachedTo(elk) {
		t.Fatalf("the Aura is not on the battlefield attached to the card in hand (on battlefield %v)", ok)
	}
	// {2}{G} less {1}: two mana casts it.
	effectstest.B06AddMana(me, "G", "C")
	if err := g.CastSpell(me.ID, elk, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the enchanted card for {1}{G}: %v", err)
	}
	g.RunStateChecksForTest()
	if _, ok := h011Aura(g, aura); ok {
		t.Error("the Aura stayed on the battlefield after its card left the hand")
	}
	if !me.Graveyard.Contains(aura) {
		t.Error("the Aura is not in its owner's graveyard")
	}
	h011Settle(t, g, me.ID)
	elks := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Test Elk" && c.Controller == me.ID {
			elks++
		}
	}
	if elks != 2 {
		t.Errorf("%d Test Elks on the battlefield, want 2 (the card and its copy)", elks)
	}
}

// Any other way out of the hand buries it too, and the discount and the
// copy are for the enchanted card alone.
func TestDontWorryAboutItFallsOffWhenTheCardLeavesTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	aura := h011HandAura(g, me, h011DontWorry, "Don't Worry About It", "{1}{G}{U}")
	elk := effectstest.HandSpell(me, "Test Elk", "Creature — Elk", "{2}{G}")
	other := effectstest.HandSpell(me, "Other Elk", "Creature — Elk", "{1}{G}")
	effectstest.B06AddMana(me, "G", "U", "C")
	if err := g.CastSpell(me.ID, aura, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: elk}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	h011Settle(t, g, me.ID)
	// The other card is not discounted: {1}{G} with one green mana fails.
	effectstest.B06AddMana(me, "G")
	if err := g.CastSpell(me.ID, other, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a card the Aura does not enchant was discounted")
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, elk); err != nil {
		t.Fatalf("discard: %v", err)
	}
	g.RunStateChecksForTest()
	if _, ok := h011Aura(g, aura); ok {
		t.Error("the Aura stayed after its card was discarded")
	}
}
