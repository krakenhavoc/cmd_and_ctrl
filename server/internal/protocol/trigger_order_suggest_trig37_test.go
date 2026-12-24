package protocol

import "testing"

// #7876: a creature maker whose condition or count needs the lands,
// artifacts or enchantments its controller's destroy-all takes goes before
// the destroy, when the destroy can't hit its new creature. Labels are the
// engine's, ability texts the printed lines.
func TestSuggestTriggerOrderWhatYourDestroyTakesFirst(t *testing.T) {
	const rule = "what your destroy-all takes before the destroy"
	disaster := [2]string{"Impending Disaster — sacrifice it and destroy all lands",
		"At the beginning of your upkeep, if there are seven or more lands on the battlefield, sacrifice this enchantment and destroy all lands."}
	armageddon := [2]string{"Decree of Annihilation — cycled: destroy all lands", "When you cycle this card, destroy all lands."}
	outcast := [2]string{"Dragonmaster Outcast — create a 5/5 red Dragon with flying",
		"At the beginning of your upkeep, if you control six or more lands, create a 5/5 red Dragon creature token with flying."}
	hulk := [2]string{"Hulk — destroy all artifacts", "When Hulk enters, destroy all artifacts."}
	soldiers := [2]string{"Artifact-count maker — create a 1/1 white Soldier for each artifact you control",
		"At the beginning of your upkeep, create a 1/1 white Soldier creature token for each artifact you control."}
	spies := [2]string{"Thopter Spy Network — create a 1/1 Thopter",
		"At the beginning of your upkeep, if you control an artifact, create a 1/1 colorless Thopter artifact creature token with flying."}
	tranquility := [2]string{"Enchantment sweep — destroy all enchantments", "When this creature enters, destroy all enchantments."}
	honden := [2]string{"Honden of Life's Web — create a 1/1 colorless Spirit creature token for each Shrine you control",
		"At the beginning of your upkeep, create a 1/1 colorless Spirit creature token for each Shrine you control."}
	worldslayer := [2]string{"Worldslayer — destroy all permanents other than this Equipment",
		"Whenever equipped creature deals combat damage to a player, destroy all permanents other than this Equipment."}
	child := [2]string{"Child of Alara — destroy all nonland permanents",
		"When Child of Alara dies, destroy all nonland permanents. They can't be regenerated."}
	novablast := [2]string{"Novablast Wurm — destroy all other creatures", "Whenever this creature attacks, destroy all other creatures."}
	zombies := [2]string{"Endless Ranks of the Dead — create a Zombie for every two Zombies you control",
		"At the beginning of your upkeep, create X 2/2 black Zombie creature tokens, where X is half the number of Zombies you control, rounded down."}
	priest := [2]string{"Priest of the Blessed Graf — create X 1/1 white Spirit tokens with flying",
		"At the beginning of your end step, create X 1/1 white Spirit creature tokens with flying, where X is the number of opponents who control more lands than you."}
	beza := [2]string{"Beza, the Bounding Spring — create a Treasure, gain 4 life, create two Fish, draw a card",
		"When Beza enters, create a Treasure token if an opponent controls more lands than you. You gain 4 life if an opponent has more life than you. Create two 1/1 blue Fish creature tokens if an opponent controls more creatures than you. Draw a card if an opponent has more cards in hand than you."}
	desolation := [2]string{"Desolation Angel — destroy all lands you control",
		"When this creature enters, destroy all lands you control. If it was kicked, destroy all lands instead."}
	hazezon := [2]string{"Hazezon Tamar — create X Sand Warriors at the beginning of your next upkeep",
		"When Hazezon enters, create X 1/1 Sand Warrior creature tokens that are red, green, and white at the beginning of your next upkeep, where X is the number of lands you control at that time."}
	landDraw := [2]string{"Land-count draw — draw a card if you control seven or more lands",
		"At the beginning of your upkeep, if you control seven or more lands, draw a card."}

	for _, p := range [][2][2]string{
		{outcast, disaster}, {outcast, armageddon}, {outcast, desolation}, {soldiers, hulk}, {honden, tranquility},
	} {
		wantFirst(t, 30, p[0], p[1], rule)
	}
	// The destroy may also hit the new creature, takes nothing the maker
	// needs, or the trigger makes no creature: each keeps its place, and
	// #7674's destroy-first pairs are unchanged.
	for _, p := range [][2][2]string{
		{hulk, spies}, {worldslayer, outcast}, {child, honden}, {disaster, landDraw},
		{desolation, priest}, {desolation, beza}, {disaster, hazezon},
	} {
		wantUnsorted(t, 30, p[0], p[1])
	}
	wantFirst(t, 30, child, outcast, "your destroy-all before your new creatures")
	wantFirst(t, 30, novablast, zombies, "your destroy-all before your new creatures")
}
