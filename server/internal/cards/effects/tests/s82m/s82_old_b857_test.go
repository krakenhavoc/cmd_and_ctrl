package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b857_test.go — The Dark, batch 857 (damage, #5638): each test plays the
// real catalog entry through the real engine paths.

const (
	b857Wormwood   = "2a014ef1-0450-4485-8a8c-8210a985be4c"
	b857Banshee    = "438546b8-0b67-4bec-a43b-f2fc7449c90e"
	b857MarshViper = "5249df56-7571-46c0-882e-cf88e452fb4d"
	b857Allergy    = "58e0cc31-7f7c-4cea-9453-d377a039da36"
	b857Witch      = "5fc1f04a-2c39-4b3a-b62e-6e30c3d8a583"
	b857Tracker    = "86260d53-a68e-43cb-88ba-6a97c0b2f4f4"
	b857Inquis     = "9178253e-0d89-450d-a93b-ed4765e945db"
	b857Eel        = "ad8213db-074d-475c-b94a-9f1e81c8f4fd"
	b857Brimstone  = "b1f857c5-cd22-4a4e-8039-1e7eeb3754d8"
	b857Flame      = "b3119f27-45fd-4411-8a09-5f8d3cd8d927"
	b857Brothers   = "ee9208e7-2075-45b9-9ed7-b18e1a280d79"
	b857MindBomb   = "fad1562d-0ab9-4a3f-b80a-476d8132f66d"
)

func TestS82OldB857CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		b857Wormwood: "Wormwood Treefolk", b857Banshee: "Banshee", b857MarshViper: "Marsh Viper",
		b857Allergy: "Psychic Allergy", b857Witch: "Witch Hunter", b857Tracker: "Tracker",
		b857Inquis: "Inquisition", b857Eel: "Electric Eel", b857Brimstone: "Fire and Brimstone",
		b857Flame: "Eternal Flame", b857Brothers: "Brothers of Fire", b857MindBomb: "Mind Bomb",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func TestS82OldB857WormwoodTreefolkGainsWalkAndHurtsYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	tree := effectstest.B12Push(g, me.ID, "Wormwood Treefolk", "Creature — Treefolk", b857Wormwood, 4, 4)
	life := me.Life
	if effectstest.EffectiveAbilitiesContain(t, g, tree, "forestwalk") {
		t.Fatal("the Treefolk starts with forestwalk")
	}
	effectstest.ApaMana(me, "G", "G")
	effectstest.ApaActivate(t, g, me, tree, 0, game.ActivateAbilityParams{})
	if !effectstest.EffectiveAbilitiesContain(t, g, tree, "forestwalk") || effectstest.EffectiveAbilitiesContain(t, g, tree, "swampwalk") {
		t.Error("row 0 should grant forestwalk and only that")
	}
	if me.Life != life-2 {
		t.Errorf("life %d, want %d", me.Life, life-2)
	}
	effectstest.ApaMana(me, "B", "B")
	effectstest.ApaActivate(t, g, me, tree, 1, game.ActivateAbilityParams{})
	if !effectstest.EffectiveAbilitiesContain(t, g, tree, "swampwalk") {
		t.Error("row 1 should grant swampwalk")
	}
	if me.Life != life-4 {
		t.Errorf("life %d, want %d", me.Life, life-4)
	}
	// A pool that can't pay is refused.
	if err := g.ActivateCatalogAbility(me.ID, tree, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the {G}{G} row was activated with no mana")
	}
}

func TestS82OldB857BansheeDealsHalfXRoundedDownAndUp(t *testing.T) {
	for x, want := range map[int][2]int{5: {2, 3}, 4: {2, 2}, 1: {0, 1}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := effectstest.Top100ActiveSeat(g), effectstest.Top100Opponent(g)
		banshee := effectstest.B12Push(g, me.ID, "Banshee", "Creature — Spirit", b857Banshee, 0, 1)
		myLife, oppLife := me.Life, opp.Life
		for i := 0; i < x; i++ {
			effectstest.ApaMana(me, "C")
		}
		effectstest.ApaActivate(t, g, me, banshee, 0, game.ActivateAbilityParams{XValue: x,
			Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
		if opp.Life != oppLife-want[0] || me.Life != myLife-want[1] {
			t.Errorf("X=%d: opponent %d→%d, you %d→%d; want -%d and -%d", x, oppLife, opp.Life, myLife, me.Life, want[0], want[1])
		}
		if !effectstest.HmlTapped(t, g, banshee) {
			t.Errorf("X=%d: the Banshee did not tap", x)
		}
	}
}

func TestS82OldB857MarshViperPoisonsTheDamagedPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	viper := effectstest.B12Push(g, me.ID, "Marsh Viper", "Creature — Snake", b857MarshViper, 1, 2)
	effectstest.DeclareAttack(t, g, opp.ID, viper)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PoisonOn(opp); got != 2 {
		t.Errorf("the damaged player has %d poison counters, want 2", got)
	}
	if got := effectstest.PoisonOn(me); got != 0 {
		t.Errorf("the Viper's controller has %d poison counters, want 0", got)
	}
}

func TestS82OldB857WitchHunterPingsAndBounces(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := effectstest.Top100ActiveSeat(g), effectstest.Top100Opponent(g)
	witch := effectstest.B12Push(g, me.ID, "Witch Hunter", "Creature — Human Cleric", b857Witch, 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Ally", "Creature — Bear", 2, 2)
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, witch, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Error("the ping was aimed at a creature")
	}
	effectstest.ApaActivate(t, g, me, witch, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	if opp.Life != life-1 {
		t.Errorf("the player is at %d, want %d", opp.Life, life-1)
	}
	// Tapped now: the bounce row needs the {T} too.
	if err := g.ActivateCatalogAbility(me.ID, witch, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Error("the bounce row was activated while tapped")
	}
	effectstest.Untap(g, witch)
	effectstest.ApaMana(me, "W", "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, witch, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(mine)}); err == nil {
		t.Error("the bounce row targeted your own creature")
	}
	effectstest.ApaActivate(t, g, me, witch, 1, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == bear {
			t.Error("the Bear is still on the battlefield")
		}
	}
	if !opp.Hand.Contains(bear) {
		t.Error("the Bear did not return to its owner's hand")
	}
}

func TestS82OldB857TrackerAndTargetExchangeDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := effectstest.Top100ActiveSeat(g), effectstest.Top100Opponent(g)
	tracker := effectstest.B12Push(g, me.ID, "Tracker", "Creature — Human", b857Tracker, 2, 2)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.ApaMana(me, "G", "G")
	effectstest.ApaActivate(t, g, me, tracker, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(ogre)})
	effectstest.Settle(t, g)
	var trackerAlive, ogreAlive bool
	for _, c := range g.Battlefield.Cards {
		trackerAlive = trackerAlive || c.InstanceID == tracker
		ogreAlive = ogreAlive || c.InstanceID == ogre
	}
	if trackerAlive {
		t.Error("the Tracker took 3 damage and survived")
	}
	if !ogreAlive {
		t.Error("the 3/3 Ogre died to 2 damage")
	}
}

func TestS82OldB857InquisitionCountsWhiteCardsInTheRevealedHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := effectstest.Top100Opponent(g)
	opp.Hand.Cards = nil
	effectstest.HandCardFull(opp, "White One", "Creature — Human", "{W}", "", []string{"W"})
	effectstest.HandCardFull(opp, "White Two", "Instant", "{1}{W}", "", []string{"W"})
	effectstest.HandCardFull(opp, "Red One", "Instant", "{R}", "", []string{"R"})
	effectstest.HandCardFull(opp, "Gold", "Creature — Human", "{W}{U}", "", []string{"W", "U"})
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Inquisition", "Sorcery", b857Inquis, effectstest.RtPlayerRef(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("the player is at %d, want %d (three white cards)", opp.Life, life-3)
	}
}

func TestS82OldB857ElectricEelHurtsYouOnEnterAndPumps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Electric Eel", "Creature — Fish", b857Eel, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("after entering %d, want %d", me.Life, life-1)
	}
	life = me.Life
	eel := effectstest.B12Push(g, me.ID, "Electric Eel", "Creature — Fish", b857Eel, 1, 1)
	effectstest.ApaMana(me, "R", "R")
	effectstest.ApaActivate(t, g, me, eel, 0, game.ActivateAbilityParams{})
	if p, tough := effectstest.PtOf(t, g, eel); p != 3 || tough != 1 {
		t.Errorf("the Eel is %d/%d, want 3/1", p, tough)
	}
	if me.Life != life-1 {
		t.Errorf("after pumping %d, want %d", me.Life, life-1)
	}
}

func TestS82OldB857FireAndBrimstoneNeedsAPlayerWhoAttacked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	raider := effectstest.B12Creature(g, opp.ID, "Raider", "Creature — Human", 2, 2)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 1)
	cast := func() error {
		id := effectstest.HandCardFull(me, "Fire and Brimstone", "Instant", "{3}{W}{W}", b857Brimstone, []string{"W"})
		effectstest.ApaMana(me, "W", "W", "C", "C", "C")
		return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	}
	if err := cast(); err == nil {
		t.Fatal("targeted a player who had not attacked yet")
	}
	me.ManaPool = game.ManaPool{}
	if err := g.DeclareAttacker(raider, me.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	myLife, oppLife := me.Life, opp.Life
	if err := cast(); err != nil {
		t.Fatalf("cast at a player who attacked: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-4 || me.Life != myLife-4 {
		t.Errorf("opponent %d→%d, you %d→%d; want -4 each", oppLife, opp.Life, myLife, me.Life)
	}
}

func TestS82OldB857EternalFlameCountsMountainsAndHurtsYouHalfRoundedUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := effectstest.Top100ActiveSeat(g), effectstest.Top100Opponent(g)
	for i := 0; i < 3; i++ {
		effectstest.BlbB1Push(g, me.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	}
	effectstest.BlbB1Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	effectstest.BlbB1Push(g, opp.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	myLife, oppLife := me.Life, opp.Life
	effectstest.CastCatalogSpell(t, g, "Eternal Flame", "Sorcery", b857Flame, effectstest.RtPlayerRef(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-3 || me.Life != myLife-2 {
		t.Errorf("opponent %d→%d, you %d→%d; want -3 and -2", oppLife, opp.Life, myLife, me.Life)
	}
	if err := effectstest.CastCatalogSpellErr(t, g, "Eternal Flame", "Sorcery", b857Flame, effectstest.RtPlayerRef(me.ID)); err == nil {
		t.Error("Eternal Flame targeted its own controller")
	}
}

func TestS82OldB857BrothersOfFireHurtTheTargetAndYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := effectstest.Top100ActiveSeat(g), effectstest.Top100Opponent(g)
	bro := effectstest.B12Push(g, me.ID, "Brothers of Fire", "Creature — Human Shaman", b857Brothers, 2, 2)
	myLife, oppLife := me.Life, opp.Life
	effectstest.ApaMana(me, "R", "R", "C")
	effectstest.ApaActivate(t, g, me, bro, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	if opp.Life != oppLife-1 || me.Life != myLife-1 {
		t.Errorf("opponent %d→%d, you %d→%d; want -1 each", oppLife, opp.Life, myLife, me.Life)
	}
}

func TestS82OldB857MindBombDiscardsReduceTheDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		p.Hand.Cards = nil
		for i := 0; i < 3; i++ {
			effectstest.HandCardFull(p, "Filler", "Instant", "{R}", "", []string{"R"})
		}
	}
	me := effectstest.Top100ActiveSeat(g)
	before := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		before[p.ID] = p.Life
	}
	effectstest.CastCatalogSpell(t, g, "Mind Bomb", "Sorcery", b857MindBomb, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// Seat 0 discards all three, seat 1 discards one, the rest none.
	discard := map[uuid.UUID]int{me.ID: 3, g.Seats[1].ID: 1}
	for i := 0; i < 8; i++ {
		answered := false
		for _, p := range g.Seats {
			if c := effectstest.DiscardChoiceFor(g, p.ID); c != nil {
				var ids []uuid.UUID
				for j := 0; j < discard[p.ID]; j++ {
					ids = append(ids, p.Hand.Cards[j].InstanceID)
				}
				effectstest.AnswerDiscard(t, g, p.ID, ids...)
				answered = true
				break
			}
		}
		if !answered {
			break
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := before[p.ID] - (3 - discard[p.ID])
		if p.Life != want {
			t.Errorf("%s is at %d, want %d", p.Name, p.Life, want)
		}
	}
}

func TestS82OldB857PsychicAllergyHurtsPerChosenColorPermanentAndTaxesYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Psychic Allergy", "Enchantment", b857Allergy, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 2; i++ {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Red Guy", TypeLine: "Creature — Goblin",
			Colors: []string{"R"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	}
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Blue Guy", TypeLine: "Creature — Merfolk",
		Colors: []string{"U"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	life := opp.Life
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("the opponent is at %d, want %d (two red nontoken permanents)", opp.Life, life-2)
	}
	// Your upkeep with no Islands: it is destroyed.
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Psychic Allergy" {
			t.Error("Psychic Allergy survived an upkeep with no Islands to sacrifice")
		}
	}
}
