package testsex

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_test.go — ADR 0018's #3013 amendment, sub-PR 1.
//
// A row's footprint is derived from the primitives its Do runs
// (footprint.go), so it cannot drift from the card's code. What can go
// wrong is a primitive's footprint() saying less than its Apply does: a
// step that changes a player or an object, or emits an event kind, that
// its declaration leaves out would let the #2884 check skip a prompt on
// a batch whose order shows. This test resolves every primitive that
// declares a footprint on a real board and fails on anything it changes
// or emits outside what game.FootprintDeclarationForTest — the check's
// own reading of the step — declares.

// conformancePayloadDamage is the probe's own keyed tail for
// PayloadExiledToGraveyardThenDamageEachOpponent.
var conformancePayloadDamage = effects.PayloadLandedDamagesEachOpponent("then/conformance-payload-damage")

func conformanceVampire(g *game.Game, me *game.Player) {
	effectstest.B21Push(g, me.ID, "Conformance Vampire", "Creature — Vampire", "", 1, 1)
}

// conformanceCase is one footprinter, resolved once.
type conformanceCase struct {
	step effects.Applier
	// target puts an opponent's vanilla creature on the item as its
	// one card target (ExileChosenTarget).
	target bool
	// subject gives the item a triggering event about a 2/3 creature of
	// its controller's that just entered (GainLifeEqualToSubject).
	subject bool
	// tappedSubject taps that subject first, for an untap of it (#8538).
	tappedSubject bool
	// subjectControlled names the subject's controller on its snapshot, as
	// the trigger dispatch does (Rampaging Ferocidon's "that creature's
	// controller", #9992).
	subjectControlled bool
	// targetPlayer puts an opponent on the item as its one player
	// target (TargetPlayerLosesLife).
	targetPlayer bool
	// stamped names the item's source object on it (StackItem.SourceObject),
	// as the trigger dispatch does: a step that reads its source only while
	// it is the same object refuses an item without it (#8659).
	stamped bool
	// departed destroys the item's source before the probe, so a damage
	// step deals its damage as the source last existed (CR 608.2h).
	departed bool
	// fromGraveyard is departed for a row that triggers from its card's
	// graveyard (Bloodghast's landfall, #10346): the item's source object
	// is stamped as the graveyard card it became, and its triggering event
	// is a land of mine entering.
	fromGraveyard bool
	// diedSource is departed for a dies trigger: the item's triggering event
	// is the source's own death, its object the source as it was (#8684).
	diedSource bool
	// diedPlusOneCounters is the number of +1/+1 counters the source had as
	// it died (DrawForEachCounterItHad, #8743).
	diedPlusOneCounters int
	// movedOn then exiles it from the graveyard, so no last-known record
	// matches the card any more (a commander gone to the command zone).
	movedOn bool
	// drew gives the item a triggering draw event: an opponent drew a
	// card (DamageThePlayerWhoDrew, ThePlayerWhoDrewLosesLife, #7824).
	drew bool
	// drawStep gives the item a triggering draw step: an opponent's
	// (TheDrawStepPlayerDraws, #7984).
	drawStep bool
	// upkeep gives the item a triggering upkeep: an opponent's
	// (TheUpkeepPlayerLosesLife, #8536; TheUpkeepPlayerDraws, #8581).
	upkeep bool
	// blocked gives the item a triggering becomes-blocked event: its
	// source, blocked by an opponent (TheBlockedDefenderLosesLife, #8693).
	blocked bool
	// left gives the item a triggering exit: an opponent's creature left
	// the battlefield under that opponent's control
	// (TheLeaverControllerDraws, #8089).
	left bool
	// cast gives the item a triggering cast: an opponent cast a spell
	// (TheCasterDraws, #8089).
	cast bool
	// playedLand gives the item a triggering land play: an opponent's
	// (TheLandPlayerDraws, #9070).
	playedLand bool
	// turnedUp makes the subject's event its being turned face up instead of
	// its entering (CounterOnTheTurnedFaceUp, #9070).
	turnedUp bool
	// died gives the item a triggering death: an opponent's nontoken
	// creature destroyed before the probe, the event naming the card in
	// its graveyard (ScheduleForTheDeadCard, #8089). Such a step emits
	// nothing: the probe proves it did something by the one delayed
	// trigger it queued, which must name that card, and holds it to
	// declaring the card read.
	died bool
	// exilesDead is died for a step that exiles the dead card from its
	// graveyard with no link (ExileTheDeadCard, #8657): the probe proves it
	// did something by the card reaching exile, and holds the step to
	// declaring it written.
	exilesDead bool
	// ptTarget is a step that registers a power and toughness record on
	// its one card target and emits no event (SwitchEachTargetPTUntilEOT,
	// TargetHasBasePTUntilEOT, #8657): the probe proves it did something
	// by the target's power and toughness changing, and holds it to
	// declaring the target written.
	ptTarget bool
	// imprints is died for a step that exiles the dead card with its
	// source and returns the cards already exiled with it
	// (ExileDeadCardReturnOthers, #8298). An opponent's card is exiled
	// with the source first, so the return has something to move, and the
	// usual checks hold the step to its declaration.
	imprints bool
	// payload puts two of my cards in exile and names them on the item's
	// Payload, as a Build freezes "the cards exiled with this"
	// (PayloadExiledToGraveyardThenDamageEachOpponent, #9881).
	payload bool
	// discarded gives the item a triggering discard: a card of mine put
	// into my graveyard before the probe, the event naming it
	// (ExileTheDiscardedCard, #8508). The probe proves it did something
	// by that card reaching exile linked to the source.
	discarded bool
	// copies gives the item a triggering cast: an artifact spell of mine,
	// on the stack as the probe runs (CopyTriggeringSpell, #8616). The copy
	// it makes is resolved before the board is compared, since the step
	// answers for the token too.
	copies bool
	// grants is a step that registers a keyword record on the item's
	// subject (with attacked, on the attacking source) and emits no event (TheEnteredGainsUntilEOT, #8128): it
	// needs subject, the probe proves it did something by the subject's
	// keywords, and holds it to declaring the subject written.
	grants bool
	// grantsEach is a step that registers a keyword record on every
	// creature its controller controls and emits no event
	// (CreaturesYouControlGainUntilEOT, #8089): the probe holds who has
	// that keyword afterwards to exactly the objects declared written.
	grantsEach string
	// restricts is a step that registers a combat restriction on its
	// source and emits no event (ThisRestrictedThisTurn, #8578): the probe
	// proves it did something by the source's restrictions, and holds it
	// to declaring the source written.
	restricts bool
	// keywords is a step that registers a keyword record on its source
	// and emits no event (ThisKeywordsUntilEOT, #8724): the probe proves
	// it did something by the source's keywords, and holds it to
	// declaring the source written.
	keywords bool
	// keyword is the keyword a keywords step gives its source; "" is
	// vigilance. SuspectThis's is menace (CR 701.60c).
	keyword string
	// becomes is a step that registers a type and ability record on its
	// target and emits no event (TheTargetBecomesAndGains, #8572): the
	// probe proves it did something by the target being a Demon, and holds
	// it to declaring the target written.
	becomes bool
	// board seeds permanents before the probe, outside the write lock
	// (the seeding helpers take it): Cordial Vampire's Vampires (#8298).
	board func(g *game.Game, me *game.Player)
	// suspects marks a suspect-and-goad step, which emits nothing (#8686).
	suspects bool
	// setup arranges the board before the probe, under the write lock:
	// an If's condition made to hold (#3033).
	setup func(t *testing.T, g *game.Game, me *game.Player, src uuid.UUID)
	// castCost gives the item a triggering cast: an artifact spell of mine
	// with this mana cost, on the stack as the probe runs, paid from a pool
	// of white (CreateTokenThenPutPlusOneCounters' "that spell's mana
	// value", #8673). Nothing resolves it.
	castCost string
	// x is the item's XValue, as XFromCast stamps it (CreateXByXToken).
	x int
	// amount is the item's Params.Amount, as a row's Build freezes it
	// (Gap8DrainItemAmount).
	amount int
	// damaged gives the item a triggering combat damage event: its
	// source dealt 2 combat damage to an opponent
	// (DamagedPlayerDiscardsStep, #8346).
	damaged bool
	// damagedBy is damaged with an opponent's creatures as the dealers:
	// the event's Actor is that opponent (TheDamagerControllerDraws,
	// #8577).
	damagedBy bool
	// attacked gives the item a triggering attack event: its source
	// attacking an opponent (DamageAttackedPlayer, #7754).
	attacked bool
	// attackedByOpp is attacked by an opponent instead: the event's Actor
	// is that opponent, at the next seat after them (a Curse's "the
	// attacking opponent does the same", #8498).
	attackedByOpp bool
	// pumps marks a step that registers a P/T record on its source and
	// emits no event (ThisGetsUntilEOT, #7817): the probe proves it did
	// something by the source's power instead, and it must emit nothing.
	pumps bool
	// pumpsOther is pumps for a step that pumps every other attacker: the
	// creature board puts there, named "Conformance Attacker", grows, is
	// declared written, and the step emits nothing.
	pumpsOther bool
	// pumpsOwn is pumps for a step that pumps every creature its
	// controller controls (#8757): those that grow are the controller's,
	// each is declared written, and the step emits nothing.
	pumpsOwn bool
	// silent is a step that registers a layer-7c record on its source and
	// emits no event (DoubleThisPower, #7836). The probe proves it did
	// something by the source's power instead, and holds it to declaring
	// the source written.
	silent bool
	// inert is a step declared only where it does nothing
	// (WhenYouDoIfSourceCounters below its threshold, #8576): it must
	// emit nothing and declare its source read.
	inert bool
	// graveyardTarget puts a creature card of the controller's with this
	// mana cost in their graveyard as the item's one card target, and
	// experience gives them that many experience counters
	// (ReturnChosenCardByExperience, #8581).
	graveyardTarget string
	experience      int
	// promises is a step that grants its controller a next-spell promise
	// and emits no event (GrantNextSpellPromise, #8581): the probe proves
	// it did something by the new promise.
	promises bool
	// addsPhases is the number of phases an AddPhases case adds to the
	// turn (#8721); with a rider, one delayed trigger is bound to the
	// first added combat. main puts the game in a main phase first.
	addsPhases int
	main       bool
	// reflexive is a WhenYouDoIfSourceCounters step at its threshold
	// that declares what its reflexive trigger does (GrowsChosen,
	// #8576): the trigger is made, its target is the source, and it
	// resolves before the probe reads what changed.
	reflexive bool
}

// ifCase is an If case: its condition is made to hold by setup, and its
// Then step must emit something for the probe to prove anything.
func ifCase(cond effects.Condition, then effects.Applier, setup func(t *testing.T, g *game.Game, me *game.Player, src uuid.UUID)) conformanceCase {
	return conformanceCase{step: effects.If{Cond: cond, Then: []effects.Applier{then}}, setup: setup}
}

// footprintConformanceCases has one case per type that implements
// footprinter, keyed by the type's name.
// TestEveryFootprinterHasAConformanceCase keeps the two lists equal.
var footprintConformanceCases = map[string]conformanceCase{
	"GainLife": {step: effects.GainLife{Amount: 3}},
	// "You lose N life" (Bitterblossom, Phyrexian Arena, #7779).
	"GainLife:loss": {step: effects.GainLife{Amount: -2}},
	// #8684: "it deals damage equal to its power to each opponent" from a
	// source that died, at its last-known power, and from the entering
	// subject.
	"ItDiedDealsDamageEqualToItsPowerToEachOpponent": {step: effects.ItDiedDealsDamageEqualToItsPowerToEachOpponent{}, diedSource: true},
	// #9903: Ukkima, Stalking Shadow's "it deals X damage to target player
	// and you gain X life", X the power it left with.
	"ItLeftDealsItsPowerToTargetPlayerAndYouGainThatMuch": {step: effects.ItLeftDealsItsPowerToTargetPlayerAndYouGainThatMuch{}, diedSource: true, targetPlayer: true},
	"TheSubjectDealsDamageEqualToItsPowerToEachOpponent":  {step: effects.TheSubjectDealsDamageEqualToItsPowerToEachOpponent{}, subject: true},
	"DrawCards":             {step: effects.DrawCards{N: 2}},
	"DrawThatMany":          {step: effects.DrawThatMany{}, damaged: true},
	"MillCards":             {step: effects.MillCards{N: 2}},
	"TargetPlayerMillsStep": {step: effects.TargetPlayerMillsStep{N: 2}, targetPlayer: true},
	// #8129: Stella Lee's impulse draw, both windows.
	"ExileTopYouMayPlay":                 {step: effects.ExileTopYouMayPlay{N: 2}},
	"ExileTopYouMayPlay:until-next-turn": {step: effects.ExileTopYouMayPlay{N: 1, Window: effects.ImpulseUntilEndOfYourNextTurn}},
	// #8460: Valakut Exploration's, linked to its source.
	"ExileTopYouMayPlay:while-exiled-with-source": {step: effects.ExileTopYouMayPlay{N: 1, Window: effects.ImpulseWhileExiledWithSource}},
	// #8680: Theater of Horrors' exile, linked to its source with no grant.
	"ExileTopYouMayPlay:linked-by-source-static": {step: effects.ExileTopYouMayPlay{N: 1, Window: effects.ImpulseLinkedBySourceStatic}},
	"Scry": {step: effects.Scry{N: 2}},
	// A proliferate (#8464) over a creature with a +1/+1 counter and a
	// player with an experience counter, every candidate chosen.
	"Proliferate": {step: effects.Proliferate{}, board: func(g *game.Game, me *game.Player) {
		grown := effectstest.PushBattlefieldCreature(g, me.ID)
		g.WithWriteLock(func() {
			_ = g.AddCounterForEffect(grown, game.CounterPlusOne, 1)
			me.Counters = map[string]int{"experience": 1}
		})
	}},
	"Surveil":   {step: effects.Surveil{N: 2}},
	"GetEnergy": {step: effects.GetEnergy{N: 2}},
	// "You get that many {E}" off the triggering combat damage (#8573).
	"GetEnergyThatMany": {step: effects.GetEnergyThatMany{}, damaged: true},
	"CreateToken":       {step: effects.CreateToken{Template: effects.TokenCard("1/1 green Elf Warrior"), N: 2}},
	// #8159: Ruin Crab's "each opponent mills three cards".
	"MillEachOpponent": {step: effects.MillEachOpponent{N: 2}},
	// Tireless Provisioner and Ant-Man's Army (#4455, #3556): the
	// Treasure answer, the first option, which the probe's prompt
	// answerer picks.
	"CreateFoodOrTreasureStep": {step: effects.CreateFoodOrTreasureStep{Question: "Food or Treasure?"}},
	"BecomeTheMonarch":         {step: effects.BecomeTheMonarch{}},
	// S9-06: the head chef and a player counter with no rule of its own.
	"BecomeHeadChef":    {step: effects.BecomeHeadChef{}},
	"GetPlayerCounters": {step: effects.GetPlayerCounters{Kind: effects.CounterAcorn, N: 2}},
	// #8616: Arixmethes' slumber counter, off a source with three.
	"CounterOffThis": {step: effects.CounterOffThis{Kind: "slumber", N: 1}, setup: func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
		if err := g.AddCounterForEffect(src, "slumber", 3); err != nil {
			t.Fatalf("seeding the source's counters: %v", err)
		}
	}},
	// #8616: Salinae's copy of an artifact spell, resolved into its token.
	"CopyTriggeringSpell": {step: effects.CopyTriggeringSpell{Size: 1, Subtype: "Fish"}, copies: true},
	"CounterOnThis":       {step: effects.CounterOnThis{Kind: game.CounterPlusOne, N: 2}},
	// #8576: Earthbender Ascension's "When you do, if it has four or more
	// quest counters on it", on a source with two: the step is declared
	// only while it can't make its reflexive trigger, so it does nothing.
	"WhenYouDoIfSourceCounters": {step: effects.WhenYouDoIfSourceCounters{Kind: "quest", AtLeast: 4,
		Label: "conformance — when you do", Body: effects.AntManCounterBody}, inert: true,
		setup: func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			if err := g.AddCounterForEffect(src, "quest", 2); err != nil {
				t.Fatalf("quest counters on the source: %v", err)
			}
		}},
	// #8576: the same step at its threshold, declaring its reflexive
	// +1/+1 counter on a creature its controller chooses (the source).
	"WhenYouDoIfSourceCounters:charged": {step: effects.WhenYouDoIfSourceCounters{Kind: "quest", AtLeast: 4,
		Label: "conformance — when you do", Body: effects.AntManCounterBody, GrowsChosen: true}, reflexive: true,
		setup: func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			if err := g.AddCounterForEffect(src, "quest", 4); err != nil {
				t.Fatalf("quest counters on the source: %v", err)
			}
		}},
	// #8151: Thermo-Alchemist's "untap this creature", on a tapped source.
	"UntapThis": {step: effects.UntapThis{}, setup: func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
		if err := g.TapTargetForEffect(src); err != nil {
			t.Fatalf("tapping the source: %v", err)
		}
	}},
	// #8377: Mossborn Hydra's "double the number of +1/+1 counters on
	// this creature", on a source with two.
	"DoubleCountersOnThis": {step: effects.DoubleCountersOnThis{Kind: game.CounterPlusOne}, setup: func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
		if err := g.AddCounterForEffect(src, game.CounterPlusOne, 2); err != nil {
			t.Fatalf("seeding the source's counters: %v", err)
		}
	}},
	// #8463: Lotus Cobra's "add one mana of any color", and a fixed
	// colour.
	"AddMana":       {step: effects.AddMana{Produced: "{W|U|B|R|G}"}},
	"AddMana:fixed": {step: effects.AddMana{Produced: "{G}{G}"}},
	// #8729: Tesak, Judith's Hellhound's "add {R} for each attacking creature".
	"AddManaForEachAttacker": {step: effects.AddManaForEachAttacker{Color: "R"},
		board: func(g *game.Game, _ *game.Player) {
			id := effectstest.B21Push(g, g.Seats[1].ID, "Conformance Attacker", "Creature — Bear", "", 2, 2)
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
						c.AttackingTarget = g.Seats[0].ID
					}
				}
			})
		}},
	// #8461: Drana's counters on attackers, with the source attacking.
	"CounterOnEachAttackingCreatureYouControl": {step: effects.CounterOnEachAttackingCreatureYouControl{}, setup: func(t *testing.T, g *game.Game, me *game.Player, src uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == src {
				c.AttackingTarget = g.Seats[1].ID
			}
		}
	}},
	// #8461: Murmuration's Storm Crows, two spells cast this turn.
	"CreateTokensForEachSpellYouCastThisTurn": {step: effects.CreateTokensForEachSpellYouCastThisTurn{Template: effects.TokenCard("1/2 blue Bird with flying named Storm Crow")}, setup: func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
		g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{me.ID: {Total: 2}}
	}},
	// #8461: Arvinox's face-down exile of each opponent's bottom card.
	"ExileBottomOfEachOpponentsLibraryFaceDown": {step: effects.ExileBottomOfEachOpponentsLibraryFaceDown{Permission: game.CastPermission{
		CastOnly: true, AnyColor: true, Duration: game.WhileInZoneDuration(), Filter: game.PermissionFilter{NonLandPermanentOnly: true},
	}}, board: func(g *game.Game, me *game.Player) {
		for _, p := range g.Seats {
			if p != me {
				effectstest.B02TopOfLibrary(p, "Conformance Bottom", "Creature — Bear")
			}
		}
	}},
	// #8461: Vengeful Ancestor's ping, the source attacking.
	"AttackerDamagesItsController": {step: effects.AttackerDamagesItsController{N: 1}, attacked: true},
	// "Double this creature's power" (Devilish Valet, #7836).
	"DoubleThisPower":    {step: effects.DoubleThisPower{Label: "Footprint conformance — double power"}, silent: true},
	"DamageEachOpponent": {step: effects.DamageEachOpponent{N: 2}},
	// #10346: Fanatic of Mogis' damage equal to my devotion to red, off a
	// source that costs {R}{R}.
	"DamageEachOpponentForDevotion": {step: effects.DamageEachOpponentForDevotion{Color: "R"},
		setup: func(_ *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == src {
					g.Battlefield.Cards[i].ManaCost = "{R}{R}"
				}
			}
		}},
	// #9897: Gray Merchant of Asphodel's drain for my devotion to black,
	// off a source that costs {B}{B}.
	"DrainEachOpponentForDevotion": {step: effects.DrainEachOpponentForDevotion{Color: "B"},
		setup: func(_ *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == src {
					g.Battlefield.Cards[i].ManaCost = "{B}{B}"
				}
			}
		}},
	// #10346: Bloodghast's return of its own card from my graveyard.
	"ReturnThisCardToTheBattlefield": {step: effects.ReturnThisCardToTheBattlefield{}, fromGraveyard: true},
	// #8659: Giggling Skitterspike's damage equal to its power.
	"ThisDealsDamageEqualToItsPowerToEachOpponent": {step: effects.ThisDealsDamageEqualToItsPowerToEachOpponent{}, stamped: true},
	// #8657: Inversion Behemoth's switch, Octavia's base 8/8 and Patron of
	// the Vein's exile of the dead card.
	"SwitchEachTargetPTUntilEOT": {step: effects.SwitchEachTargetPTUntilEOT{Label: "probe switch"}, target: true, ptTarget: true, board: conformanceLopsidedTarget},
	"TargetHasBasePTUntilEOT":    {step: effects.TargetHasBasePTUntilEOT{Power: 8, Toughness: 8, Label: "probe base"}, target: true, ptTarget: true},
	"ExileTheDeadCard":           {step: effects.ExileTheDeadCard{}, exilesDead: true},
	// #7817: Steppe Lynx's and Brazen Wolves' pump of their own source.
	"ThisGetsUntilEOT": {step: effects.ThisGetsUntilEOT{Power: 2, Toughness: 2, Label: "probe pump"}, pumps: true},
	// #8757: Canyon Jerboa's "creatures you control get +1/+1", on the
	// source and another of the controller's creatures and not on an
	// opponent's.
	"PumpEachCreatureYouControl": {step: effects.PumpEachCreatureYouControl{Power: 1, Toughness: 1, Label: "probe pump"}, pumpsOwn: true,
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Bear A", "Creature — Bear", "", 2, 2)
			effectstest.B21Push(g, g.Seats[1].ID, "Conformance Bear B", "Creature — Bear", "", 2, 2)
		}},
	// #8852: Riot Ringleader's "Human creatures you control get +1/+0",
	// here the source's own type: the source and the controller's other
	// Test grow, and neither the controller's Bear nor an opponent's Test.
	"PumpEachCreatureYouControl:subtype": {step: effects.PumpEachCreatureYouControl{Subtype: "Test", Power: 1, Label: "probe pump"}, pumpsOwn: true,
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Test A", "Creature — Test", "", 2, 2)
			effectstest.B21Push(g, me.ID, "Conformance Bear", "Creature — Bear", "", 2, 2)
			effectstest.B21Push(g, g.Seats[1].ID, "Conformance Test B", "Creature — Test", "", 2, 2)
		}},
	// #9903: Jyoti, Moag Ancient's "land creatures you control get +X/+X,
	// where X is its power": the controller's two land creatures grow by
	// the source's 2, and neither the source, the controller's Bear nor an
	// opponent's land creature does.
	"LandCreaturesYouControlGetSourcePowerUntilEOT": {step: effects.LandCreaturesYouControlGetSourcePowerUntilEOT{Label: "probe pump"}, pumpsOwn: true, stamped: true,
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Dryad A", "Land Creature — Forest Dryad", "", 1, 1)
			effectstest.B21Push(g, me.ID, "Conformance Dryad B", "Land Creature — Forest Dryad", "", 1, 1)
			effectstest.B21Push(g, me.ID, "Conformance Bear", "Creature — Bear", "", 2, 2)
			effectstest.B21Push(g, g.Seats[1].ID, "Conformance Dryad C", "Land Creature — Forest Dryad", "", 1, 1)
		}},
	// #8746: Asmoranomardicadaistinaculdacar's Kitchen's chaos sacrifice,
	// the first permanent offered taken: one card drawn, one life lost.
	"SacrificeAnyArtifactsOrCreaturesDrawAndLose": {step: effects.SacrificeAnyArtifactsOrCreaturesDrawAndLose{Question: "probe sacrifice"},
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Thopter", "Artifact Creature — Thopter", "", 1, 1)
			for i := 0; i < 2; i++ {
				effectstest.B02TopOfLibrary(me, "Conformance Library Card", "Instant")
			}
		}},
	// #8508: Demolisher Spawn's "other attacking creatures get +4/+4".
	"OtherAttackersGetUntilEOT": {step: effects.OtherAttackersGetUntilEOT{Power: 4, Toughness: 4, Label: "probe pump"}, pumpsOther: true,
		board: func(g *game.Game, _ *game.Player) {
			id := effectstest.B21Push(g, g.Seats[1].ID, "Conformance Attacker", "Creature — Bear", "", 2, 2)
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
						c.AttackingTarget = g.Seats[0].ID
					}
				}
			})
		}},
	// #8852: Iroh, Firebending Instructor's "attacking creatures get
	// +1/+1": the one attacker grows, whoever controls it, and the source,
	// which isn't attacking here, doesn't.
	"AttackingCreaturesGetUntilEOT": {step: effects.AttackingCreaturesGetUntilEOT{Power: 1, Toughness: 1, Label: "probe pump"}, pumpsOther: true,
		board: func(g *game.Game, _ *game.Player) {
			id := effectstest.B21Push(g, g.Seats[1].ID, "Conformance Attacker", "Creature — Bear", "", 2, 2)
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
						c.AttackingTarget = g.Seats[0].ID
					}
				}
			})
		}},
	// #8852: Kangee, Sky Warden's "attacking creatures with flying get
	// +2/+0": of two attackers, only the one with flying grows.
	"AttackingCreaturesGetUntilEOT:flying": {step: effects.AttackingCreaturesGetUntilEOT{Power: 2, WithKeyword: "flying", Label: "probe pump"}, pumpsOther: true,
		board: func(g *game.Game, _ *game.Player) {
			flier := effectstest.B21Push(g, g.Seats[1].ID, "Conformance Attacker", "Creature — Bird", "", 2, 2)
			walker := effectstest.B21Push(g, g.Seats[1].ID, "Conformance Walker", "Creature — Bear", "", 2, 2)
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					c := &g.Battlefield.Cards[i]
					if c.InstanceID == flier || c.InstanceID == walker {
						c.AttackingTarget = g.Seats[0].ID
					}
					if c.InstanceID == flier {
						c.Keywords = append(c.Keywords, "flying")
					}
				}
			})
		}},
	// #8508: Pyrogoyf's "that creature deals damage equal to its power to
	// any target", at a player, at a creature that dies and at one that
	// lives.
	"TheEnteredDamagesTarget:player": {step: effects.TheEnteredDamagesTarget{}, subject: true, targetPlayer: true},
	"TheEnteredDamagesTarget:lethal": {step: effects.TheEnteredDamagesTarget{}, subject: true, target: true},
	"TheEnteredDamagesTarget:survives": {step: effects.TheEnteredDamagesTarget{}, subject: true, target: true, board: func(g *game.Game, me *game.Player) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Controller != me.ID {
				c.Toughness = 9
			}
		}
	}},
	// #8508: "you may pay {1}. If you do, …", paid with a Plains: a card
	// (Mentor of the Meek) and a copy of the source (Copy Catchers).
	"MayPay:draw": {step: effects.MayPay{Cost: "{1}", Question: "Pay {1}?", Then: effects.MayPayDrawACard}, board: conformancePlains},
	"MayPay:copy": {step: effects.MayPay{Cost: "{1}", Question: "Pay {1}?", Then: conformancePaidCopy}, board: conformancePlains},
	// #9282 (trig118): "sacrifice this unless you pay {1}", paid with a
	// Plains, and declined (no mana, so the source is sacrificed).
	"UpkeepPayUnless:paid":     {step: trig118SacrificeUnlessPaid, board: conformancePlains},
	"UpkeepPayUnless:declined": {step: trig118SacrificeUnlessPaid},
	"CreateTokenCopyOfThis":    {step: effects.CreateTokenCopyOfThis{}},
	"If:delirium": ifCase(effects.B24CondDelirium{}, effects.MillCards{N: 2},
		func(_ *testing.T, _ *game.Game, me *game.Player, _ uuid.UUID) {
			for _, tl := range []string{"Artifact", "Enchantment", "Creature — Bear", "Land"} {
				effectstest.PushGraveyardPermanent(me, "Grave "+tl, tl, "{1}")
			}
		}),
	"DamageEachOpponent:departed": {
		step: effects.DamageEachOpponent{N: 2}, departed: true,
	},
	"DamageController": {step: effects.DamageController{N: 2}},
	"DamageEachOpponent:moved-on": {
		step: effects.DamageEachOpponent{N: 2}, departed: true, movedOn: true,
	},
	"DamageController:departed": {step: effects.DamageController{N: 2}, departed: true},
	"TargetPlayerLosesLife":     {step: effects.TargetPlayerLosesLife{N: 2}, targetPlayer: true},
	// #8719: Vein Ripper's "target opponent loses 2 life and you gain 2 life".
	"TargetPlayerLosesYouGain": {step: effects.TargetPlayerLosesYouGain{N: 2}, targetPlayer: true},
	// #7754: Hellrider's ping, and "to defending player" as it resolves.
	"DamageAttackedPlayer": {step: effects.DamageAttackedPlayer{N: 2}, attacked: true},
	// #7824: Underworld Dreams' and Sheoldred's opponent who drew.
	"DamageThePlayerWhoDrew": {step: effects.DamageThePlayerWhoDrew{N: 2}, drew: true},
	// Nelly Borca's "the controller of those creatures … draw a card" (#8577).
	"TheDamagerControllerDraws":       {step: effects.TheDamagerControllerDraws{N: 1}, damagedBy: true},
	"DamageThePlayerWhoDrew:departed": {step: effects.DamageThePlayerWhoDrew{N: 2}, drew: true, departed: true},
	"ThePlayerWhoDrewLosesLife":       {step: effects.ThePlayerWhoDrewLosesLife{N: 2}, drew: true},
	// #7984: Howling Mine's and Rites of Flourishing's "that player".
	"TheDrawStepPlayerDraws": {step: effects.TheDrawStepPlayerDraws{N: 2}, drawStep: true},
	// #8581: Ghirapur Orrery's "that player draws three cards".
	"TheUpkeepPlayerDraws": {step: effects.TheUpkeepPlayerDraws{N: 3}, upkeep: true},
	// #8089: Takenuma's "its controller draws a card".
	"TheLeaverControllerDraws": {step: effects.TheLeaverControllerDraws{N: 2}, left: true},
	// #8295: Massacre Wurm's "that player loses 2 life".
	"TheLeaverControllerLosesLife": {step: effects.TheLeaverControllerLosesLife{N: 2}, left: true},
	// #8536: Persistent Constrictor's "they lose 1 life".
	"TheUpkeepPlayerLosesLife": {step: effects.TheUpkeepPlayerLosesLife{N: 2}, upkeep: true},
	// #8693: afflict's "defending player loses 2 life".
	"TheBlockedDefenderLosesLife": {step: effects.TheBlockedDefenderLosesLife{N: 2}, blocked: true},
	// #8089: Coal Hill School's "that player draws a card".
	"TheCasterDraws": {step: effects.TheCasterDraws{N: 2}, cast: true},
	// #9070: Horn of Greed's "that player draws a card", Salt Road Ambushers'
	// counters on the creature turned up, and the two "each player" upkeeps.
	"TheLandPlayerDraws":                {step: effects.TheLandPlayerDraws{N: 2}, playedLand: true},
	"CounterOnTheTurnedFaceUp":          {step: effects.CounterOnTheTurnedFaceUp{Kind: game.CounterPlusOne, N: 2}, subject: true, turnedUp: true},
	"EachPlayerDrawsCards":              {step: effects.EachPlayerDrawsCards{N: 2}},
	"EachPlayerDrawsACardAndLosesALife": {step: effects.EachPlayerDrawsACardAndLosesALife{}},
	// #8128: Rapid Augmenter's "it gains haste until end of turn".
	"TheEnteredGainsUntilEOT": {step: effects.TheEnteredGainsUntilEOT{Keywords: []string{"haste"}, Label: "probe haste"}, subject: true, grants: true},
	"CounterOnTheEntered":     {step: effects.CounterOnTheEntered{Kind: game.CounterPlusOne, N: 1}, subject: true},
	// #10346: Tribute to the World Tree's "draw a card if its power is 3 or
	// greater. Otherwise, put two +1/+1 counters on it", on the 2/3 subject
	// (the counters) and at 2 (the draw).
	"IfElse:entered-power": {step: effects.IfElse{Cond: effects.EnteredPowerAtLeast{N: 3},
		Then: []effects.Applier{effects.DrawCards{N: 1}}, Else: []effects.Applier{effects.CounterOnTheEntered{Kind: game.CounterPlusOne, N: 2}}}, subject: true},
	"IfElse:entered-power-draws": {step: effects.IfElse{Cond: effects.EnteredPowerAtLeast{N: 2},
		Then: []effects.Applier{effects.DrawCards{N: 1}}, Else: []effects.Applier{effects.CounterOnTheEntered{Kind: game.CounterPlusOne, N: 2}}}, subject: true},
	// #8579: Frontier Warmonger's menace, on the attacker its event names
	// (with attacked, grants checks the attacking source).
	"TheAttackerGainsUntilEOT": {step: effects.TheAttackerGainsUntilEOT{Keywords: []string{"haste"}, Label: "probe haste"}, attacked: true, grants: true},
	// #8693: an "attacks alone" row names its keywords.
	"TheAttackerGainsUntilEOT:lone": {step: effects.TheAttackerGainsUntilEOT{Keywords: []string{"haste"}, Label: "probe lone haste", Lone: true}, attacked: true, grants: true},
	// #8581: Meren of Clan Nel Toth's end step, both ways, and
	// Mycosynthwave's chaos.
	"ReturnChosenCardByExperience:hand":        {step: effects.ReturnChosenCardByExperience{}, graveyardTarget: "{2}{G}"},
	"ReturnChosenCardByExperience:battlefield": {step: effects.ReturnChosenCardByExperience{}, graveyardTarget: "{1}", experience: 1},
	"GrantNextSpellPromise":                    {step: effects.GrantNextSpellPromise{From: "probe", Promise: game.NextSpellPromise{AffinityFor: "Artifact", Text: "probe"}}, promises: true},
	// #8487: Marauding Raptor's damage to the creature that entered, the
	// 2/3 surviving it, and the same damage made lethal.
	"DamageTheEnteredPermanent":        {step: effects.DamageTheEnteredPermanent{N: 2}, subject: true},
	"DamageTheEnteredPermanent:lethal": {step: effects.DamageTheEnteredPermanent{N: 3}, subject: true},
	// #8487: Bladegriff Prototype's destroy, on the opponent's creature.
	"DestroyChosenTarget": {step: effects.DestroyChosenTarget{}, target: true},
	// #9881: Noxious Gearhulk's destroy, then life equal to the toughness.
	"DestroyTargetGainItsToughness": {step: effects.DestroyTargetGainItsToughness{}, target: true},
	// #8538: Amulet of Vigor's "untap it".
	"UntapTheEntered": {step: effects.UntapTheEntered{}, subject: true, tappedSubject: true},

	// #8578: Rapid Augmenter's "can't be blocked this turn" and Junk
	// Winder's tap.
	"ThisRestrictedThisTurn": {step: effects.ThisRestrictedThisTurn{Restrictions: game.CantBeBlocked, Label: "probe unblockable"}, restricts: true},
	"ThisKeywordsUntilEOT":   {step: effects.ThisKeywordsUntilEOT{Keywords: []string{"vigilance"}, Label: "probe vigilance"}, keywords: true},
	// #10049: suspecting the source grants menace through the layers.
	"SuspectThis": {step: effects.SuspectThis{}, keywords: true, keyword: "menace"},
	// #8572: Uro's sacrifice and land drop, a bounce land's return, and
	// Clavileño's Demon grant.
	"SacrificeThisUnlessItEscapedStep": {step: effects.SacrificeThisUnlessItEscapedStep{}},
	"PutFromHandOntoBattlefield": {step: effects.MayPutALandFromHand("Conformance"), board: func(_ *game.Game, me *game.Player) {
		effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
	}},
	"PutFromHandOntoBattlefield:tapped": {step: effects.MayPutALandFromHandTapped("Conformance"), board: func(_ *game.Game, me *game.Player) {
		effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
	}},
	// A shockland, its 2 life paid.
	"PutFromHandOntoBattlefield:shockland": {step: effects.MayPutALandFromHand("Conformance"), board: func(_ *game.Game, me *game.Player) {
		effectstest.HandCardForTest(me, "Breeding Pool", "Land — Forest Island", effectstest.OracleByName("Breeding Pool"))
	}},
	"ReturnALandYouControl": {step: effects.ReturnALandYouControl{Question: "Conformance — return a land you control to its owner's hand"}, board: func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	}},
	"TheTargetBecomesAndGains": {step: effects.TheTargetBecomesAndGains{Subtype: "Demon",
		Keys: []string{"clavileno-first-of-the-blessed/demon-dies"}, Label: "probe Demon"}, target: true, becomes: true},
	"TapChosenTargetAndFreeze": {step: effects.TapChosenTargetAndFreeze{Label: "probe freeze"}, target: true},
	// #8089: Agyrem's "return it at the beginning of the next end step".
	// #8721: Moraug's "after this phase, there is an additional combat
	// phase; at the beginning of that combat, untap all creatures you
	// control", and the bare extra combat.
	"AddPhases": {step: effects.AddPhases{Anchor: game.PhaseAnchor{Kind: game.AnchorThisPhase}, Kinds: []game.PhaseKind{game.PhaseKindCombat},
		AtThatCombat: &effects.ScheduleDelayedTrigger{Label: "Footprint conformance — untap", Body: effects.UntapAllYouControlAtThatCombatBody}}, addsPhases: 1},
	"AddPhases:combat-and-main":      {step: effects.ExtraCombatAndMainAfterThisMain(), addsPhases: 2, main: true},
	"ScheduleForTheDeadCard":         {step: effects.ScheduleForTheDeadCard{Label: "Footprint conformance — return it", Body: conformanceReturnBody}, died: true},
	"DamageAttackedPlayer:defending": {step: effects.DamageAttackedPlayer{N: 2, ToDefendingPlayer: true}, attacked: true},
	"EachOpponentLosesLife":          {step: effects.EachOpponentLosesLife{N: 2}},
	"Gap8DrainItemAmount":            {step: effects.Gap8DrainItemAmount{}, amount: 2},
	// #8298: Elenda's "X 1/1 Vampire tokens", X frozen on the item.
	"CreateTokensForItemAmount": {step: effects.CreateTokensForItemAmount{Template: effects.TokenCard("1/1 white Vampire with lifelink")}, amount: 2},
	// #8743: Nested Shambler's tapped Squirrels and Goldvein Hydra's
	// tapped Treasures.
	"CreateTokensForItemAmount:tapped": {step: effects.CreateTokensForItemAmount{Template: effects.TreasureToken(), Tapped: true}, amount: 2},
	// #8298: Cordial Vampire's counters, on two of the controller's
	// Vampires and not on an opponent's.
	"CounterOnEachOfTypeYouControl": {step: effects.CounterOnEachOfTypeYouControl{Subtype: "Vampire"},
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Vampire A", "Creature — Vampire", "", 1, 1)
			effectstest.B21Push(g, me.ID, "Conformance Vampire B", "Creature — Vampire Knight", "", 2, 2)
			effectstest.B21Push(g, g.Seats[1].ID, "Conformance Vampire C", "Creature — Vampire", "", 1, 1)
		}},
	// #8341: Cathars' Crusade's counters, on each of the controller's
	// creatures and not on an opponent's.
	// #8089: Ten Wizards Mountain's flying, on both of my creatures and
	// not on the opponent's. It emits nothing, so grantsEach proves it did
	// something by who has the keyword.
	"CreaturesYouControlGainUntilEOT": {step: effects.CreaturesYouControlGainUntilEOT{Keywords: []string{"flying"}, Label: "probe flying"}, grantsEach: "flying",
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Bear A", "Creature — Bear", "", 2, 2)
			effectstest.B21Push(g, g.Seats[1].ID, "Conformance Bear B", "Creature — Bear", "", 2, 2)
			effectstest.B21Push(g, me.ID, "Conformance Rock", "Artifact", "", 0, 0)
		}},
	// #8488: printed offspring's 1/1 copy of the item's source.
	"OffspringCopyOfThis": {step: effects.OffspringCopyOfThis{}},
	"CounterOnEachCreatureYouControl": {step: effects.CounterOnEachCreatureYouControl{N: 1},
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Bear A", "Creature — Bear", "", 2, 2)
			effectstest.B21Push(g, me.ID, "Conformance Bear B", "Creature — Bear", "", 2, 2)
			effectstest.B21Push(g, g.Seats[1].ID, "Conformance Bear C", "Creature — Bear", "", 2, 2)
		}},
	// #8346: Sword of Feast and Famine's "that player discards a card"
	// and "untap all lands you control", and Sword of Fire and Ice's
	// "2 damage to any target" at a player.
	"DamagedPlayerDiscardsStep": {step: effects.DamagedPlayerDiscardsStep{N: 1}, damaged: true},
	// #8742: "whenever this creature deals combat damage to a player" bodies
	// that act on the board or on life totals.
	"CounterOnTheDamager":                {step: effects.CounterOnTheDamager{Kind: game.CounterPlusOne, N: 1}, damaged: true},
	"ThatMuchToEachOtherOpponent":        {step: effects.ThatMuchToEachOtherOpponent{}, damaged: true},
	"TheDamagedPlayerLosesHalfTheirLife": {step: effects.TheDamagedPlayerLosesHalfTheirLife{}, damaged: true},
	"GainControlOfTheDamagedPlayersArtifacts": {step: effects.GainControlOfTheDamagedPlayersArtifacts{Label: "Conformance theft"}, damaged: true,
		board: func(g *game.Game, me *game.Player) {
			for _, p := range g.Seats {
				effectstest.PushCatalogPermanent(g, p.ID, "Conformance Relic", "Artifact", "", false)
				effectstest.PushCatalogPermanent(g, p.ID, "Conformance Golem", "Artifact Creature — Golem", "", false)
			}
		}},
	"RemoveHitCounterDrawAndTreasures": {step: effects.RemoveHitCounterDrawAndTreasures{}, damaged: true,
		setup: func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			for i := 0; i < 2; i++ {
				g.Exile.Cards = append(g.Exile.Cards, game.Card{InstanceID: uuid.New(), Name: "Conformance Marked",
					TypeLine: "Creature — Bear", Owner: g.Seats[1].ID, Controller: g.Seats[1].ID, Counters: map[string]int{"hit": 1}})
			}
		}},
	// #8848: what a hit gives its controller. The exile runs once for each
	// kind of card, and the manifest for a hit and for an upkeep.
	"DamagedPlayerExilesTopWithPermission":  {step: effects.DamagedPlayerExilesTopWithPermission{Grant: effects.ExileTopWithPermission{N: 1, CastOnly: true, WhileExiled: true}}, damaged: true},
	"CreateTokenSizedByTheDamage":           {step: effects.CreateTokenSizedByTheDamage{Template: effects.Cmdr2B08DinosaurBeast()}, damaged: true},
	"ManifestThatPlayersTopCard":            {step: effects.ManifestThatPlayersTopCard{}, damaged: true},
	"ManifestThatPlayersTopCard:upkeep":     {step: effects.ManifestThatPlayersTopCard{}, upkeep: true},
	"ExileCardForRogueTreasureOrLife":       {step: effects.ExileCardForRogueTreasureOrLife{}, graveyardTarget: "{2}{G}"},
	"ExileCardForRogueTreasureOrLife:both":  {step: effects.ExileCardForRogueTreasureOrLife{}, graveyardTarget: "{0}", setup: conformanceGraveyardType("Land Creature — Forest Dryad")},
	"ExileCardForRogueTreasureOrLife:spell": {step: effects.ExileCardForRogueTreasureOrLife{}, graveyardTarget: "{U}", setup: conformanceGraveyardType("Instant")},
	// #8461: Summoner's Sending's exile and Spirit, below and at the
	// counter's mana value. Exile is the catalog row's own resolution.
	"ExileGraveyardCreatureForToken":     {step: conformanceSummonersSending(), graveyardTarget: "{2}{G}"},
	"ExileGraveyardCreatureForToken:big": {step: conformanceSummonersSending(), graveyardTarget: "{3}{G}{G}"},
	"MayPutGraveyardTargetUnderYou": {step: effects.MayPutGraveyardTargetUnderYou{Choice: effects.MayChoice{Question: "Put it onto the battlefield?",
		YesLabel: "Yes", NoLabel: "No", Then: conformanceReanimate}}, graveyardTarget: "{2}{G}"},
	// #8379: Sword of Body and Mind's "that player mills ten cards".
	"DamagedPlayerMills": {step: effects.DamagedPlayerMills{N: 2}, damaged: true},
	// #8545: Gonti's and Dream-Thief's Bandana's face-down exile of that
	// player's top card.
	"DamagedPlayerExilesTopToPlay": {step: effects.DamagedPlayerExilesTopToPlay{}, damaged: true},
	// #8742: library and hand rows. The Hacker's source is probed both ways:
	// the harness' creature entered this turn, or an earlier one.
	"LookAtTopTakeOneRestOnBottom": {step: effects.LookAtTopTakeOneRestOnBottom{N: 3, Label: "Footprint conformance — take one"}},
	// #9992: Miirym's copy of the creature that entered.
	"CreateTokenCopyOfTheEntered": {step: effects.CreateTokenCopyOfTheEntered{NotLegendary: true}, subject: true},
	// #9903: Floriferous Vinewall's look, with a land to take.
	"LookAtTopMayRevealToHand":  {step: effects.LookAtTopMayRevealToHand{N: 3, Match: effects.Land(), Label: "Footprint conformance — a land card", Key: effects.DmuB04VinewallTake}, setup: conformanceForestOnTop},
	"MaySearchForSubtypeToHand": {step: effects.MaySearchForSubtypeToHand{Subtype: "Ninja", Reason: "Footprint conformance — a Ninja card"}, setup: conformanceNinjaInLibrary},
	// #9891: Sword of the Animist's search, with a Forest to find.
	"MaySearchBasicLandTapped":          {step: effects.MaySearchBasicLandTapped{Reason: "Footprint conformance — a basic land card"}, setup: conformanceForestInLibrary},
	"DamagedPlayerExilesTopPlayFree":    {step: effects.DamagedPlayerExilesTopPlayFree{N: 2}, damaged: true},
	"EachPlayerExilesTopPlayOneForLife": {step: effects.EachPlayerExilesTopPlayOneForLife{SourceName: "Footprint conformance", AltCostKey: "nashi_moon_sages_scion", Label: "Footprint conformance"}},
	"MayDrawThenDiscardUnlessEntered": {step: effects.MayDrawThenDiscardUnlessEntered{Question: "Draw a card?"},
		setup: func(_ *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) { delete(g.TurnTally.Entered, src) }},
	"MayDrawThenDiscardUnlessEntered:entered": {step: effects.MayDrawThenDiscardUnlessEntered{Question: "Draw a card?"},
		setup: func(_ *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			g.TurnTally.Entered = map[uuid.UUID]int{src: 1}
		}},
	"UntapLandsYouControl": {step: effects.UntapLandsYouControl{},
		board: func(g *game.Game, me *game.Player) {
			effectstest.PushLand(g, me.ID, "Conformance Forest A")
			effectstest.PushLand(g, me.ID, "Conformance Forest B")
			effectstest.PushLand(g, g.Seats[1].ID, "Conformance Forest C")
		},
		setup: func(t *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) {
			for _, c := range g.Battlefield.Cards {
				if c.IsLand() {
					if err := g.TapTargetForEffect(c.InstanceID); err != nil {
						t.Fatalf("tapping %s: %v", c.Name, err)
					}
				}
			}
		}},
	// #10126: Fandaniel's end step, an opponent with a nontoken creature
	// and two instants in my graveyard; the probe's answerer declines the
	// sacrifice, so the opponents lose 4 each.
	"FandanielEndStep": {step: effects.FandanielEndStep{},
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, g.Seats[1].ID, "Conformance Bear", "Creature — Bear", "", 2, 2)
			for i := 0; i < 2; i++ {
				me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Conformance Spell", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
			}
		}},
	// #10321: Myr Battlesphere's attack, two untapped Myr of mine and a
	// tapped one; the probe's answerer taps the first offered.
	"MyrBattlesphereAttack": {step: effects.MyrBattlesphereAttack{}, attacked: true,
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Myr A", "Artifact Creature — Myr", "", 1, 1)
			effectstest.B21Push(g, me.ID, "Conformance Myr B", "Artifact Creature — Myr", "", 1, 1)
			effectstest.B21Push(g, me.ID, "Conformance Myr C", "Artifact Creature — Myr", "", 1, 1)
		},
		setup: func(t *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) {
			for _, c := range g.Battlefield.Cards {
				if c.Name == "Conformance Myr C" {
					if err := g.TapTargetForEffect(c.InstanceID); err != nil {
						t.Fatalf("tapping %s: %v", c.Name, err)
					}
				}
			}
		}},
	// #10049: Peregrine Drake's "untap up to five lands", an opponent's
	// land among the tapped ones offered.
	"UntapUpToLands": {step: effects.UntapUpToLands{N: 5, Question: "probe untap"},
		board: func(g *game.Game, me *game.Player) {
			effectstest.PushLand(g, me.ID, "Conformance Island A")
			effectstest.PushLand(g, g.Seats[1].ID, "Conformance Island B")
		},
		setup: func(t *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) {
			for _, c := range g.Battlefield.Cards {
				if c.IsLand() {
					if err := g.TapTargetForEffect(c.InstanceID); err != nil {
						t.Fatalf("tapping %s: %v", c.Name, err)
					}
				}
			}
		}},
	"DamageChosenTargets": {step: effects.DamageChosenTargets{N: 2}, targetPlayer: true},
	// #8838, #8833: the same on a creature, which dies of it or doesn't,
	// and on a planeswalker.
	"DamageChosenTargets:lethal":    {step: effects.DamageChosenTargets{N: 9}, target: true},
	"DamageChosenTargets:nonlethal": {step: effects.DamageChosenTargets{N: 1}, target: true, setup: conformanceSturdyTarget},
	"DamageChosenTargets:planeswalker": {step: effects.DamageChosenTargets{N: 3}, target: true,
		setup: func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.Controller != me.ID {
					c.TypeLine, c.Counters = "Planeswalker — Conformance", map[string]int{game.CounterLoyalty: 3}
				}
			}
		}},
	// #8838: Hakbal's land or draw, with a land to put and with none.
	"PutFromHandOntoBattlefield:or draw": {step: effects.MayPutALandFromHandOrDraw("Conformance"), board: func(_ *game.Game, me *game.Player) {
		effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
	}},
	"PutFromHandOntoBattlefield:or draw, no land": {step: effects.MayPutALandFromHandOrDraw("Conformance"), setup: func(_ *testing.T, _ *game.Game, me *game.Player, _ uuid.UUID) {
		me.Hand.Cards = nil
	}},
	// #8833: amounts and riders off the triggering spell, a {1}{W} artifact
	// and one of mana value 5.
	"ByCast:life by mana value": {castCost: "{1}{W}", step: effects.ByCast{Amount: game.CastAmountManaValue,
		Make: func(n int) effects.Applier { return effects.GainLife{Amount: -n} }}},
	"ByCast:damage by spells cast": {castCost: "{1}{W}", step: effects.ByCast{Amount: game.CastAmountSpellsYouCast,
		Make: func(n int) effects.Applier { return effects.DamageEachOpponent{N: n} }}},
	"ByCast:caster's spells": {castCost: "{1}{W}", step: effects.ByCast{Amount: game.CastAmountNoncreatureTheyCast,
		Make: func(n int) effects.Applier { return effects.DamageTheCaster{N: 2 * n} }}},
	"ByCast:pump": {castCost: "{1}{W}", pumps: true, step: effects.ByCast{Amount: game.CastAmountManaValue,
		Make: func(n int) effects.Applier {
			return effects.ThisGetsUntilEOT{Power: n, Label: "probe pump"}
		}}},
	"ByCast:token size": {castCost: "{1}{W}", step: effects.ByCast{Amount: game.CastAmountManaValue,
		Make: func(n int) effects.Applier {
			tok := effects.TokenCard("1/1 white Soldier")
			tok.Power, tok.Toughness = n, n
			return effects.CreateToken{Template: tok, N: 1}
		}}},
	"If:the triggering spell's mana value": {castCost: "{1}{W}", step: effects.If{Cond: effects.TriggeringSpellMVAtLeast{N: 2},
		Then: []effects.Applier{effects.DrawCards{N: 1}}}},
	"DamageTheCaster":                      {step: effects.DamageTheCaster{N: 2}, cast: true},
	"DamageTheCasterEqualToItsPower":       {step: effects.DamageTheCasterEqualToItsPower{}, cast: true, stamped: true},
	"TheCasterLosesLife":                   {step: effects.TheCasterLosesLife{N: 2}, cast: true},
	"DamageTheEnteringCreaturesController": {step: effects.DamageTheEnteringCreaturesController{N: 2}, subject: true, subjectControlled: true},
	"TheTargetGetsUntilEOT":                {step: effects.TheTargetGetsUntilEOT{Power: 2, Toughness: 1, Label: "probe pump"}, target: true, ptTarget: true},
	"TheTargetGetsUntilEOT:haste":          {step: effects.TheTargetGetsUntilEOT{Power: 1, Keywords: []string{"haste"}, Label: "probe pump"}, target: true, ptTarget: true},
	"TapChosenTarget":                      {step: effects.TapChosenTarget{}, target: true},
	"ReturnChosenTargetToHand":             {step: effects.ReturnChosenTargetToHand{}, target: true},
	"UntapChosenTarget":                    {step: effects.UntapChosenTarget{}, target: true, setup: conformanceTapAll},
	"ThreatenEachTarget":                   {step: effects.ThreatenEachTarget{Name: "Conformance", Keywords: []string{"trample", "haste", "annihilator 1"}}, target: true, setup: conformanceTapAll},
	"ThreatenAndPaintEachTarget":           {step: effects.ThreatenAndPaintEachTarget{Name: "Conformance", Subtype: "Pirate"}, target: true, setup: conformanceTapAll},
	"TapOrUntapChosenTarget":               {step: effects.TapOrUntapChosenTarget{CardName: "Conformance"}, target: true},
	"TheTargetLosesAllAbilitiesUntilEOT":   {step: effects.TheTargetLosesAllAbilitiesUntilEOT{Toughness: 1, Label: "probe"}, target: true, ptTarget: true},
	"TypeCounterOnTheTargets":              {step: effects.TypeCounterOnTheTargets{Kind: "everything"}, target: true},
	"TypeCounterOnTheTargets:flood":        {step: effects.TypeCounterOnTheTargets{Kind: "flood", CardName: "Conformance"}, target: true},
	"UntapNonlandPermanentsYouControl": {step: effects.UntapNonlandPermanentsYouControl{}, board: func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
		effectstest.PushBattlefieldCreature(g, g.Seats[1].ID)
	}, setup: conformanceTapAll},
	"SacrificeThisPermanent":   {step: effects.SacrificeThisPermanent{}},
	"ReturnThisToHand":         {step: effects.ReturnThisToHand{}},
	"TapThis":                  {step: effects.TapThis{}},
	"Loot":                     {step: effects.Loot{Draw: 1}},
	"CharmingScoundrelRummage": {step: effects.CharmingScoundrelRummage{}},
	"RemoveFromThis": {step: effects.RemoveFromThis{Kind: game.CounterMinusOne}, setup: func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
		if err := g.AddCounterForEffect(src, game.CounterMinusOne, 1); err != nil {
			t.Fatal(err)
		}
	}},
	// #8741: Xolatoyac's untap, on a tapped creature with a counter, one
	// with none and an opponent's.
	"UntapCounteredPermanentsYouControl": {step: effects.UntapCounteredPermanentsYouControl{},
		board: func(g *game.Game, me *game.Player) {
			counted := effectstest.PushBattlefieldCreature(g, me.ID)
			bare := effectstest.PushBattlefieldCreature(g, me.ID)
			theirs := effectstest.PushBattlefieldCreature(g, g.Seats[1].ID)
			g.WithWriteLock(func() {
				for _, id := range []uuid.UUID{counted, theirs} {
					_ = g.AddCounterForEffect(id, "flood", 1)
				}
				for _, id := range []uuid.UUID{counted, bare, theirs} {
					_ = g.TapTargetForEffect(id)
				}
			})
		}},
	// #8741: Gadrak's Treasures, two nontoken creatures dead this turn.
	"CreateTokensForEachNontokenDeathThisTurn": {step: effects.CreateTokensForEachNontokenDeathThisTurn{Template: effects.TreasureToken()},
		setup: func(_ *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) { g.TurnTally.NontokenCreaturesDied = 2 }},
	// #8741: Spawnbed Protector's return to hand, Primordial Mist's
	// manifest and Betor's two sentences.
	// #8990: Wingmantle Chaplain's Birds, for two creatures with defender
	// of mine, one without, and an opponent's with defender.
	"CreateTokensForEachDefenderYouControl": {step: effects.CreateTokensForEachDefenderYouControl{Template: effects.TokenCard("1/1 white Bird with flying")},
		board: func(g *game.Game, me *game.Player) {
			for _, c := range []struct {
				owner    uuid.UUID
				defender bool
			}{{me.ID, true}, {me.ID, true}, {me.ID, false}, {g.Seats[1].ID, true}} {
				card := game.Card{InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4, Owner: c.owner, Controller: c.owner}
				if c.defender {
					card.Keywords = []string{"defender"}
				}
				g.Battlefield.PushTop(card)
			}
		}},
	"ReturnChosenGraveyardCardsToHand": {step: effects.ReturnChosenGraveyardCardsToHand{}, graveyardTarget: "{2}{G}"},
	"Manifest":                         {step: effects.Manifest{N: 2}},
	"CountersForLifeGainedOnClause": {step: effects.CountersForLifeGainedOnClause{}, target: true,
		setup: func(t *testing.T, g *game.Game, me *game.Player, src uuid.UUID) {
			if err := g.ChangePlayerLifeForEffect(src, me.ID, 3); err != nil {
				t.Fatal(err)
			}
		}},
	"ReanimateClause": {step: effects.ReanimateClause{}, graveyardTarget: "{2}{G}"},
	// #8298: Mimic Vat's "exile that card; if you do, return each other
	// card exiled with it".
	"ExileDeadCardReturnOthers": {step: effects.ExileDeadCardReturnOthers{}, imprints: true},
	// #8508: Bag of Holding's and Currency Converter's "exile that card
	// from your graveyard".
	"ExileTheDiscardedCard":                          {step: effects.ExileTheDiscardedCard{}, discarded: true},
	"PayloadExiledToGraveyardThenDamageEachOpponent": {step: effects.PayloadExiledToGraveyardThenDamageEachOpponent{Tail: conformancePayloadDamage}, payload: true},
	// #8089: Math is for Blockers' "exile it; return it at its owner's
	// next declare attackers step", the attacker being the item's source.
	"ExileAttackerReturnAtOwnersAttack": {step: effects.ExileAttackerReturnAtOwnersAttack{}, attacked: true},
	"TargetPlayerLosesItemAmount":       {step: effects.TargetPlayerLosesItemAmount{}, targetPlayer: true, amount: 2},
	"DrainEachOpponentGainTheTotal":     {step: effects.DrainEachOpponentGainTheTotal{N: 2}},
	// #8581: Creeping Bloodsucker's upkeep.
	"DamageEachOpponentGainThatMuch": {step: effects.DamageEachOpponentGainThatMuch{N: 1}},
	"ExileChosenTarget":              {step: effects.ExileChosenTarget{}, target: true},
	"GainLifeEqualToSubject": {
		step: effects.GainLifeEqualToSubject{Stat: effects.SubjectToughness}, subject: true,
	},
	// A variant of a type is keyed "<Type>:<variant>".
	"GainLifeEqualToSubject:power": {
		step: effects.GainLifeEqualToSubject{Stat: effects.SubjectPower}, subject: true,
	},
	// #8537: Soaring Lightbringer's Glimmer and Combat Calligrapher's
	// Inkling, tapped and attacking the attacked player.
	"CreateTokenAttackingEachOpponent": {step: effects.CreateTokenAttackingEachOpponent{Template: effects.RedGoblinToken()}},
	"CreateTokensAttackingThatPlayer":  {step: effects.CreateTokensAttackingThatPlayer{Template: effects.TokenCard("1/1 white Glimmer enchantment"), N: 1}, attacked: true},
	"CreateTokensAttackingThatPlayer:attacker": {
		step:     effects.CreateTokensAttackingThatPlayer{Template: effects.TokenCard("2/1 white and black Inkling with flying"), N: 2, ForAttacker: true},
		attacked: true,
	},
	// #8680: Rendmaw, Creaking Nest's tapped, goaded Bird for each player.
	"EachPlayerCreatesGoadedBird": {step: effects.EachPlayerCreatesGoadedBird{}},
	// #8498: a Curse's "the attacking opponent does the same".
	"TheAttackingOpponentDraws":         {step: effects.TheAttackingOpponentDraws{N: 1}, attackedByOpp: true},
	"TheAttackingOpponentGainsLife":     {step: effects.TheAttackingOpponentGainsLife{N: 2}, attackedByOpp: true},
	"TheAttackingOpponentCreates":       {step: effects.TheAttackingOpponentCreates{Template: effects.GoldToken(), N: 1}, attackedByOpp: true},
	"TheAttackingOpponentUntapsNonland": {step: effects.TheAttackingOpponentUntapsNonland{}, attackedByOpp: true, setup: conformanceTappedOppArtifact},
	// #8089: Isle of Vesuva's copy of the entered creature, for its
	// controller.
	"CopyTheEnteredForItsController": {step: effects.CopyTheEnteredForItsController{}, subject: true, subjectControlled: true},
	// #8498: Octomancer's copy of its target, attacking nothing.
	"CopyTheChosenToken": {step: effects.CopyTheChosenToken{}, target: true},
	// #9883: Hazel of the Rootbloom's copy, two when the target has the
	// subtype (the probe's target is a "Creature — Test").
	"CopyTheChosenTokenTwiceIf":         {step: effects.CopyTheChosenTokenTwiceIf{Subtype: "Squirrel"}, target: true},
	"CopyTheChosenTokenTwiceIf:doubled": {step: effects.CopyTheChosenTokenTwiceIf{Subtype: "Test"}, target: true},
	"CreateTokenAdvanced:tapped": {
		step: effects.CreateTokenAdvanced{Spec: effects.Token(effects.TreasureToken()).EntersTapped(), N: 2},
	},
	// An intervening "if" (#3033), one case per Condition type
	// (TestEveryConditionHasAConformanceCase). The condition reads and
	// writes nothing, so each case proves the If declares its Then.
	"If:life-gained": ifCase(effects.CondLifeGained{AtLeast: 3}, effects.DrawCards{N: 1},
		func(t *testing.T, g *game.Game, me *game.Player, src uuid.UUID) {
			if err := g.ChangePlayerLifeForEffect(src, me.ID, 3); err != nil {
				t.Fatal(err)
			}
		}),
	"If:life-lost": ifCase(effects.CondLifeLost{}, effects.GainLife{Amount: 2},
		func(t *testing.T, g *game.Game, me *game.Player, src uuid.UUID) {
			if err := g.ChangePlayerLifeForEffect(src, me.ID, -1); err != nil {
				t.Fatal(err)
			}
		}),
	// #9070: Y'shtola's "if a player lost 4 or more life", an opponent.
	"If:any-player-lost-life": ifCase(effects.CondAnyPlayerLostLife{AtLeast: 4}, effects.DrawCards{N: 1},
		func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			if err := g.ChangePlayerLifeForEffect(src, g.Seats[1].ID, -4); err != nil {
				t.Fatal(err)
			}
		}),
	"If:cards-drawn": ifCase(effects.CondCardsDrawn{AtLeast: 2}, effects.GainLife{Amount: 2},
		func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			if err := g.DrawNForEffect(me.ID, 2); err != nil {
				t.Fatal(err)
			}
		}),
	"If:creature-died": ifCase(effects.CondCreatureDied{}, effects.MillCards{N: 2},
		func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			if err := g.DestroyPermanentForEffect(effectstest.PushBattlefieldCreature(g, me.ID)); err != nil {
				t.Fatal(err)
			}
		}),
	"If:citys-blessing": ifCase(effects.CondCitysBlessing{}, effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1},
		func(_ *testing.T, _ *game.Game, me *game.Player, _ uuid.UUID) { me.CitysBlessing = true }),
	"If:spells-cast": ifCase(effects.CondSpellsCast{AtLeast: 2}, effects.GainLife{Amount: 2},
		func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{me.ID: {Total: 2}}
		}),
	// #8534: Tannuk's "if this is the second time this ability has
	// resolved this turn": the probe's item resolved once before.
	"If:this-resolution": ifCase(effects.CondThisResolution{Nth: 2}, effects.DrawCards{N: 1},
		func(_ *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			g.NoteDoneThisTurn(src, "Footprint conformance probe")
			g.NoteDoneThisTurn(src, "Footprint conformance probe")
		}),
	// #8534: Rose Room Treasurer's Treasure, on its first resolution.
	"WhileResolvedAtMost": {step: effects.WhileResolvedAtMost{N: 2, Then: []effects.Applier{effects.CreateToken{Template: effects.TreasureToken(), N: 1}}}},
	"If:no-spells-cast":   ifCase(effects.CondNoSpellsCast{}, effects.CounterOnThis{Kind: game.CounterPlusOne, N: 2}, nil),
	"If:monarch": ifCase(effects.CondMonarch{}, effects.CreateToken{Template: effects.TokenCard("1/1 green Elf Warrior"), N: 1},
		func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) { g.Monarch = me.ID }),
	"If:source":   ifCase(effects.CondFewerCountersOnThis{Kind: game.CounterPlusOne, N: 3}, effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}, nil),
	"If:untapped": ifCase(effects.CondThisUntapped{}, effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}, nil),
	"If:power":    ifCase(effects.CondPowerAtLeast{N: 2}, effects.DamageEachOpponent{N: 2}, nil),
	"If:source-size": {
		step:   effects.If{Cond: effects.CondManaSpentExceedsThis{}, Then: []effects.Applier{effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}}},
		amount: 3,
	},
	"If:board": ifCase(effects.CondBoard{Name: "a creature", Test: func(ctx *effects.Context) bool {
		return len(ctx.Game.Battlefield.Cards) > 0
	}}, effects.EachOpponentLosesLife{N: 2}, nil),
	// #8572: Field of the Dead's "if", on a land its controller controls.
	"If:lands": ifCase(effects.CondLands{Name: "a land you control", Test: func(ctx *effects.Context) bool {
		return effects.B04LandNamesControlled(ctx.Game, ctx.Controller()) >= 1
	}}, effects.EachOpponentLosesLife{N: 2}, func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
		g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	}),
	// #10049: Padeem's "if you control the artifact with the greatest mana
	// value", on an artifact of mine above an opponent's.
	"If:greatestArtifact": ifCase(effects.CondGreatestArtifact{Name: "the artifact with the greatest mana value", Test: func(ctx *effects.Context) bool {
		best, mine := -1, false
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if !c.IsArtifact() {
				continue
			}
			if mv := c.ManaValue(); mv > best {
				best, mine = mv, c.Controller == ctx.Controller()
			} else if mv == best && c.Controller == ctx.Controller() {
				mine = true
			}
		}
		return mine
	}}, effects.EachOpponentLosesLife{N: 2}, func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
		g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Conformance Idol", TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
		g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Conformance Rock", TypeLine: "Artifact", ManaCost: "{1}", Owner: g.Seats[1].ID, Controller: g.Seats[1].ID})
	}),
	// #8708: Scute Swarm's "if you control N or more lands, a copy
	// instead", each branch run once.
	"IfElse:then": {step: effects.IfElse{Cond: effects.CondLands{Name: "a land you control", Test: func(ctx *effects.Context) bool {
		return effects.B02CountLandsControlledBy(ctx.Game, ctx.Controller()) >= 1
	}}, Then: []effects.Applier{effects.EachOpponentLosesLife{N: 2}}, Else: []effects.Applier{effects.CreateToken{Template: effects.TreasureToken(), N: 1}}},
		setup: func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		}},
	"IfElse:else": {step: effects.IfElse{Cond: effects.CondLands{Name: "six lands you control", Test: func(ctx *effects.Context) bool {
		return effects.B02CountLandsControlledBy(ctx.Game, ctx.Controller()) >= 6
	}}, Then: []effects.Applier{effects.EachOpponentLosesLife{N: 2}}, Else: []effects.Applier{effects.CreateToken{Template: effects.TreasureToken(), N: 1}}}},
	"If:players": ifCase(effects.CondPlayers{Name: "you have 5 or less life",
		Reads: effects.PlayerReads{effects.LifeAtMost(game.FootprintYou)},
		Test: func(ctx *effects.Context) bool {
			p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
			return p != nil && p.Life <= 5
		}}, effects.GainLife{Amount: 3},
		func(_ *testing.T, _ *game.Game, me *game.Player, _ uuid.UUID) { me.Life = 5 }),
	// Counted and X amounts (#3033).
	"CreateXByXToken": {step: effects.CreateXByXToken{Template: game.Card{Name: "Treefolk", TypeLine: "Token Creature — Treefolk"}}, x: 3},
	// ADR 0208: Goblin Airbrusher's count reads the triggering placement.
	"CreateTokensForPlacedSticker": {step: effects.CreateTokensForPlacedSticker{Template: effects.TokenCard("1/1 green Elf Warrior"), N: 1, ArtN: 2}},
	// S8-36: Grek the Ogre's "one of the following at random you don't
	// already control".
	"CreateOneTokenAtRandomYouDontControl": {step: effects.CreateOneTokenAtRandomYouDontControl{Options: []game.Card{
		effects.TokenCard("1/1 green Donkey"), effects.TokenCard("2/2 white Cat"), effects.FoodToken(),
	}}},
	"CreateTokensForEach": {step: effects.CreateTokensForEach{
		Template: effects.TokenCard("1/1 white Rabbit"), Name: "creature",
		Count: func(ctx *effects.Context) int { return len(ctx.Game.Battlefield.Cards) },
	}},
	// S82 OLD batch 083: Nevinyrral's tapped Zombies and Gor Muldrak's Salamanders.
	"S82OldB083TappedTokensForEachCreatureDied": {
		step:  effects.S82OldB083TappedTokensForEachCreatureDied{Template: effects.TokenCard("2/2 black Zombie")},
		setup: func(_ *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) { g.TurnTally.CreaturesDied = 2 },
	},
	"S82OldB083FewestCreaturesEachMakes": {step: effects.S82OldB083FewestCreaturesEachMakes{Template: effects.TokenCard("4/3 blue Salamander Warrior")}},
	"Cmdr2S18TappedTreasuresForDamage": {step: effects.Cmdr2S18TappedTreasuresForDamage{
		Count: func(ctx *effects.Context) int { return len(ctx.Game.Battlefield.Cards) },
	}},
	// #5425: investigate is the Clue's creation and EventInvestigate.
	"Investigate": {step: effects.Investigate{N: 2}},
	"InvestigateForEach": {step: effects.InvestigateForEach{
		Name:  "creature",
		Count: func(ctx *effects.Context) int { return len(ctx.Game.Battlefield.Cards) },
	}},
	// S82 BRO batch 17: Bladecoil Serpent's draw per pair spent.
	"DrawForEach": {step: effects.DrawForEach{Name: "its power", SourcePower: true, Count: effects.SourcePowerNow}, stamped: true},
	// #9070: counts of the board and of opponents, read as the item resolves.
	"CreateTokensForEach:graveyard": {step: effects.CreateTokensForEach{
		Template: effects.TokenCard("1/1 black and green Insect"), Name: "creature card in your graveyard", Read: game.FootprintCondGraveyard,
		Count: func(ctx *effects.Context) int {
			return effects.CreatureCardsInGraveyard(ctx.Game, ctx.Controller())
		},
	}, board: func(g *game.Game, me *game.Player) {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Conformance Corpse", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	}},
	"CreateTokensForEach:opponents": {step: effects.CreateTokensForEach{
		Template: effects.TokenCard("1/1 black Rat"), Name: "opponent you have", Read: game.FootprintCondOpponents, Count: effects.OpponentCount,
	}},
	"DrawForEach:item": {step: effects.DrawForEach{Name: "pair of {U} spent", ItemAmount: true, Count: effects.ItemPairsSpent}, amount: 2},
	"DrawForEach:yours": {step: effects.DrawForEach{Name: "creature you control", Yours: true,
		Count: func(ctx *effects.Context) int { return effects.B14CreaturesControlled(ctx.Game, ctx.Controller()) },
	}},
	"GainLifeForEach":                        {step: effects.GainLifeForEachCreatureYouControl()},
	"DrawAndLoseLifeForEachOfTypeYouControl": {step: effects.DrawAndLoseLifeForEachOfTypeYouControl{Subtype: "Vampire"}, board: conformanceVampire},
	"DrainForEachOfTypeYouControl":           {step: effects.DrainForEachOfTypeYouControl{Subtype: "Vampire"}, board: conformanceVampire},
	"CounterOnEachAngelYouControl": {step: effects.CounterOnEachAngelYouControl{}, board: func(g *game.Game, me *game.Player) {
		effectstest.B21Push(g, me.ID, "Conformance Angel A", "Creature — Angel", "", 4, 4)
		effectstest.B21Push(g, me.ID, "Conformance Angel B", "Creature — Angel", "", 4, 4)
		effectstest.B21Push(g, g.Seats[1].ID, "Conformance Angel C", "Creature — Angel", "", 4, 4)
	}},
	"If:nested": {step: effects.If{Cond: effects.CondNoSpellsCast{}, Then: []effects.Applier{
		effects.GainLife{Amount: 1},
		effects.If{Cond: effects.CondMonarch{}, Then: []effects.Applier{effects.DrawCards{N: 1}}},
	}}, setup: func(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) { g.Monarch = me.ID }},
	// #8089: Strixhaven Rivalry's and Ten Wizards Mountain's "put a +1/+1
	// counter on up to one target creature".
	"CounterOnChosenTarget": {step: effects.CounterOnChosenTarget{Kind: game.CounterPlusOne, N: 1}, target: true},
	// #8489: Aetherstorm Roc's payment, made, with its counter and tap; the
	// tap on its own; and Satya's attacking copy of a target, its energy and
	// the delayed sacrifice.
	"MayPayEnergy": {step: effects.MayPayEnergy{N: 2, Question: "pay?", Then: conformanceEnergyPaid}, target: true,
		setup: func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			if err := g.AddPlayerCounterForEffect(me.ID, game.CounterEnergy, 3); err != nil {
				t.Fatalf("seeding energy: %v", err)
			}
		}},
	"AttackingCopyOfTargetAndEnergy": {step: effects.AttackingCopyOfTargetAndEnergy{N: 2, Name: "Footprint conformance",
		Then: conformanceCopyThenEnergy}, target: true, attacked: true},
	// #10406: Echoing Assault's 1/1 copy of a target, tapped and attacking
	// the attacked player, with the delayed sacrifice its tail schedules.
	"OneOneCopyOfTargetAttackingThatPlayer": {step: effects.OneOneCopyOfTargetAttackingThatPlayer{Then: conformanceOneOneCopySacrifice},
		target: true, attacked: true},
	// #9069: the counter on each chosen target (Vineshaper Mystic).
	"CountersOnEachChosenTarget": {step: effects.CountersOnEachChosenTarget{Kind: game.CounterPlusOne, N: 1}, target: true},
	// #8617: Demonic Covenant's token, mill and self-sacrifice, with a
	// tail that always sacrifices.
	"CreateTokenThenMillMaySacrificeThis": {step: effects.CreateTokenThenMillMaySacrificeThis{
		Template: effects.TokenCard("5/5 black Demon with flying"), Mill: 2, Then: conformanceMillThenSacrifice,
	}},
	// #10346: Six's "mill three cards. You may put a land card from among
	// them into your hand", with a Forest on top to take.
	"MillThenMayTakeOne": {step: effects.MillThenMayTakeOne{N: 2, Then: conformanceMillThenTakeLand}, setup: conformanceForestOnTop},
	// #8536: Persistent Constrictor's -1/-1 counter.
	"CounterOnChosenTarget:minus": {step: effects.CounterOnChosenTarget{Kind: game.CounterMinusOne, N: 1}, target: true},
	// #9070: Singer of Swift Rivers' shield counter.
	"CounterOnChosenTarget:shield": {step: effects.CounterOnChosenTarget{Kind: game.CounterShield, N: 1}, target: true},
	// #8673: "create a 0/0 Fractal. Put N +1/+1 counters on it", a fixed N
	// and Deekah's "where X is that spell's mana value" off a spell of mine
	// on the stack.
	"CreateTokenThenPutPlusOneCounters": {step: effects.CreateTokenThenPutPlusOneCounters{Template: effects.TokenCard("0/0 green and blue Fractal"), N: 2}},
	"CreateTokenThenPutPlusOneCounters:spell": {step: effects.CreateTokenThenPutPlusOneCounters{Template: effects.TokenCard("0/0 green and blue Fractal"), FromTriggeringSpellMV: true},
		castCost: "{3}"},
	// #8673: Primal Amulet's charge counter, below its four-counter transform.
	"PrimalAmuletCharge": {step: effects.PrimalAmuletCharge{}},
	// #8817: five "whenever you gain life" rows. Blech's set with a creature
	// of two of the types, a noncreature one and an opponent's; Prize Pig's
	// ribbons below three and, tapped, reaching three.
	"CounterOnEachOfTypesYouControl": {step: effects.CounterOnEachOfTypesYouControl{Subtypes: []string{"Pest", "Bat", "Insect", "Snake", "Spider"}},
		board: func(g *game.Game, me *game.Player) {
			effectstest.B21Push(g, me.ID, "Conformance Bat Snake", "Creature — Bat Snake", "", 1, 1)
			effectstest.B21Push(g, me.ID, "Conformance Web", "Land — Spider", "", 0, 0)
			effectstest.B21Push(g, me.ID, "Conformance Cat", "Creature — Cat", "", 1, 1)
			effectstest.B21Push(g, g.Seats[1].ID, "Conformance Pest", "Creature — Pest", "", 1, 1)
		}},
	"CounterThenKeywordsOnChosenTarget": {step: effects.CounterThenKeywordsOnChosenTarget{
		Kind: game.CounterPlusOne, N: 1, Keywords: []string{"indestructible"}, Label: "Conformance",
	}, target: true},
	// Cat Café's "that many": the triggering event's amount (#8817).
	"CounterThenKeywordsOnChosenTarget:that-many": {step: effects.CounterThenKeywordsOnChosenTarget{
		Kind: game.CounterPlusOne, ThatMany: true, Keywords: []string{"trample"}, Label: "Conformance",
	}, target: true, damaged: true},
	"CounterOnEachChosenTarget":         {step: effects.CounterOnEachChosenTarget{Kind: game.CounterPlusOne, N: 1}, target: true},
	"PlusCountersOnChosenTargetByParty": {step: effects.PlusCountersOnChosenTargetByParty{N: 1, FullParty: 3}, target: true},
	"PlusCountersOnChosenTargetByParty:full": {step: effects.PlusCountersOnChosenTargetByParty{N: 1, FullParty: 3}, target: true,
		board: func(g *game.Game, me *game.Player) { effectstest.FinB9FillParty(g, me.ID, "") }},
	"PrizePigRibbons": {step: effects.PrizePigRibbons{}, damaged: true},
	"PrizePigRibbons:full": {step: effects.PrizePigRibbons{}, damaged: true,
		setup: func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
			if err := g.AddCounterForEffect(src, effects.PrizePigCounter, 1); err != nil {
				t.Fatal(err)
			}
			if err := g.TapTargetForEffect(src); err != nil {
				t.Fatal(err)
			}
		}},
	// #8545: Ghirapur Grand Prix's "X +1/+1 counters, where X is your
	// speed", with a speed of 1.
	"SpeedCountersOnChosenTarget": {step: effects.SpeedCountersOnChosenTarget{Kind: game.CounterPlusOne}, target: true,
		setup: func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
			if !g.StartEnginesForEffect(me.ID) {
				t.Fatal("no speed to start")
			}
		}},
}

// footprinterTypes lists the receiver types of every footprint() method
// in this package's non-test files.
func footprinterTypes(t *testing.T) []string {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := effectstest.FlatReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := effectstest.FlatParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || (fn.Name.Name != "Footprint" && fn.Name.Name != "footprints") || len(fn.Recv.List) != 1 {
				continue
			}
			typ := fn.Recv.List[0].Type
			if star, ok := typ.(*ast.StarExpr); ok {
				typ = star.X
			}
			if id, ok := typ.(*ast.Ident); ok {
				out = append(out, id.Name)
			}
		}
	}
	sort.Strings(out)
	return out
}

// A new primitive that declares a footprint fails here until it has a
// conformance case, and a case for a type that no longer declares one
// fails too.
func TestEveryFootprinterHasAConformanceCase(t *testing.T) {
	types := footprinterTypes(t)
	if len(types) == 0 {
		t.Fatal("found no footprint() methods: the scan is broken")
	}
	for _, name := range types {
		if _, ok := footprintConformanceCases[name]; !ok && !hasVariantCase(name) {
			t.Errorf("%s declares a footprint and has no case in footprintConformanceCases", name)
		}
	}
	for key, c := range footprintConformanceCases {
		name, _, _ := strings.Cut(key, ":")
		if !slices.Contains(types, name) {
			t.Errorf("footprintConformanceCases has %s, which declares no footprint", key)
		}
		if got := fmt.Sprintf("%T", c.step); got[strings.LastIndex(got, ".")+1:] != name {
			t.Errorf("the case keyed %s holds a %s", key, got)
		}
	}
}

// hasVariantCase reports a case keyed "<name>:<variant>".
func hasVariantCase(name string) bool {
	for key := range footprintConformanceCases {
		if base, _, ok := strings.Cut(key, ":"); ok && base == name {
			return true
		}
	}
	return false
}

// confPlayer is what a footprint can say about a player.
type confPlayer struct {
	life, energy, mana, speed int
	counters                  string
	library, hand, graveyard  []uuid.UUID
}

// confState is the part of the game a footprint describes: every
// player, every object's zone and rules-relevant state, the monarch.
type confState struct {
	players map[uuid.UUID]confPlayer
	// objects maps an object to "<zone>|<owner of the zone>|<state>".
	objects map[uuid.UUID]string
	monarch uuid.UUID
}

func countersKey(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k, v := range m {
		if v != 0 {
			keys = append(keys, fmt.Sprintf("%s=%d", k, v))
		}
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func zoneIDs(z *game.Zone) []uuid.UUID {
	if z == nil {
		return nil
	}
	out := make([]uuid.UUID, 0, len(z.Cards))
	for i := range z.Cards {
		out = append(out, z.Cards[i].InstanceID)
	}
	return out
}

func captureConformance(g *game.Game) confState {
	s := confState{players: map[uuid.UUID]confPlayer{}, objects: map[uuid.UUID]string{}, monarch: g.Monarch}
	add := func(z *game.Zone, zone string, holder uuid.UUID) {
		if z == nil {
			return
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			// Suspected and the goads are records on the object (#8686).
			// FaceDown stays last: the manifest exemption reads it there.
			s.objects[c.InstanceID] = fmt.Sprintf("%s|%s|%s|%s|%v|%d|%v|%v|%v|%v",
				zone, holder, c.Controller, countersKey(c.Counters), c.Tapped, c.DamageMarked, c.AttachedTo, c.Suspected, c.Goads, c.FaceDown)
		}
	}
	add(g.Battlefield, "battlefield", uuid.Nil)
	add(g.Exile, "exile", uuid.Nil)
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		s.players[p.ID] = confPlayer{
			life: p.Life, energy: p.Energy, mana: p.ManaPool.Total(), speed: p.Speed, counters: countersKey(p.Counters),
			library: zoneIDs(p.Library), hand: zoneIDs(p.Hand), graveyard: zoneIDs(p.Graveyard),
		}
		add(p.Library, "library", p.ID)
		add(p.Hand, "hand", p.ID)
		add(p.Graveyard, "graveyard", p.ID)
		add(p.Command, "command", p.ID)
	}
	return s
}

// cardZoneHolder is the player whose library, hand or graveyard an
// object fingerprint is in, or uuid.Nil.
func cardZoneHolder(fp string) uuid.UUID {
	parts := strings.SplitN(fp, "|", 3)
	if len(parts) < 2 {
		return uuid.Nil
	}
	switch parts[0] {
	case "library", "hand", "graveyard":
		id, _ := uuid.Parse(parts[1])
		return id
	}
	return uuid.Nil
}

func confZoneOf(fp string) string {
	zone, _, _ := strings.Cut(fp, "|")
	return zone
}

// answerConformancePrompts answers every scry or surveil prompt the
// step opened, sending every card away, so the move it makes is seen, and
// a Food-or-Treasure pick with its first option.
// conformancePaidCopy is Copy Catchers' paid branch under a test's own key.
var conformancePaidCopy = effects.MayPayStep("test/footprint-conformance-paid-copy", effects.CreateTokenCopyOfThis{})

// conformanceNinjaInLibrary gives me a Ninja to find.
func conformanceNinjaInLibrary(_ *testing.T, _ *game.Game, me *game.Player, _ uuid.UUID) {
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Conformance Ninja", TypeLine: "Creature — Human Ninja"})
}

func conformanceForestInLibrary(_ *testing.T, _ *game.Game, me *game.Player, _ uuid.UUID) {
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Conformance Forest", TypeLine: "Basic Land — Forest"})
}

// conformanceForestOnTop puts a Forest on top of my library, where a look at
// the top cards sees it (#9903).
func conformanceForestOnTop(_ *testing.T, _ *game.Game, me *game.Player, _ uuid.UUID) {
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Conformance Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
}

// conformanceReanimate is Ink-Eyes' "yes" under a test's own key.
var conformanceReanimate = effects.MayYes("test/footprint-conformance-reanimate", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	return effects.MoseoInfusion(ctx.Game, ctx.Item)
})

// conformanceGraveyardType gives the graveyard target another type line.
func conformanceGraveyardType(line string) func(*testing.T, *game.Game, *game.Player, uuid.UUID) {
	return func(_ *testing.T, _ *game.Game, me *game.Player, _ uuid.UUID) {
		me.Graveyard.Cards[len(me.Graveyard.Cards)-1].TypeLine = line
	}
}

// trig118SacrificeUnlessPaid is Nicol Bolas's upkeep body with a {1} cost.
var trig118SacrificeUnlessPaid = effects.UpkeepPayUnless{Cost: "{1}", Question: "Pay {1}?", Else: effects.UpkeepSacrificeSource}

func conformancePlains(g *game.Game, me *game.Player) {
	effectstest.PushCatalogPermanent(g, me.ID, "Plains", "Basic Land — Plains", "", false)
}

func answerConformancePrompts(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 8 && len(g.PendingChoices) > 0; i++ {
		c := g.PendingChoices[0]
		var err error
		switch c.Kind {
		case game.PendingChoicePayAmount:
			// How many of the tokens attack the first thing (#9067): all.
			err = g.ResolvePayAmount(c.ID, c.Chooser, c.PayAmount.Max)
		case game.PendingChoiceScry:
			err = g.ResolveScry(c.ID, c.Chooser, c.ScryCards, nil)
		case game.PendingChoiceSurveil:
			err = g.ResolveSurveil(c.ID, c.Chooser, c.ScryCards, nil)
		case game.PendingChoiceChooseCards:
			// A discard (#8346): the first card offered.
			err = g.ResolveChooseCards(c.ID, c.Chooser, c.ChooseCards[:1])
		case game.PendingChoiceConfirm:
			// "You may draw a card" (#8742): yes.
			err = g.ResolveConfirm(c.ID, c.Chooser, true)
		case game.PendingChoicePutInLibrary:
			// The rest of a look, on the bottom (#8742).
			err = g.ResolvePutInLibrary(c.ID, c.Chooser, c.ScryCards, nil)
		case game.PendingChoiceSearchLibrary:
			// A "you may search" (#8742): search, and take the first match.
			// A search that isn't a "may" has begun already (#10099).
			if err = g.BeginSearchLibrary(c.ID, c.Chooser); err == nil || errors.Is(err, game.ErrInvalidParam) {
				err = g.ResolveSearchLibrary(c.ID, c.Chooser, g.PendingChoices[0].SearchCards[:1])
			}
		case game.PendingChoiceOptionPick:
			// Food or Treasure: the first answer.
			err = g.ResolveOptionPick(c.ID, c.Chooser, 0)
		case game.PendingChoiceProliferate:
			// Every permanent and player offered (#8464).
			err = g.ResolveProliferate(c.ID, c.Chooser, append(append([]uuid.UUID(nil), c.ChooseCards...), c.ChoosePlayers...))
		case game.PendingChoicePayUnless:
			// A "may pay" (#8508) or an energy payment (#8489): paid.
			err = g.ResolvePayUnless(c.ID, c.Chooser, true)
		case game.PendingChoiceEntryPayLife:
			// A shockland's life, paid (#8572).
			err = g.ResolveEntryPayLife(c.ID, c.Chooser, true)
		case game.PendingChoiceOwnPermanents:
			// A land to return (#8572): the first one offered.
			err = g.ResolveOwnPermanents(c.ID, c.Chooser, c.ChooseCards[:1])
		case game.PendingChoiceMana:
			// A mana colour (#8463): the first one offered.
			err = g.ResolveManaChoice(c.ID, c.Chooser, c.ColorOptions[0])
		default:
			t.Fatalf("the step opened a %q prompt this test cannot answer", c.Kind)
		}
		if err != nil {
			t.Fatalf("answering %q: %v", c.Kind, err)
		}
	}
}

func TestFootprintStepsDoOnlyWhatTheyDeclare(t *testing.T) {
	names := make([]string, 0, len(footprintConformanceCases))
	for name := range footprintConformanceCases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		c := footprintConformanceCases[name]
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			src := effectstest.PushBattlefieldCreature(g, me.ID)
			var source game.Card
			for _, card := range g.Battlefield.Cards {
				if card.InstanceID == src {
					source = card
				}
			}
			item := game.NewTriggeredItem(&source, "Footprint conformance probe")
			item.ID = uuid.New()
			if c.stamped {
				item.SourceObject = game.ObjectRef{ID: src, Epoch: source.ObjectEpoch}
			}
			if c.target {
				victim := effectstest.PushBattlefieldCreature(g, opp.ID)
				item.Targets = []game.TargetRef{{Kind: game.TargetCard, ID: victim}}
			}
			item.XValue = c.x
			item.Params.Amount = c.amount
			if c.targetPlayer {
				item.Targets = []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
			}
			if c.graveyardTarget != "" {
				card := game.Card{InstanceID: uuid.New(), Name: "Conformance Graveyard Bear", TypeLine: "Creature — Bear",
					ManaCost: c.graveyardTarget, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
				me.Graveyard.PushTop(card)
				item.Targets = []game.TargetRef{{Kind: game.TargetCard, ID: card.InstanceID}}
				if me.Counters == nil {
					me.Counters = map[string]int{}
				}
				me.Counters[game.CounterExperience] = c.experience
			}
			if c.diedSource {
				g.WithWriteLock(func() {
					if c.diedPlusOneCounters > 0 {
						if err := g.AddCounterForEffect(src, game.CounterPlusOne, c.diedPlusOneCounters); err != nil {
							t.Fatalf("counters on the source: %v", err)
						}
					}
					if err := g.DestroyPermanentForEffect(src); err != nil {
						t.Fatalf("destroying the source: %v", err)
					}
				})
				item.Trigger = &game.TriggerContext{
					Event:  game.Event{Kind: game.EventLTB, CardID: src, LastKnownController: me.ID, LastKnownTypes: []string{"Creature"}},
					Object: &game.ObjectSnapshot{ID: src, Epoch: source.ObjectEpoch},
				}
			}
			if c.departed {
				g.WithWriteLock(func() {
					if err := g.DestroyPermanentForEffect(src); err != nil {
						t.Fatalf("destroying the source: %v", err)
					}
					if c.movedOn {
						if err := g.ExileCardForEffect(src); err != nil {
							t.Fatalf("exiling the source: %v", err)
						}
					}
				})
			}
			if c.fromGraveyard {
				g.WithWriteLock(func() {
					if err := g.DestroyPermanentForEffect(src); err != nil {
						t.Fatalf("destroying the source: %v", err)
					}
				})
				item.SourceObject = game.ObjectRef{ID: src, Epoch: g.ObjectEpochForEffect(src)}
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventETB, CardID: uuid.New(), Actor: me.ID},
				}
			}
			var subject uuid.UUID
			if c.subject {
				subject = effectstest.B21Push(g, me.ID, "Conformance Subject", "Creature — Elf", "", 2, 3)
				var epoch int
				for i, card := range g.Battlefield.Cards {
					if card.InstanceID == subject {
						epoch = card.ObjectEpoch
						g.Battlefield.Cards[i].Tapped = c.tappedSubject
					}
				}
				item.Trigger = &game.TriggerContext{
					Event:  game.Event{Kind: game.EventETB, CardID: subject, Actor: me.ID},
					Object: &game.ObjectSnapshot{ID: subject, Epoch: epoch},
				}
				if c.subjectControlled {
					item.Trigger.Object.Controller, item.Trigger.Object.Owner = me.ID, me.ID
				}
			}
			if c.turnedUp {
				item.Trigger.Event.Kind = game.EventTurnedFaceUp
			}
			if c.playedLand {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventZoneMove, Actor: opp.ID, CardID: uuid.New(), NewZone: game.ZoneBattlefield, Played: true},
				}
			}
			if c.attacked {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventAttack, CardID: src, Actor: me.ID, Target: opp.ID},
				}
			}
			if c.attackedByOpp {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventAttack, CardID: uuid.New(), Actor: opp.ID, Target: g.Seats[2].ID},
				}
			}
			if c.damaged {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventDealDamage, Source: src, Target: opp.ID, Amount: 2, Combat: true},
				}
			}
			if c.damagedBy {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventDealDamage, Source: src, Target: opp.ID, Actor: opp.ID, Amount: 2, Combat: true},
				}
			}
			if c.drew {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventDrawCard, Actor: opp.ID},
				}
			}
			if c.drawStep {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventBeginDrawStep, Actor: opp.ID},
				}
			}
			if c.upkeep {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventBeginUpkeep, Actor: opp.ID},
				}
			}
			if c.blocked {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventBecomesBlocked, Actor: opp.ID, Source: item.SourceCardID, CardID: item.SourceCardID, Target: item.SourceCardID},
				}
			}
			if c.left {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventLTB, CardID: uuid.New(), LastKnownController: opp.ID, LastKnownTypes: []string{"Creature"}},
				}
			}
			if c.cast {
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventCast, Actor: opp.ID, CardID: uuid.New()},
				}
			}
			if c.copies {
				effectstest.ToMain(t, g)
				rock := effectstest.PushHandCardWithManaCost(me, "Conformance Rock", "Artifact", "{0}")
				if err := g.CastSpell(me.ID, rock, game.CastSpellParams{}); err != nil {
					t.Fatalf("casting the artifact: %v", err)
				}
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventCast, Actor: me.ID, CardID: rock},
				}
			}
			if c.castCost != "" {
				effectstest.ToMain(t, g)
				signet := game.Card{InstanceID: uuid.New(), Name: "Conformance Signet", TypeLine: "Artifact", ManaCost: c.castCost}
				if err := effectstest.SocB19CastWithPool(g, me, signet, "W", 3, game.CastSpellParams{}); err != nil {
					t.Fatalf("casting the artifact: %v", err)
				}
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventCast, Actor: me.ID, CardID: signet.InstanceID},
				}
			}
			var dead uuid.UUID
			if c.imprints {
				dead = effectstest.PushBattlefieldCreature(g, opp.ID)
				g.WithWriteLock(func() {
					if err := g.DestroyPermanentForEffect(dead); err != nil {
						t.Fatalf("destroying the creature: %v", err)
					}
					g.Exile.Cards = append(g.Exile.Cards, game.Card{InstanceID: uuid.New(), Name: "Conformance Imprinted",
						TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID,
						ExiledWith: game.PermissionCardRef{ID: src, Epoch: source.ObjectEpoch}})
				})
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventLTB, CardID: dead, LastKnownController: opp.ID, LastKnownTypes: []string{"Creature"}},
				}
			}
			if c.payload {
				for i := 0; i < 2; i++ {
					id := uuid.New()
					g.Exile.Cards = append(g.Exile.Cards, game.Card{InstanceID: id, Name: "Conformance Exiled",
						TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
					item.Payload = append(item.Payload, game.TargetRef{Kind: game.TargetCard, ID: id})
				}
			}
			if c.discarded {
				dead = uuid.New()
				g.WithWriteLock(func() {
					me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Conformance Discarded",
						TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
				})
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventDiscardCard, Actor: me.ID, CardID: dead},
				}
			}
			if c.died || c.exilesDead {
				dead = effectstest.PushBattlefieldCreature(g, opp.ID)
				g.WithWriteLock(func() {
					if err := g.DestroyPermanentForEffect(dead); err != nil {
						t.Fatalf("destroying the creature: %v", err)
					}
				})
				item.Trigger = &game.TriggerContext{
					Event: game.Event{Kind: game.EventLTB, CardID: dead, LastKnownController: opp.ID, LastKnownTypes: []string{"Creature"}},
				}
			}
			if c.main {
				effectstest.ToMain(t, g)
			}
			steps, ok := effects.StepFootprints(c.step)
			if !ok {
				t.Fatalf("the case's %s declares no footprint: give it fields that do", name)
			}

			var pumpPower int
			if c.pumps {
				pumpPower = effectstest.EffectivePower(t, g, src)
			}
			var decl game.FootprintDeclaration
			var before confState
			var events int
			var applyErr error
			power := func() int {
				for _, card := range g.Battlefield.Cards {
					if card.InstanceID == src {
						return card.Effective().Power
					}
				}
				return 0
			}
			var powerBefore, powerAfter int
			var targetPTBefore, targetPT [2]int
			targetPower := func() [2]int {
				if !c.ptTarget || len(item.Targets) == 0 {
					return [2]int{}
				}
				for _, card := range g.Battlefield.Cards {
					if card.InstanceID == item.Targets[0].ID {
						e := card.Effective()
						return [2]int{e.Power, e.Toughness}
					}
				}
				return [2]int{}
			}
			var delayed, plan int
			if c.board != nil {
				c.board(g, me)
			}
			g.WithWriteLock(func() {
				if c.setup != nil {
					c.setup(t, g, me, src)
				}
				decl, ok = footprintDeclarationOfSteps(g, item, steps)
				before = captureConformance(g)
				events = len(g.Events)
				delayed = len(g.DelayedTriggers)
				plan = len(g.TurnPlan)
				powerBefore = power()
				targetPTBefore = targetPower()
				applyErr = c.step.Apply(effects.NewContext(g, item))
			})
			// A snapshot read runs the layer pass the record joins.
			g.ReadSnapshot(func() { powerAfter, targetPT = power(), targetPower() })
			if !ok {
				t.Fatalf("the check refuses %s on this board", name)
			}
			if applyErr != nil {
				t.Fatalf("Apply: %v", applyErr)
			}
			if c.reflexive {
				effectstest.AssistCardSettle(t, g, me.ID, &game.TargetRef{Kind: game.TargetCard, ID: src}, true)
			}
			answerConformancePrompts(t, g)
			if c.copies {
				for i := 0; i < len(g.Seats) && g.Stack.Size() > 1; i++ {
					if err := g.PassPriority(); err != nil {
						t.Fatalf("resolving the copy: %v", err)
					}
				}
				if n := g.Stack.Size(); n != 1 {
					t.Fatalf("%d spells on the stack after the copy resolved, want the copied one alone", n)
				}
			}
			after := captureConformance(g)

			// Event kinds.
			var emitted []string
			seen := map[game.EventKind]bool{}
			for _, ev := range g.Events[events:] {
				if seen[ev.Kind] {
					continue
				}
				seen[ev.Kind] = true
				emitted = append(emitted, string(ev.Kind))
				if !decl.Emits[ev.Kind] {
					t.Errorf("emitted %q, which the footprint does not declare (declared %v)", ev.Kind, decl.Emits)
				}
			}
			switch {
			case c.pumps:
				if len(emitted) > 0 {
					t.Errorf("a pump emitted %v", emitted)
				}
				if got := effectstest.EffectivePower(t, g, src); got <= pumpPower {
					t.Errorf("the source's power went %d → %d: the probe did nothing, so it proves nothing", pumpPower, got)
				}
			case c.pumpsOther:
				if len(emitted) > 0 {
					t.Errorf("a pump emitted %v", emitted)
				}
				grew := 0
				for _, card := range g.Battlefield.Cards {
					if card.Effective().Power <= card.Power {
						continue
					}
					grew++
					if card.Name != "Conformance Attacker" || !decl.Writes[card.InstanceID] {
						t.Errorf("%s grew, declared written %v", card.Name, decl.Writes[card.InstanceID])
					}
				}
				if grew != 1 {
					t.Errorf("%d creatures grew, want the one other attacker", grew)
				}
			case c.pumpsOwn:
				if len(emitted) > 0 {
					t.Errorf("a pump emitted %v", emitted)
				}
				grew := 0
				for _, card := range g.Battlefield.Cards {
					if card.Effective().Power <= card.Power {
						continue
					}
					grew++
					if card.Controller != me.ID || !decl.Writes[card.InstanceID] {
						t.Errorf("%s grew, controller %v, declared written %v", card.Name, card.Controller, decl.Writes[card.InstanceID])
					}
				}
				if grew != 2 {
					t.Errorf("%d creatures grew, want the controller's two", grew)
				}
			case c.reflexive:
				if got := effectstest.CounterCount(g, src, game.CounterPlusOne); got != 1 {
					t.Errorf("the source has %d +1/+1 counters, want the reflexive one: the probe proves nothing", got)
				}
				if !decl.Writes[src] || !decl.Reads[src] {
					t.Error("the reflexive trigger can choose the source and the step does not declare it read and written")
				}
			case c.inert:
				if len(emitted) > 0 {
					t.Errorf("emitted %v: a step declared only where it does nothing did something", emitted)
				}
				if !decl.Reads[src] {
					t.Error("the step reads its source's counters and does not declare it read")
				}
			case c.silent:
				if powerAfter == powerBefore {
					t.Errorf("the source's power stayed %d: the probe did nothing, so it proves nothing", powerBefore)
				}
				if !decl.Writes[src] {
					t.Error("the step changes its source and does not declare it written")
				}
			case c.restricts:
				if len(emitted) > 0 {
					t.Errorf("a restriction emitted %v", emitted)
				}
				var restricted bool
				g.ReadSnapshot(func() {
					for _, card := range g.Battlefield.Cards {
						if card.InstanceID == src {
							restricted = card.Effective().Restrictions.Has(game.CantBeBlocked)
						}
					}
				})
				if !restricted {
					t.Error("the source can still be blocked: the probe did nothing, so it proves nothing")
				}
				if !decl.Writes[src] {
					t.Error("the step changes its source and does not declare it written")
				}
			case c.grantsEach != "":
				if len(emitted) > 0 {
					t.Errorf("a keyword grant emitted %v", emitted)
				}
				gained := 0
				for _, card := range g.Battlefield.Cards {
					has := effectstest.HasKeywordOf(g, card.InstanceID, c.grantsEach)
					if has != decl.Writes[card.InstanceID] {
						t.Errorf("%s has %s: %v, declared written: %v", card.Name, c.grantsEach, has, decl.Writes[card.InstanceID])
					}
					if has {
						gained++
					}
				}
				if gained < 2 {
					t.Errorf("%d creatures gained %s, want both of mine: the probe proves nothing", gained, c.grantsEach)
				}
			case c.keywords:
				if len(emitted) > 0 {
					t.Errorf("a keyword grant emitted %v", emitted)
				}
				kw := c.keyword
				if kw == "" {
					kw = "vigilance"
				}
				if !effectstest.HasKeywordOf(g, src, kw) {
					t.Errorf("the source did not gain %s: the probe did nothing, so it proves nothing", kw)
				}
				if !decl.Writes[src] {
					t.Error("the step changes its source and does not declare it written")
				}
			case c.becomes:
				if len(emitted) > 0 {
					t.Errorf("a type and ability grant emitted %v", emitted)
				}
				var demon bool
				g.ReadSnapshot(func() {
					for _, card := range g.Battlefield.Cards {
						if card.InstanceID == item.Targets[0].ID {
							demon = card.HasSubtype("Demon")
						}
					}
				})
				if !demon {
					t.Error("the target is no Demon: the probe did nothing, so it proves nothing")
				}
				if !decl.Writes[item.Targets[0].ID] {
					t.Error("the step changes its target and does not declare it written")
				}
			case c.suspects:
				// A suspect and a goad are records on the permanents and
				// emit nothing (#8686): the probe proves itself by the
				// target, suspected and goaded by the item's controller.
				if len(emitted) > 0 {
					t.Errorf("a suspect-and-goad emitted %v", emitted)
				}
				target, ok := effectstest.BattlefieldCard(g, item.Targets[0].ID)
				if !ok || !target.Suspected || !slices.Contains(target.AllGoaders(), me.ID) {
					t.Error("the target is not suspected and goaded: the probe did nothing, so it proves nothing")
				}
			case c.promises:
				if len(emitted) > 0 {
					t.Errorf("a next-spell promise emitted %v", emitted)
				}
				promised := false
				for _, st := range me.Statics {
					if st.NextSpell.Active && st.Label == "probe" {
						promised = true
					}
				}
				if !promised {
					t.Error("no promise was granted: the probe did nothing, so it proves nothing")
				}
			case c.grants:
				granted := subject
				if c.attacked {
					// The attack event's creature, the item's source.
					granted = src
				}
				if len(emitted) > 0 {
					t.Errorf("a keyword grant emitted %v", emitted)
				}
				if !effectstest.HasKeywordOf(g, granted, "haste") {
					t.Error("the subject did not gain haste: the probe did nothing, so it proves nothing")
				}
				if !decl.Writes[granted] {
					t.Error("the step changes the subject and does not declare it written")
				}
			case c.exilesDead:
				if z := g.FindCardZoneForEffect(dead); z == nil || z.Kind != game.ZoneExile {
					t.Errorf("the dead card is in %v, want exile", z)
				}
				if !decl.Writes[dead] {
					t.Error("the step moves the dead card and does not declare it written")
				}
				if len(emitted) == 0 {
					t.Errorf("emitted no event: the probe did nothing, so it proves nothing")
				}
			case c.ptTarget:
				if len(emitted) > 0 {
					t.Errorf("a power and toughness record emitted %v", emitted)
				}
				if targetPT == targetPTBefore {
					t.Errorf("the target is still %v: the probe did nothing, so it proves nothing", targetPT)
				}
				if !decl.Writes[item.Targets[0].ID] {
					t.Error("the step changes its target and does not declare it written")
				}
			case c.addsPhases > 0:
				if len(g.TurnPlan) <= plan {
					t.Fatalf("the turn plan has %d steps, %d before: the probe added no phase, so it proves nothing", len(g.TurnPlan), plan)
				}
				if a, ok := c.step.(effects.AddPhases); ok {
					want := 0
					if a.AtThatCombat != nil {
						want = 1
					}
					if got := len(g.DelayedTriggers) - delayed; got != want {
						t.Fatalf("queued %d delayed triggers, want %d", got, want)
					}
					if want == 1 && g.DelayedTriggers[len(g.DelayedTriggers)-1].OnPhaseID == 0 {
						t.Error("the delayed trigger is bound to no added combat")
					}
				}
				if len(decl.Writes) > 0 || len(decl.Reads) > 0 {
					t.Errorf("adding phases declares objects: reads %v, writes %v", decl.Reads, decl.Writes)
				}
			case c.died:
				if len(emitted) > 0 {
					t.Errorf("scheduling emitted %v", emitted)
				}
				if got := len(g.DelayedTriggers) - delayed; got != 1 {
					t.Fatalf("queued %d delayed triggers, want 1: the probe proves nothing", got)
				}
				if dt := g.DelayedTriggers[len(g.DelayedTriggers)-1]; len(dt.Cards) != 1 || dt.Cards[0] != dead {
					t.Errorf("the delayed trigger names %v, want the dead card %v", dt.Cards, dead)
				}
				if !decl.Reads[dead] {
					t.Error("the step reads the dead card and does not declare it")
				}
			case c.discarded:
				if z := g.FindCardZoneForEffect(dead); z == nil || z.Kind != game.ZoneExile {
					t.Errorf("the discarded card is in %v, want exile", z)
				}
				for _, card := range g.Exile.Cards {
					if card.InstanceID == dead && card.ExiledWith.ID != src {
						t.Errorf("the discarded card is exiled with %v, want the source %v", card.ExiledWith.ID, src)
					}
				}
				if !decl.Writes[dead] {
					t.Error("the step moves the discarded card and does not declare it written")
				}
				if len(emitted) == 0 {
					t.Errorf("emitted no event: the probe did nothing, so it proves nothing")
				}
			case c.imprints:
				if z := g.FindCardZoneForEffect(dead); z == nil || z.Kind != game.ZoneExile {
					t.Errorf("the dead card is in %v, want exile", z)
				}
				for _, card := range g.Exile.Cards {
					if card.Name == "Conformance Imprinted" {
						t.Error("the card exiled with the source before is still in exile, want its owner's graveyard")
					}
				}
				if len(emitted) == 0 {
					t.Errorf("emitted no event: the probe did nothing, so it proves nothing")
				}
			case len(emitted) == 0:
				t.Errorf("emitted no event: the probe did nothing, so it proves nothing")
			}

			// Players.
			for id, b := range before.players {
				a := after.players[id]
				if a.life > b.life && !decl.LifeUp[id] {
					t.Errorf("player %s gained life (%d → %d) undeclared", id, b.life, a.life)
				}
				if a.life < b.life && !decl.LifeDown[id] {
					t.Errorf("player %s lost life (%d → %d) undeclared", id, b.life, a.life)
				}
				if (!slices.Equal(a.library, b.library) || !slices.Equal(a.hand, b.hand) || !slices.Equal(a.graveyard, b.graveyard)) &&
					!decl.Cards[id] && !touchesOnlyWrites(b, a, decl) {
					t.Errorf("player %s's library, hand or graveyard changed undeclared", id)
				}
				if a.mana != b.mana && !decl.ManaPools[id] {
					t.Errorf("player %s's mana pool changed (%d → %d) undeclared", id, b.mana, a.mana)
				}
				if a.speed != b.speed && !decl.Speeds[id] {
					t.Errorf("player %s's speed changed (%d → %d) undeclared", id, b.speed, a.speed)
				}
				if (a.energy != b.energy || a.counters != b.counters) && !decl.Emits[game.EventPlayerCounterPlaced] {
					t.Errorf("player %s's counters changed (%d/%q → %d/%q) undeclared", id, b.energy, b.counters, a.energy, a.counters)
				}
			}
			if before.monarch != after.monarch && !decl.Monarch {
				t.Error("the monarch changed undeclared")
			}

			// Objects.
			for id, b := range before.objects {
				a, still := after.objects[id]
				if still && a == b {
					continue
				}
				if decl.Writes[id] {
					continue
				}
				if h := cardZoneHolder(b); h != uuid.Nil && decl.Cards[h] && (!still || cardZoneHolder(a) == h) {
					continue
				}
				// A card moved from a declared library to exile, the
				// shared zone, by a step that declares the move: an
				// impulse exile's top cards (#8129), as a mill's land in
				// the same player's graveyard.
				if h := cardZoneHolder(b); h != uuid.Nil && decl.Cards[h] && still && confZoneOf(b) == "library" &&
					confZoneOf(a) == "exile" && decl.Emits[game.EventZoneMove] {
					continue
				}
				// A card put onto the battlefield from a declared hand, by
				// a step that declares the entry (#8572).
				if h := cardZoneHolder(b); h != uuid.Nil && decl.Cards[h] && still && confZoneOf(b) == "hand" &&
					confZoneOf(a) == "battlefield" && decl.Emits[game.EventETB] &&
					slices.ContainsFunc(decl.Entries, func(e game.FootprintEntryDeclaration) bool { return e.Controller == h && !e.Nonland }) {
					continue
				}
				// A land searched out of a declared library onto the
				// battlefield, by a step that declares the entry under
				// that player (#9891, Sword of the Animist).
				if h := cardZoneHolder(b); h != uuid.Nil && decl.Cards[h] && still && confZoneOf(b) == "library" &&
					confZoneOf(a) == "battlefield" && decl.Emits[game.EventETB] && decl.Emits[game.EventSearchLibrary] &&
					slices.ContainsFunc(decl.Entries, func(e game.FootprintEntryDeclaration) bool { return e.Controller == h && !e.Nonland }) {
					continue
				}
				// A card manifested from a declared library (#8741): face
				// down, whatever it is, by a step that declares its entry
				// under the player who controls it (#8848: not always the
				// library's owner).
				if h := cardZoneHolder(b); h != uuid.Nil && decl.Cards[h] && still && confZoneOf(b) == "library" &&
					confZoneOf(a) == "battlefield" && strings.HasSuffix(a, "|true") && decl.Emits[game.EventETB] &&
					slices.ContainsFunc(decl.Entries, func(e game.FootprintEntryDeclaration) bool { return e.Controller.String() == strings.Split(a, "|")[2] }) {
					continue
				}
				t.Errorf("object %s changed undeclared: %q → %q", id, b, a)
			}
			for id, a := range after.objects {
				if _, was := before.objects[id]; was {
					continue
				}
				switch {
				case confZoneOf(a) == "battlefield" && decl.Emits[game.EventTokenCreated]:
				case confZoneOf(a) == "exile" && len(decl.Writes) > 0:
				default:
					t.Errorf("new object %s undeclared: %q", id, a)
				}
			}
		})
	}
}

// conformanceEnergyPaid is the paid half of MayPayEnergy's case.
var conformanceEnergyPaid = effects.EnergyPaidSteps("footprint-conformance/energy-paid",
	effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}, effects.TapChosenTarget{})

// conformanceCopyThenEnergy is the rest of AttackingCopyOfTargetAndEnergy's
// case, whose delayed trigger never fires here.
// conformanceOneOneCopySacrifice is OneOneCopyOfTargetAttackingThatPlayer's
// tail in its case: the delayed sacrifice of the token, never triggered.
var conformanceOneOneCopySacrifice = effects.CardTail("footprint-conformance/one-one-copy-sacrifice", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.ScheduleDelayedTrigger{Label: "Footprint conformance — sacrifice the token", Cards: o.IDs, Body: conformanceReturnBody}.Apply(ctx)
})

var conformanceCopyThenEnergy = effects.AttackingCopyThenEnergy("footprint-conformance/copy-then-energy",
	"Footprint conformance — sacrifice it", conformanceReturnBody)

// conformanceReturnBody is the delayed body ScheduleForTheDeadCard's case
// queues. The probe never lets it trigger.
var conformanceReturnBody = game.DelayedBody("footprint-conformance/return-it", func(*game.Game, *game.StackItem, game.EffectParams) error {
	return nil
})

// conformanceMillThenTakeLand is MillThenMayTakeOne's tail: Six's.
var conformanceMillThenTakeLand = effects.CardTail("test/10346-conformance-mill-take", func(ctx *effects.Context, o game.TailOutcome) error {
	return effects.MayTakeOneFromAmongThem(ctx, o.IDs, effects.Land(), "Footprint conformance — a land card")
})

// conformanceMillThenSacrifice is CreateTokenThenMillMaySacrificeThis's
// tail: mill two, then sacrifice the source whatever they were.
var conformanceMillThenSacrifice = effects.CardTail("test/8617-conformance-mill", func(ctx *effects.Context, _ game.TailOutcome) error {
	return ctx.Game.MillToZoneKeyedMovedForEffect(ctx.Controller(), 2, game.ZoneGraveyard, ctx.ItemTail(conformanceSacrificeSource))
})

var conformanceSacrificeSource = effects.CardTail("test/8617-conformance-sacrifice", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) != 2 {
		return nil
	}
	return effects.SacrificePermanent{Target: ctx.Item.SourceCardID}.Apply(ctx)
})

// footprintDeclarationOfSteps is the union of the check's reading of
// each step, or false when it refuses one. Caller holds the write lock.
func footprintDeclarationOfSteps(g *game.Game, item *game.StackItem, steps []game.FootprintStep) (game.FootprintDeclaration, bool) {
	out := game.FootprintDeclaration{
		Reads: map[uuid.UUID]bool{}, Writes: map[uuid.UUID]bool{},
		LifeUp: map[uuid.UUID]bool{}, LifeDown: map[uuid.UUID]bool{},
		Cards: map[uuid.UUID]bool{}, Emits: map[game.EventKind]bool{},
	}
	for _, s := range steps {
		d, ok := g.FootprintDeclarationForTest(item, s)
		if !ok {
			return game.FootprintDeclaration{}, false
		}
		for _, pair := range []struct{ dst, src map[uuid.UUID]bool }{
			{out.Reads, d.Reads}, {out.Writes, d.Writes}, {out.LifeUp, d.LifeUp}, {out.LifeDown, d.LifeDown}, {out.Cards, d.Cards},
		} {
			for k := range pair.src {
				pair.dst[k] = true
			}
		}
		for k := range d.Emits {
			out.Emits[k] = true
		}
		for k := range d.Speeds {
			if out.Speeds == nil {
				out.Speeds = map[uuid.UUID]bool{}
			}
			out.Speeds[k] = true
		}
		out.Monarch = out.Monarch || d.Monarch
		for k := range d.ManaPools {
			if out.ManaPools == nil {
				out.ManaPools = map[uuid.UUID]bool{}
			}
			out.ManaPools[k] = true
		}
		out.Entries = append(out.Entries, d.Entries...)
	}
	return out, true
}

// A Condition type with no If case would be an intervening "if" whose
// read nothing resolves on a real board.
func TestEveryConditionHasAConformanceCase(t *testing.T) {
	fset := token.NewFileSet()
	var decls []ast.Decl
	for _, name := range []string{"footprint_if.go", "footprint_players.go"} {
		f, err := effectstest.FlatParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		decls = append(decls, f.Decls...)
	}
	covered := map[string]bool{}
	var walk func(a effects.Applier)
	walk = func(a effects.Applier) {
		if s, ok := a.(effects.If); ok {
			covered[strings.TrimPrefix(fmt.Sprintf("%T", s.Cond), "effects.")] = true
			for _, th := range s.Then {
				walk(th)
			}
		}
	}
	for _, c := range footprintConformanceCases {
		walk(c.step)
	}
	found := 0
	for _, d := range decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "Condition" || len(fn.Recv.List) != 1 {
			continue
		}
		id, ok := fn.Recv.List[0].Type.(*ast.Ident)
		if !ok {
			continue
		}
		found++
		if !covered[id.Name] {
			t.Errorf("Condition %s has no If case in footprintConformanceCases", id.Name)
		}
	}
	if found == 0 {
		t.Fatal("found no condition() methods: the scan is broken")
	}
}

// touchesOnlyWrites reports whether a player's card zones changed only
// by losing or gaining objects the declaration writes (an exiled
// target that was in no card zone of theirs changes none of them, so
// this is for a written object that moved through one).
func touchesOnlyWrites(b, a confPlayer, decl game.FootprintDeclaration) bool {
	diff := func(x, y []uuid.UUID) bool {
		for _, id := range x {
			if !slices.Contains(y, id) && !decl.Writes[id] {
				return false
			}
		}
		return true
	}
	return diff(b.library, a.library) && diff(a.library, b.library) &&
		diff(b.hand, a.hand) && diff(a.hand, b.hand) &&
		diff(b.graveyard, a.graveyard) && diff(a.graveyard, b.graveyard)
}

// conformanceTapAll taps every permanent.
func conformanceTapAll(t *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) {
	for i := range g.Battlefield.Cards {
		if err := g.TapTargetForEffect(g.Battlefield.Cards[i].InstanceID); err != nil {
			t.Fatal(err)
		}
	}
}

// conformanceSturdyTarget gives the opponent's creatures 5 toughness.
func conformanceSturdyTarget(_ *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) {
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller != me.ID {
			c.Toughness = 5
		}
	}
}

// conformanceLopsidedTarget makes the opponent's creatures 3/2, so a switch
// of power and toughness shows.
func conformanceLopsidedTarget(g *game.Game, me *game.Player) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Controller != me.ID {
				c.Power, c.Toughness = 3, 2
			}
		}
	})
}

// conformanceTappedOppArtifact is a tapped artifact under the second seat,
// the attacking opponent of an attackedByOpp case, for the untap to untap
// (#8498).
func conformanceTappedOppArtifact(_ *testing.T, g *game.Game, _ *game.Player, _ uuid.UUID) {
	opp := g.Seats[1]
	g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{InstanceID: uuid.New(), Name: "Conformance Rock",
		TypeLine: "Artifact", Owner: opp.ID, Controller: opp.ID, Tapped: true})
}

// conformanceSummonersSending is Summoner's Sending's step (#8461), its
// Exile the catalog row's resolution, read as the probe runs.
func conformanceSummonersSending() effects.ExileGraveyardCreatureForToken {
	return effects.ExileGraveyardCreatureForToken{Template: effects.TokenCard("1/1 white Spirit with flying"), CounterAtManaValue: 4,
		Exile: func(g *game.Game, item *game.StackItem) error {
			return game.CatalogTriggers("46b01055-4839-4b95-aa53-b954e9669e03")[0].Effect(g, item)
		}}
}
