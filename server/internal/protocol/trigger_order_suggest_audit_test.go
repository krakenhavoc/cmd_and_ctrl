package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_audit_test.go: batches from the trigaudit3 audit
// (320 games on cross-set and 3-seat precon tables and drafted cube
// tables, seeds 170000 + 100 × table + game).

// #7197: Dire Fleet Ravager's "each player loses a third of their life,
// rounded up" takes a share of the total as it resolves, so a gain of
// its controller's before it only makes the loss larger (seed 172000,
// turn 8, at 6 life: Lamentation's 3 life first leaves 6, the Ravager
// first leaves 7). When the share would take the controller to 0 the gain
// goes first (CR 704.5a).
func TestSuggestTriggerOrderShareOfLifeBeforeAGain(t *testing.T) {
	lamentation := [2]string{"Lamentation — destroy target creature an opponent controls. You gain 3 life",
		"When this creature enters, destroy target creature an opponent controls. You gain 3 life."}
	ravager := [2]string{"Dire Fleet Ravager — each player loses a third of their life, rounded up",
		"When this creature enters, each player loses a third of their life, rounded up."}
	bloodwitch := [2]string{"Malakir Bloodwitch — each opponent loses life equal to the number of Vampires you control and you gain the life lost",
		"When this creature enters, each opponent loses life equal to the number of Vampires you control. You gain life equal to the life lost this way."}
	got, sorted := suggestFor(6, lamentation, ravager, bloodwitch)
	if !sorted || got[0] != 1 {
		t.Fatalf("order %v (sorted %v): at 6 life the Ravager must resolve before the gains", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(ravager), traitsOf(lamentation), traitsOf(bloodwitch)}, 6); !strings.Contains(why, "a loss of a share of life before life gain") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted := suggestFor(6, ravager, lamentation); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the Ravager was first and must stay first", got, sorted)
	}
	// At 1 life a third rounded up is 1: the gain must go first.
	if got, sorted := suggestFor(1, ravager, lamentation); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): at 1 life the gain must resolve first", got, sorted)
	}
	if got, _ := suggestFor(1, lamentation, ravager); !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v: at 1 life the gain was first and must stay first", got)
	}
	// "you lose half your life" is a share loss too, not a loss of 1.
	half := [2]string{"Doomsday Excruciator — you lose half your life, rounded up",
		"At the beginning of your upkeep, you lose half your life, rounded up."}
	if tr := traitsOf(half); tr.LosesLifeShare != 2 || tr.LosesLife != 0 {
		t.Errorf("half your life read as share %d, loss %d", tr.LosesLifeShare, tr.LosesLife)
	}
	// An opponent's share loss leaves the controller's life alone.
	theirs := [2]string{"Sorin — each opponent loses half their life, rounded up",
		"When this creature enters, each opponent loses half their life, rounded up."}
	if traitsOf(theirs).LosesLifeShare != 0 {
		t.Errorf("each opponent's share loss read as the controller's")
	}
	if got, sorted := suggestFor(20, lamentation, theirs); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): an opponent's share loss must not move", got, sorted)
	}
}

// #7198: "graveyard feeders before what counts the graveyard" fired for
// Jadar's token, read as a sacrifice from decayed's reminder (seed 170313,
// turn 6, against Fandaniel), and for annihilator, whose sacrifice is the
// defending player's, against Demolisher Spawn's count of its own
// controller's graveyard (seed 170701, turn 11). Neither order changes
// anything, so each batch keeps its order.
func TestSuggestTriggerOrderGraveyardRuleReadsWhoseGraveyard(t *testing.T) {
	fandaniel := [2]string{"Fandaniel — each opponent sacrifices a nontoken creature or loses life",
		"At the beginning of your end step, each opponent may sacrifice a nontoken creature of their choice. Each opponent who doesn't loses 2 life for each instant and sorcery card in your graveyard."}
	jadar := [2]string{"Jadar, Ghoulcaller of Nephalia — create a 2/2 black Zombie creature token with decayed",
		"At the beginning of your end step, if you control no creatures with decayed, create a 2/2 black Zombie creature token with decayed. (It can't block. When it attacks, sacrifice it at end of combat.)"}
	if got, sorted := suggestFor(30, fandaniel, jadar); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): Jadar sacrifices nothing as it resolves, want the batch kept", got, sorted)
	}
	if tr := traitsOf(jadar); tr.CausesDeaths || tr.FeedsGraveyard {
		t.Errorf("decayed's reminder read as a sacrifice (deaths %v, feeds %v)", tr.CausesDeaths, tr.FeedsGraveyard)
	}
	annihilator := [2]string{"Annihilator 1 — defending player sacrifices a permanent", ""}
	spawn := [2]string{"Demolisher Spawn — other attacking creatures get +4/+4 until end of turn",
		"Delirium — Whenever this creature attacks, if there are four or more card types among cards in your graveyard, other attacking creatures get +4/+4 until end of turn."}
	if got, sorted := suggestFor(30, spawn, annihilator); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): the defending player's sacrifice misses a count of your graveyard, want the batch kept", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(annihilator), traitsOf(spawn)}, 30); strings.Contains(why, "graveyard") {
		t.Errorf("why %q names a graveyard rule", why)
	}
	// A count of all graveyards still takes annihilator first (#6964).
	altar := [2]string{"Altar of the Goyf — the lone attacker gets +X/+X until end of turn, where X is the number of card types among cards in all graveyards",
		"Whenever a creature you control attacks alone, it gets +X/+X until end of turn, where X is the number of card types among cards in all graveyards."}
	if got, sorted := suggestFor(30, altar, annihilator); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): annihilator must still go before Altar of the Goyf", got, sorted)
	}
	// The controller's own mill still goes before the Spawn's count.
	winter := [2]string{"Winter, Cynical Opportunist — mill three cards", "Whenever Winter attacks, mill three cards."}
	if got, sorted := suggestFor(30, spawn, winter); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v): your own mill must go before the Spawn's count", got, sorted)
	}
}

// #7199: manifest dread puts a face-down 2/2 creature onto the
// battlefield (CR 701.62a), and Salvation Colossus's "other creatures you
// control get +2/+2" affects only the creatures there as it resolves (CR
// 611.2c): the manifest goes first (seed 172401, turn 9).
func TestSuggestTriggerOrderManifestBeforeATeamPump(t *testing.T) {
	colossus := [2]string{"Salvation Colossus — other creatures get +2/+2 and indestructible",
		"Whenever you attack, other creatures you control get +2/+2 and gain indestructible until end of turn."}
	lander := [2]string{"Horizon Explorer — create a Lander token",
		"Whenever you attack a player, create a Lander token. (It's an artifact with \"{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.\")"}
	beastie := [2]string{"Curator Beastie — manifest dread",
		"Whenever this creature enters or attacks, manifest dread. (Look at the top two cards of your library. Put one onto the battlefield face down as a 2/2 creature and the other into your graveyard. Turn it face up any time for its mana cost if it's a creature card.)"}
	got, sorted := suggestFor(16, colossus, lander, beastie)
	if !sorted || !reflect.DeepEqual(got, []int{1, 2, 0}) {
		t.Errorf("order %v (sorted %v): the manifest must resolve before the Colossus's pump", got, sorted)
	}
	if !traitsOf(beastie).MakesCreatures {
		t.Errorf("manifest dread not read as making a creature")
	}
	// Drana's count of attacking creatures still misses it (#7181).
	drana := [2]string{"Drana — a +1/+1 counter on each attacking creature you control",
		"Whenever Drana deals combat damage to a player, put a +1/+1 counter on each attacking creature you control."}
	if got, sorted := suggestFor(30, drana, beastie); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a manifest isn't attacking, want the batch kept", got, sorted)
	}
}
