package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam7_09_f154_test.go — gap7 batch f154 (#6479): the Unstable hosts
// Eager Beaver, Feisty Stegosaurus, Gnome-Made Engine and Labro Bot, and the
// augments Half-Kitten, Half-; Half-Orc, Half-; Half-Shark, Half-; Monkey-;
// Multi-Headed and Ninja, driven through the engine on the S7-09 seam. Gnome-
// Made Engine is the host the augments are combined with: its enters effect
// makes a Gnome, so each combined trigger is seen as a token.

const (
	f154Beaver    = "551023a7-9db3-4204-ac64-5847adbafe79"
	f154Stego     = "a693ec4c-14cf-4ad8-b58f-d21936bd72cb"
	f154Engine    = "50e6558d-5a70-4c12-9c3e-a9657ef26222"
	f154Kitten    = "d7e6fdc7-5c08-4832-9cf9-4e697db7eb4a"
	f154Orc       = "7b3b5be0-8bec-43c9-bd61-39fd92e0d705"
	f154Shark     = "804941b4-86ef-4c3c-9a08-bf3cac231cc1"
	f154Labro     = "085db4e5-74a0-494d-8cc3-4ec4c64cea6e"
	f154Monkey    = "8937f17f-f052-416a-b5d4-b91b9f0793c9"
	f154Multi     = "8c1ca49b-8161-44d0-b4fc-a26a37e10c4a"
	f154NinjaCard = "2a857df5-c3d8-4d95-bb2f-087d8aa6f478"
)

func TestF154CardsAreFull(t *testing.T) {
	hosts := map[string]string{f154Beaver: "Eager Beaver", f154Stego: "Feisty Stegosaurus", f154Engine: "Gnome-Made Engine", f154Labro: "Labro Bot"}
	augments := map[string]string{
		f154Kitten: "Half-Kitten, Half-", f154Orc: "Half-Orc, Half-", f154Shark: "Half-Shark, Half-",
		f154Monkey: "Monkey-", f154Multi: "Multi-Headed", f154NinjaCard: "Ninja",
	}
	for oracle, name := range hosts {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
			continue
		}
		if len(spec.Triggered) != 1 || !spec.Triggered[0].HostEffect {
			t.Errorf("%s: one host enters trigger, got %+v", name, spec.Triggered)
		}
	}
	for oracle, name := range augments {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
			continue
		}
		if spec.AugmentTrigger == nil || spec.AugmentText == "" || len(spec.Activated) != 1 {
			t.Errorf("%s: an augment condition and one activated ability", name)
			continue
		}
		a := spec.Activated[0]
		if len(a.Zones) != 1 || a.Zones[0] != game.ZoneHand || !a.Cost.RevealThis {
			t.Errorf("%s: augment works from the hand, revealing the card: %+v", name, a)
		}
		if want := name != "Ninja"; a.SorcerySpeed != want {
			t.Errorf("%s: sorcery speed %v, want %v", name, a.SorcerySpeed, want)
		}
	}
}

func f154EngineCard() game.Card {
	return s709Host("Gnome-Made Engine", "Host Artifact Creature — Construct", "{4}", f154Engine, nil, 2, 2)
}

func f154Gnomes(g *game.Game, p *game.Player) int {
	return effectstest.TokensNamedControlledBy(g, "Gnome", p.ID)
}

// f154Run passes priority until the stack, the trigger queue and the prompts
// are empty, choosing `target` for a target prompt and "yes" for a may.
func f154Run(t *testing.T, g *game.Game, me *game.Player, target uuid.UUID) {
	t.Helper()
	for i := 0; i < 40; i++ {
		if target != uuid.Nil {
			effectstest.AnswerPickTargetIfOpen(t, g, target)
		}
		if effectstest.LatestConfirmFor(g, me.ID) != nil {
			effectstest.AnswerMayChoice(t, g, me.ID, true)
		}
		if effectstest.OwedMays(g, me.ID) > 0 {
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		}
		s709DiscardIfAsked(t, g, me.ID)
		if len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 && len(g.PendingChoices) == 0 {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the table never settled")
}

// augmentEngine puts the augment `card` in hand, an Engine on the
// battlefield, and combines them.
func f154Combined(t *testing.T, g *game.Game, me *game.Player, name, typeLine, oracle, color string, p, tt int, mana []string, kw ...string) (uuid.UUID, uuid.UUID) {
	t.Helper()
	engine := s709OnBattlefield(g, me.ID, f154EngineCard())
	aug := s709AugmentInHand(me, name, typeLine, oracle, color, p, tt, kw...)
	s709Give(g, me, mana...)
	s709Augment(t, g, me, aug, engine)
	return engine, aug
}

func TestF154GnomeMadeEngineMakesAGnome(t *testing.T) {
	g, me, _ := s709Table(t)
	s709Give(g, me, "C", "C", "C", "C")
	effectstest.CastFromHand(t, g, f154EngineCard(), game.CastSpellParams{Strict: true})
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 1 {
		t.Fatalf("Gnome tokens: %d, want 1", n)
	}
}

func TestF154EagerBeaverMayUntapAPermanent(t *testing.T) {
	g, me, _ := s709Table(t)
	land := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, land).Tapped = true })
	s709Give(g, me, "G", "G", "G")
	effectstest.CastFromHand(t, g, s709Host("Eager Beaver", "Host Creature — Beaver", "{2}{G}", f154Beaver, []string{"G"}, 3, 2), game.CastSpellParams{Strict: true})
	f154Run(t, g, me, land)
	if c := effectstest.FindBattlefieldCardForTest(g, land); c == nil || c.Tapped {
		t.Fatalf("the tapped Forest should have untapped: %+v", c)
	}
}

func TestF154FeistyStegosaurusDealsTheRollToAnOpponentCreature(t *testing.T) {
	g, me, opp := s709Table(t)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 9, 9)
	theirs := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 20)
	s709Give(g, me, "R", "R", "R", "R", "R")
	effectstest.CastFromHand(t, g, s709Host("Feisty Stegosaurus", "Host Creature — Dinosaur", "{4}{R}", f154Stego, []string{"R"}, 2, 1), game.CastSpellParams{Strict: true})
	// Only an opponent's creature may be chosen.
	f154Run(t, g, me, theirs)
	c := effectstest.FindBattlefieldCardForTest(g, theirs)
	if c == nil || c.DamageMarked < 1 || c.DamageMarked > 6 {
		t.Fatalf("damage equal to a d6, got %+v", c)
	}
	if m := effectstest.FindBattlefieldCardForTest(g, mine); m.DamageMarked != 0 {
		t.Fatalf("my own creature took %d", m.DamageMarked)
	}
}

func TestF154LabroBotReturnsAHostOrAugmentCard(t *testing.T) {
	g, me, _ := s709Table(t)
	host := uuid.New()
	monkey := uuid.New()
	plain := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: host, Name: "Gnome-Made Engine", TypeLine: "Host Artifact Creature — Construct", OracleID: f154Engine, Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: monkey, Name: "Monkey-", TypeLine: "Creature — Monkey", OracleID: f154Monkey, Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: plain, Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	})
	s709Give(g, me, "C", "C", "C", "C", "C")
	labro := s709Host("Labro Bot", "Host Artifact Creature — Dog", "{5}", f154Labro, nil, 3, 3)
	effectstest.CastFromHand(t, g, labro, game.CastSpellParams{Strict: true})
	f154Run(t, g, me, monkey)
	if !me.Hand.Contains(monkey) || me.Graveyard.Contains(monkey) {
		t.Fatalf("the augment card should be back in hand")
	}
	if !me.Graveyard.Contains(plain) || !me.Graveyard.Contains(host) {
		t.Fatalf("nothing else moves")
	}
}

func TestF154HalfKittenWhenYouAreDealtDamage(t *testing.T) {
	g, me, opp := s709Table(t)
	engine, _ := f154Combined(t, g, me, "Half-Kitten, Half-", "Creature — Cat", f154Kitten, "W", 1, 2, []string{"W", "W", "W"})
	c := effectstest.FindBattlefieldCardForTest(g, engine)
	if c.Name != "Half-Kitten, Half-Gnome-Made Engine" || c.CurrentPower() != 3 || c.CurrentToughness() != 4 {
		t.Fatalf("combined: %q %d/%d", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	// Damage to an opponent does nothing; damage to me makes a Gnome.
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(engine, opp.ID, 2) })
	g.RunStateChecksForTest()
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 0 {
		t.Fatalf("damage to an opponent made %d Gnomes", n)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(engine, me.ID, 2) })
	g.RunStateChecksForTest()
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 1 {
		t.Fatalf("damage to me: %d Gnomes, want 1", n)
	}
}

// Damage from two sources at one time is one "you're dealt damage" (#9065).
func TestF154HalfKittenTriggersOnceForDamageDealtTogether(t *testing.T) {
	g, me, opp := s709Table(t)
	engine, _ := f154Combined(t, g, me, "Half-Kitten, Half-", "Creature — Cat", f154Kitten, "W", 1, 2, []string{"W", "W", "W"})
	theirs := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		_ = g.DamageInstanceForEffect(func() error {
			_ = g.DealDamageToPlayerForEffect(theirs, me.ID, 2)
			return g.DealDamageToPlayerForEffect(engine, me.ID, 1)
		})
	})
	g.RunStateChecksForTest()
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 1 {
		t.Fatalf("%d Gnomes, want 1", n)
	}
}

func TestF154HalfOrcAtTheEndStepIfAnOpponentWasDealtDamage(t *testing.T) {
	g, me, opp := s709Table(t)
	engine, _ := f154Combined(t, g, me, "Half-Orc, Half-", "Creature — Orc Warrior", f154Orc, "R", 3, 1, []string{"R", "R", "R"}, "trample")
	c := effectstest.FindBattlefieldCardForTest(g, engine)
	if c.Name != "Half-Orc, Half-Gnome-Made Engine" || c.CurrentPower() != 5 || c.CurrentToughness() != 3 || !game.HasKeyword(c, "trample") {
		t.Fatalf("combined: %q %d/%d %v", c.Name, c.CurrentPower(), c.CurrentToughness(), c.Keywords)
	}
	effectstest.AdvanceToEndStep(t, g)
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 0 {
		t.Fatalf("no opponent was dealt damage, yet %d Gnomes", n)
	}

	// A second turn: the opponent is dealt damage first.
	g2, me2, opp2 := s709Table(t)
	engine2, _ := f154Combined(t, g2, me2, "Half-Orc, Half-", "Creature — Orc Warrior", f154Orc, "R", 3, 1, []string{"R", "R", "R"}, "trample")
	g2.WithWriteLock(func() { _ = g2.DealDamageToPlayerForEffect(engine2, opp2.ID, 1) })
	_ = opp
	effectstest.AdvanceToEndStep(t, g2)
	f154Run(t, g2, me2, uuid.Nil)
	if n := f154Gnomes(g2, me2); n != 1 {
		t.Fatalf("an opponent was dealt damage: %d Gnomes, want 1", n)
	}
}

func TestF154HalfSharkAtYourUpkeep(t *testing.T) {
	g, me, _ := s709Table(t)
	engine, _ := f154Combined(t, g, me, "Half-Shark, Half-", "Creature — Shark", f154Shark, "U", 3, 3, []string{"U", "U", "U", "U", "U", "U"})
	c := effectstest.FindBattlefieldCardForTest(g, engine)
	if c.CurrentPower() != 5 || c.CurrentToughness() != 5 {
		t.Fatalf("combined: %d/%d", c.CurrentPower(), c.CurrentToughness())
	}
	// Another player's upkeep does nothing; mine, next turn, does.
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 0 {
		t.Fatalf("an opponent's upkeep made %d Gnomes", n)
	}
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 1 {
		t.Fatalf("my upkeep: %d Gnomes, want 1", n)
	}
}

func TestF154MonkeyWhenANontokenCreatureYouControlDies(t *testing.T) {
	g, me, opp := s709Table(t)
	engine, _ := f154Combined(t, g, me, "Monkey-", "Creature — Monkey", f154Monkey, "G", 2, 2, []string{"G", "G", "G"})
	c := effectstest.FindBattlefieldCardForTest(g, engine)
	if c.Name != "Monkey-Gnome-Made Engine" || c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
		t.Fatalf("combined: %q %d/%d", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	oppBear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(oppBear) })
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 0 {
		t.Fatalf("an opponent's creature died: %d Gnomes", n)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 1 {
		t.Fatalf("my nontoken creature died: %d Gnomes, want 1", n)
	}
	// A token dying is not enough.
	var gnome uuid.UUID
	for _, p := range g.Battlefield.Cards {
		if p.Name == "Gnome" && p.Controller == me.ID {
			gnome = p.InstanceID
		}
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(gnome) })
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 0 {
		t.Fatalf("a token died and made a Gnome: %d", n)
	}
}

func TestF154MultiHeadedAtTheEndStepIfYouRolledADie(t *testing.T) {
	g, me, _ := s709Table(t)
	engine, _ := f154Combined(t, g, me, "Multi-Headed", "Creature — Hydra", f154Multi, "G", 4, 4, []string{"G", "G", "G", "G", "G"})
	c := effectstest.FindBattlefieldCardForTest(g, engine)
	if c.Name != "Multi-HeadedGnome-Made Engine" || c.CurrentPower() != 6 || c.CurrentToughness() != 6 {
		t.Fatalf("combined: %q %d/%d", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	effectstest.AdvanceToEndStep(t, g)
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 0 {
		t.Fatalf("no die was rolled, yet %d Gnomes", n)
	}

	g2, me2, _ := s709Table(t)
	f154Combined(t, g2, me2, "Multi-Headed", "Creature — Hydra", f154Multi, "G", 4, 4, []string{"G", "G", "G", "G", "G"})
	g2.WithWriteLock(func() {
		if _, err := g2.RollDiceForEffect(game.RandomDraw{Player: me2.ID}, 6, 1); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
	effectstest.AdvanceToEndStep(t, g2)
	f154Run(t, g2, me2, uuid.Nil)
	if n := f154Gnomes(g2, me2); n != 1 {
		t.Fatalf("a die was rolled: %d Gnomes, want 1", n)
	}
}

func TestF154NinjaAugmentsAtInstantSpeedAndTriggersOnCombatDamage(t *testing.T) {
	g, me, opp := s709Table(t)
	engine := s709OnBattlefield(g, me.ID, f154EngineCard())
	ninja := s709AugmentInHand(me, "Ninja", "Creature — Ninja", f154NinjaCard, "B", 1, 0)
	// A sorcery-speed augment is refused outside the main phase; Ninja's is
	// not, so it can be activated in the beginning of combat.
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	s709Give(g, me, "B", "B", "B")
	s709Augment(t, g, me, ninja, engine)
	c := effectstest.FindBattlefieldCardForTest(g, engine)
	if c.Name != "NinjaGnome-Made Engine" || c.CurrentPower() != 3 || c.CurrentToughness() != 2 {
		t.Fatalf("combined: %q %d/%d", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	// Combat damage to a player makes a Gnome; to another creature's
	// controller by something else does not.
	effectstest.DealCombatDamageToPlayer(g, engine, opp.ID, 3)
	f154Run(t, g, me, uuid.Nil)
	if n := f154Gnomes(g, me); n != 1 {
		t.Fatalf("combat damage to a player: %d Gnomes, want 1", n)
	}
}
