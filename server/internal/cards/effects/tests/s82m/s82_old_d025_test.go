package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d025_test.go — Scourge, gap batch d025 (#5608, S82): ten cards.

const (
	d025Sentinels = "9023c530-f329-4301-8b24-4cf676194265"
	d025Alpha     = "839fb071-6585-4f3e-a13e-1c14779b401a"
	d025Ambush    = "e75b2a97-b28d-43fe-8b1e-ba87a09f339c"
	d025Ooze      = "2076b2a7-6e07-4b6d-ae17-c1cfd0961022"
	d025Runecast  = "949eb86a-94b2-4c9f-8040-f4ad8e1a7e33"
	d025Ark       = "b4505b07-ac99-4706-88b2-6164389e447c"
	d025Farseer   = "4591e1e5-5cac-4812-80e0-67c1237862d3"
	d025Liberator = "0f3fff7a-cc46-4c72-9edc-fdbddd3b51b5"
	d025Thrall    = "f068a0f3-48bc-4d5d-be79-c23c0be11c27"
	d025Valesk    = "32bb6d53-3b9e-4f13-a17e-46b564afd366"
)

func TestD025CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d025Sentinels: "Ageless Sentinels", d025Alpha: "Alpha Status", d025Ambush: "Ambush Commander",
		d025Ooze: "Ancient Ooze", d025Runecast: "Aphetto Runecaster", d025Ark: "Ark of Blight",
		d025Farseer: "Aven Farseer", d025Liberator: "Aven Liberator", d025Thrall: "Bladewing's Thrall",
		d025Valesk: "Bonethorn Valesk",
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

func TestD025AlphaStatusCountsOtherCreaturesSharingATypeWithTheHost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	host := effectstest.B12Creature(g, me.ID, "Host Elf", "Creature — Elf Warrior", 2, 2)
	effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Warrior", "Creature — Human Warrior", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Goblin", "Creature — Goblin", 1, 1)
	effectstest.AuraCast(t, g, "Alpha Status", d025Alpha, host)
	if p, tt := effectstest.MkmMPPT(t, g, host); p != 6 || tt != 6 {
		t.Errorf("host is %d/%d, want 6/6 (two others share a type)", p, tt)
	}
}

func TestD025AncientOozeTotalsTheManaValueOfOtherCreaturesYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ooze := effectstest.B12Push(g, me.ID, "Ancient Ooze", "Creature — Ooze", d025Ooze, 0, 0)
	for _, mc := range []string{"{2}{G}", "{4}"} {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Mine", TypeLine: "Creature — Bear",
			ManaCost: mc, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	}
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Theirs", TypeLine: "Creature — Bear",
		ManaCost: "{5}", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	if p, tt := effectstest.MkmMPPT(t, g, ooze); p != 7 || tt != 7 {
		t.Errorf("Ooze is %d/%d, want 7/7", p, tt)
	}
}

func TestD025AmbushCommanderMakesForestsOneOneGreenElfLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Ambush Commander", "Creature — Elf", d025Ambush, 2, 2)
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	plains := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Plains", TypeLine: "Basic Land — Plains", Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID})
	g.RunStateChecksForTest()
	var eff game.Characteristic
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == mine {
				eff = g.Battlefield.Cards[i].Effective()
			}
		}
	})
	if !slices.Contains(eff.Types, "Creature") || !slices.Contains(eff.Types, "Land") || !slices.Contains(eff.Subtypes, "Elf") || !slices.Contains(eff.Subtypes, "Forest") {
		t.Errorf("my Forest is %v — %v, want a Forest land that is an Elf creature", eff.Types, eff.Subtypes)
	}
	if !slices.Equal(eff.Colors, []string{"G"}) {
		t.Errorf("my Forest's colours are %v, want green", eff.Colors)
	}
	if p, tt := effectstest.MkmMPPT(t, g, mine); p != 1 || tt != 1 {
		t.Errorf("my Forest is %d/%d, want 1/1", p, tt)
	}
	for _, id := range []uuid.UUID{plains, theirs} {
		if effectstest.TmtB1Card(t, g, id).IsCreature() {
			t.Error("a Forest I don't control, or a Plains, became a creature")
		}
	}
}

func TestD025AmbushCommanderSacrificesAnElfForPlusThreePlusThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	cmdr := effectstest.B12Push(g, me.ID, "Ambush Commander", "Creature — Elf", d025Ambush, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.B06AddMana(me, "G", "G")
	effectstest.RavB2MustActivate(t, g, me.ID, cmdr, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), SacrificeIDs: []uuid.UUID{elf}})
	if g.Battlefield.Contains(elf) {
		t.Error("the Elf was not sacrificed")
	}
	if p, tt := effectstest.MkmMPPT(t, g, bear); p != 5 || tt != 5 {
		t.Errorf("the target is %d/%d, want 5/5", p, tt)
	}
}

func TestD025BladewingsThrallFliesWhileYouControlADragonAndReturnsWhenOneEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	thrall := effectstest.B12Push(g, me.ID, "Bladewing's Thrall", "Creature — Zombie", d025Thrall, 3, 3)
	if effectstest.HasEffectiveKeyword(t, g, thrall, "flying") {
		t.Error("flying with no Dragon")
	}
	effectstest.B12Creature(g, me.ID, "Dragon", "Creature — Dragon", 4, 4)
	if !effectstest.HasEffectiveKeyword(t, g, thrall, "flying") {
		t.Error("no flying with a Dragon")
	}

	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dead := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Bladewing's Thrall", TypeLine: "Creature — Zombie", OracleID: d025Thrall,
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: bear, Actor: opp.ID}) })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(dead) {
		t.Fatal("a non-Dragon brought it back")
	}
	dragon := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Dragon", TypeLine: "Creature — Dragon",
		Power: 4, Toughness: 4, Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: dragon, Actor: opp.ID}) })
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dead) {
		t.Fatal("the Thrall did not return when a Dragon entered")
	}
}

func TestD025FaceUpWatchersSeeAnyPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	farseer := effectstest.B12Push(g, me.ID, "Aven Farseer", "Creature — Bird Soldier", d025Farseer, 1, 1)
	runecaster := effectstest.B12Push(g, me.ID, "Aphetto Runecaster", "Creature — Human Wizard", d025Runecast, 2, 3)
	_ = runecaster
	valesk := effectstest.B12Push(g, me.ID, "Bonethorn Valesk", "Creature — Beast", d025Valesk, 4, 2)
	_ = valesk
	theirs := effectstest.B12Creature(g, opp.ID, "Their Morph", "Creature — Bear", 2, 2)
	handBefore := len(me.Hand.Cards)
	oppLife := opp.Life
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventTurnedFaceUp, CardID: theirs, Actor: opp.ID}) })
	for i := 0; i < 8; i++ {
		switch {
		case effectstest.TriggerOrderPrompt(g) != nil:
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
		case effectstest.LatestPickTarget(g, me.ID) != nil:
			effectstest.PickPlayer(t, g, me.ID, opp.ID)
		case effectstest.ConfirmForTriggerPrompt(g, me.ID) != nil:
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		default:
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if p, _ := effectstest.MkmMPPT(t, g, farseer); p != 2 {
		t.Errorf("Farseer power %d, want 2", p)
	}
	if len(me.Hand.Cards) != handBefore+1 {
		t.Errorf("hand %d -> %d, want one card drawn", handBefore, len(me.Hand.Cards))
	}
	if opp.Life != oppLife-1 {
		t.Errorf("opponent life %d -> %d, want 1 damage", oppLife, opp.Life)
	}
}

func TestD025AgelessSentinelsBecomesABirdGiantWithoutDefenderWhenItBlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	sentinels := effectstest.B12Push(g, me.ID, "Ageless Sentinels", "Creature — Wall", d025Sentinels, 4, 4)
	attacker := effectstest.B12Creature(g, opp.ID, "Attacker", "Creature — Bear", 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, sentinels, "defender") {
		t.Fatal("no defender to begin with")
	}
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBlock, CardID: sentinels, Target: attacker, Actor: me.ID, Amount: 1})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasEffectiveKeyword(t, g, sentinels, "defender") {
		t.Error("still has defender")
	}
	var eff game.Characteristic
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == sentinels {
				eff = g.Battlefield.Cards[i].Effective()
			}
		}
	})
	if slices.Contains(eff.Subtypes, "Wall") || !slices.Contains(eff.Subtypes, "Bird") || !slices.Contains(eff.Subtypes, "Giant") {
		t.Errorf("subtypes %v, want Bird Giant and no Wall", eff.Subtypes)
	}
	if !effectstest.HasEffectiveKeyword(t, g, sentinels, "flying") {
		t.Error("lost flying")
	}
}

func TestD025ArkOfBlightDestroysATargetLandAndIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ark := effectstest.B12Push(g, me.ID, "Ark of Blight", "Artifact", d025Ark, 0, 0)
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID})
	effectstest.B06AddMana(me, "C", "C", "C")
	effectstest.RavB2MustActivate(t, g, me.ID, ark, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(land)})
	if g.Battlefield.Contains(land) {
		t.Error("the land survived")
	}
	if g.Battlefield.Contains(ark) {
		t.Error("the Ark was not sacrificed")
	}
}

func TestD025AvenLiberatorMorphsForThreeAndTurnsUpForThreeWhite(t *testing.T) {
	ac := game.AlternativeCostByKey(d025Liberator, "morph")
	if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpCost != "{3}{W}" {
		t.Fatalf("morph row %+v", ac)
	}
}
