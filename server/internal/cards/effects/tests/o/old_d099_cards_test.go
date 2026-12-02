package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap batch d099 (Time Spiral, #5596): Reiterate, Restore Balance, Saffi
// Eriksdotter, Sangrophage, Sarpadian Empires, Vol. VII, Savage Thallid, Scryb
// Ranger and Skittering Monstrosity. Psychotic Episode is skipped (see the
// commit message).

const (
	d099Reiterate = "38394ee3-6726-4f91-bc25-36bce0c6aab9"
	d099Restore   = "ca79d130-6387-47b0-bde8-f45dd93f9221"
	d099Saffi     = "84ba3e2c-ea96-470b-92c6-b937dc87549b"
	d099Sangro    = "5d03e6a7-81ea-47d3-add7-8dfdbbfec6d3"
	d099Sarpadian = "f71d55f5-f220-4cb0-9468-b8d339ab8535"
	d099Savage    = "309a57cb-cc08-4892-bc63-c424ca9c5b43"
	d099Scryb     = "d1961110-575b-4a1b-9cee-db0e1f0fdbc1"
	d099Skitter   = "c6cd6934-b661-455a-8de5-ceb920664bbe"
)

func TestD099EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d099Reiterate: "Reiterate", d099Restore: "Restore Balance", d099Saffi: "Saffi Eriksdotter",
		d099Sangro: "Sangrophage", d099Sarpadian: "Sarpadian Empires, Vol. VII", d099Savage: "Savage Thallid",
		d099Scryb: "Scryb Ranger", d099Skitter: "Skittering Monstrosity",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestD099ReiterateCopiesAndBuysBack(t *testing.T) {
	for _, buyback := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		life := opp.Life
		bolt := effectstest.CastFor(t, g, me, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
			game.CastSpellParams{Targets: effectstest.RtPlayerRef(opp.ID)})
		effectstest.FillPoolColored(me, "R", 2)
		effectstest.FillPool(me, 4)
		params := game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bolt}}}
		if buyback {
			params.OptionalCosts = []int{0}
		}
		id := effectstest.CastFor(t, g, me, "Reiterate", "Instant", d099Reiterate, params)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			effectstest.B16PickPlayer(t, g, me.ID, opp.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if opp.Life != life-6 {
			t.Errorf("buyback %v: life %d → %d, want a Bolt and its copy (6)", buyback, life, opp.Life)
		}
		if got := me.Hand.Contains(id); got != buyback {
			t.Errorf("buyback %v: Reiterate in hand = %v", buyback, got)
		}
	}
}

func TestD099RestoreBalanceHasSuspendSixAndNoManaCost(t *testing.T) {
	effectstest.S40SuspendAction(t, d099Restore, 6, "{W}")
}

func TestD099RestoreBalanceEvensLandsCreaturesAndCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		effectstest.B12Permanent(g, me.ID, "Plains", "Basic Land — Plains")
		effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	}
	effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	for _, p := range g.Seats[2:] {
		effectstest.B12Permanent(g, p.ID, "Forest", "Basic Land — Forest")
		effectstest.B12Creature(g, p.ID, "Bear", "Creature — Bear", 2, 2)
	}
	for len(me.Hand.Cards) < 5 {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	for len(opp.Hand.Cards) > 1 {
		opp.Hand.Cards = opp.Hand.Cards[:len(opp.Hand.Cards)-1]
	}
	for _, p := range g.Seats[2:] {
		for len(p.Hand.Cards) > 2 {
			p.Hand.Cards = p.Hand.Cards[:len(p.Hand.Cards)-1]
		}
		for len(p.Hand.Cards) < 2 {
			p.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		}
	}
	effectstest.CastCatalogSpell(t, g, "Restore Balance", "Sorcery", d099Restore, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 60; i++ {
		answered := false
		for _, seat := range g.Seats {
			c := effectstest.LatestChooseCards(g, seat.ID)
			if c == nil || len(c.ChooseCards) == 0 {
				continue
			}
			n := c.ChooseMin
			if n == 0 {
				n = 1
			}
			if n > len(c.ChooseCards) {
				n = len(c.ChooseCards)
			}
			if err := g.ResolveChooseCards(c.ID, seat.ID, c.ChooseCards[:n]); err != nil {
				t.Fatalf("ResolveChooseCards: %v", err)
			}
			answered = true
			break
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !answered && effectstest.StackFullyEmpty(g) {
			break
		}
	}
	count := func(p *game.Player, match func(game.Card) bool) int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p.ID && match(c) {
				n++
			}
		}
		return n
	}
	for _, p := range g.Seats {
		if l, c := count(p, game.Card.IsLand), count(p, game.Card.IsCreature); l != 1 || c != 1 {
			t.Errorf("seat %v ends with %d lands and %d creatures, want 1 and 1", p.ID, l, c)
		}
	}
	if len(me.Hand.Cards) != len(opp.Hand.Cards) {
		t.Errorf("hands %d and %d, want equal", len(me.Hand.Cards), len(opp.Hand.Cards))
	}
}

func d099SaffiTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	saffi := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Saffi Eriksdotter", d099Saffi, "Legendary Creature — Human Scout", 2, 2))
	mine := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("My Bear", "", "Creature — Bear", 2, 2))
	return g, me, saffi, mine
}

func TestD099SaffiReturnsTheTargetWhenItDiesIntoYourGraveyard(t *testing.T) {
	g, me, saffi, mine := d099SaffiTable(t)
	if err := effectstest.InvB1Activate(g, me.ID, saffi, 0, game.TargetRef{Kind: game.TargetCard, ID: mine}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(saffi) {
		t.Fatal("Saffi is still on the battlefield after the sacrifice cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.KillCreature(t, g, me.ID, mine)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(mine) {
		t.Error("the creature did not return to the battlefield")
	}
}

func TestD099SaffiDoesNothingForAnotherPlayersGraveyard(t *testing.T) {
	g, me, saffi, _ := d099SaffiTable(t)
	opp := g.Seats[1]
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.StCard("Their Bear", "", "Creature — Bear", 2, 2))
	if err := effectstest.InvB1Activate(g, me.ID, saffi, 0, game.TargetRef{Kind: game.TargetCard, ID: theirs}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.KillCreature(t, g, opp.ID, theirs)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("a creature that died into an opponent's graveyard returned")
	}
}

func TestD099SaffiDoesNothingAfterTheTurn(t *testing.T) {
	g, me, saffi, mine := d099SaffiTable(t)
	if err := effectstest.InvB1Activate(g, me.ID, saffi, 0, game.TargetRef{Kind: game.TargetCard, ID: mine}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.KillCreature(t, g, me.ID, mine)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) {
		t.Error("it returned on a later turn")
	}
}

func TestD099SangrophageTapsUnlessYouPayTwoLife(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		sang := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Sangrophage", d099Sangro, "Creature — Zombie", 3, 3))
		me.Life = 40
		effectstest.BeginUpkeep(t, g, me.ID)
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.FindTestCard(g, sang)
		if c == nil {
			t.Fatal("the Sangrophage is gone")
		}
		if c.Tapped == pay {
			t.Errorf("paid %v: tapped = %v", pay, c.Tapped)
		}
		want := 40
		if pay {
			want = 38
		}
		if me.Life != want {
			t.Errorf("paid %v: life %d, want %d", pay, me.Life, want)
		}
	}
}

func TestD099SarpadianEmpiresMakesTheChosenToken(t *testing.T) {
	for _, tc := range []struct {
		option, name, color string
	}{
		{"white Citizen", "Citizen", "W"}, {"blue Camarid", "Camarid", "U"}, {"black Thrull", "Thrull", "B"},
		{"red Goblin", "Goblin", "R"}, {"green Saproling", "Saproling", "G"},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		book := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Sarpadian Empires, Vol. VII", OracleID: d099Sarpadian,
			TypeLine: "Artifact — Book", ChosenOption: tc.option})
		effectstest.FillPool(me, 3)
		if err := effectstest.InvB1Activate(g, me.ID, book, 0); err != nil {
			t.Fatalf("%s: activate: %v", tc.option, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		found := false
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Name == tc.name && c.Controller == me.ID {
				found = true
				if p, th := effectstest.PtOf(t, g, c.InstanceID); p != 1 || th != 1 {
					t.Errorf("%s: token is %d/%d", tc.option, p, th)
				}
				if cols := c.EffectiveColors(); len(cols) != 1 || cols[0] != tc.color {
					t.Errorf("%s: token colors %v", tc.option, cols)
				}
			}
		}
		if !found {
			t.Errorf("%s: no %s token", tc.option, tc.name)
		}
	}
}

func TestD099SarpadianEmpiresAsksForOneOfFiveWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 3)
	id := effectstest.HandCardFull(me, "Sarpadian Empires, Vol. VII", "Artifact — Book", "{3}", d099Sarpadian, nil)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
	if prompt == nil {
		t.Fatal("no option prompt as it entered")
	}
	if len(prompt.PickOptions) != 5 {
		t.Fatalf("%d options offered, want 5", len(prompt.PickOptions))
	}
	if err := g.ResolveOptionPick(prompt.ID, me.ID, 3); err != nil {
		t.Fatalf("pick: %v", err)
	}
	if c := effectstest.FindTestCard(g, id); c == nil || c.ChosenOption != "red Goblin" {
		t.Errorf("chosen option %+v, want red Goblin", c)
	}
}

func TestD099SavageThallidSporesSaprolingsAndRegeneration(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	thallid := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Savage Thallid", OracleID: d099Savage,
		TypeLine: "Creature — Fungus", Power: 5, Toughness: 2, Counters: map[string]int{"spore": 3}})
	if err := effectstest.InvB1Activate(g, me.ID, thallid, 0); err != nil {
		t.Fatalf("saproling: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var sap uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Saproling" {
			sap = c.InstanceID
		}
	}
	if sap == uuid.Nil {
		t.Fatal("no Saproling token")
	}
	if got := effectstest.FindTestCard(g, thallid).Counters["spore"]; got != 0 {
		t.Errorf("%d spore counters left, want 0", got)
	}
	// Sacrificing the Saproling regenerates the Fungus.
	if err := g.ActivateCatalogAbility(me.ID, thallid, 1, game.ActivateAbilityParams{Strict: true,
		SacrificeIDs: []uuid.UUID{sap}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: thallid}}}); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(sap) {
		t.Error("the Saproling was not sacrificed")
	}
	// A creature that is not a Fungus is not a legal target.
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	sap2 := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Saproling", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	if err := g.ActivateCatalogAbility(me.ID, thallid, 1, game.ActivateAbilityParams{Strict: true,
		SacrificeIDs: []uuid.UUID{sap2}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Error("regenerated a non-Fungus")
	}
}

func TestD099SavageThallidGainsASporeCounterEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	thallid := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Savage Thallid", d099Savage, "Creature — Fungus", 5, 2))
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.FindTestCard(g, thallid).Counters["spore"]; got != 1 {
		t.Errorf("%d spore counters, want 1", got)
	}
}

func TestD099ScrybRangerUntapsOncePerTurnForAForest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ranger := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Scryb Ranger", d099Scryb, "Creature — Faerie Ranger", 1, 1))
	f1 := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Forest", "", "Basic Land — Forest", 0, 0))
	f2 := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Forest", "", "Basic Land — Forest", 0, 0))
	tapped := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Tapped Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Tapped: true})
	target := []game.TargetRef{{Kind: game.TargetCard, ID: tapped}}
	if err := g.ActivateCatalogAbility(me.ID, ranger, 0, game.ActivateAbilityParams{Strict: true, ReturnIDs: []uuid.UUID{f1}, Targets: target}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindTestCard(g, tapped); c == nil || c.Tapped {
		t.Error("the creature was not untapped")
	}
	if !me.Hand.Contains(f1) {
		t.Error("the Forest did not return to its owner's hand")
	}
	if err := g.ActivateCatalogAbility(me.ID, ranger, 0, game.ActivateAbilityParams{Strict: true, ReturnIDs: []uuid.UUID{f2}, Targets: target}); err == nil {
		t.Error("activated a second time in one turn")
	}
}

func TestD099ScrybRangerKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ranger := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Scryb Ranger", d099Scryb, "Creature — Faerie Ranger", 1, 1))
	for _, kw := range []string{"flying", "flash"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, ranger, kw) {
			t.Errorf("no %s", kw)
		}
	}
	if got := effectstest.ProtectionsOn(t, g, ranger); !effectstest.HasString(got, "blue") {
		t.Errorf("protections %q, want blue", got)
	}
}

func TestD099SkitteringMonstrositeIsSacrificedWhenYouCastACreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mon := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Skittering Monstrosity", d099Skitter, "Creature — Horror", 5, 5))
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Rock", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(mon) {
		t.Fatal("a noncreature spell sacrificed it")
	}
	bear := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mon) {
		t.Error("casting a creature spell did not sacrifice it")
	}
}

func TestD099SengirNosferatuBatBringsItBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	nos := effectstest.ApaPush(g, me.ID, me.ID, effectstest.StCard("Sengir Nosferatu", "2efdfcae-c3ad-4c6b-8a60-45a203bd14c6", "Creature — Vampire", 4, 4))
	effectstest.FillPool(me, 1)
	effectstest.FillPoolColored(me, "B", 1)
	if err := effectstest.InvB1Activate(g, me.ID, nos, 0); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(nos) || !effectstest.InExile(g, nos) {
		t.Fatal("the Nosferatu is not exiled as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	var bat uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Bat" {
			bat = c.InstanceID
		}
	}
	if bat == uuid.Nil {
		t.Fatal("no Bat token")
	}
	if p, th := effectstest.PtOf(t, g, bat); p != 1 || th != 2 {
		t.Errorf("the Bat is %d/%d, want 1/2", p, th)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bat, "flying") {
		t.Error("the Bat has no flying")
	}
	effectstest.FillPool(me, 1)
	effectstest.FillPoolColored(me, "B", 1)
	if err := effectstest.InvB1Activate(g, me.ID, bat, 0); err != nil {
		t.Fatalf("the Bat's ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bat) {
		t.Error("the Bat was not sacrificed")
	}
	back := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Sengir Nosferatu" && c.Controller == me.ID {
			back = true
		}
	}
	if !back {
		t.Error("the exiled Sengir Nosferatu did not return to the battlefield")
	}
	if effectstest.InExile(g, nos) {
		t.Error("it is still in exile")
	}
}
