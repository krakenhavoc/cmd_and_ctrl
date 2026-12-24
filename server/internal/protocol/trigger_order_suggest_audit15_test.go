package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7658, #7659, #7661, #7662 and #7674, from the S83 re-run of the
// trigger-order audit. Labels are the engine's, ability texts the printed
// lines; internal/ws/trigger_order_presort_cards_test.go plays the
// batches with the real cards.

// wantFirst checks that first is suggested before then from both harvest
// orders, and that the reason names rule.
func wantFirst(t *testing.T, life int, first, then [2]string, rule string) {
	t.Helper()
	if got, _ := suggestFor(life, then, first); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("%q harvested after %q: order %v, want it first; traits %+v / %+v",
			first[0], then[0], got, traitsOf(first), traitsOf(then))
	}
	if got, _ := suggestFor(life, first, then); !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("%q harvested before %q: reordered to %v", first[0], then[0], got)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(first), traitsOf(then)}, life); !strings.Contains(why, rule) {
		t.Errorf("%q before %q: why %q, want %q", first[0], then[0], why, rule)
	}
}

// wantUnsorted checks that a pair keeps its harvest order, either way
// round.
func wantUnsorted(t *testing.T, life int, a, b [2]string) {
	t.Helper()
	for _, p := range [][2][2]string{{a, b}, {b, a}} {
		if got, sorted := suggestFor(life, p[0], p[1]); sorted {
			t.Errorf("%q and %q: reordered to %v", p[0][0], p[1][0], got)
		}
	}
}

var (
	audit15Fountain = [2]string{"Fountain of Renewal — you gain 1 life", "At the beginning of your upkeep, you gain 1 life."}
	audit15Second   = [2]string{"Second Chance — sacrifice this enchantment and take an extra turn after this one",
		"At the beginning of your upkeep, if you have 5 or less life, sacrifice this enchantment and take an extra turn after this one."}
	audit15Care = [2]string{"Convalescent Care — you gain 3 life and draw a card",
		"At the beginning of your upkeep, if you have 5 or less life, you gain 3 life and draw a card."}
	audit15Convalescence = [2]string{"Convalescence — you gain 1 life",
		"At the beginning of your upkeep, if you have 10 or less life, you gain 1 life."}
	audit15Mayhem = [2]string{"Spawn of Mayhem — 1 damage to each player, then a +1/+1 counter if you have 10 or less life",
		"At the beginning of your upkeep, this creature deals 1 damage to each player. Then if you have 10 or less life, put a +1/+1 counter on this creature."}
)

func TestSuggestTriggerOrderLowLifeChecksAndResetsBeforeALifeGain(t *testing.T) {
	const rule = "a low-life check or a life total reset before life gain"
	for _, first := range [][2]string{
		audit15Second,
		audit15Care,
		audit15Mayhem,
		{"Arguel's Blood Fast — transform it",
			"At the beginning of your upkeep, if you have 5 or less life, you may transform Arguel's Blood Fast."},
		{"Cryptolith Fragment — transform this artifact",
			"At the beginning of your upkeep, if each player has 10 or less life, transform this artifact."},
		{"Near-Death Experience — you win the game",
			"At the beginning of your upkeep, if you have exactly 1 life, you win the game."},
		{"Form of the Dragon — your life total becomes 5", "At the beginning of each end step, your life total becomes 5."},
		{"The Endstone — your life total becomes half your starting life total",
			"At the beginning of your end step, your life total becomes half your starting life total, rounded up."},
		{"Elderscale Wurm — your life total becomes 7",
			"When this creature enters, if your life total is less than 7, your life total becomes 7."},
		{"Touch of the Eternal — your life total becomes the number of permanents you control",
			"At the beginning of your upkeep, count the number of permanents you control. Your life total becomes that number."},
		// The target may be its controller, whose gain is then kept; any
		// other player's total is no worse for the gain coming after.
		{"Magister Sphinx — target player's life total becomes 10",
			"When this creature enters, target player's life total becomes 10."},
		{"Torgaar, Famine Incarnate — up to one target player's life total becomes half their starting life total",
			"When Torgaar enters, up to one target player's life total becomes half their starting life total, rounded down."},
		{"Soulgorger Orgg — you lose all but 1 life", "When this creature enters, you lose all but 1 life."},
	} {
		wantFirst(t, 5, first, audit15Fountain, rule)
	}
	// Both check and gain: the lower ceiling goes first.
	wantFirst(t, 5, audit15Care, audit15Convalescence, rule)
	// Spawn of Mayhem's damage is lethal at 1 life without the gain.
	wantFirst(t, 1, audit15Fountain, audit15Mayhem, "life gain before life loss")
}

func TestSuggestTriggerOrderLifeGainStillBeforeAHighLifeCheck(t *testing.T) {
	for _, then := range [][2]string{
		{"Felidar Sovereign — if you have 40 or more life, you win the game",
			"At the beginning of your upkeep, if you have 40 or more life, you win the game."},
		{"The Gaffer — draw a card", "At the beginning of each end step, if you gained 3 or more life this turn, draw a card."},
		// Doubling grows with the total.
		{"Angelic Enforcer — double your life total", "Whenever this creature attacks, double your life total."},
		// Another player's life, and a replacement that waits, read as
		// they did.
		{"Razor Pendulum — 2 damage to that player",
			"At the beginning of each player's end step, if that player has 5 or less life, this artifact deals 2 damage to that player."},
		{"Master of Cruelties — that player's life total becomes 1",
			"Whenever this creature attacks a player and isn't blocked, that player's life total becomes 1. This creature assigns no combat damage this combat."},
		{"Nira, Hellkite Duelist — the next time you would lose the game this turn, instead draw three cards and your life total becomes 5",
			"When Nira, Hellkite Duelist enters, the next time you would lose the game this turn, instead draw three cards and your life total becomes 5."},
	} {
		wantFirst(t, 20, audit15Fountain, then, "life gain before what checks life")
	}
	// "Exactly 13 life" is read as the modes are chosen, before the batch
	// resolves.
	if tr := traitsOf([2]string{"Disciple of Perdition — choose one",
		"When this creature dies, choose one. If you have exactly 13 life, you may choose both instead. • You draw a card and you lose 1 life. • Exile target opponent's graveyard. That player loses 1 life."}); tr.LowLifeCeiling != 0 {
		t.Errorf("Disciple of Perdition: LowLifeCeiling %d, want 0", tr.LowLifeCeiling)
	}
}

var (
	audit15Rakdos = [2]string{"Rakdos, the Showstopper — flip a coin for each creature that isn't a Demon, Devil, or Imp; destroy each creature whose coin comes up tails",
		"When Rakdos enters, flip a coin for each creature that isn't a Demon, Devil, or Imp. Destroy each creature whose coin comes up tails."}
	audit15Sanctuary = [2]string{"Blessed Sanctuary — create a 2/2 white Unicorn",
		"Whenever a nontoken creature you control enters, create a 2/2 white Unicorn creature token."}
)

// #7659: Rakdos flips a coin for each creature to destroy it, so nothing
// that adds creatures is moved ahead of him.
func TestSuggestTriggerOrderACoinFlipForEachCreatureIsNoCount(t *testing.T) {
	if tr := traitsOf(audit15Rakdos); tr.CountsBoard || tr.CountsCreatures {
		t.Errorf("Rakdos read as a board count: %+v", tr)
	}
	for _, feeder := range [][2]string{
		audit15Sanctuary,
		{"Curator Beastie — manifest dread",
			"Whenever this creature or another nontoken creature you control dies, manifest dread."},
		artisanOfKozilek,
	} {
		if got, _ := suggestFor(30, audit15Rakdos, feeder); !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%q moved ahead of Rakdos: order %v", feeder[0], got)
		}
	}
	// A plain count still gets the token first.
	wantFirst(t, 30, audit15Sanctuary, [2]string{"Tishana — draw a card for each creature you control",
		"When Tishana enters, draw a card for each creature you control."}, "tokens before what counts them")
}

// #7661: Flubs, the Fool draws only with no cards in hand as it resolves.
func TestSuggestTriggerOrderADrawThatNeedsAnEmptyHandFirst(t *testing.T) {
	flubs := [2]string{"Flubs, the Fool — draw a card if you have no cards in hand, otherwise discard a card",
		"Whenever you play a land or cast a spell, draw a card if you have no cards in hand. Otherwise, discard a card."}
	academy := [2]string{"Academy at Tolaria West — if you have no cards in hand, draw seven cards",
		"At the beginning of your end step, if you have no cards in hand, draw seven cards."}
	tatyova := [2]string{"Tatyova — gain 1 life and draw a card (landfall)",
		"Landfall — Whenever a land you control enters, you gain 1 life and draw a card."}
	kirk := [2]string{"Captain James T. Kirk — choose one (one or more with no cards in hand)",
		"Whenever Captain Kirk enters or attacks, choose one. If you have no cards in hand, choose one or more instead. • Discard a card, then draw a card. • Create a 1/1 red Officer creature token. • Creatures you control get +1/+0 until end of turn."}
	order := func(empty bool, trigs ...[2]string) []int {
		traits := make([]TriggerTraits, len(trigs))
		for i, tr := range trigs {
			traits[i] = traitsOf(tr)
			traits[i].HandEmpty = empty
		}
		got, _ := SuggestTriggerOrder(traits, 30)
		return got
	}
	for _, tc := range []struct {
		name        string
		empty       bool
		first, then [2]string
	}{
		{"an empty hand: Flubs", true, flubs, tatyova},
		{"an empty hand: Academy at Tolaria West", true, academy, tatyova},
		{"a card in hand: the draw", false, tatyova, flubs},
		{"Kirk's modes are already chosen: the draw", true, tatyova, kirk},
	} {
		if got := order(tc.empty, tc.first, tc.then); !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: already first, but reordered to %v", tc.name, got)
		}
		if got := order(tc.empty, tc.then, tc.first); !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v, want it first", tc.name, got)
		}
	}
	if traitsOf(kirk).DrawsOnEmptyHand {
		t.Error("Captain James T. Kirk read as a draw that needs an empty hand")
	}
}

// #7662: whose tokens they are is read from the subject of "create", not
// from a player the text names earlier.
func TestSuggestTriggerOrderReadsWhoCreatesTheTokens(t *testing.T) {
	taskmaster := [2]string{"Demonic Taskmaster — sacrifice a creature other than this creature",
		"At the beginning of your upkeep, sacrifice a creature other than this creature."}
	for _, own := range [][2]string{
		{"Wolfcaller's Howl — create a 2/2 green Wolf for each opponent with four or more cards in hand",
			"At the beginning of your upkeep, create X 2/2 green Wolf creature tokens, where X is the number of your opponents with four or more cards in hand."},
		{"Goblin Goliath — create a Goblin for each opponent",
			"When this creature enters, create a number of 1/1 red Goblin creature tokens equal to the number of opponents you have."},
		{"Liliana's Reaver — that player discards a card and you create a tapped 2/2 black Zombie token",
			"Whenever this creature deals combat damage to a player, that player discards a card and you create a tapped 2/2 black Zombie creature token."},
		{"Lictor — create a 3/3 green Tyranid Warrior creature token with trample",
			"Pheromone Trail — When this creature enters, if a creature entered the battlefield under an opponent's control this turn, create a 3/3 green Tyranid Warrior creature token with trample."},
		{"Generous Plunderer — create a Treasure",
			"At the beginning of your upkeep, you may create a Treasure token. When you do, target opponent creates a tapped Treasure token."},
		{"Bloodroot Apothecary — you and target opponent each create a Treasure",
			"When this creature enters, you and target opponent each create a Treasure token."},
		{"Infernal Genesis — that player mills a card, then creates X 1/1 black Minion tokens, where X is the milled card's mana value",
			"At the beginning of each player's upkeep, that player mills a card. Then they create X 1/1 black Minion creature tokens, where X is the milled card's mana value."},
	} {
		if traitsOf(own).TokensForOthers {
			t.Errorf("%q read as another player's tokens", own[0])
		}
		wantFirst(t, 30, own, taskmaster, "tokens before a sacrifice of your choice")
	}
	for _, others := range [][2]string{
		{"Baffling End — target opponent creates a 3/3 green Dinosaur creature token with trample",
			"When this enchantment leaves the battlefield, target opponent creates a 3/3 green Dinosaur creature token with trample."},
		{"Akroan Horse — each opponent creates a 1/1 white Soldier creature token",
			"At the beginning of your upkeep, each opponent creates a 1/1 white Soldier creature token."},
		{"The Phasing of Zhalfir — III: destroy all creatures; a 2/2 Phyrexian for each",
			"III — Destroy all creatures. For each creature destroyed this way, its controller creates a 2/2 black Phyrexian creature token."},
		{"Brood Sliver — its controller may create a 1/1 colorless Sliver creature token",
			"Whenever a Sliver deals combat damage to a player, its controller may create a 1/1 colorless Sliver creature token."},
		{"Curse of Disturbance — the attacking opponent creates a 2/2 black Zombie",
			"Whenever enchanted player is attacked, create a 2/2 black Zombie creature token. Each opponent attacking that player does the same."},
		{"Vraska, the Cutting Glare — destroy target permanent an opponent controls; they create a Treasure",
			"When Vraska enters, if you control six or more lands, destroy target permanent an opponent controls. They create a Treasure token."},
		{"Gunk Slug — create three Gunk token cards and shuffle them into target opponent's library",
			"When Gunk Slug enters, create three Gunk token cards and shuffle them into target opponent's library."},
	} {
		if tr := traitsOf(others); !tr.TokensForOthers || tr.MakesOwnCreature {
			t.Errorf("%q read as its controller's own: %+v", others[0], tr)
		}
		wantUnsorted(t, 30, others, taskmaster)
	}
}

// #7674, owner decision (2026-12-23), extending #7159's: its controller's
// own destroy of all or each creature goes before a trigger that gives
// them a creature.
func TestSuggestTriggerOrderYourDestroyAllBeforeYourNewCreature(t *testing.T) {
	const rule = "your destroy-all before your new creatures"
	novablast := [2]string{"Novablast Wurm — destroy all other creatures", "Whenever this creature attacks, destroy all other creatures."}
	hordecaller := [2]string{"Razorkin Hordecaller — create a 1/1 red Gremlin creature token",
		"Whenever you attack, create a 1/1 red Gremlin creature token."}
	thopter := [2]string{"Pia Nalaar — create a 1/1 Thopter",
		"When this creature enters, create a 1/1 colorless Thopter artifact creature token with flying."}
	goblin := [2]string{"Goblin Goliath — create a Goblin for each opponent",
		"When this creature enters, create a number of 1/1 red Goblin creature tokens equal to the number of opponents you have."}
	dinosaur := [2]string{"Scalestorm-like — create a 3/3 green Dinosaur",
		"When this creature enters, create a 3/3 green Dinosaur creature token with trample."}
	black := [2]string{"Abzan-like — create a 2/2 black Zombie",
		"When this creature enters, create a 2/2 black Zombie creature token."}

	avatar := [2]string{"Wakening Sun's Avatar — destroy all non-Dinosaur creatures",
		"When this creature enters, if you cast it from your hand, destroy all non-Dinosaur creatures."}
	reiver := [2]string{"Reiver Demon — destroy all nonartifact, nonblack creatures",
		"When this creature enters, if you cast it from your hand, destroy all nonartifact, nonblack creatures. They can't be regenerated."}
	pyromancer := [2]string{"Goblin Pyromancer — destroy all Goblins", "At the beginning of the end step, destroy all Goblins."}
	hulk := [2]string{"Hulk — destroy all artifacts", "When Hulk enters, destroy all artifacts."}
	child := [2]string{"Child of Alara — destroy all nonland permanents",
		"When Child of Alara dies, destroy all nonland permanents. They can't be regenerated."}
	etchings := [2]string{"The Argent Etchings — III: destroy all other permanents except artifacts, lands, and Phyrexians, then exile this Saga and return it front face up",
		"III — Destroy all other permanents except for artifacts, lands, and Phyrexians. Exile this Saga, then return it to the battlefield (front face up)."}
	glyphbridge := [2]string{"Unstable Glyphbridge — choose a creature with power 2 or less for each player, destroy the rest",
		"When this artifact enters, if you cast it, for each player, choose a creature with power 2 or less that player controls. Then destroy all creatures except creatures chosen this way."}
	office := [2]string{"Restricted Office — destroy all creatures with power 3 or greater",
		"When you unlock this door, destroy all creatures with power 3 or greater."}
	sunblast := [2]string{"Sunblast Angel — destroy all tapped creatures", "When this creature enters, destroy all tapped creatures."}
	nevinyrral := [2]string{"Nevinyrral — you may pay {1}; when you do, destroy all artifacts, creatures, and enchantments",
		"When Nevinyrral dies, you may pay {1}. When you do, destroy all artifacts, creatures, and enchantments."}
	fiora := [2]string{"Invasion of Fiora — choose one or both",
		"When this Siege enters, choose one or both — • Destroy all legendary creatures. • Destroy all nonlegendary creatures."}

	for _, p := range [][2][2]string{
		{novablast, hordecaller}, {audit15Rakdos, audit15Sanctuary},
		{novablast, artisanOfKozilek}, {avatar, artisanOfKozilek},
		{avatar, hordecaller}, {reiver, hordecaller}, {pyromancer, goblin}, {hulk, thopter}, {child, hordecaller},
		{etchings, hordecaller}, {etchings, goblin}, {glyphbridge, hordecaller}, {office, dinosaur}, {nevinyrral, hordecaller}, {fiora, hordecaller},
	} {
		wantFirst(t, 30, p[0], p[1], rule)
	}

	// A destroy that can't hit the new creature keeps its place.
	for _, p := range [][2][2]string{
		{avatar, dinosaur}, {reiver, black}, {reiver, thopter}, {pyromancer, hordecaller}, {hulk, hordecaller},
		{etchings, thopter}, {office, hordecaller}, {sunblast, hordecaller},
		{audit15Rakdos, {"Demon-like — create a 5/5 black Demon", "When this creature enters, create a 5/5 black Demon creature token with flying."}},
		{{"Dread Cacodemon — destroy all creatures your opponents control, then tap all other creatures you control",
			"When this creature enters, if you cast it from your hand, destroy all creatures your opponents control, then tap all other creatures you control."}, hordecaller},
		{{"Bearer of the Heavens — destroy all permanents at the beginning of the next end step",
			"When this creature dies, destroy all permanents at the beginning of the next end step."}, hordecaller},
		{{"Decree of Annihilation — cycled: destroy all lands", "When you cycle this card, destroy all lands."}, hordecaller},
		{{"Heat Stroke — destroy each creature that blocked or was blocked this turn",
			"At end of combat, destroy each creature that blocked or was blocked this turn."}, hordecaller},
	} {
		wantUnsorted(t, 30, p[0], p[1])
	}

	// What counts or replaces the creatures the destroy kills: a maker
	// that counts deaths waits for it, a destroy that pays for each kill
	// is not moved ahead of one more creature, and a maker that counts its
	// controller's creatures is not moved behind it.
	wantFirst(t, 30, novablast, [2]string{"Vile Redeemer — create a 1/1 Eldrazi Scion for each nontoken creature that died under your control this turn",
		"When you cast this spell, create a 1/1 colorless Eldrazi Scion creature token for each nontoken creature that died under your control this turn."},
		"removal before what counts deaths")
	for _, p := range [][2][2]string{
		{{"The Phasing of Zhalfir — III: destroy all creatures; a 2/2 Phyrexian for each",
			"III — Destroy all creatures. For each creature destroyed this way, its controller creates a 2/2 black Phyrexian creature token."}, hordecaller},
		{{"Bane of Progress — destroy all artifacts and enchantments",
			"When this creature enters, destroy all artifacts and enchantments. Put a +1/+1 counter on this creature for each permanent destroyed this way."}, thopter},
		{novablast, {"Court of Embereth — create a 3/1 red Knight; if you're the monarch, it deals X damage to each opponent",
			"At the beginning of your upkeep, create a 3/1 red Knight creature token. Then if you're the monarch, this enchantment deals X damage to each opponent, where X is the number of creatures you control."}},
	} {
		wantUnsorted(t, 30, p[0], p[1])
	}

	// Only the token's own description says what it is: not "attach this to
	// it", "this turn" or "six or more lands" after it.
	disaster := [2]string{"Impending Disaster — sacrifice it and destroy all lands",
		"At the beginning of your upkeep, if there are seven or more lands on the battlefield, sacrifice this enchantment and destroy all lands."}
	outcast := [2]string{"Dragonmaster Outcast — create a 5/5 red Dragon with flying",
		"At the beginning of your upkeep, if you control six or more lands, create a 5/5 red Dragon creature token with flying."}
	arsenal := [2]string{"Machinist's Arsenal — job select: create a 1/1 Hero and attach this to it",
		"Job select (When this Equipment enters, create a 1/1 colorless Hero creature token, then attach this to it.)"}
	accord := [2]string{"Angelic Accord — create a 4/4 Angel with flying",
		"At the beginning of each end step, if you gained 4 or more life this turn, create a 4/4 white Angel creature token with flying."}
	for _, p := range [][2][2]string{{etchings, outcast}, {glyphbridge, arsenal}, {glyphbridge, accord}} {
		wantFirst(t, 30, p[0], p[1], rule)
	}

	// A maker is not moved behind a destroy that takes the permanents its
	// condition or count needs: lands, artifacts, enchantments, and
	// creatures where its own may outlive the destroy.
	spies := [2]string{"Thopter Spy Network — create a 1/1 Thopter",
		"At the beginning of your upkeep, if you control an artifact, create a 1/1 colorless Thopter artifact creature token with flying."}
	honden := [2]string{"Honden of Life's Web — create a 1/1 colorless Spirit creature token for each Shrine you control",
		"At the beginning of your upkeep, create a 1/1 colorless Spirit creature token for each Shrine you control."}
	apprentice := [2]string{"Loyal Apprentice — create a 1/1 Thopter with flying that gains haste",
		"Lieutenant — At the beginning of combat on your turn, if you control your commander, create a 1/1 colorless Thopter artifact creature token with flying. That token gains haste until end of turn."}
	zombies := [2]string{"Endless Ranks of the Dead — create a Zombie for every two Zombies you control",
		"At the beginning of your upkeep, create X 2/2 black Zombie creature tokens, where X is half the number of Zombies you control, rounded down."}
	murf := [2]string{"Rok-Tahk, Budding Scientist — create Murf, a legendary 0/1 green Ooze Slug token with indestructible",
		"When Rok-Tahk enters, create Murf, a legendary 0/1 green Ooze Slug creature token with indestructible."}
	worldslayer := [2]string{"Worldslayer — destroy all permanents other than this Equipment",
		"Whenever equipped creature deals combat damage to a player, destroy all permanents other than this Equipment."}
	for _, p := range [][2][2]string{
		{worldslayer, outcast}, {hulk, spies}, {child, spies}, {child, honden},
		{audit15Rakdos, apprentice}, {audit15Rakdos, zombies}, {office, zombies}, {novablast, murf},
	} {
		wantUnsorted(t, 30, p[0], p[1])
	}
	// #7876: the Dragon made first outlives the destroy of the lands.
	wantFirst(t, 30, outcast, disaster, "what your destroy-all takes before the destroy")
	// The Zombies made first would die with the ones they are counted from.
	wantFirst(t, 30, novablast, zombies, rule)
	wantFirst(t, 30, child, outcast, rule)

	// The decision is about destroy: other sweeps keep their places.
	for _, sweep := range [][2]string{
		{"Exile-like — exile all other creatures", "When this creature enters, exile all other creatures."},
		{"Bounce-like — return all other creatures to their owners' hands", "When this creature enters, return all other creatures to their owners' hands."},
		{"Shefet Archfiend — all other creatures get -2/-2 until end of turn", "When this creature enters, all other creatures get -2/-2 until end of turn."},
		{"Sacrifice-like — each player sacrifices all other creatures they control", "When this creature enters, each player sacrifices all other creatures they control."},
	} {
		wantUnsorted(t, 30, sweep, hordecaller)
	}
}

// #7674: a Saga that returns "front face up" turns no face-down creature
// face up, so a manifest is not put ahead of it for that.
func TestSuggestTriggerOrderAReturnFrontFaceUpTurnsNothingFaceUp(t *testing.T) {
	shaman := [2]string{"Temur War Shaman — manifest the top card of your library",
		"When this creature enters, manifest the top card of your library. (Put that card onto the battlefield face down as a 2/2 creature. Turn it face up any time for its mana cost if it's a creature card.)"}
	wantFirst(t, 30, [2]string{"The Argent Etchings — III: destroy all other permanents except artifacts, lands, and Phyrexians, then exile this Saga and return it front face up",
		"III — Destroy all other permanents except for artifacts, lands, and Phyrexians. Exile this Saga, then return it to the battlefield (front face up)."},
		shaman, "your destroy-all before your new creatures")
	wantUnsorted(t, 30, [2]string{"Fate Reforged — III: exile Fate Reforged, then return it to the battlefield front face up",
		"III — (Both) Exile Fate Reforged, then return it to the battlefield (Front face up)."}, shaman)
	wantFirst(t, 30, shaman, [2]string{"Ugin's Mastery — you may turn a face-down creature you control face up",
		"Whenever you attack with creatures with total power 6 or greater, you may turn a face-down creature you control face up."},
		"a face-down creature before what turns one face up")
}
