package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d090_cards_test.go — S82 gap batch d090 (#5594): Future Sight.
// Every test plays the real catalog entry through the engine.

const (
	d090Revivalist = "f62b38d5-0bf9-4805-814a-d15689114817"
	d090Riftwurm   = "a71448ce-8d57-418e-b862-bd526726074d"
	d090Strobe     = "2097ac9e-0f9b-4cd0-8537-2518195e4549"
	d090Saltskit   = "831e9f71-9664-4dbb-94f5-935d7cf95d77"
	d090Censer     = "e980e565-2612-467e-aff1-e0a9ec1b80e9"
	d090SecondWind = "1d8569c1-0b10-40a7-9a87-38571a782dd9"
	d090Marrow     = "a5a2d17d-5759-46fb-8e44-694bd3b72f5d"
	d090SandMage   = "3afe854a-7daa-4745-a5d9-04879e5d940a"
	d090Exhumer    = "4ed9bccf-c655-426e-8192-65beab830fcd"
)

func TestS82OldD090EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d090Revivalist: "Ramosian Revivalist", d090Riftwurm: "Ravaging Riftwurm", d090Strobe: "Reality Strobe",
		d090Saltskit: "Saltskitter", d090Censer: "Samite Censer-Bearer", d090SecondWind: "Second Wind",
		d090Marrow: "Shapeshifter's Marrow", d090SandMage: "Shivan Sand-Mage", d090Exhumer: "Skirk Ridge Exhumer",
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

func d090Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func d090Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

func d090Attach(g *game.Game, owner uuid.UUID, name, oracle string, host uuid.UUID) uuid.UUID {
	aura := effectstest.PushCatalogPermanent(g, owner, name, "Enchantment — Aura", oracle, false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, aura).AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
	})
	return aura
}

func d090PickMode(t *testing.T, g *game.Game, me uuid.UUID, mode int) {
	t.Helper()
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me)
	if c == nil {
		t.Fatalf("no mode_pick prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveModePick(c.ID, me, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick(%d): %v", mode, err)
	}
}

func TestS82OldD090RevivalistReturnsOnlyARebelPermanentCardOfManaValueFiveOrLess(t *testing.T) {
	g, me, _ := d090Table(t)
	rev := effectstest.PushCatalogPermanent(g, me.ID, "Ramosian Revivalist", "Creature — Human Rebel Cleric", d090Revivalist, false)
	rebel := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: rebel, Name: "Test Rebel", TypeLine: "Creature — Human Rebel", ManaCost: "{3}{W}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	big := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: big, Name: "Big Rebel", TypeLine: "Creature — Human Rebel", ManaCost: "{5}{W}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	other := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: other, Name: "Test Elf", TypeLine: "Creature — Elf", ManaCost: "{1}{G}", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	d090Give(g, me, "C", "C", "C", "C", "C", "C")
	for _, bad := range []uuid.UUID{big, other} {
		if err := g.ActivateCatalogAbility(me.ID, rev, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bad)}); err == nil {
			t.Fatal("targeted a card that is not a Rebel of mana value 5 or less")
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, rev, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(rebel)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(rebel) {
		t.Error("the Rebel did not return to the battlefield")
	}
}

func d090CastRiftwurm(t *testing.T, kicked bool) int {
	t.Helper()
	g, me, _ := d090Table(t)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Ravaging Riftwurm", TypeLine: "Creature — Wurm", OracleID: d090Riftwurm, Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID})
	params := game.CastSpellParams{}
	if kicked {
		d090Give(g, me, "C", "C", "C", "C")
		params.OptionalCosts = []int{0}
	}
	if err := g.CastSpell(me.ID, id, params); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return effects.CounterCountOn(g, id, game.CounterTime)
}

func TestS82OldD090RiftwurmEntersWithTwoTimeCountersOrFiveWhenKicked(t *testing.T) {
	if got := d090CastRiftwurm(t, false); got != 2 {
		t.Errorf("unkicked: %d time counters, want 2", got)
	}
	if got := d090CastRiftwurm(t, true); got != 5 {
		t.Errorf("kicked: %d time counters, want 5", got)
	}
}

func TestS82OldD090RealityStrobeBouncesThenExilesItselfWithThreeTimeCounters(t *testing.T) {
	g, me, opp := d090Table(t)
	target := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	strobe := effectstest.CastCatalogSpell(t, g, "Reality Strobe", "Sorcery", d090Strobe, effectstest.CardRefs(target))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(target) || !opp.Hand.Contains(target) {
		t.Error("the target was not returned to its owner's hand")
	}
	if got := effects.CounterCountOn(g, strobe, game.CounterTime); got != 3 {
		t.Errorf("%d time counters on Reality Strobe, want 3", got)
	}
	if me.Graveyard.Contains(strobe) {
		t.Error("Reality Strobe went to the graveyard instead of exile")
	}
}

func TestS82OldD090RealityStrobeSuspendsForThree(t *testing.T) {
	g, me, _ := d090Table(t)
	card := effectstest.HandCardForTest(me, "Reality Strobe", "Sorcery", d090Strobe)
	d090Give(g, me, "U", "C", "C")
	if err := g.PerformSpecialAction(me.ID, card, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if got := effects.CounterCountOn(g, card, game.CounterTime); got != 3 {
		t.Errorf("%d time counters after suspending, want 3", got)
	}
}

func TestS82OldD090SaltskitterExilesItselfWhenAnotherCreatureEntersAndReturnsAtTheEndStep(t *testing.T) {
	g, me, _ := d090Table(t)
	salt := effectstest.PushCatalogPermanent(g, me.ID, "Saltskitter", "Creature — Wurm", d090Saltskit, false)
	g.WithWriteLock(func() { c := effectstest.FindBattlefieldCardForTest(g, salt); c.Power, c.Toughness = 3, 4 })
	effectstest.CastHoldCreature(t, g, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(salt) {
		t.Fatal("Saltskitter stayed on the battlefield when another creature entered")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldByName(g, "Saltskitter") == uuid.Nil {
		t.Error("Saltskitter did not return at the beginning of the next end step")
	}
}

func TestS82OldD090CenserBearerShieldsEachCreatureYouControlFromTheNextDamage(t *testing.T) {
	g, me, _ := d090Table(t)
	censer := effectstest.PushCatalogPermanent(g, me.ID, "Samite Censer-Bearer", "Creature — Human Rebel Cleric", d090Censer, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 9)
	d090Give(g, me, "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, censer, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(censer) {
		t.Error("the Censer-Bearer was not sacrificed")
	}
	effectstest.Pr6Damage(t, g, bear, bear, 3)
	if got := effectstest.Pr6Marked(g, bear); got != 2 {
		t.Errorf("%d damage marked on the shielded creature, want 2 (3 less the prevented 1)", got)
	}
}

func TestS82OldD090SecondWindTapsAndUntapsTheEnchantedCreature(t *testing.T) {
	g, me, opp := d090Table(t)
	host := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	wind := d090Attach(g, me.ID, "Second Wind", d090SecondWind, host)
	if err := g.ActivateCatalogAbility(me.ID, wind, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("tap ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.B16Tapped(t, g, host) {
		t.Fatal("the enchanted creature did not tap")
	}
	effectstest.P1g3Untap(g, wind)
	if err := g.ActivateCatalogAbility(me.ID, wind, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("untap ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, host) {
		t.Error("the enchanted creature did not untap")
	}
}

func TestS82OldD090MarrowBecomesACopyOfARevealedCreatureCard(t *testing.T) {
	g, me, opp := d090Table(t)
	marrow := effectstest.PushCatalogPermanent(g, me.ID, "Shapeshifter's Marrow", "Enchantment", d090Marrow, false)
	top := effectstest.SeedLibraryTop(opp, "Test Bear", "Creature — Bear", "{1}{G}")
	g.WithWriteLock(func() {
		for i := range opp.Library.Cards {
			if opp.Library.Cards[i].InstanceID == top {
				opp.Library.Cards[i].Power, opp.Library.Cards[i].Toughness = 2, 2
			}
		}
	})
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat+1)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(top) {
		t.Error("the revealed creature card did not go to its owner's graveyard")
	}
	if got := effectstest.LayeredCard(t, g, marrow).Name; got != "Test Bear" {
		t.Errorf("the Marrow is %q, want a copy of Test Bear", got)
	}
}

func TestS82OldD090MarrowLeavesANoncreatureCardOnTop(t *testing.T) {
	g, me, opp := d090Table(t)
	marrow := effectstest.PushCatalogPermanent(g, me.ID, "Shapeshifter's Marrow", "Enchantment", d090Marrow, false)
	top := effectstest.SeedLibraryTop(opp, "Test Sorcery", "Sorcery", "{1}{R}")
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat+1)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(top) {
		t.Error("a noncreature card was put into the graveyard")
	}
	if got := effectstest.LayeredCard(t, g, marrow).Name; got != "Shapeshifter's Marrow" {
		t.Errorf("the Marrow became %q", got)
	}
}

func TestS82OldD090SandMageRemovesOrPutsTwoTimeCounters(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode, from int
		want       int
	}{{"remove", 0, 3, 1}, {"put", 1, 1, 3}} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _ := d090Table(t)
			perm := effectstest.B12Creature(g, me.ID, "Doomed", "Creature — Bear", 2, 2)
			g.WithWriteLock(func() {
				effectstest.FindBattlefieldCardForTest(g, perm).Counters = map[string]int{game.CounterTime: tc.from}
			})
			effectstest.CastAndResolveCreature(t, g, "Shivan Sand-Mage", "Creature — Lizard Shaman", d090SandMage)
			d090PickMode(t, g, me.ID, tc.mode)
			effectstest.PickCard(t, g, me.ID, perm)
			effectstest.PassPriorityAroundTable(t, g)
			if got := effects.CounterCountOn(g, perm, game.CounterTime); got != tc.want {
				t.Errorf("%d time counters, want %d", got, tc.want)
			}
		})
	}
}

func TestS82OldD090ExhumerMakesAFesteringGoblinThatShrinksOnDeath(t *testing.T) {
	g, me, opp := d090Table(t)
	ex := effectstest.PushCatalogPermanent(g, me.ID, "Skirk Ridge Exhumer", "Creature — Zombie Spellshaper", d090Exhumer, false)
	victim := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	d090Give(g, me, "B")
	effectstest.B16Activate(t, g, me.ID, ex, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{pitch}})
	effectstest.PassPriorityAroundTable(t, g)
	var goblin uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Festering Goblin" {
				goblin = c.InstanceID
			}
		}
	})
	if goblin == uuid.Nil {
		t.Fatal("no Festering Goblin token")
	}
	if p, tough := effectstest.EffectivePower(t, g, goblin), effectstest.EffectiveToughness(t, g, goblin); p != 1 || tough != 1 {
		t.Errorf("the token is %d/%d, want 1/1", p, tough)
	}
	effectstest.P1Destroy(t, g, goblin)
	effectstest.PassPriorityUntilChoice(t, g)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, victim); p != 1 {
		t.Errorf("the target is %d power, want 1 after -1/-1", p)
	}
}
