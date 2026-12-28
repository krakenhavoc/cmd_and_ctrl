package teststo

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_frequency_purpose_test.go — #6595: a triggered row declares how
// often it fires, and an engine's counter statics are declared on the
// card.

func TestTriggerFrequencyDeclarations(t *testing.T) {
	rows := func(oracle, name string) []game.Purpose {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Fatalf("%s is not registered", name)
		}
		var out []game.Purpose
		for _, tr := range spec.Triggered {
			if tr.Purpose.Fires != "" {
				// #9045: a pointer; TestTargetPunishDeclarations pins it.
				tr.Purpose.TargetPunish = nil
				out = append(out, tr.Purpose)
			}
		}
		return out
	}
	for _, c := range []struct {
		oracle, name string
		want         []game.Purpose
	}{
		// #7477: a counter on its source for each opposing creature that dies.
		{"fdba89eb-1cf5-46e6-9d09-1adb9bc40fcd", "Yahenni, Undying Partisan", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, SourceCounters: 1}}},
		{"4fbaf052-a8c3-4395-8f40-0cb3a10d5ccd", "Malakir Cullblade", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, SourceCounters: 1}}},
		{"ab431f93-73bb-49d9-9321-a0712f096ed7", "Slaughter Specialist", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, SourceCounters: 1}}},
		{"ddc12487-f577-4def-acdb-491f7ba6dc51", "Legolas, Counter of Kills", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, SourceCounters: 1}}},
		{"6af71c5a-2c1b-4120-b3c9-c3c70d94a5c9", "Sephiroth, Planet's Heir", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, SourceCounters: 1}}},
		{"5e277de5-793a-4364-923a-a55b53c0fa85", "Istvan, Butcher of Eln", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, SourceCounters: 2}}},
		{"f1acb469-9d02-44e6-8c09-8b4157551b2c#1", "Grandmother Ravi Sengir", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, SourceCounters: 1, LifeGain: 1}}},
		// #8168: a card each upkeep for 1 life, and a card for a creature
		// that connects (the floor of one a turn).
		{"ee579a32-a048-4335-b966-231ba731cdea", "Phyrexian Arena", []game.Purpose{{Fires: game.FiresYourUpkeep, Draws: 1, ControllerLosesLife: 1}}},
		{"276dc5c8-c8cf-4b9c-ad75-31876e6e040a", "The Indomitable", []game.Purpose{{Fires: game.FiresCombatDamageToPlayer, Draws: 1}}},
		{"e1afaef7-9fa3-4662-a95f-adfb0da9fd11", "Bident of Thassa", []game.Purpose{{Fires: game.FiresCombatDamageToPlayer, Draws: 1}}},
		// #7654: once each of its controller's first main phases.
		{"d2664f28-49e1-46f8-a863-b217e961a57c", "Black Market Connections", []game.Purpose{{Fires: game.FiresYourFirstMain, Draws: 1, Tokens: 2, CreatureTokens: 1,
			CreatureTokenPower: 3, CreatureTokenToughness: 2, ControllerLosesLife: 6}}},
		{"64fe83b1-5aae-4433-82c3-a11c8c83137e", "Four Knocks", []game.Purpose{{Fires: game.FiresYourFirstMain, Draws: 1}}},
		// #7692: life for each opposing creature that dies.
		{"920445ab-0ac2-4de7-bc1c-f5e58eb4424c", "Sangromancer", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, LifeGain: 3}}},
		{"0b620775-70a5-4423-8453-e403a5b79554", "Kamber, the Plunderer", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, LifeGain: 1, Tokens: 1}}},
		// #8305: a 2/2 Zombie for each opposing nontoken creature that dies.
		{"c1f085ce-5b52-45b3-aef0-f77f36b3da36", "Overseer of the Damned", []game.Purpose{{Fires: game.FiresOpponentNontokenCreatureDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2}}},
		{"127de52b-df75-4342-95a0-20d84c5bf916", "The Meathook Massacre", []game.Purpose{{Fires: game.FiresOpponentCreatureDies, LifeGain: 1}}},
		{"153376c9-dffd-458c-8ce3-a4c8269bc4e9", "Smothering Tithe", []game.Purpose{{Fires: game.FiresOpponentDraw, Tokens: 1}}},
		{"49be65fd-3755-410d-b0dc-2e5861ea2552", "Thopter Spy Network", []game.Purpose{
			{Fires: game.FiresYourUpkeep, Tokens: 1, CreatureTokens: 1},
			{Fires: game.FiresCombatDamageToPlayer, Draws: 1},
		}},
		{"72deedab-7c17-4505-aeca-4bc8596d80a5", "Tribute to the World Tree", []game.Purpose{
			{Fires: game.FiresCreatureEnters, Draws: 1, EnteringCounters: 2, DrawsAtPower: 3},
		}},
		// #6903: The Great Henge, a counter and a card for each nontoken
		// creature that enters.
		{"78427103-9543-41fb-b6d4-72963fe87275", "The Great Henge", []game.Purpose{
			{Fires: game.FiresCreatureEnters, Draws: 1, EnteringCounters: 1},
		}},
		// #7183: 2 damage to each other creature entering under its
		// controller's control.
		{"b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf", "Marauding Raptor", []game.Purpose{
			{Fires: game.FiresCreatureEnters, EnteringDamage: 2},
		}},
		{"73089a39-a2f6-4aa2-a058-e6551475153d", "Sanguine Bond", []game.Purpose{{Fires: game.FiresLifeGain, LoseLifeThatMuch: true}}},
		// #8011: Sanguine Bond's other half.
		{"8f933fae-6c0c-42d7-a817-14760d8285cd", "Exquisite Blood", []game.Purpose{{Fires: game.FiresOpponentLosesLife, GainLifeThatMuch: true}}},
		{"fd505c02-c59e-476d-8e88-35da862ddc23", "Bloodthirsty Conqueror", []game.Purpose{{Fires: game.FiresOpponentLosesLife, GainLifeThatMuch: true}}},
		{"34f34409-326d-4994-a0ea-1a69aa278f03", "Sheoldred, the Apocalypse", []game.Purpose{{Fires: game.FiresOpponentDraw, DrawerLosesLife: 2}}},
		// #9415: what an opponent's entering creature costs that opponent.
		{"41087db6-34c4-4e2b-9f54-5e4488ca9c0b", "Blood Seeker", []game.Purpose{{Fires: game.FiresOpponentCreatureEnters, EntererLosesLife: 1}}},
		{"c4d36522-3ace-4bfb-bf2d-1a366f458698", "Suture Priest", []game.Purpose{{Fires: game.FiresOpponentCreatureEnters, EntererLosesLife: 1}}},
		{"7afa530f-ea51-4bee-af3b-59b83ea5cb25", "Gideon the Oathless", []game.Purpose{{Fires: game.FiresOpponentCreatureEnters, EntererLosesLife: 1}}},
		{"3e5ca524-8dd1-4f7f-a467-5210d768b8a1", "Rampaging Ferocidon", []game.Purpose{{Fires: game.FiresOpponentCreatureEnters, EntererLosesLife: 1, EntererAnyPlayer: true}}},
		{"38872730-0fd1-414e-8015-29d1bc649913", "Poisonbelly Ogre", []game.Purpose{{Fires: game.FiresOpponentCreatureEnters, EntererLosesLife: 1, EntererAnyPlayer: true}}},
		// #7617: what its controller's own draws pay.
		{"2876e74f-a242-4995-9702-0b737a1ab67a", "Psychosis Crawler", []game.Purpose{{Fires: game.FiresYouDraw, LoseLifeEachOpponent: 1}}},
		{"a1ed77f9-51ac-4cca-a9ce-d3874f3948ad", "Horizon Chimera", []game.Purpose{{Fires: game.FiresYouDraw, LifeGain: 1}}},
		{"e025a714-02da-4b0c-8021-cf3e8dc9b19e", "The Locust God", []game.Purpose{
			{Fires: game.FiresYouDraw, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying,haste"},
		}},
		// #7617: a creature from the player whose upkeep it is.
		{"9218b56d-aaec-482f-99e9-d95d227bfe25", "Sheoldred, Whispering One", []game.Purpose{
			{Fires: game.FiresOpponentUpkeep, PlayerSacrifices: game.SacrificesCreature, Answers: game.AnswerRemove, EdictPlayer: game.EdictEventActor},
		}},
		{"21ea9501-9a0f-43a3-a2cc-e9648325c45e", "Woebringer Demon", []game.Purpose{
			{Fires: game.FiresEachUpkeep, PlayerSacrifices: game.SacrificesCreature, Answers: game.AnswerRemove, EdictPlayer: game.EdictEventActor},
		}},
		// #7140: the damage a clamped blocker's draws take.
		{"7d66f67d-3148-4636-ac5a-2cf8a51d5e50", "Fate Unraveler", []game.Purpose{{Fires: game.FiresOpponentDraw, DrawerLosesLife: 1}}},
		{"967cf377-ae26-464d-85ac-8448b5a911f7", "Underworld Dreams", []game.Purpose{{Fires: game.FiresOpponentDraw, DrawerLosesLife: 1}}},
		// #6610: every player's draw, its controller's too.
		{"922cf963-2b1b-43ad-819e-6e49133e6aae", "Spiteful Visions", []game.Purpose{{Fires: game.FiresOpponentDraw, DrawerLosesLife: 1, DrawerAnyPlayer: true}}},
		// #7499: the defending player's creatures their attack damages.
		{"fcca3c9d-a2b6-4f29-b43c-2f061074a332", "Scalding Salamander", []game.Purpose{{Fires: game.FiresSelfAttacks, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, OpponentsOnly: true, Partial: true, DefendingPlayer: true, SparesKeyword: "flying"}}}},
		{"ce8fc1bb-5dd0-41b1-909a-bbfe6b165158", "Ronin Cliffrider", []game.Purpose{{Fires: game.FiresSelfAttacks, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, OpponentsOnly: true, DefendingPlayer: true}}}},
		{"fc16a2ce-a570-454f-8498-f9c604c0d68b", "Swathcutter Giant", []game.Purpose{{Fires: game.FiresSelfAttacks, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, OpponentsOnly: true, DefendingPlayer: true}}}},
		// #7204, ADR 0243: what each card an opponent draws pays.
		{"311a449d-dc74-46e6-9a47-6a597931f736", "Consecrated Sphinx", []game.Purpose{{Fires: game.FiresOpponentDraw, Draws: 2}}},
		{"88cd12e5-ca89-4176-96fd-320fe2ccd087", "Ob Nixilis, the Hate-Twisted", []game.Purpose{{Fires: game.FiresOpponentDraw, DrawerLosesLife: 1}}},
		{"a78f981a-bf8a-42a4-b171-d655cc2cc1a2", "Razorkin Needlehead", []game.Purpose{{Fires: game.FiresOpponentDraw, DrawerLosesLife: 1}}},
		// #6724: the drain a forced draw (Folio of Fancies) sets off.
		{"1d60c80d-9a95-4051-bbf7-02ca51ee1be2", "Scrawling Crawler", []game.Purpose{{Fires: game.FiresOpponentDraw, DrawerLosesLife: 1}}},
		// #6659: a Human for each opponent, each time its controller attacks.
		{"38515f89-348b-4cf3-b7bd-1f6fe4ce2fba", "Adeline, Resplendent Cathar", []game.Purpose{
			{Fires: game.FiresYouAttack, Tokens: 1, CreatureTokens: 1, PerOpponent: true},
		}},
		// #7638: once for each player attacked, or for an attacker with the power.
		{"e9a24ed8-e844-4c50-b386-bc28da9989b1", "Bitter Work", []game.Purpose{{Fires: game.FiresYouAttackPlayer, AttackerMinPower: 4, Draws: 1}}},
		{"e8d20361-d9b7-4f9c-8ec5-3ac7c460dcb2", "Horizon Explorer", []game.Purpose{{Fires: game.FiresYouAttackPlayer, Tokens: 1}}},
		{"65ea7eb1-751b-4ecd-83cb-e9b6015ec194", "Soaring Lightbringer", []game.Purpose{
			{Fires: game.FiresYouAttackPlayer, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1},
		}},
		{"fb8efd6e-b8f8-4da8-ac65-5b745c02d2bb", "Jolene, Plundering Pugilist", []game.Purpose{{Fires: game.FiresYouAttack, AttackerMinPower: 4, Tokens: 1}}},
		// #7638: damage to each opponent that its attack counts.
		{"ca02cb31-9850-48bf-bc8d-ed86a4d4d4f7", "Giggling Skitterspike", []game.Purpose{{Fires: game.FiresSelfAttacks, DamageEachOpponentPower: true}}},
		{"84702796-389a-4d7b-804b-de6ebd80a883", "Dáin of the Ancient Halls", []game.Purpose{{Fires: game.FiresSelfAttacks, DamageEachOpponentPerType: "dwarf"}}},
		{"1b4a07bd-5345-4520-bd05-b5173e08135c", "Eivor, Battle-Ready", []game.Purpose{{Fires: game.FiresSelfAttacks, DamageEachOpponentPerType: "equipment"}}},
		// #8234: the defending player's artifacts, in damage to that player.
		{"91c835d1-22ca-4c90-9ba6-c8e01bbc0347", "Generous Plunderer", []game.Purpose{{Fires: game.FiresSelfAttacks, DamageDefenderPerType: "artifact"}}},
		// #7205: its own attack makes a Goblin attacking each opponent.
		{"8c1fda45-09f1-4b58-a487-e11c868e1357", "Ainok Strike Leader", []game.Purpose{
			{Fires: game.FiresSelfAttacks, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, PerOpponent: true},
		}},
		// #7692: counters on the team at the beginning of its controller's combat.
		{"50d6fd91-23d3-4d32-804f-6233e4386904", "Ouroboroid", []game.Purpose{{Fires: game.FiresYourCombat, TeamCountersSourcePower: true}}},
		{"730be0d6-2612-44d6-9d36-e1fc6510c6bd#1", "Hollowhenge Huntmaster", []game.Purpose{{Fires: game.FiresYourCombat, TeamCounters: 2}}},
		// #6724: 1 to the defender, once for each creature its controller attacks with.
		{"f02557b0-f422-48cb-875e-2c814c39967d", "Hellrider", []game.Purpose{{Fires: game.FiresCreatureAttacks, DamageDefender: 1}}},
		// #7618: what +1/+1 counters put on the source set off.
		{"9ad730b5-8950-4215-9319-387e2970dd22", "Exemplar of Light", []game.Purpose{{Fires: game.FiresCountersOnSelf, Draws: 1, OncePerTurn: true}}},
		{"30367a59-a812-41d4-a451-80d9071dd4a4", "Dusk Legion Duelist", []game.Purpose{{Fires: game.FiresCountersOnSelf, Draws: 1, OncePerTurn: true}}},
		{"4b8736e2-fc41-4a25-bb6c-7351afc40981", "Pensive Professor", []game.Purpose{{Fires: game.FiresCountersOnSelf, Draws: 1}}},
		{"03873314-6e64-43ab-95c0-3d8692a57a03", "Herd Baloth", []game.Purpose{{Fires: game.FiresCountersOnSelf, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 4, CreatureTokenToughness: 4}}},
		{"eee6c02b-7d6a-4445-ad27-8b03176147d4", "Scurry Oak", []game.Purpose{{Fires: game.FiresCountersOnSelf, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}}},
		{"d7fd16ce-282d-49cd-b2b4-0d25935e7a72", "Mycoloth", []game.Purpose{{Fires: game.FiresYourUpkeep, TokensCounted: game.TokenCountSourcePlusOneCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1}}},
		{"a7c69802-99c4-4778-934e-cc09ba58c267", "Basking Broodscale", []game.Purpose{{Fires: game.FiresCountersOnSelf, Tokens: 1, CreatureTokens: 1, CreatureTokenToughness: 1}}},
		// #6791: the player its hit damages loses half their life.
		{"ee82947d-1cf0-4c53-84d4-81f81c6201ee", "Shredder, Shadow Master", []game.Purpose{{Fires: game.FiresCombatDamageToPlayer, HalvesLife: true}}},
		// #7631: the creature cards in its controller's graveyard.
		{"e8815686-8c47-4067-9dfa-744b2f5c1ba2", "Black Widow, Daring Operative", []game.Purpose{{Fires: game.FiresCombatDamageToPlayer, LoseLifeEachOpponentCounted: game.LifeLossCountCreatureCardsInYourGraveyard}}},
		// #7023: two poison to the opponent who sacrificed a noncreature token.
		{"09ecb8df-2a17-4e5a-814c-474bce54794d", "Bloodroot Apothecary", []game.Purpose{
			{Fires: game.FiresOpponentSacrifice, SacrificerPoison: 2, SacrificedNoncreatureToken: true},
		}},
		// #6719: the draw engines an opponent's removal is priced by.
		{"53236dd7-845a-444c-96d5-f41ed7325d8f", "Rhystic Study", []game.Purpose{{Fires: game.FiresOpponentCast, Draws: 1}}},
		{"4f9e07ae-6341-4b46-9f77-f17ab659d266", "Guardian Project", []game.Purpose{{Fires: game.FiresCreatureEnters, Draws: 1}}},
		// #7635: a Clue for each nontoken creature that enters.
		{"0ee06ed0-717a-4bfa-b634-d00e013c1f16", "Lonis, Cryptozoologist", []game.Purpose{{Fires: game.FiresCreatureEnters, Tokens: 1}}},
		{"d9a7e5a6-3e41-4fc6-987a-18fe1b9d67dd", "Elemental Bond", []game.Purpose{{Fires: game.FiresCreatureEnters, Draws: 1, DrawsAtPower: 3}}},
	} {
		got := rows(c.oracle, c.name)
		if len(got) != len(c.want) {
			t.Errorf("%s declares %d firing rows, want %d", c.name, len(got), len(c.want))
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s row %d declares %+v, want %+v", c.name, i, got[i], c.want[i])
			}
		}
	}
	// #6724: Beastmaster Ascension's quest counter on each attack, and
	// the +5/+5 at seven.
	if got := rows("11b5308d-5bc0-4782-875f-a28be36e665d", "Beastmaster Ascension"); len(got) != 1 || got[0].Fires != game.FiresCreatureAttacks ||
		got[0].CounterAnthem == nil || got[0].CounterAnthem.Kind != "quest" || got[0].CounterAnthem.Threshold != 7 ||
		got[0].CounterAnthem.Pump.Power != 5 || got[0].CounterAnthem.Pump.Toughness != 5 {
		t.Errorf("Beastmaster Ascension declares %+v, want one creature_attacks row with a quest anthem of +5/+5 at 7", got)
	}
	// #7331: a free return at each of its controller's end steps.
	// Mirko also grows on each surveil (#7150), its first row.
	for _, c := range []struct {
		oracle, name string
		grows        []game.Purpose
		want         game.TargetPurpose
	}{
		{"1692f19e-4906-4808-965f-5f0284004f55", "Mirko, Obsessive Theorist", []game.Purpose{{Fires: game.FiresYouSurveil, SourceCounters: 1}}, game.TargetPurpose{Reanimates: true, LesserPower: true}},
		{"0310dfdb-0498-488d-9f1a-279f8239e024", "Meren of Clan Nel Toth", nil, game.TargetPurpose{ReturnsWithinExperience: true}},
	} {
		got := rows(c.oracle, c.name)
		if len(got) != len(c.grows)+1 || !reflect.DeepEqual(got[:len(c.grows)], append([]game.Purpose{}, c.grows...)) {
			t.Errorf("%s declares %+v, want %+v and then one your_end_step row", c.name, got, c.grows)
			continue
		}
		got = got[len(c.grows):]
		if len(got) != 1 || got[0].Fires != game.FiresYourEndStep || len(got[0].Targets.List()) != 1 || got[0].Targets.List()[0] != c.want {
			t.Errorf("%s declares %+v, want one your_end_step row with %+v", c.name, got, c.want)
		}
	}
	for _, c := range []struct {
		oracle, name string
		want         game.Purpose
	}{
		{"28fe909b-06e0-424c-9f75-c824a25f5865", "Branching Evolution", game.Purpose{DoublesPlusOneCounters: true}},
		{"01546b7d-a233-4176-8843-d732074dc5b6", "Doubling Season", game.Purpose{DoublesPlusOneCounters: true, DoublesTokens: true}},
		// #7692: the other doublers of its controller's creatures' counters.
		{"ca0cc02b-b106-4eca-9388-d4b48dd3be49", "Corpsejack Menace", game.Purpose{DoublesPlusOneCounters: true}},
		{"5e7ef7fe-968b-4ada-9fe4-6fda0541aafc", "The Earth Crystal", game.Purpose{DoublesPlusOneCounters: true}},
		{"16156274-8dc0-439c-94c4-e8c89bbb5687", "Loading Zone", game.Purpose{DoublesPlusOneCounters: true}},
		{"14d3e014-9c4f-4864-8f1e-a45ac27e4dbf", "Shang-Chi, Martial Mentor", game.Purpose{DoublesPlusOneCounters: true}},
		{"acfa77fd-3610-4f12-9c3c-bd860ce91700", "Rhythm of the Wild", game.Purpose{CreatureEntryCounters: 1}},
		// #6655: Grumgully's counter is a Replacement, not a Static.
		{"fa4afcf7-9cf7-4f67-95b9-1f7fe66bf332", "Grumgully, the Generous", game.Purpose{CreatureEntryCounters: 1}},
		// #6655: the enters trigger's draw, counted at resolution.
		{"d7f49243-a96e-499f-b2d7-8e9842432420", "Armorcraft Judge", game.Purpose{DrawsCounted: game.DrawCountCreaturesWithPlusOneCounter}},
		// #7839: Inspiring Call's draw counts the same creatures.
		{"9b9a10ff-5a5d-4df8-88aa-18d84ff9117c", "Inspiring Call", game.Purpose{Answers: game.AnswerSurvive, DrawsCounted: game.DrawCountCreaturesWithPlusOneCounter}},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		if spec.Purpose != c.want {
			t.Errorf("%s declares %+v, want %+v", c.name, spec.Purpose, c.want)
		}
	}
}

func TestTriggerFrequencyGuard(t *testing.T) {
	cases := []struct {
		name string
		slot effects.PurposeSlot
		p    game.Purpose
		want string // "" = accepted
	}{
		{"an upkeep token", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, Tokens: 1}, ""},
		{"on an activated row", effects.PurposeOnActivated, game.Purpose{Fires: game.FiresYourUpkeep, Tokens: 1}, "off a triggered row"},
		{"on the card", effects.PurposeOnCard, game.Purpose{Fires: game.FiresYourUpkeep, Tokens: 1}, "off a triggered row"},
		{"unknown", effects.PurposeOnTriggered, game.Purpose{Fires: "each_full_moon", Tokens: 1}, "not a known frequency"},
		{"does nothing", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep}, "declares nothing one firing does"},
		{"beside a payoff", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresLifeGain, LifeGainPayoff: &game.LifeGainPayoff{Counters: 1}}, "already says when"},
		{"entering counters", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureEnters, EnteringCounters: 1}, ""},
		{"entering counters on upkeep", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, EnteringCounters: 1}, "does not fire on a creature entering"},
		{"entering counters without fires", effects.PurposeOnTriggered, game.Purpose{EnteringCounters: 1}, "without Fires"},
		{"entering damage", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureEnters, EnteringDamage: 2}, ""},
		{"entering damage on upkeep", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, EnteringDamage: 2}, "does not fire on a creature entering"},
		{"entering damage without fires", effects.PurposeOnTriggered, game.Purpose{EnteringDamage: 2}, "without Fires"},
		{"entry power damage", effects.PurposeOnTriggered, game.Purpose{EntryPowerDamage: &game.EntryPowerDamage{Subtype: "lhurgoyf"}}, ""},
		{"entry power damage off a trigger", effects.PurposeOnCard, game.Purpose{EntryPowerDamage: &game.EntryPowerDamage{}}, "sets EntryPowerDamage"},
		{"entry power damage beside fires", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureEnters, EntryPowerDamage: &game.EntryPowerDamage{}}, "sets EntryPowerDamage"},
		{"entry power damage of a capitalised type", effects.PurposeOnTriggered, game.Purpose{EntryPowerDamage: &game.EntryPowerDamage{Subtype: "Lhurgoyf"}}, "sets EntryPowerDamage"},
		{"copies a creature", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, CopiesCreature: &game.CopiesCreature{Nontoken: true}}, ""},
		{"copies a creature without fires", effects.PurposeOnTriggered, game.Purpose{CopiesCreature: &game.CopiesCreature{}}, "sets CopiesCreature"},
		{"copies a creature on upkeep", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, CopiesCreature: &game.CopiesCreature{}}, "sets CopiesCreature"},
		{"an end-step return", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourEndStep, Targets: game.ForTargets(effects.ReanimatesLesserPower(0))}, ""},
		{"a surveil that returns off the card", effects.PurposeOnTriggered, game.Purpose{SurveilsThenReturnsCreature: true}, "off the card"},
		{"negative entering damage", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureEnters, EnteringDamage: -1}, "negative"},
		{"power split without draws", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureEnters, EnteringCounters: 2, DrawsAtPower: 3}, "DrawsAtPower without Draws"},
		{"that much", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresLifeGain, LoseLifeThatMuch: true}, ""},
		{"that much on a draw", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentDraw, LoseLifeThatMuch: true}, "does not fire on its controller gaining life"},
		{"gains that much", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentLosesLife, GainLifeThatMuch: true}, ""},
		{"gains that much on a life gain", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresLifeGain, GainLifeThatMuch: true}, "does not fire on an opponent losing life"},
		{"gains that much without fires", effects.PurposeOnTriggered, game.Purpose{GainLifeThatMuch: true}, "without Fires"},
		{"the drawer loses", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentDraw, DrawerLosesLife: 2}, ""},
		{"the drawer loses on upkeep", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, DrawerLosesLife: 2}, "does not fire on an opponent drawing"},
		{"the drawer loses without fires", effects.PurposeOnTriggered, game.Purpose{DrawerLosesLife: 2}, "without Fires"},
		{"the enterer loses", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentCreatureEnters, EntererLosesLife: 1}, ""},
		{"the enterer loses on upkeep", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, EntererLosesLife: 1}, "does not fire on an opponent's creature entering"},
		{"every player's creature that costs nothing", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentCreatureEnters, Draws: 1, EntererAnyPlayer: true}, "without EntererLosesLife"},
		{"every player's draw", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentDraw, DrawerLosesLife: 1, DrawerAnyPlayer: true}, ""},
		{"every player's draw that costs nothing", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentDraw, Draws: 1, DrawerAnyPlayer: true}, "without DrawerLosesLife"},
		{"reflected damage", effects.PurposeOnTriggered, game.Purpose{ReflectsDamageOf: "dinosaur"}, ""},
		{"reflected damage on the card", effects.PurposeOnCard, game.Purpose{ReflectsDamageOf: "dinosaur"}, "ReflectsDamageOf off a triggered row"},
		{"reflected damage capitalised", effects.PurposeOnTriggered, game.Purpose{ReflectsDamageOf: "Dinosaur"}, "not in lowercase"},
		{"an upkeep edict", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentUpkeep, PlayerSacrifices: game.SacrificesCreature}, ""},
		{"an edict on its own upkeep", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, PlayerSacrifices: game.SacrificesCreature}, "does not fire on another player's upkeep"},
		{"an edict without fires", effects.PurposeOnTriggered, game.Purpose{PlayerSacrifices: game.SacrificesCreature}, "without Fires"},
		{"an edict on an unknown kind", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresEachUpkeep, PlayerSacrifices: "non-Elf creature"}, "unknown kind of permanent"},
		{"what it needs to stay", effects.PurposeOnTriggered, game.Purpose{SacrificedWithout: "snow land"}, ""},
		{"what it needs to stay, on the card", effects.PurposeOnCard, game.Purpose{SacrificedWithout: "artifact"}, "SacrificedWithout off a triggered row"},
		{"what it needs to stay, capitalised", effects.PurposeOnTriggered, game.Purpose{SacrificedWithout: "Island"}, "not in lowercase"},
		{"the sacrificer's poison", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentSacrifice, SacrificerPoison: 2, SacrificedNoncreatureToken: true}, ""},
		{"the sacrificer's poison on a draw", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentDraw, SacrificerPoison: 2}, "does not fire on an opponent sacrificing"},
		{"the sacrificer's poison without fires", effects.PurposeOnTriggered, game.Purpose{SacrificerPoison: 2}, "without Fires opponent_sacrifice"},
		{"a sacrifice that does nothing", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentSacrifice, SacrificedNoncreatureToken: true}, "declares nothing one firing does"},
		{"a nontoken creature's death (#7952)", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourNontokenCreatureDies, Tokens: 1}, ""},
		{"an opposing nontoken creature's death (#8305)", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentNontokenCreatureDies, Tokens: 1, CreatureTokens: 1}, ""},
		{"a nontoken creature's death beside a death payoff", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourNontokenCreatureDies, DeathPayoff: true}, "already says when"},
		{"a return that draws (#7952)", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourEndStep, OwnReturnDraws: 1}, ""},
		{"a return that draws without fires", effects.PurposeOnTriggered, game.Purpose{OwnReturnDraws: 1}, "OwnReturnDraws without Fires"},
		{"a return that draws on the card", effects.PurposeOnCard, game.Purpose{OwnReturnDraws: 1}, "OwnReturnDraws without Fires"},
		{"a return that draws less than nothing", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourEndStep, OwnReturnDraws: -1}, "negative"},
		{"a ping per attacker", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureAttacks, DamageDefender: 1}, ""},
		{"a ping per attacker on its own attack", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, DamageDefender: 1}, "does not fire on each creature"},
		{"a ping without fires", effects.PurposeOnTriggered, game.Purpose{DamageDefender: 1}, "without Fires"},
		{"a negative ping", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureAttacks, DamageDefender: -1}, "negative"},
		{"a firing that does nothing", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureAttacks}, "declares nothing one firing does"},
		{"a counter anthem per attacker", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureAttacks, CounterAnthem: &game.CounterAnthem{Kind: "quest", Threshold: 7, Pump: game.Pump{Power: 5, Toughness: 5}}}, ""},
		{"a counter anthem on its own attack", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, CounterAnthem: &game.CounterAnthem{Kind: "quest", Threshold: 7, Pump: game.Pump{Power: 5, Toughness: 5}}}, "does not fire on each creature"},
		{"a counter anthem without fires", effects.PurposeOnTriggered, game.Purpose{CounterAnthem: &game.CounterAnthem{Kind: "quest", Threshold: 7, Pump: game.Pump{Power: 5, Toughness: 5}}}, "without Fires"},
		{"a counter anthem without a threshold", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureAttacks, CounterAnthem: &game.CounterAnthem{Kind: "quest", Pump: game.Pump{Power: 5}}}, "threshold of at least 1"},
		{"a counter anthem that shrinks", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCreatureAttacks, CounterAnthem: &game.CounterAnthem{Kind: "quest", Threshold: 7, Pump: game.Pump{Power: -1}}}, "only adds"},
		{"a hit that halves", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCombatDamageToPlayer, HalvesLife: true}, ""},
		{"a halving on its attack", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, HalvesLife: true}, "does not fire on its source dealing combat damage"},
		{"a halving without fires", effects.PurposeOnTriggered, game.Purpose{HalvesLife: true}, "without Fires"},
		{"a counted drain on a hit", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCombatDamageToPlayer, LoseLifeEachOpponentCounted: game.LifeLossCountCreatureCardsInYourGraveyard}, ""},
		{"a counted drain on its attack", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, LoseLifeEachOpponentCounted: game.LifeLossCountCreatureCardsInYourGraveyard}, "does not fire on its source dealing combat damage"},
		{"a counted drain without fires", effects.PurposeOnTriggered, game.Purpose{LoseLifeEachOpponentCounted: game.LifeLossCountCreatureCardsInYourGraveyard}, "without Fires"},
		{"a drain of an unknown count", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCombatDamageToPlayer, LoseLifeEachOpponentCounted: "lands"}, "not a known count"},
		{"a counted drain beside a printed one", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresCombatDamageToPlayer, LoseLifeEachOpponent: 1, LoseLifeEachOpponentCounted: game.LifeLossCountCreatureCardsInYourGraveyard}, "beside a printed"},
		{"an untap of what enters tapped", effects.PurposeOnTriggered, game.Purpose{UntapsTappedEntries: game.TappedEntriesPermanents}, ""},
		{"an untap of what enters tapped on the card", effects.PurposeOnCard, game.Purpose{UntapsTappedEntries: game.TappedEntriesPermanents}, "off a triggered row"},
		{"lands that enter untapped", effects.PurposeOnCard, game.Purpose{UntapsTappedEntries: game.TappedEntriesLands}, ""},
		{"lands that enter untapped on a row", effects.PurposeOnTriggered, game.Purpose{UntapsTappedEntries: game.TappedEntriesLands}, "off the card"},
		{"an untap of an unknown kind", effects.PurposeOnTriggered, game.Purpose{UntapsTappedEntries: "creatures"}, "other than permanents or lands"},
		{"per opponent", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouAttack, Tokens: 1, CreatureTokens: 1, PerOpponent: true}, ""},
		{"per opponent without fires", effects.PurposeOnTriggered, game.Purpose{Tokens: 1, PerOpponent: true}, "without Fires"},
		{"per opponent alone", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouAttack, PerOpponent: true}, "declares nothing one firing does"},
		{"a power floor", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouAttackPlayer, AttackerMinPower: 4, Draws: 1}, ""},
		{"a power floor on its own attack", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, AttackerMinPower: 4, Draws: 1}, "does not fire on its controller attacking"},
		{"a power floor without fires", effects.PurposeOnTriggered, game.Purpose{AttackerMinPower: 4, Draws: 1}, "without Fires"},
		{"a power floor alone", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouAttackPlayer, AttackerMinPower: 4}, "declares nothing one firing does"},
		{"its power in damage", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, DamageEachOpponentPower: true}, ""},
		{"a count beside its power", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, DamageEachOpponentPower: true, DamageEachOpponentPerType: "dwarf"}, "two ways"},
		{"its power beside a printed amount", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, DamageEachOpponent: 1, DamageEachOpponentPower: true}, "beside a printed"},
		{"a count not in lowercase", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, DamageEachOpponentPerType: "Dwarf"}, "not one lowercase word"},
		// #8234: Generous Plunderer's count of the defender's artifacts.
		{"the defender's count", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, DamageDefenderPerType: "artifact"}, ""},
		{"the defender's count off its attack", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouAttack, DamageDefenderPerType: "artifact"}, "does not fire on its source attacking"},
		{"the defender's count beside each opponent's", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, DamageEachOpponent: 1, DamageDefenderPerType: "artifact"}, "beside a damage to each opponent"},
		{"the defender's count not in lowercase", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, DamageDefenderPerType: "Artifact"}, "not one lowercase word"},
		{"life lost each first main", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourFirstMain, Draws: 1, ControllerLosesLife: 2}, ""},
		// #8168: Phyrexian Arena's 1 life each upkeep.
		{"life lost each upkeep", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, Draws: 1, ControllerLosesLife: 2}, ""},
		{"life lost each end step", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourEndStep, Draws: 1, ControllerLosesLife: 2}, "ControllerLosesLife off"},
		{"token doubler on the card", effects.PurposeOnCard, game.Purpose{DoublesTokens: true}, ""},
		// #8286: a spell's own fateful hour.
		{"a fateful hour on the card", effects.PurposeOnCard, game.Purpose{CantLoseAtLife: 5}, ""},
		{"a fateful hour on a row", effects.PurposeOnTriggered, game.Purpose{CantLoseAtLife: 5}, "off the card"},
		{"a negative fateful hour", effects.PurposeOnCard, game.Purpose{CantLoseAtLife: -1}, "below zero"},
		{"token doubler on a row", effects.PurposeOnTriggered, game.Purpose{DoublesTokens: true}, "off the card"},
		{"a steal when kicked", effects.PurposeOnCard, game.Purpose{Kicked: &game.Purpose{EntersSteals: "artifact", EntersStealsUpToX: true}}, ""},
		{"a steal on a row", effects.PurposeOnTriggered, game.Purpose{EntersSteals: "artifact"}, "off the card"},
		{"an X limit without a steal", effects.PurposeOnCard, game.Purpose{EntersStealsUpToX: true}, "without it"},
		{"doubler on the card", effects.PurposeOnCard, game.Purpose{DoublesPlusOneCounters: true}, ""},
		{"counters equal to its power at combat", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourCombat, TeamCountersSourcePower: true}, ""},
		{"counters equal to its power on another trigger", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouAttack, TeamCountersSourcePower: true}, "TeamCountersSourcePower"},
		{"counters equal to its power on an activated row", effects.PurposeOnActivated, game.Purpose{TeamCountersSourcePower: true}, "TeamCountersSourcePower"},
		{"counters equal to its power beside a number", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourCombat, TeamCounters: 1, TeamCountersSourcePower: true}, "TeamCountersSourcePower"},
		{"doubler on a row", effects.PurposeOnTriggered, game.Purpose{DoublesPlusOneCounters: true}, "off the card"},
		{"riot on a row", effects.PurposeOnActivated, game.Purpose{CreatureEntryCounters: 1}, "off the card"},
		{"negative riot", effects.PurposeOnCard, game.Purpose{CreatureEntryCounters: -1}, "negative"},
		{"counted by counters on the card", effects.PurposeOnCard, game.Purpose{DrawsCounted: game.DrawCountCreaturesWithPlusOneCounter}, ""},
		{"counted by counters on a trigger", effects.PurposeOnTriggered, game.Purpose{DrawsCounted: game.DrawCountCreaturesWithPlusOneCounter}, "off the card"},
		{"the cast spell's mana value", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsTreasurePaid, DamageEachOpponentCastMV: true}, ""},
		{"the cast spell's mana value on a draw", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouDraw, DamageEachOpponentCastMV: true}, "does not fire on its controller casting"},
		{"a target's counter per draw", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouDraw, TargetCounters: 1}, ""},
		{"a target's counter without fires", effects.PurposeOnTriggered, game.Purpose{TargetCounters: 1}, "without Fires"},
		{"a card an opponent's artifact", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentArtifactDies, Draws: 1}, ""},
		{"a level's return", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresBecomesLevel, GraveyardReturn: &game.GraveyardReturn{Kind: game.ReturnsCreature, Cards: 1}}, ""},
		{"a level's return on upkeep", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYourUpkeep, GraveyardReturn: &game.GraveyardReturn{Kind: game.ReturnsCreature, Cards: 1}}, "does not fire on its Class"},
		{"a leave trigger's return (#7737)", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfLeaves, GraveyardReturn: &game.GraveyardReturn{Kind: game.ReturnsCreature, Cards: 2, MaxPower: 2}}, ""},
		{"a dies trigger's return (#7615)", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfDies, GraveyardReturn: &game.GraveyardReturn{Kind: game.ReturnsCreature, Cards: 1, ToHand: true}}, ""},
		{"a power cap on a return of artifacts", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfLeaves, GraveyardReturn: &game.GraveyardReturn{Kind: game.ReturnsArtifact, Cards: 1, MaxPower: 2}}, "MaxPower"},
		{"a level's return of nothing", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresBecomesLevel, GraveyardReturn: &game.GraveyardReturn{Kind: game.ReturnsCreature}}, "without a card to return"},
		{"a level's return of an unknown kind", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresBecomesLevel, GraveyardReturn: &game.GraveyardReturn{Kind: "land", Cards: 1}}, "unknown kind"},
		{"a level's token copy", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresBecomesLevel, CopiesToken: true}, ""},
		{"a Treasure's mana on a row", effects.PurposeOnTriggered, game.Purpose{TreasureExtraMana: 1}, "LevelUpWithStatic"},
		{"an unknown count", effects.PurposeOnCard, game.Purpose{DrawsCounted: "lands_with_a_counter"}, "other than creatures"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var msg string
			func() {
				defer func() {
					if r := recover(); r != nil {
						msg, _ = r.(string)
					}
				}()
				effects.CheckPurpose("Test Card", "ability 0", c.slot, c.p)
			}()
			switch {
			case c.want == "" && msg != "":
				t.Errorf("refused: %s", msg)
			case c.want != "" && !strings.Contains(msg, c.want):
				t.Errorf("got %q, want a refusal containing %q", msg, c.want)
			}
		})
	}
}

// TestDiesReturnsAreDeclared (#7615): the dies triggers that return a
// creature card to hand say so.
func TestDiesReturnsAreDeclared(t *testing.T) {
	want := game.GraveyardReturn{Kind: game.ReturnsCreature, Cards: 1, ToHand: true}
	for oracle, name := range map[string]string{
		"426fa8e8-b0f9-4b6c-b22b-04ec2073187a": "Undead Butler",
		"37042a3e-c377-4282-80f9-068e4955f8a1": "Doombot Harbinger",
		"e9195f10-8cc2-482a-9e28-0be9a37099b4": "Dutiful Attendant",
		"e98361d9-1e3a-464e-bac6-75314fc49f32": "Sylvan Hierophant",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name {
			t.Errorf("%s is not registered under %s", name, oracle)
			continue
		}
		found := false
		for _, tr := range spec.Triggered {
			if tr.Dies && tr.Purpose.Fires == game.FiresSelfDies && tr.Purpose.GraveyardReturn != nil && *tr.Purpose.GraveyardReturn == want {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no dies trigger declares its return", name)
		}
	}
}

// TestSacrificedWithoutDeclarations: every "when you control no
// <permanents>, sacrifice this creature" says what it needs (#7617).
func TestSacrificedWithoutDeclarations(t *testing.T) {
	want := map[string]string{
		"Barbarian Outcast": "swamp", "Bog Serpent": "swamp", "Covetous Dragon": "artifact", "Dandân": "island",
		"Emperor Crocodile": "creature", "Giant Shark": "island", "Gorilla Pack": "forest", "Island Fish Jasconius": "island",
		"Kukemssa Serpent": "island", "Manta Ray": "island", "Marjhan": "island", "Merchant Ship": "island",
		"Pirate Ship": "island", "Ronom Serpent": "snow land", "Sea Serpent": "island", "Seasinger": "island",
		"Serendib Djinn": "land", "Skeleton Ship": "island", "Slipstream Serpent": "island", "Synod Centurion": "artifact",
		"Tethered Griffin": "enchantment", "Vodalian Knights": "island",
	}
	got := map[string]string{}
	for _, spec := range effects.All() {
		for _, tr := range spec.Triggered {
			if tr.Purpose.SacrificedWithout != "" {
				got[spec.Name] = tr.Purpose.SacrificedWithout
			}
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("declared %v, want %v", got, want)
	}
}

// TestHandSizedDeclarations: a creature whose power and toughness are each
// the cards in its controller's hand says so (#7617).
func TestHandSizedDeclarations(t *testing.T) {
	want := []string{"Aeon Chronicler", "Kagemaro, First to Suffer", "Kiyomaro, First to Stand", "Maro", "Psychosis Crawler",
		"Sage of Ancient Lore", "Soramaro, First to Dream", "Sturmgeist"}
	var got []string
	for _, spec := range effects.All() {
		if spec.Purpose.SizeCounts == game.SizeCountsHand {
			got = append(got, spec.Name)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("declared %v, want %v", got, want)
	}
}

// #7631: the cards that untap at once what their controller has enter
// tapped. Tiller Engine (a mode), Archelos (while it is untapped) and
// Spelunking (its CR 616.1 order) depend on more, and say nothing.
func TestUntapsTappedEntriesDeclarations(t *testing.T) {
	for _, tc := range []struct {
		oracle, name string
		card, row    game.TappedEntries
	}{
		{"dba16032-66c1-4ccb-9d65-d41ac550d182", "Amulet of Vigor", "", game.TappedEntriesPermanents},
		{"e8d20361-d9b7-4f9c-8ec5-3ac7c460dcb2", "Horizon Explorer", game.TappedEntriesLands, ""},
		{"e6e6e3d2-f2fb-46a1-8798-13a2f2efe8cc", "The Wandering Minstrel", game.TappedEntriesLands, ""},
		{"4c3ff272-5b0b-40dc-a585-9d52598c1e1b", "Vigorous Farming", game.TappedEntriesLands, ""},
		{"5a824931-2b65-42b1-8653-d4313a6693d2", "Warp Speed", game.TappedEntriesLands, ""},
		{"62f6baba-da3b-45b8-a3c1-efb75763cca8", "Tiller Engine", "", ""},
		{"fd19a009-d1ab-4148-a829-3d4c3af1b0b2", "Archelos, Lagoon Mystic", "", ""},
		{"2962fe4c-bf48-454b-8a6b-0f8253352ae8", "Spelunking", "", ""},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok || spec.Name != tc.name {
			t.Errorf("%s is not registered under %s", tc.name, tc.oracle)
			continue
		}
		var row game.TappedEntries
		for _, tr := range spec.Triggered {
			if tr.Purpose.UntapsTappedEntries != "" {
				row = tr.Purpose.UntapsTappedEntries
			}
		}
		if spec.Purpose.UntapsTappedEntries != tc.card || row != tc.row {
			t.Errorf("%s declares card %q, row %q; want %q, %q", tc.name, spec.Purpose.UntapsTappedEntries, row, tc.card, tc.row)
		}
	}
}
