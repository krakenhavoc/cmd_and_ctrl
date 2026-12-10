package testsru

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f236_ranks_test.go — the Rank cards of GAP7 batch f236 (S82
// #6479, seam S7-21), each played from its real catalog entry while it
// sits in its owner's command zone, and the Ranks table option dealing
// them from the real catalog.

const (
	rkCaptain   = "e51f49d9-eb81-41dc-bef0-40a733e4061d"
	rkEngineer  = "53247633-94ec-4033-ac3f-a87d154f51b8"
	rkMedical   = "53310037-4e69-46eb-8025-1126a668700f"
	rkNavigator = "0bb7c0fe-985f-4734-ae39-aa33e1a036e0"
	rkSecurity  = "d34d5c46-8c87-4724-b79e-7c950ac91d85"
	// First Officer (Rank) was skipped here and is built by seam S10-04
	// (first_officer_rank_test.go).
	rkFirstOfficer = "6291b9e4-333a-42f5-8d0f-af77f67b8a42"
)

func TestRanksF236AreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		rkCaptain: "Captain (Rank)", rkEngineer: "Chief Engineer (Rank)", rkMedical: "Chief Medical Officer (Rank)",
		rkNavigator: "Navigator (Rank)", rkSecurity: "Head of Security (Rank)",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
	// S10-04: built on owner answer Q23's reading, which its one caveat names.
	if spec, ok := effects.Lookup(rkFirstOfficer); !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 1 {
		t.Errorf("First Officer (Rank): registered %v (%v, caveats %v)", ok, spec.Completeness, spec.Caveats)
	}
}

// rkCatalogRanks is the catalog's Rank cards as the card database would
// serve them, so a table deals from the real pool.
type rkCatalogRanks struct{}

func (rkCatalogRanks) RankCards() []game.Card {
	var out []game.Card
	for _, id := range []string{rkCaptain, rkEngineer, rkMedical, rkNavigator, rkSecurity, rkFirstOfficer} {
		name := "First Officer (Rank)"
		if spec, ok := effects.Lookup(id); ok {
			name = spec.Name
		}
		out = append(out, game.Card{Name: name, TypeLine: "Rank", OracleID: id})
	}
	return out
}

// A four-seat table with the option deals four different catalogued
// ranks; the Chief
// Medical Officer's owner starts at 50 and, when the Captain is dealt,
// its owner chooses who starts and gets a Treasure.
func TestRanksF236TableDealsFromTheCatalog(t *testing.T) {
	prev := game.RankCards
	game.RankCards = rkCatalogRanks{}
	t.Cleanup(func() { game.RankCards = prev })
	for seed := uint64(1); seed <= 6; seed++ {
		g := game.NewGame()
		on := true
		if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Ranks: &on}); err != nil {
			t.Fatalf("UpdateSettings: %v", err)
		}
		for i := 0; i < 4; i++ {
			deck := make([]game.Card, 20)
			for j := range deck {
				deck[j] = game.NewCard("basic-filler", uuid.Nil)
			}
			if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
				t.Fatalf("AddPlayer: %v", err)
			}
		}
		if err := g.Start(rand.New(rand.NewPCG(seed, 7))); err != nil {
			t.Fatalf("Start: %v", err)
		}
		seen := map[string]bool{}
		var captain *game.Player
		for _, p := range g.Seats {
			r, ok := g.RankOf(p.ID)
			if !ok {
				t.Fatalf("seed %d: seat %d has no rank", seed, p.Seat)
			}
			if seen[r.OracleID] {
				t.Fatalf("seed %d: seat %d dealt %s", seed, p.Seat, r.Name)
			}
			seen[r.OracleID] = true
			want := game.StartingLife
			if r.OracleID == rkMedical {
				want = 50
			}
			if p.Life != want {
				t.Errorf("seed %d: %s's owner has %d life, want %d", seed, r.Name, p.Life, want)
			}
			if r.OracleID == rkCaptain {
				captain = p
			}
		}
		if captain == nil {
			if g.OpeningRoll != nil {
				t.Errorf("seed %d: no captain, yet a choice is open", seed)
			}
			continue
		}
		if g.OpeningRoll == nil || g.OpeningRoll.Chooser != captain.Seat {
			t.Fatalf("seed %d: the captain does not choose: %+v", seed, g.OpeningRoll)
		}
		target := g.Seats[(captain.Seat+1)%4]
		if err := g.ChooseStartingPlayer(captain.ID, target.Seat); err != nil {
			t.Fatalf("ChooseStartingPlayer: %v", err)
		}
		if g.StartingSeat != target.Seat {
			t.Errorf("seed %d: starting seat %d, want %d", seed, g.StartingSeat, target.Seat)
		}
		treasures := 0
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Treasure" {
				if c.Controller != captain.ID {
					t.Errorf("seed %d: a Treasure under %v", seed, c.Controller)
				}
				treasures++
			}
		}
		if treasures != 1 {
			t.Errorf("seed %d: %d Treasures, want 1", seed, treasures)
		}
		return
	}
	t.Fatal("no seed in 1..6 dealt the Captain")
}

// Command Codes: {4}, an opponent's creature; it is untapped, has haste
// and can't attack its owner (but can attack someone else); once only; no
// other player may activate it.
func TestRanksF236CaptainCommandCodes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	r := giveRankF236(t, g, me, rkCaptain)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == theirs {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}}
	effectstest.B06AddMana(me, "R", "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, r, 0, params); err == nil {
		t.Fatal("activated for three mana")
	}
	effectstest.B06AddMana(opp, "R", "R", "R", "R")
	if err := g.ActivateCatalogAbility(opp.ID, r, 0, params); err == nil {
		t.Fatal("an opponent activated my rank")
	}
	effectstest.B06AddMana(me, "R")
	effectstest.B16Activate(t, g, me.ID, r, 0, params)
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, theirs)
	if c.Controller != me.ID || c.Tapped {
		t.Fatalf("the creature: controller %v tapped %v; want mine and untapped", c.Controller, c.Tapped)
	}
	if !effectstest.HasEffectiveKeyword(t, g, theirs, "haste") {
		t.Error("the creature lacks haste")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(theirs, opp.ID); err == nil {
		t.Error("the stolen creature attacked its owner")
	}
	if err := g.DeclareAttacker(theirs, other.ID); err != nil {
		t.Errorf("the stolen creature could not attack another player: %v", err)
	}
	// Activate only once.
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "R", "R", "R", "R")
	mine := effectstest.B12Creature(g, opp.ID, "Second Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, r, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: mine}}}); err == nil {
		t.Error("Command Codes was activated twice")
	}
}

// Resuscitation Pack: {5}, at sorcery speed only, once.
func TestRanksF236ChiefMedicalOfficerResuscitationPack(t *testing.T) {
	spec, _ := effects.Lookup(rkMedical)
	if spec.Rank == nil || spec.Rank.StartingLife != 50 {
		t.Fatalf("the starting life is not declared: %+v", spec.Rank)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	r := giveRankF236(t, g, me, rkMedical)
	dead := effectstest.PushGraveyardCardForTest(me, "Big Thing")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == dead {
				me.Graveyard.Cards[i].TypeLine = "Creature — Giant"
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 5, 5
			}
		}
	})
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: dead}}}
	effectstest.AdvanceToMain(t, g)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.B06AddMana(me, "B", "B", "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, r, 0, params); err == nil {
		t.Fatal("activated during combat")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.B06AddMana(me, "B", "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, r, 0, params); err == nil {
		t.Fatal("activated for four mana")
	}
	effectstest.B06AddMana(me, "B")
	effectstest.B16Activate(t, g, me.ID, r, 0, params)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dead) {
		t.Fatal("the creature card did not return")
	}
	second := effectstest.PushGraveyardCardForTest(me, "Other Thing")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == second {
				me.Graveyard.Cards[i].TypeLine = "Creature — Giant"
			}
		}
	})
	effectstest.B06AddMana(me, "B", "B", "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, r, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: second}}}); err == nil {
		t.Error("Resuscitation Pack was activated twice")
	}
}

// Evasive Maneuvers: the first 2 damage to its owner each turn, across
// damage events, and fresh next turn; nobody else's. Hyper Thrusters: a
// flying counter, once.
func TestRanksF236Navigator(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	r := giveRankF236(t, g, me, rkNavigator)
	src := effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Goblin", 1, 1)
	hit := func(p *game.Player, n int) {
		t.Helper()
		g.WithWriteLock(func() {
			if err := g.DealDamageToPlayerForEffect(src, p.ID, n); err != nil {
				t.Fatal(err)
			}
		})
	}
	life := me.Life
	hit(me, 1)
	if me.Life != life {
		t.Fatalf("1 damage: life %d, want %d", me.Life, life)
	}
	hit(me, 3)
	if me.Life != life-2 {
		t.Fatalf("then 3 damage: life %d, want %d (1 of it prevented)", me.Life, life-2)
	}
	hit(me, 2)
	if me.Life != life-4 {
		t.Fatalf("then 2 more: life %d, want %d", me.Life, life-4)
	}
	oppLife := opp.Life
	hit(opp, 2)
	if opp.Life != oppLife-2 {
		t.Errorf("an opponent's damage was prevented")
	}
	// Next turn the shield is fresh.
	seq := g.Turn.Seq
	for i := 0; i < 40 && g.Turn.Seq == seq; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	life = me.Life
	hit(me, 5)
	if me.Life != life-3 {
		t.Errorf("next turn, 5 damage: life %d, want %d", me.Life, life-3)
	}

	// Hyper Thrusters.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	r2 := giveRankF236(t, g2, me2, rkNavigator)
	_ = r
	bear := effectstest.B12Creature(g2, me2.ID, "Bear", "Creature — Bear", 2, 2)
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}
	effectstest.B06AddMana(me2, "U")
	effectstest.B16Activate(t, g2, me2.ID, r2, 0, params)
	effectstest.PassPriorityAroundTable(t, g2)
	c, _ := effectstest.BattlefieldCard(g2, bear)
	if c.Counters[game.CounterFlying] != 1 || !effectstest.HasEffectiveKeyword(t, g2, bear, "flying") {
		t.Errorf("the Bear has %d flying counters", c.Counters[game.CounterFlying])
	}
	effectstest.B06AddMana(me2, "U")
	if err := g2.ActivateCatalogAbility(me2.ID, r2, 0, params); err == nil {
		t.Error("Hyper Thrusters was activated twice")
	}
}

// Watchful Eye: at the beginning of combat on its owner's turn, a
// creature they control gains vigilance; an opponent's creature is not a
// legal target.
func TestRanksF236ChiefEngineerWatchfulEye(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	giveRankF236(t, g, me, rkEngineer)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePickTarget, me.ID)
	if pick == nil {
		t.Fatal("no target prompt for Watchful Eye")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: theirs}); err == nil {
		t.Fatal("an opponent's creature was a legal target")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "vigilance") {
		t.Error("the Bear did not gain vigilance")
	}
}

// Miracle Worker: reveal to the first nonland card, cast it free; the
// lands stay in the library; once.
func TestRanksF236ChiefEngineerMiracleWorker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	r := giveRankF236(t, g, me, rkEngineer)
	effectstest.AdvanceToMain(t, g)
	// Top first.
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Land A", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Land B", TypeLine: "Basic Land — Island"},
		game.Card{Name: "Big Sorcery", TypeLine: "Sorcery", ManaCost: "{7}"},
		game.Card{Name: "Deep Card", TypeLine: "Creature — Bear"},
	)
	effectstest.B06AddMana(me, "G", "G", "G", "G")
	if err := g.ActivateCatalogAbility(me.ID, r, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated for four mana")
	}
	effectstest.B06AddMana(me, "G")
	effectstest.B16Activate(t, g, me.ID, r, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	offer := effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast)
	if offer == nil || offer.Chooser != me.ID {
		t.Fatal("no free cast was offered")
	}
	effectstest.AnswerKeywordCast(t, g, offer, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(ids[2]) {
		t.Error("the free sorcery did not resolve into the graveyard")
	}
	for _, id := range []uuid.UUID{ids[0], ids[1], ids[3]} {
		if !me.Library.Contains(id) {
			t.Errorf("a revealed or unreached card left the library")
		}
	}
	effectstest.B06AddMana(me, "G", "G", "G", "G", "G")
	if err := g.ActivateCatalogAbility(me.ID, r, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("Miracle Worker was activated twice")
	}
}

// Weapons Hot: attacking nontoken creatures its owner controls get +1/+0;
// a token attacker and a creature at home do not. Confine to Quarters:
// every attacker leaves combat, once.
func TestRanksF236HeadOfSecurity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	r := giveRankF236(t, g, me, rkSecurity)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	tok := effectstest.B12Creature(g, me.ID, "Soldier", "Token Creature — Soldier", 1, 1)
	home := effectstest.B12Creature(g, me.ID, "Home Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, bear, tok)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 2 {
		t.Errorf("the attacking Bear is %d/%d, want 3/2", p, tough)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, tok); p != 1 {
		t.Errorf("the attacking token has power %d, want 1", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, home); p != 2 {
		t.Errorf("the creature at home has power %d, want 2", p)
	}
	effectstest.B06AddMana(me, "W", "W")
	effectstest.B16Activate(t, g, me.ID, r, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{bear, tok} {
		if c, _ := effectstest.BattlefieldCard(g, id); c.AttackingTarget != uuid.Nil {
			t.Errorf("%s is still attacking", c.Name)
		}
	}
	effectstest.B06AddMana(me, "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, r, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("Confine to Quarters was activated twice")
	}
}

func giveRankF236(t *testing.T, g *game.Game, p *game.Player, oracle string) uuid.UUID {
	t.Helper()
	return effectstest.GiveRank(t, g, p, oracle)
}

// Evasive Maneuvers against two attackers at once: 4 damage in one damage
// instance against a budget of 2, so its owner divides the 2 between the
// attackers (CR 615.7); 2 is prevented, 2 dealt, and the budget is spent
// for the turn.
func TestRanksF236NavigatorDividesSimultaneousDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	att, me := g.Seats[0], g.Seats[1]
	giveRankF236(t, g, me, rkNavigator)
	a := effectstest.B12Creature(g, att.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, att.ID, "Bear B", "Creature — Bear", 2, 2)
	life := me.Life
	effectstest.DeclareAttack(t, g, me.ID, a, b)
	var c *game.PendingChoice
	for i := 0; i < 40 && g.Turn.Step != game.StepEndCombat; i++ {
		g.ReadSnapshot(func() {
			for _, p := range g.PendingChoices {
				if p != nil && p.Kind == game.PendingChoiceDivideShield {
					c = p
				}
			}
		})
		if c != nil {
			break
		}
		effectstest.AnswerOpenOrderingIfAny(t, g, att.ID)
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if c == nil {
		t.Fatal("no divide_shield prompt for two attackers' damage")
	}
	if c.Chooser != me.ID || c.DivideShield.Charge != 2 || len(c.DivideShield.Entries) != 2 {
		t.Fatalf("prompt %+v, want the Navigator's owner dividing 2 between two attackers", c.DivideShield)
	}
	split := map[uuid.UUID]int{}
	for _, en := range c.DivideShield.Entries {
		split[en.ID] = 1
	}
	if err := g.ResolveDivideShield(c.ID, me.ID, split); err != nil {
		t.Fatalf("ResolveDivideShield: %v", err)
	}
	if me.Life != life-2 {
		t.Fatalf("life %d after 4 combat damage, want %d", me.Life, life-2)
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(a, me.ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	if me.Life != life-3 {
		t.Errorf("the budget was not spent: life %d, want %d", me.Life, life-3)
	}
}
