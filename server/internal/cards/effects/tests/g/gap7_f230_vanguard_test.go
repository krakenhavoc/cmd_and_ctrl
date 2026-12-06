package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap7_f230_vanguard_test.go — the vanguards of GAP7 batch f230 (S82 #6479,
// seam S7-20, ADR 0232), each played from its real catalog entry while it
// sits in its owner's command zone.
//
//	902.7  Any abilities of a face-up vanguard card in the command zone
//	       function from that zone. The card's static abilities affect
//	       the game, its triggered abilities may trigger, and its
//	       activated abilities may be activated.

const (
	f230Oni      = "e5d807cd-25a0-4ee9-8016-d0e1e2cfb011"
	f230Squatter = "092c3426-57dd-4c65-8579-89d9de76b5a2"
	f230Peace    = "3253876a-58e9-413a-83fb-4fd6b9185b8b"
	f230Phage    = "6569e4d8-067b-4639-8388-cd9dc11be857"
	f230Platinum = "a7e888e1-24d8-45bf-8ceb-4a3c3f989376"
	f230Prodigal = "0923e9cb-eb00-493f-8d96-3e8cbfcb92b0"
	f230Raksha   = "245aed94-d7d3-4de6-967e-0deab7afc3a4"
	f230Reaper   = "7642a5d4-3889-42bc-87cc-0240ee9b3df6"
	f230Rith     = "151190db-f481-419f-92ed-f8820c6e63a4"
	f230Royal    = "4696b1ff-b094-4d6a-8eda-ce8406c7e7df"
)

func TestF230VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f230Oni: "Oni of Wild Places Avatar", f230Squatter: "Orcish Squatters Avatar",
		f230Peace: "Peacekeeper Avatar", f230Phage: "Phage the Untouchable Avatar",
		f230Platinum: "Platinum Angel Avatar", f230Prodigal: "Prodigal Sorcerer Avatar",
		f230Raksha: "Raksha Golden Cub Avatar", f230Reaper: "Reaper King Avatar",
		f230Rith: "Rith, the Awakener Avatar", f230Royal: "Royal Assassin Avatar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// "Creatures you control have haste. At the beginning of your upkeep,
// return a creature you control to its owner's hand." — haste for its
// owner's creatures only; the return is the owner's pick, on their upkeep
// only, and any creature will do.
func TestF230OniOfWildPlacesAvatar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f230Oni, 0, -2)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Wolf", "Creature — Wolf", 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if !effectstest.HasKeywordOnBattlefield(t, g, mine, "haste") {
		t.Error("my creature lacks haste")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, theirs, "haste") {
		t.Error("an opponent's creature has haste")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID) != nil || !g.Battlefield.Contains(mine) {
		t.Fatal("the vanguard triggered on an opponent's upkeep")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if p == nil {
		t.Fatal("no return pick on my upkeep")
	}
	if !effectstest.HasID(p.ChooseCards, mine) || !effectstest.HasID(p.ChooseCards, other) || effectstest.HasID(p.ChooseCards, theirs) {
		t.Errorf("offered %v, want my two creatures and not the opponent's", p.ChooseCards)
	}
	if err := g.ResolveOwnPermanents(p.ID, me.ID, []uuid.UUID{other}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	if !me.Hand.Contains(other) || !g.Battlefield.Contains(mine) {
		t.Error("the chosen creature did not return, or the wrong one did")
	}
}

// "At the beginning of your first main phase, add {C} for each land target
// opponent controls." — the opponent is a target, the lands are counted as
// it resolves, and an opponent's first main does nothing.
func TestF230OrcishSquattersAvatarAddsColorlessPerTargetOpponentsLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f230Squatter, -1, -1)
	for i := 0; i < 3; i++ {
		effectstest.PushPermanentForTest(g, opp.ID, "Forest", "", "Basic Land — Forest")
	}
	effectstest.PushPermanentForTest(g, opp.ID, "Bear", "", "Creature — Bear")
	effectstest.PushPermanentForTest(g, me.ID, "Mountain", "", "Basic Land — Mountain")
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.B04WaitForPick(t, g, me.ID)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}); err == nil {
		t.Fatal("the trigger targeted its own controller")
	}
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.ManaPool.Total(); got != 3 {
		t.Errorf("my pool has %d mana, want 3 (one per land the opponent controls)", got)
	}
	// An opponent's first main phase does not trigger it.
	effectstest.AdvanceToMainOf(t, g, 1)
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		t.Error("the vanguard triggered at an opponent's first main phase")
	}
}

func f230OpponentWithCreatures(g *game.Game, opp *game.Player, n int) []uuid.UUID {
	var ids []uuid.UUID
	for i := 0; i < n; i++ {
		ids = append(ids, effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2))
	}
	return ids
}

func f230ArrestOn(g *game.Game, host uuid.UUID) *game.Card {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Name == "Arrest" && c.AttachedTo.ID == host {
			return c
		}
	}
	return nil
}

// "{3}: For each opponent who controls a creature, create a token that's a
// copy of a card named Arrest and attach it to a creature that player
// controls chosen at random." — one Arrest token per opponent with a
// creature, on one of that opponent's creatures, controlled by the
// activator; an opponent with no creature gets none.
func TestF230PeacekeeperAvatarArrestsARandomCreatureOfEachOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, o1, o2, o3 := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	v := effectstest.GiveVanguard(t, g, me, f230Peace, 0, 9)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	c1 := f230OpponentWithCreatures(g, o1, 3)
	c2 := f230OpponentWithCreatures(g, o2, 2)
	_ = o3 // controls no creature
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated for {2}")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "W", "W", "W")
	if err := g.ActivateCatalogAbility(o1.ID, v, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("an opponent activated my vanguard")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	count := func(ids []uuid.UUID) (n int) {
		for _, id := range ids {
			if a := f230ArrestOn(g, id); a != nil {
				n++
				if a.Controller != me.ID || !a.IsToken() {
					t.Errorf("the Arrest on %s is controlled by %s, token %v", id, a.Controller, a.IsToken())
				}
			}
		}
		return n
	}
	if n := count(c1); n != 1 {
		t.Errorf("the first opponent's creatures carry %d Arrests, want 1", n)
	}
	if n := count(c2); n != 1 {
		t.Errorf("the second opponent's creatures carry %d Arrests, want 1", n)
	}
	if f230ArrestOn(g, mine) != nil {
		t.Error("my own creature was arrested")
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Arrest"); n != 2 {
		t.Errorf("%d Arrest tokens, want 2", n)
	}
}

func f230Damage(g *game.Game, source, target uuid.UUID, combat bool) {
	effectstest.EmitDamageEventForTest(g, source, target, 2, combat)
}

// "Pay 1 life: Until end of turn, whenever a creature deals combat damage to
// you, destroy that creature." — the life is a cost, any creature counts
// (mine too), noncombat damage doesn't, and it ends with the turn.
func TestF230PhageTheUntouchableAvatarDestroysCreaturesThatHitYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f230Phage, 0, -5)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, opp.ID, "Other Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	// Before it is activated nothing is watching.
	f230Damage(g, other, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(other) {
		t.Fatal("a creature was destroyed with no ability active")
	}
	life := me.Life
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("life %d → %d, want 1 paid", life, me.Life)
	}
	f230Damage(g, theirs, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(theirs) {
		t.Fatal("noncombat damage destroyed the creature")
	}
	f230Damage(g, theirs, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(theirs) {
		t.Fatal("combat damage to another player destroyed the creature")
	}
	f230Damage(g, theirs, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the creature that dealt combat damage to me survived")
	}
	f230Damage(g, mine, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) {
		t.Error("my own creature that dealt combat damage to me survived")
	}
	// Until end of turn: gone at the next turn.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	f230Damage(g, other, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(other) {
		t.Error("the delayed trigger outlived the turn")
	}
}

// "Pay 1 life: Until end of turn, whenever target creature you control deals
// combat damage to a creature, destroy the damaged creature." — bound to the
// chosen creature, a creature of mine only, and a hit on a player does
// nothing.
func TestF230PhageTheUntouchableAvatarDestroysWhatYourCreatureDamages(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f230Phage, 0, -5)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	mate := effectstest.B12Creature(g, me.ID, "My Mate", "Creature — Bear", 2, 2)
	prey := effectstest.B12Creature(g, opp.ID, "Prey", "Creature — Bear", 2, 2)
	prey2 := effectstest.B12Creature(g, opp.ID, "Prey Two", "Creature — Bear", 2, 2)
	prey3 := effectstest.B12Creature(g, opp.ID, "Prey Three", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, v, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(prey)}); err == nil {
		t.Fatal("an opponent's creature was a legal target")
	}
	life := me.Life
	effectstest.B16Activate(t, g, me.ID, v, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(mine)})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("life %d → %d, want 1 paid", life, me.Life)
	}
	f230Damage(g, mine, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(prey) {
		t.Fatal("a hit on a player destroyed a creature")
	}
	f230Damage(g, mate, prey, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(prey) {
		t.Fatal("damage from a creature that was not the target destroyed the creature")
	}
	f230Damage(g, mine, prey, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(prey) {
		t.Fatal("noncombat damage destroyed the creature")
	}
	f230Damage(g, mine, prey, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(prey) {
		t.Error("the damaged creature survived")
	}
	// Repeats for the turn: a second creature it damages is destroyed too.
	f230Damage(g, mine, prey2, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(prey2) {
		t.Error("a second damaged creature survived")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	f230Damage(g, mine, prey3, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(prey3) {
		t.Error("the delayed trigger outlived the turn")
	}
}

// "If you control an artifact, a creature, an enchantment, and a land, you
// can't lose the game and your opponents can't win the game." — only while
// all four are there, from the command zone.
func TestF230PlatinumAngelAvatarNeedsAllFourTypes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f230Platinum, -1, -2)
	me.Life = -5
	effectstest.CheckState(t, g)
	if !me.Eliminated {
		t.Fatal("a player controlling nothing was kept in the game")
	}

	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f230Platinum, -1, -2)
	effectstest.PushPermanentForTest(g, me.ID, "Rock", "", "Artifact")
	effectstest.PushPermanentForTest(g, me.ID, "Forest", "", "Basic Land — Forest")
	effectstest.PushPermanentForTest(g, me.ID, "Pacifism", "", "Enchantment — Aura")
	me.Life = -5
	effectstest.CheckState(t, g)
	if !me.Eliminated {
		t.Fatal("three of the four types kept the player in the game")
	}

	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f230Platinum, -1, -2)
	effectstest.PushPermanentForTest(g, me.ID, "Rock", "", "Artifact")
	effectstest.PushPermanentForTest(g, me.ID, "Forest", "", "Basic Land — Forest")
	effectstest.PushPermanentForTest(g, me.ID, "Pacifism", "", "Enchantment")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	me.Life = -5
	effectstest.CheckState(t, g)
	if me.Eliminated {
		t.Fatal("a player with all four types lost at -5")
	}
	// When the creature leaves, the next check reads life afresh.
	effectstest.B27Kill(g, bear)
	effectstest.CheckState(t, g)
	if !me.Eliminated {
		t.Error("the player stayed in once the creature was gone")
	}
}

// "…your opponents can't win the game." — with all four types, an effect
// that would make an opponent win does not.
func TestF230PlatinumAngelAvatarStopsOpponentsWinning(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f230Platinum, -1, -2)
	effectstest.PushPermanentForTest(g, me.ID, "Rock", "", "Artifact")
	effectstest.PushPermanentForTest(g, me.ID, "Forest", "", "Basic Land — Forest")
	effectstest.PushPermanentForTest(g, me.ID, "Pacifism", "", "Enchantment")
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if won, _ := g.WinTheGameForEffect(opp.ID, uuid.Nil); won {
			t.Error("an opponent won the game")
		}
	})
	if g.State != game.StateActive {
		t.Errorf("the game ended: %+v", g.Outcome)
	}
}

// "At the beginning of your upkeep, look at the top card of your library.
// You may put that card into your graveyard." — yes puts that card in the
// graveyard, no leaves it on top; an opponent's upkeep does nothing.
func TestF230ProdigalSorcererAvatarMayBinTheTopCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f230Prodigal, 0, 5)
	top := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: top, Name: "Top Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	})
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestConfirmFor(g, me.ID) != nil {
		t.Fatal("an opponent's upkeep asked me")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	if !me.Library.Contains(top) || me.Graveyard.Contains(top) {
		t.Fatal("declining moved the card")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	top = uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: top, Name: "Next Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	if me.Library.Contains(top) || !me.Graveyard.Contains(top) {
		t.Error("accepting did not put the card into the graveyard")
	}
}

// "Creatures you control get +0/+1. Equipped creatures you control get +1/+0
// and have first strike." — the equipped one gets all of it, an unequipped
// one only the toughness, an opponent's none.
func TestF230RakshaGoldenCubAvatarPumpsEquippedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f230Raksha, 1, 9)
	armed := effectstest.B12Creature(g, me.ID, "Armed Bear", "Creature — Bear", 2, 2)
	bare := effectstest.B12Creature(g, me.ID, "Bare Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	sword := effectstest.PushPermanentForTest(g, me.ID, "Test Blade", "", "Artifact — Equipment")
	if p, tough := effectstest.EffectivePTOf(t, g, bare); p != 2 || tough != 3 {
		t.Errorf("an unequipped creature is %d/%d, want 2/3", p, tough)
	}
	effectstest.AttachForTest(t, g, sword, armed)
	if p, tough := effectstest.EffectivePTOf(t, g, armed); p != 3 || tough != 3 {
		t.Errorf("the equipped creature is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, armed, "first strike") {
		t.Error("the equipped creature lacks first strike")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, bare, "first strike") {
		t.Error("an unequipped creature has first strike")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("an opponent's creature is %d/%d, want 2/2", p, tough)
	}
	// An opponent's equipped creature is not mine.
	sword2 := effectstest.PushPermanentForTest(g, opp.ID, "Their Blade", "", "Artifact — Equipment")
	effectstest.AttachForTest(t, g, sword2, theirs)
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 2 {
		t.Errorf("an opponent's equipped creature has power %d, want 2", p)
	}
}

// "Each creature you control gets +1/+1 for each of its colors." — one color
// +1/+1, two +2/+2, colorless nothing, an opponent's nothing.
func TestF230ReaperKingAvatarPumpsPerColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f230Reaper, -2, -5)
	mono := effectstest.B12Creature(g, me.ID, "Mono", "Creature — Bear", 2, 2)
	gold := effectstest.B12Creature(g, me.ID, "Gold", "Creature — Bear", 2, 2)
	none := effectstest.B12Creature(g, me.ID, "None", "Creature — Golem", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, mono).Colors = []string{"G"}
		effectstest.FindBattlefieldCardForTest(g, gold).Colors = []string{"W", "U"}
		effectstest.FindBattlefieldCardForTest(g, theirs).Colors = []string{"G"}
	})
	for _, tc := range []struct {
		id   uuid.UUID
		want int
		name string
	}{{mono, 3, "one color"}, {gold, 4, "two colors"}, {none, 2, "colorless"}, {theirs, 2, "an opponent's"}} {
		if p, tough := effectstest.EffectivePTOf(t, g, tc.id); p != tc.want || tough != tc.want {
			t.Errorf("%s: %d/%d, want %d/%d", tc.name, p, tough, tc.want, tc.want)
		}
	}
}

// "Whenever a creature you control deals combat damage to a player, you may
// pay {5}. If you do, create a 5/5 red Dragon creature token with flying." —
// each creature that hits is an offer; an opponent's creature or noncombat
// damage is none.
func TestF230RithTheAwakenerAvatarOnlyOffersForMyCreaturesCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f230Rith, 0, 6)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	f230Damage(g, theirs, me.ID, true)
	f230Damage(g, mine, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("an opponent's creature, or noncombat damage, offered a Dragon")
	}
}

func f230RithAttack(t *testing.T, mana int, pay bool) (dragons int, g *game.Game, me *game.Player) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f230Rith, 0, 6)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, mine)
	for i := 0; i < mana; i++ {
		effectstest.B06AddMana(me, "R")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, pay)
	effectstest.PassPriorityAroundTable(t, g)
	dragons, _ = effectstest.CountTokensNamed(g, me.ID, "Dragon")
	return dragons, g, me
}

func TestF230RithTheAwakenerAvatarMakesADragonForFiveMana(t *testing.T) {
	if n, _, _ := f230RithAttack(t, 5, false); n != 0 {
		t.Errorf("declining made %d Dragons", n)
	}
	if n, _, _ := f230RithAttack(t, 4, true); n != 0 {
		t.Errorf("paying {4} made %d Dragons", n)
	}
	n, g, me := f230RithAttack(t, 5, true)
	if n != 1 {
		t.Fatalf("paying {5} made %d Dragons, want 1", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Dragon" && c.Controller == me.ID {
			if p, tough := effectstest.EffectivePTOf(t, g, c.InstanceID); p != 5 || tough != 5 || !effectstest.HasKeywordOnBattlefield(t, g, c.InstanceID, "flying") {
				t.Errorf("the Dragon is %d/%d (flying %v), want 5/5 flying", p, tough, effectstest.HasKeywordOnBattlefield(t, g, c.InstanceID, "flying"))
			}
		}
	}
}

// "At the beginning of your upkeep, you draw a card and you lose 1 life." —
// on my upkeep only.
func TestF230RoyalAssassinAvatarDrawsAndLosesLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f230Royal, -2, 0)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	hand, life := me.Hand.Size(), me.Life
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 || me.Life != life-1 {
		t.Errorf("hand %d→%d, life %d→%d; want +1 card and -1 life", hand, me.Hand.Size(), life, me.Life)
	}
}
