package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_audit6_test.go: batches from the trigaudit6
// audit (cross-set precon tables, precon + curated tables and 4-seat
// drafts from a cube of every Full nonland catalog card with a triggered
// ability, seeds 310000 + 100 × table + game).

var (
	lightmineField = [2]string{"Lightmine Field — deals damage to each attacking creature equal to the number of attacking creatures",
		"Whenever one or more creatures attack, this enchantment deals damage to each of those creatures equal to the number of attacking creatures."}
	steelPlume = [2]string{"Steel-Plume Marshal — other attacking creatures you control with flying get +2/+2 until end of turn",
		"Whenever this creature attacks, other attacking creatures you control with flying get +2/+2 until end of turn."}
)

// #7267: a toughness pump of its controller's own creatures goes before
// damage dealt to each creature, as a +1/+1 counter does (#7103's owner
// decision): the toughness is raised before the damage is checked against
// it (CR 704.5g), and the pump lasts until end of turn either way. The
// audit had the player's own Lightmine Field damage their attackers
// before Steel-Plume Marshal's +2/+2 (seed 312200, turn 10, cube table
// K10).
func TestSuggestTriggerOrderPumpOnYourCreaturesBeforeDamageToEach(t *testing.T) {
	if !traitsOf(lightmineField).DamagesEachCreature {
		t.Errorf("Lightmine Field's damage to each attacking creature not read as damage to each creature")
	}
	got, sorted := suggestFor(17, lightmineField, steelPlume)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v): Steel-Plume Marshal's +2/+2 must resolve before Lightmine Field's damage", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(steelPlume), traitsOf(lightmineField)}, 17); !strings.Contains(why, "pumps of your creatures before damage to each creature") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(17, steelPlume, lightmineField); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the pump was first and must stay first", got, sorted)
	}

	swordtooth := [2]string{"Raging Swordtooth — 1 damage to each other creature",
		"When this creature enters, it deals 1 damage to each other creature."}
	for _, own := range [][2]string{
		{"Syr Alin, the Lion's Claw — other creatures you control get +1/+1 until end of turn",
			"Whenever Syr Alin attacks, other creatures you control get +1/+1 until end of turn."},
		{"Neighborhood Guardian — target creature you control gets +1/+1 until end of turn",
			"Whenever another creature you control with power 2 or less enters, target creature you control gets +1/+1 until end of turn."},
		{"Rabid Bite-like — this creature gets +2/+2 until end of turn",
			"Whenever this creature attacks, this creature gets +2/+2 until end of turn."},
	} {
		if got, sorted := suggestFor(30, swordtooth, own); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the pump first", own[0], got, sorted)
		}
	}
	// A +X/+0 raises no toughness, and "target creature" may be another
	// player's: both keep their places.
	for _, kept := range [][2]string{
		{"Boltwing Marauder — target creature gets +2/+0 until end of turn",
			"Whenever another creature you control enters, target creature gets +2/+0 until end of turn."},
		{"Perimeter Patrol — this creature gets +1/+0 until end of turn",
			"Whenever this creature attacks, this creature gets +1/+0 until end of turn."},
		{"Giant Growth-like — target creature gets +3/+3 until end of turn",
			"Whenever you cast a noncreature spell, target creature gets +3/+3 until end of turn."},
		{"Opposing pump — creatures you don't control get +1/+1 until end of turn",
			"Whenever this creature attacks, creatures you don't control get +1/+1 until end of turn."},
	} {
		if got, sorted := suggestFor(30, swordtooth, kept); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), want the batch kept", kept[0], got, sorted)
		}
	}
	// A pump on the sweep's own source misses "each other creature".
	selfPump := [3]string{"Raging Swordtooth — this creature gets +2/+2 until end of turn",
		"Whenever another creature you control dies, this creature gets +2/+2 until end of turn.", "S"}
	if got, sorted, _ := suggestForSources(30, [3]string{swordtooth[0], swordtooth[1], "S"}, selfPump); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a pump on the spared source must keep its place", got, sorted)
	}
	// A one-sided sweep of the attackers is still no damage to each
	// creature its controller's creatures may take.
	for _, tr := range [][2]string{
		{"Hellrider-like — 1 damage to each creature your opponents control",
			"Whenever this creature attacks, it deals 1 damage to each creature your opponents control."},
		{"Ronin Cliffrider — you may have it deal 1 damage to each creature defending player controls",
			"Whenever this creature attacks, you may have it deal 1 damage to each creature defending player controls."},
	} {
		if traitsOf(tr).DamagesEachCreature {
			t.Errorf("%s read as damage to each creature", tr[0])
		}
	}
	// The counter rule reads "each attacking creature" too.
	evolve := [2]string{"Evolve — Raging Swordtooth entered", ""}
	if got, sorted := suggestFor(17, lightmineField, evolve); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): evolve must resolve before Lightmine Field's damage", got, sorted)
	}
}

var (
	archpriest = [2]string{"Archpriest of Shadows — return target creature card from your graveyard to the battlefield",
		"Whenever this creature deals combat damage to a player or battle, return target creature card from your graveyard to the battlefield."}
	graveblade = [2]string{"Graveblade Marauder — that player loses life equal to the number of creature cards in your graveyard",
		"Whenever this creature deals combat damage to a player, that player loses life equal to the number of creature cards in your graveyard."}
)

// #7268: a count of its controller's graveyard goes before a trigger that
// takes a card out of it. The audit had Archpriest of Shadows' return of
// a creature card resolve before Graveblade Marauder counted the creature
// cards there (seed 312007, turn 11, cube table K8), so the opponent lost
// one life less. The return's target was chosen as it went on the stack
// (CR 603.3d), so counting first changes nothing it returns.
func TestSuggestTriggerOrderGraveyardCountBeforeWhatTakesFromIt(t *testing.T) {
	if tr := traitsOf(archpriest); !tr.TakesFromOwnGraveyard {
		t.Errorf("Archpriest of Shadows not read as taking from its controller's graveyard")
	}
	got, sorted := suggestFor(10, archpriest, graveblade)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v): Graveblade Marauder's count must resolve before the return", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(graveblade), traitsOf(archpriest)}, 10); !strings.Contains(why, "a count of your graveyard before what takes from it") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(10, graveblade, archpriest); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the count was first and must stay first", got, sorted)
	}

	// A threshold check of your graveyard, and a return to the hand.
	tampering := [2]string{"Cemetery Tampering — you may mill three cards; then if there are twenty or more cards in your graveyard, you may play the exiled card",
		"Hideaway 5. At the beginning of your upkeep, you may mill three cards. Then if there are twenty or more cards in your graveyard, you may play the exiled card without paying its mana cost."}
	gravedigger := [2]string{"Gravedigger — return target creature card from your graveyard to your hand",
		"When this creature enters, you may return target creature card from your graveyard to your hand."}
	if got, sorted := suggestFor(30, gravedigger, tampering); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Cemetery Tampering: order %v (sorted %v), want the check before the return to hand", got, sorted)
	}
	if got, sorted := suggestFor(30, archpriest, graveblade, gravedigger); !sorted || got[0] != 1 {
		t.Errorf("order %v (sorted %v): Graveblade Marauder's count must resolve first", got, sorted)
	}

	// Teval mills three before its return: a feeder, which the feeder
	// rule puts before the count (#6964).
	teval := [2]string{"Teval, the Balanced Scale — mill three cards, then you may return a land card from your graveyard to the battlefield tapped",
		"Whenever Teval attacks, mill three cards. Then you may return a land card from your graveyard to the battlefield tapped."}
	if got, sorted := suggestFor(30, graveblade, teval); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Teval: order %v (sorted %v), want the mill first", got, sorted)
	}
	if got, sorted := suggestFor(30, teval, graveblade); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("Teval: order %v (sorted %v), want the mill kept first", got, sorted)
	}

	// Winter both counts and takes from the graveyard; it keeps its place
	// against a reanimation. A count of an opponent's graveyard is not
	// changed by a take from yours.
	winter := [2]string{"Winter, Cynical Opportunist — you may exile any number of cards from your graveyard with four or more card types among them",
		"Delirium — At the beginning of your end step, you may exile any number of cards from your graveyard with four or more card types among them. If you do, put a permanent card from among them onto the battlefield with a finality counter on it."}
	if tr := traitsOf(winter); !tr.TakesFromOwnGraveyard {
		t.Errorf("Winter not read as taking from its controller's graveyard")
	}
	if got, sorted := suggestFor(30, archpriest, winter); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("Winter: order %v (sorted %v), want the batch kept", got, sorted)
	}
	theirs := [2]string{"Thief of Graves-like — draw a card for each creature card in target opponent's graveyard",
		"Whenever this creature attacks, draw a card for each creature card in target opponent's graveyard."}
	if got, sorted := suggestFor(30, archpriest, theirs); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("a count of an opponent's graveyard: order %v (sorted %v), want the batch kept", got, sorted)
	}
	// A take from an opponent's graveyard, or of the card that just died
	// ("exile that card"), is no take from your graveyard.
	for _, tr := range [][2]string{
		{"Dire Fleet Daredevil — exile target instant or sorcery card from an opponent's graveyard",
			"When this creature enters, exile target instant or sorcery card from an opponent's graveyard. You may cast it this turn."},
		{"Mimic Vat — exile that card; if you do, return each other card exiled with this artifact to its owner's graveyard",
			"Imprint — Whenever a nontoken creature dies, you may exile that card. If you do, return each other card exiled with this artifact to its owner's graveyard."},
	} {
		if traitsOf(tr).TakesFromOwnGraveyard {
			t.Errorf("%s read as taking from its controller's graveyard", tr[0])
		}
	}
}
