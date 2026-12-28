package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b877_cards_test.go — Legends instants and sorceries, S82 OLD batch
// 877 (#5639), played through the real catalog entries.

const (
	o877DwarvenSong      = "29b7a220-cfcf-4b44-a5fb-737fd47d46cb"
	o877Visions          = "448fa4e3-7269-446b-8089-675bc1bff5f9"
	o877TouchOfDarkness  = "73648693-c67f-454b-83e2-1d1787437a2a"
	o877PartWater        = "8d51d448-14a6-4125-aa80-159ed6afbd03"
	o877SylvanParadise   = "91693cad-3233-440a-b2f0-fe4d8b17ed42"
	o877Eureka           = "917f2b4b-79ec-4ded-b4c8-cbcf363cb23b"
	o877Teleport         = "9efcf3d1-a0be-4a34-90c6-85a46b48fb83"
	o877Juxtapose        = "a52ccb40-e950-4cd0-93ab-50daa52b03f3"
	o877SeaKingsBlessing = "e6ea475e-61ba-487b-b7e9-683845a90b73"
	o877HeavensGate      = "fafdba94-51cd-413c-82f3-eb294825c6ca"
	o877Disharmony       = "fc4f1aa1-e252-4454-9ad9-d41682dff13b"
)

func o877Cast(g *game.Game, caster *game.Player, name, typeLine, oracle string, params game.CastSpellParams) error {
	id := uuid.New()
	caster.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Owner: caster.ID, Controller: caster.ID})
	return g.CastSpell(caster.ID, id, params)
}

func TestS82OldB877CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		o877DwarvenSong: "Dwarven Song", o877Visions: "Visions", o877TouchOfDarkness: "Touch of Darkness",
		o877PartWater: "Part Water", o877SylvanParadise: "Sylvan Paradise", o877Eureka: "Eureka",
		o877Teleport: "Teleport", o877Juxtapose: "Juxtapose", o877SeaKingsBlessing: "Sea Kings' Blessing",
		o877HeavensGate: "Heaven's Gate", o877Disharmony: "Disharmony",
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

func TestS82OldB877ColourInstantsRecolourEveryTarget(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, color string
	}{
		{"Dwarven Song", o877DwarvenSong, "R"},
		{"Sea Kings' Blessing", o877SeaKingsBlessing, "U"},
		{"Heaven's Gate", o877HeavensGate, "W"},
		{"Touch of Darkness", o877TouchOfDarkness, "B"},
		{"Sylvan Paradise", o877SylvanParadise, "G"},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		a := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Old Hue", TypeLine: "Creature — Bear",
			Colors: []string{"R", "G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		b := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Colourless", TypeLine: "Creature — Golem",
			Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
		if err := o877Cast(g, me, tc.name, "Instant", tc.oracle, game.CastSpellParams{Strict: true}); err == nil {
			t.Errorf("%s: cast with no target", tc.name)
		}
		effectstest.FloatMana(t, g, me, "{W}{U}{B}{R}{G}")
		if err := o877Cast(g, me, tc.name, "Instant", tc.oracle, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(a, b)}); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range []uuid.UUID{a, b} {
			c, _ := g.LookupCardForEffect(id)
			for _, other := range []string{"W", "U", "B", "R", "G"} {
				if c.HasColor(other) != (other == tc.color) {
					t.Errorf("%s: HasColor(%s) = %v, want only %s", tc.name, other, c.HasColor(other), tc.color)
				}
			}
		}
		effectstest.AdvanceTo(t, g, game.StepCleanup)
		effectstest.DiscardIfOwed(t, g)
		if c, _ := g.LookupCardForEffect(a); !c.HasColor("R") || !c.HasColor("G") {
			t.Errorf("%s: the creature did not get its colours back at end of turn", tc.name)
		}
	}
}

func TestS82OldB877TeleportOnlyInTheDeclareAttackersStepAndTheTargetIsUnblockable(t *testing.T) {
	g, me, opp, atks := effectstest.BcCombat(t, 1)
	wall := effectstest.PushMonster(g, opp.ID, "Wall", "", 0, 6)
	effectstest.FloatMana(t, g, me, "{U}{U}{U}")
	if err := o877Cast(g, me, "Teleport", "Instant", o877Teleport, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(atks[0])}); err == nil {
		t.Fatal("Teleport was cast in the beginning of combat step")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(atks[0], opp.ID); err != nil {
		t.Fatal(err)
	}
	if err := o877Cast(g, me, "Teleport", "Instant", o877Teleport, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(atks[0])}); err != nil {
		t.Fatalf("Teleport in the declare attackers step: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := effectstest.MbBlock(g, wall, atks[0]); err == nil {
		t.Error("the Teleported creature was blocked")
	}
}

func TestS82OldB877VisionsLooksAtFiveAndMayShuffle(t *testing.T) {
	for _, shuffle := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.GsSetLibrary(opp, func() []game.Card {
			var cs []game.Card
			for i := 0; i < 7; i++ {
				cs = append(cs, game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Land", Owner: opp.ID, Controller: opp.ID})
			}
			return cs
		}()...)
		effectstest.FloatMana(t, g, me, "{W}")
		effectstest.CastCatalogSpell(t, g, "Visions", "Sorcery", o877Visions, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.LibraryKnownTo(opp, me.ID); got != 5 {
			t.Fatalf("looked at %d cards, want 5", got)
		}
		effectstest.AnswerConfirmFor(t, g, me, shuffle)
		effectstest.PassPriorityAroundTable(t, g)
		want := 5
		if shuffle {
			want = 0
		}
		if got := effectstest.LibraryKnownTo(opp, me.ID); got != want {
			t.Errorf("shuffle=%v: %d cards still known, want %d", shuffle, got, want)
		}
	}
}

func TestS82OldB877PartWaterGivesIslandwalkToExactlyXCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, me.ID, "C", "Creature — Bear", 2, 2)
	effectstest.FloatMana(t, g, me, "{U}{U}{U}{U}{U}")
	if err := o877Cast(g, me, "Part Water", "Sorcery", o877PartWater, game.CastSpellParams{Strict: true, XValue: 2, Targets: effectstest.CardRefs(a)}); err == nil {
		t.Fatal("X of 2 was cast with one target")
	}
	for g.Turn.Step != game.StepPrecombatMain {
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	}
	if err := o877Cast(g, me, "Part Water", "Sorcery", o877PartWater, game.CastSpellParams{Strict: true, XValue: 2, Targets: effectstest.CardRefs(a, b)}); err != nil {
		t.Fatalf("Part Water: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]bool{a: true, b: true, c: false} {
		if got := effectstest.P1g2HasKeyword(g, id, "islandwalk"); got != want {
			t.Errorf("islandwalk = %v, want %v", got, want)
		}
	}
}

func TestS82OldB877DisharmonyStealsAnAttackerUntilEndOfTurn(t *testing.T) {
	g, me, opp, atks := effectstest.BcCombat(t, 1)
	effectstest.FloatMana(t, g, opp, "{R}{R}{R}")
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(atks[0], opp.ID); err != nil {
		t.Fatal(err)
	}
	if err := o877Cast(g, opp, "Disharmony", "Instant", o877Disharmony, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(atks[0])}); err != nil {
		t.Fatalf("Disharmony: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := g.LookupCardForEffect(atks[0])
	if c.Controller != opp.ID || c.AttackingTarget != uuid.Nil || c.Tapped {
		t.Errorf("controller %v attacking %v tapped %v, want the opponent's, out of combat and untapped", c.Controller, c.AttackingTarget, c.Tapped)
	}
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.DiscardIfOwed(t, g)
	if c, _ := g.LookupCardForEffect(atks[0]); c.Controller != me.ID {
		t.Error("the creature did not come back at end of turn")
	}
	// Refused outside combat.
	g2 := effectstest.NewCatalogGame(t)
	bear := effectstest.B12Creature(g2, g2.Seats[1].ID, "Bear", "Creature — Bear", 2, 2)
	if err := o877Cast(g2, g2.Seats[0], "Disharmony", "Instant", o877Disharmony, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("Disharmony was cast outside combat at a non-attacker")
	}
}

func TestS82OldB877EurekaRepeatsRoundsUntilNobodyPuts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hand := func(p *game.Player, name, typeLine string) uuid.UUID {
		id := uuid.New()
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
		return id
	}
	m1, m2 := hand(me, "My Relic", "Artifact"), hand(me, "My Idol", "Enchantment")
	o1 := hand(opp, "Their Bear", "Creature — Bear")
	spell := hand(opp, "Their Bolt", "Instant")
	effectstest.FloatMana(t, g, me, "{G}{G}{G}{G}")
	effectstest.CastCatalogSpell(t, g, "Eureka", "Sorcery", o877Eureka, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// Round 1: me, then the opponent.
	p := effectstest.Cmdr2WaitForChooseCards(t, g, me.ID)
	if len(p.ChooseCards) != 2 {
		t.Fatalf("offered %d cards, want my two permanents", len(p.ChooseCards))
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{m1}); err != nil {
		t.Fatal(err)
	}
	p = effectstest.Cmdr2WaitForChooseCards(t, g, opp.ID)
	if len(p.ChooseCards) != 1 || p.ChooseCards[0] != o1 {
		t.Fatalf("the opponent was offered %v, want only the creature (not the instant %v)", p.ChooseCards, spell)
	}
	if err := g.ResolveChooseCards(p.ID, opp.ID, []uuid.UUID{o1}); err != nil {
		t.Fatal(err)
	}
	if !g.Battlefield.Contains(m1) || !g.Battlefield.Contains(o1) {
		t.Fatal("the round's picks are not on the battlefield")
	}
	// Round 2: cards were put, so they are asked again; I decline, the opponent
	// has nothing to put, so the spell ends.
	p = effectstest.Cmdr2WaitForChooseCards(t, g, me.ID)
	if len(p.ChooseCards) != 1 || p.ChooseCards[0] != m2 {
		t.Fatalf("round two offered %v, want only %v", p.ChooseCards, m2)
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, nil); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID) != nil {
		t.Error("asked again after a round with no card put")
	}
	if g.Battlefield.Contains(m2) || g.Battlefield.Contains(spell) {
		t.Error("a declined card or the instant entered")
	}
}

func TestS82OldB877JuxtaposeExchangesTheGreatestCreatureThenArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	perm := func(owner uuid.UUID, name, typeLine, cost string) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine,
			ManaCost: cost, Power: 1, Toughness: 1, Owner: owner, Controller: owner})
	}
	myBig, mySmall := perm(me.ID, "My Big", "Creature — Giant", "{3}{G}"), perm(me.ID, "My Small", "Creature — Elf", "{G}")
	theirA, theirB := perm(opp.ID, "Their A", "Creature — Bear", "{1}{G}"), perm(opp.ID, "Their B", "Creature — Bear", "{1}{R}")
	theirRelic := perm(opp.ID, "Their Relic", "Artifact", "{2}")
	effectstest.FloatMana(t, g, me, "{U}{U}{U}{U}")
	effectstest.CastCatalogSpell(t, g, "Juxtapose", "Sorcery", o877Juxtapose, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	// The opponent's two creatures tie, so they choose which one is swapped.
	p := effectstest.Cmdr2WaitForChooseCards(t, g, opp.ID)
	if len(p.ChooseCards) != 2 {
		t.Fatalf("offered %d tied creatures, want 2", len(p.ChooseCards))
	}
	if err := g.ResolveChooseCards(p.ID, opp.ID, []uuid.UUID{theirB}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	owner := func(id uuid.UUID) uuid.UUID { c, _ := g.LookupCardForEffect(id); return c.Controller }
	if owner(myBig) != opp.ID || owner(theirB) != me.ID {
		t.Errorf("the greatest creatures did not swap: big %v, B %v", owner(myBig), owner(theirB))
	}
	if owner(mySmall) != me.ID || owner(theirA) != opp.ID {
		t.Error("a creature that was not the greatest changed hands")
	}
	if owner(theirRelic) != opp.ID {
		t.Error("the artifact moved although I control none")
	}
}
