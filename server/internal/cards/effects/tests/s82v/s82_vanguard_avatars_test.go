package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_vanguard_avatars_test.go — the MTGO Vanguard avatars of batches
// f226–f227 (S82 #6479, seam S7-20, ADR 0232), each played from its real
// catalog entry while it sits in its owner's command zone.
//
//	902.7  Any abilities of a face-up vanguard card in the command zone
//	       function from that zone. The card's static abilities affect
//	       the game, its triggered abilities may trigger, and its
//	       activated abilities may be activated.

const (
	vgGoblinWarchief  = "94701ec4-4cd3-46cc-a2fc-7ab3642ed247"
	vgDauntlessEscort = "6df0021c-4ba3-47fd-bf5f-c0c9c393e49f"
	vgErhnamDjinn     = "5bb2e22d-4d7f-40d7-acc4-8b7e6326549a"
	vgFallenAngel     = "3c06f0f8-c069-4354-bf7e-031c9e50b224"
	vgGrinningDemon   = "bf896f7e-2708-4276-a845-c61d84bc5f1e"
	vgEladamri        = "dcd8b9d4-c76a-4cad-8d43-13e42fb65bd6"
	vgEtchedOracle    = "731113a2-1366-41a4-9a34-61400ab3aa92"
	vgDiamondFaerie   = "ccec9306-f1c0-4c24-89c0-40163ba22e66"
	vgHellsCaretaker  = "1b035589-31eb-49a8-9677-692547091ba7"
	vgHermitDruid     = "e09485a8-fbdc-4acf-a0c8-43963bd2819f"
	vgHeartwood       = "96a78b38-114e-4048-943a-a8173d5cb214"
)

func TestVanguardAvatarsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		vgGoblinWarchief: "Goblin Warchief Avatar", vgDauntlessEscort: "Dauntless Escort Avatar",
		vgErhnamDjinn: "Erhnam Djinn Avatar", vgFallenAngel: "Fallen Angel Avatar",
		vgGrinningDemon: "Grinning Demon Avatar", vgEladamri: "Eladamri, Lord of Leaves Avatar",
		vgEtchedOracle: "Etched Oracle Avatar", vgDiamondFaerie: "Diamond Faerie Avatar",
		vgHellsCaretaker: "Hell's Caretaker Avatar", vgHermitDruid: "Hermit Druid Avatar",
		vgHeartwood: "Heartwood Storyteller Avatar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// "Attacking creatures you control get +1/+0." — from the command zone,
// for its owner's creatures only.
func TestVanguardGoblinWarchiefAvatarPumpsYourAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, vgGoblinWarchief, 1, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	home := effectstest.B12Creature(g, me.ID, "Home Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Fatalf("a creature not attacking has power %d, want 2", p)
	}
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 2 {
		t.Errorf("an attacking Bear is %d/%d, want 3/2", p, tough)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, home); p != 2 {
		t.Errorf("a creature that stayed home has power %d, want 2", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 2 {
		t.Errorf("an opponent's creature has power %d, want 2", p)
	}
}

// "Creatures you control have exalted." — each of its owner's creatures,
// and no one else's; the vanguard itself is not a permanent.
func TestVanguardDauntlessEscortAvatarGivesYourCreaturesExalted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, vgDauntlessEscort, 1, 1)
	a := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	for _, id := range []uuid.UUID{a, b} {
		if !effectstest.HasKeywordOnBattlefield(t, g, id, game.KeywordExalted) {
			t.Errorf("a creature of mine lacks exalted")
		}
	}
	if effectstest.HasKeywordOnBattlefield(t, g, theirs, game.KeywordExalted) {
		t.Errorf("an opponent's creature has exalted")
	}
	// Two instances among my permanents: an attack alone gets +2/+2.
	effectstest.DeclareAttack(t, g, opp.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, a); p != 4 || tough != 4 {
		t.Errorf("the lone attacker is %d/%d, want 4/4", p, tough)
	}
}

// "Whenever you cast a creature spell, create a 1/1 green Saproling
// creature token." — not for a noncreature spell, nor an opponent's.
func TestVanguardErhnamDjinnAvatarMakesASaprolingPerCreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, vgErhnamDjinn, 0, 3)
	effectstest.AdvanceToMain(t, g)
	bolt := game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}
	if err := effectstest.SocB19CastWithPool(g, me, bolt, "R", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast an instant: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefieldByName(g, "Saproling", me.ID); n != 0 {
		t.Fatalf("an instant made %d Saprolings", n)
	}
	elf := game.Card{Name: "Elf", TypeLine: "Creature — Elf", ManaCost: "{G}", Colors: []string{"G"}, Power: 1, Toughness: 1}
	if err := effectstest.SocB19CastWithPool(g, me, elf, "G", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast a creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefieldByName(g, "Saproling", me.ID); n != 1 {
		t.Errorf("a creature spell made %d Saprolings, want 1", n)
	}
}

// "Whenever a creature you control dies, target opponent loses 1 life and
// you gain 1 life." — the trigger targets an opponent only.
func TestVanguardFallenAngelAvatarDrainsWhenYourCreatureDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, vgFallenAngel, 0, -5)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	myLife, oppLife := me.Life, opp.Life
	// An opponent's creature dying does nothing.
	effectstest.B27Kill(g, theirs)
	g.RunStateChecksForTest()
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		t.Fatalf("an opponent's creature dying triggered the vanguard")
	}
	effectstest.B27Kill(g, bear)
	g.RunStateChecksForTest()
	effectstest.B04WaitForPick(t, g, me.ID)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}); err == nil {
		t.Fatal("the trigger targeted its own controller")
	}
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife+1 || opp.Life != oppLife-1 {
		t.Errorf("life me %d→%d, opponent %d→%d; want +1 and -1", myLife, me.Life, oppLife, opp.Life)
	}
}

// "Whenever a nontoken creature you control dies, target opponent discards
// a card." — a token dying does nothing.
func TestVanguardGrinningDemonAvatarMakesAnOpponentDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.D2dSetHand(opp, 3)
	effectstest.GiveVanguard(t, g, me, vgGrinningDemon, -1, -2)
	token := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Spirit", TypeLine: "Token Creature — Spirit",
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	effectstest.B27Kill(g, token)
	g.RunStateChecksForTest()
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		t.Fatalf("a token dying triggered the vanguard")
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B27Kill(g, bear)
	g.RunStateChecksForTest()
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.DiscardOwed(g, opp.ID); n != 1 {
		t.Errorf("the opponent owes %d discards, want 1", n)
	}
}

// "At the beginning of each player's first main phase, that player adds
// {G}{G}." — the vanguard's owner and an opponent alike.
func TestVanguardEladamriAvatarGivesEachPlayerGGAtTheirFirstMain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, vgEladamri, -1, 2)
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.ManaPool.Total(); got != 2 {
		t.Errorf("my pool has %d mana at my first main, want 2", got)
	}
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.ManaPool.Total(); got != 2 {
		t.Errorf("the next player's pool has %d mana at their first main, want 2", got)
	}
}

// "You may pay {W}{U}{B}{R}{G} rather than pay the mana cost for spells
// that you cast." — offered from the command zone, to its owner only.
func TestVanguardEtchedOracleAvatarOffersWUBRG(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.ToMain(t, g)
	effectstest.GiveVanguard(t, g, me, vgEtchedOracle, 1, -4)
	spell, theirs := uuid.New(), uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Test Sorcery", TypeLine: "Sorcery", ManaCost: "{6}{U}", Owner: me.ID, Controller: me.ID})
	opp.Hand.PushTop(game.Card{InstanceID: theirs, Name: "Test Sorcery", TypeLine: "Sorcery", ManaCost: "{6}{U}", Owner: opp.ID, Controller: opp.ID})
	if got := effectstest.OfferWithKey(effectstest.GrantedCardOffers(g, opp.ID, theirs, game.ZoneHand), effects.GrantedAltCostWUBRG); got != nil {
		t.Errorf("an opponent was offered the WUBRG cost")
	}
	if got := effectstest.OfferWithKey(effectstest.GrantedCardOffers(g, me.ID, spell, game.ZoneHand), effects.GrantedAltCostWUBRG); got == nil {
		t.Fatalf("no WUBRG offer from hand with the vanguard")
	}
	me.ManaPool.AddMana(game.ManaToken{Color: "W"}, game.ManaToken{Color: "U"}, game.ManaToken{Color: "B"},
		game.ManaToken{Color: "R"}, game.ManaToken{Color: "G"})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AlternativeCost: effects.GrantedAltCostWUBRG}); err != nil {
		t.Fatalf("cast for {W}{U}{B}{R}{G}: %v", err)
	}
}

func vgSnow(color string) game.ManaToken {
	return game.ManaToken{Color: color, Source: uuid.New(), SourceKinds: game.ManaSourceLand | game.ManaSourceSnow}
}

// "{S}: Target creature you control gets +1/+1 until end of turn." —
// activated from the command zone by its owner, paid with snow mana only,
// targeting a creature its owner controls.
func TestVanguardDiamondFaerieAvatarPumpsForSnowMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, vgDiamondFaerie, 0, 5)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "G")
	mine := game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}
	if err := g.ActivateCatalogAbility(me.ID, v, 0, mine); err == nil {
		t.Fatal("ordinary mana paid {S}")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	me.ManaPool.AddMana(vgSnow("G"))
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs)}); err == nil {
		t.Fatal("an opponent's creature was a legal target")
	}
	if err := g.ActivateCatalogAbility(opp.ID, v, 0, mine); err == nil {
		t.Fatal("an opponent activated my vanguard")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, mine)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("the Bear is %d/%d, want 3/3", p, tough)
	}
}

// "{3}, Sacrifice a creature: Return target creature card from your
// graveyard to the battlefield." — at any time its owner has priority.
func TestVanguardHellsCaretakerAvatarReanimates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	v := effectstest.GiveVanguard(t, g, me, vgHellsCaretaker, -1, -4)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	dead := effectstest.PushGraveyardCardForTest(me, "Big Thing")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == dead {
				me.Graveyard.Cards[i].TypeLine = "Creature — Giant"
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 5, 5
			}
		}
	})
	params := game.ActivateAbilityParams{
		Strict:       true,
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: dead}},
		SacrificeIDs: []uuid.UUID{fodder},
	}
	effectstest.B06AddMana(me, "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, params); err == nil {
		t.Fatal("activated for {2}")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "B", "B", "B")
	effectstest.B16Activate(t, g, me.ID, v, 0, params)
	if g.Battlefield.Contains(fodder) {
		t.Error("the sacrifice was not paid")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dead) {
		t.Error("the creature card did not return to the battlefield")
	}
}

// "At the beginning of your upkeep, put a land card from your library
// chosen at random onto the battlefield." — a land, never a nonland; not
// on an opponent's upkeep.
func TestVanguardHermitDruidAvatarPutsARandomLandOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, vgHermitDruid, -2, -2)
	var land uuid.UUID
	g.WithWriteLock(func() {
		land = uuid.New()
		me.Library.PushTop(game.Card{InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	})
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Fatal("the land came in on an opponent's upkeep")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(land) {
		t.Fatal("the only land card of the library is not on the battlefield")
	}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "basic-filler" {
			t.Errorf("a nonland card came onto the battlefield")
		}
	}
	// No land left: the next upkeep does nothing.
	before := len(me.Library.Cards)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Library.Cards) > before {
		t.Errorf("the library grew")
	}
}

// "The first creature spell you cast each turn costs {1} less to cast. The
// first noncreature spell each opponent casts each turn costs {1} more to
// cast."
func TestVanguardHeartwoodStorytellerAvatarPricesFirstSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, vgHeartwood, -1, 4)
	effectstest.AdvanceToMainOf(t, g, 0)
	bear := func() game.Card {
		return game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2}
	}
	if err := effectstest.SocB19CastWithPool(g, me, bear(), "G", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("my first creature spell was not {1} cheaper: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.SocB19CastWithPool(g, me, bear(), "G", 1, game.CastSpellParams{}); err == nil {
		t.Fatal("my second creature spell was also cheaper")
	}
	// My own noncreature spell is not taxed.
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}, "R", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("my noncreature spell was taxed: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	effectstest.AdvanceToMainOf(t, g, 1)
	shock := func() game.Card {
		return game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}
	}
	if err := effectstest.SocB19CastWithPool(g, opp, shock(), "R", 1, game.CastSpellParams{}); err == nil {
		t.Fatal("an opponent's first noncreature spell was not taxed")
	}
	if err := effectstest.SocB19CastWithPool(g, opp, shock(), "R", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("an opponent's first noncreature spell with {1} more: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.SocB19CastWithPool(g, opp, shock(), "R", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("an opponent's second noncreature spell was taxed: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.SocB19CastWithPool(g, opp, bear(), "G", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("an opponent's creature spell: %v", err)
	}
}
