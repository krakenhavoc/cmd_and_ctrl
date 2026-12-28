package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_catalog.go is the catalog half of #521, widened to every
// ability slot by #1248 / ADR 0083: a token template's printed
// abilities become a catalog entry instead of a bundle of Go closures
// riding on every token minted from it.
//
// # Why
//
// A token has no printing and so no oracle ID, and every catalog hook
// keys on one. So Treasure, Food, Clue, Blood, Gold, the Eldrazi
// Spawn and the rest carried their abilities on the template as
// closures, and the snapshot could not write them down. ADR 0041's
// rule is that a snapshot holding an unserialisable continuation is
// not a restore point, so ONE Treasure on the battlefield meant no
// restore point was written at all, for as long as it sat there — a
// deploy rewound the table past every turn the Treasure survived.
// Food, Clue and Blood also lost their activated abilities on the way
// to the client, because the wire projection skipped any card with no
// oracle ID: they reached the table inert.
//
// # How
//
// Exactly the way emblem.go and ability_grant.go already do it. The
// template's abilities are built once at init and filed in the same
// `defs` map cards are filed in, under a synthetic key from
// game.TokenKey — "token:treasure", "token:food". The template itself
// keeps no closures: it carries the KEY, and every reader that used
// to take the instance-ability route now takes the ordinary catalog
// route (ManaAbilitiesForCard, ActivatedAbilitiesForCard,
// TriggersForCard, StaticAbilitiesForCard), which is the route
// printed cards and token copies have always taken.
//
// They go in `defs` and NOT in `registry`: a token is not a card, and
// All() — which the coverage census and the deck builders read — must
// keep counting cards.
//
// # Four slots, not two (ADR 0083)
//
// #521 shipped the mana and activated slots, which were the ones that
// blocked a restore point. A token's own TRIGGER ("when this token
// dies, create a 2/2 red Dragon") and its own STATIC had nowhere to
// be written at all, because the builder returned a `game.Card` and
// `game.Card` has no triggered or static field — deliberately, since
// closures on the instance are the thing #521 deleted. So the builder
// returns a `tokenTemplate` instead: the printed characteristics, the
// four ability slots beside each other, and the printed text.
//
// Nothing in `internal/game` needed a new dispatch path for it.
// `game.CatalogKey` has answered with `Card.TokenKey` since #521, so
// the trigger harvest, the LTB harvest, the layer pass and the
// activation path all found a token's entry the moment the entry had
// something in the slot.
//
// # What did not change
//
// A token COPY (CR 707.2) carries the copied card's real oracle ID
// and keeps resolving through it; game.CatalogKey prefers an oracle
// ID and reads the token key only when there is none. And a vanilla
// token — a 1/1 Soldier, a 2/2 Shapeshifter with changeling — needs
// no entry here at all: printed keywords and stats are plain data on
// the template already and always survived a round trip.

// tokenTemplate is one token as PRINTED: its identity, what it is,
// what it does, and what the words on it say.
//
// It is the single source of truth for one token. `init` registers
// the four ability slots under the token's catalog key, and
// `tokenFromCatalog` hands out the `Card` with that key stamped on
// and no closures attached.
type TokenTemplate struct {
	// Slug is the token's catalog identity — the last segment of
	// game.TokenKey(Slug), the token's printed name lowercased and
	// hyphenated.
	//
	// It is a stable ON-DISK identity: a snapshot carries the key and
	// a restore looks it up, so renaming a slug orphans the tokens
	// already written to disk under the old one. Rename with the same
	// care a database column gets.
	//
	// A name that alone would be ambiguous (two different Dragons)
	// takes a qualifier from what makes it distinct —
	// "dragon-firebending", "dragon-nesting" — because the slug is an
	// identity and not a label. Two cards that print the SAME token
	// share one slug: Beledros Witherbloom and Sedgemoor Witch both
	// make `pest`.
	//
	// It lives on the template rather than in the registry's key so
	// that the constructors below need no map lookup. That is not
	// taste: a token template may name ANOTHER token (the Goblin
	// Shaman makes a Treasure), and a registry keyed by slug would
	// then be a package-level variable whose initialiser reaches back
	// into itself — an initialization cycle Go refuses to compile.
	Slug string

	// Card is the token's printed CHARACTERISTICS — name, type line,
	// P/T, colours, printed keywords. Plain data, and the only part
	// of this struct that reaches the battlefield.
	//
	// It must not carry ManaAbilities or ActivatedAbilities: those
	// are closures on the instance, which is what the token key
	// exists to avoid. Declare them in the slots below.
	Card game.Card

	// Mana, Activated, Triggered and Static are the token's printed
	// ABILITIES, written exactly as a printed card's are — the same
	// shapes, the same triggers_common.go constructors, the same
	// game.StaticAbility. They are registered in the catalog under
	// game.TokenKey(Slug) and are never copied onto the instance.
	Mana      []game.ManaAbilityShape
	Activated []game.ActivatedAbilityShape
	Triggered []game.TriggeredAbility
	Static    []game.StaticAbility

	// Enchant is an Aura token's printed "enchant <what>" clause, when it
	// is not the implicit "enchant creature" a Role has: Preston Garvey's
	// Settlement is "Enchant land". Judged as the state-based action
	// that checks an Aura's host does (CR 704.5m, game.auraEnchantSpecOf),
	// filed as the token key's target spec. Nil for every other token.
	Enchant *game.TargetSpec

	// Replacements are the token's printed replacement effects (CR 614),
	// written exactly as Spec.Replacements are and filed under the same
	// token key — Selenia's Curse's "If enchanted player would lose life,
	// they lose twice that much life instead" (S82 GAP batch 3).
	Replacements []game.ReplacementEffect

	// CostModifiers are the token's printed "spells you cast cost {N}
	// less" clauses (Tamiyo's Notebook, S82 NEO batch 20), written exactly
	// as Spec.CostModifiers are and filed under the same token key. The
	// engine reads a permanent's modifiers through its catalog key, a
	// token's included.
	CostModifiers []game.CostModifier

	// BlockRules are the token's printed CR 509.1b block restrictions
	// with a parameter — Avatar Kuruk's Spirit's "This token can't
	// block or be blocked by non-Spirit creatures" (#750). Built with
	// the block_rules.go constructors, exactly as a card's
	// Spec.BlockRules are, and registered under the same token key.
	BlockRules []game.BlockRule

	// AttackLimits are the token's printed CR 508.1c attack
	// restrictions — Toby, Beastie Befriender's Beast's "This token
	// can't attack or block alone" is CantAttackAlone here beside
	// CantBlockAlone in BlockRules (#5396). Built with the
	// attack_limits.go constructors, exactly as a card's
	// Spec.AttackLimits are, and registered under the same token key.
	AttackLimits []game.AttackLimit

	// Grants are the ability bundles the token gives ANOTHER object
	// (ADR 0093, amended 2026-10-08): a Role token's "Enchanted
	// creature has 'Whenever this creature attacks, scry 1.'" is a
	// layer-6 grant in Static (GrantAbilitiesToAttached) naming a
	// bundle declared here. The bundle's abilities belong to the
	// RECIPIENT, so "this creature" is the enchanted creature, not the
	// token. Registered under game.GrantKey(Key) in the same defs map a
	// card's Spec.Grants file into, with the same boot-time checks, so
	// the keys are catalog-wide: namespace them with the token's slug.
	Grants []AbilityGrant

	// Back is the token's OTHER FACE, which makes the token a
	// double-faced token (CR 111.10i: the Incubator, whose back face is
	// the 0/0 Phyrexian artifact creature it transforms into; ADR 0185).
	// Nil for every single-faced token, which is every other one.
	//
	// The back is a template of its own so that a face can carry the
	// abilities the printed face does: its Mana, Activated, Triggered
	// and Static slots are filed under the back face's catalog key,
	// game.TokenKey(Slug) + "#1" — the same suffix a double-faced
	// CARD's back face files under, and the one game.CatalogKey asks for
	// once the token is turned over. Its Slug is not read (the front's
	// names the pair), and a back that prints nothing registers nothing:
	// a vanilla face needs no entry, exactly as a vanilla token does not.
	//
	// What this does NOT hold: the card-level fields. tokenFromCatalog
	// builds Layout, Faces and ActiveFace on the front's Card from the
	// two templates, so a template never spells them by hand and the
	// "flat printed fields equal Faces[ActiveFace]" invariant cannot be
	// written wrong.
	Back *TokenTemplate

	// Text is the token's printed ability text, verbatim, as it
	// appears on the printed token card ("When this token dies,
	// create a 2/2 red Dragon creature token with flying.").
	//
	// Required for every template here, and that is the point: a
	// token has no printing behind it for the client to fetch oracle
	// text from, and a trigger's Label is a log line, not card text.
	// Without this the player would watch a token trigger fire with
	// no way to know it was coming. It reaches the board through
	// game.TokenTextForCard and CardView.TokenText.
	Text string
}

// tokenTemplateBuilder returns a token template with its printed
// abilities still attached. Re-run per call rather than a cached
// value being handed out, so each template is fresh and its slices
// are its own — the invariant the constructors have always had, and
// the one mintTokenLocked's Keywords append depends on.
type tokenTemplateBuilder func() TokenTemplate

// tokenTemplates is every token whose template declares a mana,
// activated, triggered or static ability, a block rule or an attack
// limit. A token
// that declares none is a row in tokens_table.go and needs no entry
// here; one that is not here could not declare an ability at all.
//
// A LIST and not a map, because the slug lives on the template — see
// tokenTemplate.Slug for the initialization cycle that shape avoids.
// init builds the by-slug index from it and refuses a duplicate.
var TokenTemplates = []tokenTemplateBuilder{
	printedTreasureToken,
	printedGoldToken,
	printedFoodToken,
	printedGingerbruteToken,
	printedClueToken,
	printedShardToken,
	printedJunkToken,
	printedMapToken,
	printedBloodToken,
	printedPowerstoneToken,
	printedHeartwoodToken,
	printedLotusToken,
	printedEldraziSpawnToken,
	printedOldF042EldraziSliverToken,
	printedOldF043WastesToken,
	printedOldF044SalvationDevilToken,
	printedF079ShadeToken,
	printedF080AnimatedRoleToken,
	printedB28EldraziScionToken,
	printedEmrakulChatterfangScionToken,
	printedB16LanderToken,
	printedMutagenToken,
	printedB14ReplicatedRingToken,
	printedVrenRatToken,

	// ADR 0083's first tokens with an ability of their own that is
	// not a mana or activated ability.
	printedPestToken,
	printedRekindlingElementalToken,
	printedNoncreatureCastWizardToken,
	printedFableGoblinShamanToken,
	printedFirebendingDragonToken,
	printedFirebendingSoldierToken,
	PrintedValorsReachWarriorToken,
	printedReefWormFishToken,
	printedReefWormWhaleToken,
	printedDragonEggToken,
	printedNestingDragonDragonToken,
	printedUrzaConstructToken,

	// #750: the first token whose printed text is a block rule.
	printedKurukSpiritToken,

	// ADR 0103: Spiked Corridor's Devil.
	printedDevilToken,

	// S82 AFR batch 12: Vrondiss's Dragon Spirit.
	printedAfrDragonSpiritToken,

	// Falcon, Winged Wonder's Redwing (#4455).
	printedMshA3RedwingToken,

	// Gwaihir, Greatest of the Eagles' Bird (S82 GAP batch 118, #5948).
	PrintedS82GapB118GwaihirBird,
	// Wake the Dragon's Dragon (S82 GAP batch 120, #5948).
	PrintedS82GapB120Dragon,
	// Vraska the Unseen's Assassin (S82 OLD batch 153, #5517).
	PrintedOldB153Assassin,

	// Mole Man, Moloid Master's Moloid (#4455).
	printedMshB6MoloidToken,

	// ADR 0114 PR 5: There and Back Again's Smaug.
	printedSmaugToken,

	// S82 GAP6: Map to Lorthos's Temple's Lorthos, the Tidemaker.
	printedLorthosToken,

	// S82: Wildfire Awakener's Elemental.
	printedWildfireElementalToken,

	// Weapons Manufacturing's Munitions.
	printedMunitionsToken,

	// Ashiok, Wicked Manipulator's Nightmare (Standard batch 53, #4452).
	printedStd53NightmareToken,

	// Ashiok, Nightmare Muse's Nightmare (S82 OLD batch 137, #5514).
	printedOldB137NightmareToken,

	// Scriv, the Obligator's Contract: a white Aura token (#4834).
	printedContractToken,

	// Smoke Spirits' Aid's Smoke Blessing (S82 NEO batch 15, #5493).
	printedSmokeBlessingToken,

	// Goblin Spymaster's Goblin, whose controller's creatures attack
	// each combat (Commander 2016, #5537).
	printedSpymasterGoblinToken,

	// Pursued Whale's Pirate (S82 GAP batch 222, #5948).
	printedS82GapB222PursuedPirateToken,

	// Deathpact Angel's Cleric (S82 OLD batch 416, #5565).
	PrintedOldB416Cleric,

	// Serpent Generator's Snake (S82 OLD batch 867, #5639).
	PrintedOldB867Snake,

	// Dragon Broodmother's Dragon (S82 OLD batch 503, #5586).
	PrintedOldB503Dragon,

	// Magic 2015 (S82 OLD batch 356, #5556): Brood Keeper's Dragon, Goblin
	// Kaboomist's Land Mine and Kalonian Twingrove's Treefolk Warrior.
	PrintedOldB356Dragon,
	PrintedOldB356LandMine,
	PrintedOldB356Treefolk,

	// Triskelavus's Triskelavite (S82 OLD gap batch c019, #5574).
	PrintedC019Triskelavite,

	// #1945: the Role tokens.
	printedMonsterRoleToken,
	printedCursedRoleToken,
	printedRoyalRoleToken,
	printedWickedRoleToken,
	printedSorcererRoleToken,
	printedYoungHeroRoleToken,
	printedVirtuousRoleToken,
	printedChefRoleToken,
	// Questing Cosplayer's Questing Role (S82 #5465).
	printedQuestingRoleToken,
	printedHuntsmanRoleToken,

	// Twisted Sewer-Witch's Rat (#1945).
	printedCantBlockRatToken,

	// Reality Fracture: Skrelv's Hive and White Sun's Twilight's Mite.
	printedPhyrexianMiteToken,

	// Mzed, Mercenary Leader's Mercenary (S7-22, #6479).
	printedMercenaryCantBlockToken,

	// ADR 0139 (#2796): the Jace planeswalker token Empower Jace makes,
	// the first token whose abilities are loyalty abilities.
	printedJaceToken,

	// Reality Fracture: Ajani Resolute's Ajani's Pridemate.
	printedAjanisPridemateToken,

	// Reality Fracture: Vraska, Soul of Stone's Sculpture Treasure.
	printedSculptureTreasureToken,

	// Hallowed Haunting's Spirit Cleric: a */* token that sizes itself.
	printedSpiritClericToken,

	// Consuming Blob's Ooze: a */*+1 token that sizes itself.
	printedConsumingBlobOozeToken,

	// Mitotic Slime's 2/2 Ooze, which splits into two 1/1 Oozes when it dies.
	printedMitoticSlimeOozeToken,

	// ADR 0185 (#2417): the Incubator, the first double-faced token.
	PrintedIncubatorToken,

	// ADR 0186 §5 (#3551): the two Pilot tokens, which count extra when
	// they crew or saddle.
	printedPilotToken,
	printedCrewPilotToken,

	// #3767: the first Vehicle tokens, with crew.
	printedBlackjackToken,
	printedVehicleCrew1Token,
	printedBearForceVehicleToken,  // GAP7 f241
	printedDesertVehicleHourToken, // GAP8 g003: The Bus Runner's Desert Vehicle

	// #2090: Awaken the Blood Avatar's Avatar, with an attack trigger.
	printedBloodAvatarToken,

	// #3861: Teferi, Temporal Pilgrim's Spirit, which grows on a draw.
	printedTeferiPilgrimSpiritToken,

	// #4184: Commodore Guff's Wizard, whose red mana casts only
	// planeswalker spells.
	printedGuffWizardToken,

	// Iron Hills Blacksmith's Axe: an Equipment token with equip {2}.
	printedAxeEquipmentToken,

	// The Crafter's Bling: an Equipment token with equip {1} (S82 gap7 f073).
	printedBlingEquipmentToken,
	// The Keeper of Four Scythes' Scythe: an Equipment token, +1/+1, equip {2} (S82 gap7 f075).
	printedScytheEquipmentToken,
	// The Bringer of the Red Beard's Red Beard: a red Equipment token, equip {1} (S82 gap7 f262).
	printedRedBeardEquipmentToken,
	// The Keeper of the Yellow Hat's Yellow Hat: a legendary Equipment token, +4/+4 and lifelink, equip {2} (S82 gap7 f263).
	printedYellowHatEquipmentToken,

	// Alien Invasion's Alien: haste, and it must attack each combat.
	printedAlienToken,

	// Ka-Zar's Zabu: a legendary Cat that grows on landfall.
	printedZabuToken,

	// The Sentry, Golden Guardian's The Void (#4455).
	printedMshA8VoidToken,

	// U.S.Agent's Sturdy Shield: an Equipment token, +1/+2, equip {2}.
	printedSturdyShieldToken,

	// Gwyndala, the Progeny's Neuroflux Heirloom (#4973): an Equipment
	// token, +1/+1, equip {2}.
	printedNeurofluxHeirloomToken,

	// White Tiger's The Tiger God: a legendary 4/4 Cat God that can't be
	// blocked by more than one creature.
	printedTigerGodToken,

	// S82 Midnight Hunt batch 11 (#5497): Ominous Roost's Bird and Seize the
	// Storm's Elemental.
	printedBirdBlocksOnlyFliersToken,
	PrintedSeizeTheStormElementalToken,

	// Commander 2019 batch 1 (#5517): Doomed Artisan's Sculpture, a */*
	// that counts the Sculptures its controller controls.
	printedDoomedArtisanSculptureToken,

	// The Coming of Galactus's Galactus: flying, trample, destroys a land
	// when he attacks.
	printedGalactusToken,

	// Careful Cultivation's Human Monk (Commander wave 2, #5368): a 1/1
	// green Human Monk with "{T}: Add {G}."
	printedCmdr2B19HumanMonkToken,

	// Dora Milaje Elite's Vibranium: indestructible, restricted {C}.
	printedVibraniumToken,

	// Essenceknit Scholar's Pest: gains life when it attacks (#4456).
	printedPestAttackToken,
	// Star Trek batch 23 (#4973): Cleveland Booker, Empath's Worm that
	// can't block, and The City on the Edge of Forever's Human.
	printedTrekB23CantBlockWormToken,
	printedTrekB23CantPhaseInHumanToken,

	// Genesis Effect's New Planet (Star Trek, #4973).
	printedTrekB16NewPlanetToken,
	// Tribble Cluster's Tribble: can't block (Star Trek Commander, #4974).
	printedTrekB33TribbleToken,

	// Lita, Mechanical Engineer's Zeppelin: flying, crew 3 (#5075).
	printedAvB24ZeppelinToken,
	// Pia Nalaar, Chief Mechanic's Nalaar Aetherjet: X/X, flying, crew 2 (#5368).
	printedCmdrB23NalaarAetherjetToken,
	// Synapse Necromage's Fungus: can't block (The Lost Caverns of
	// Ixalan, #4470).
	printedFungusCantBlockToken,
	// Shy Town's Warrior: haste, Cowards can't block Warriors (Unknown Event, S82 gap7 f013, #6479).
	printedShyTownWarriorToken,
	// Hold the Perimeter's Goblin: can't block (Conspiracy: Take the Crown, S82 OLD b267, #5540).
	printedS82OldB267GoblinToken,
	// Streets of New Capenna's Fish: 1/1 blue, can't be blocked (S82 SNC b07, #5491).
	printedS82SncB07FishToken,
	// The Raven Man's Bird: flying, can't block (Dominaria United, #5487).
	printedRavenManBirdToken,
	// Cybernetica Datasmith's 4/4 Robot: can't block (Warhammer 40,000, #5948).
	printedGapB190RobotToken,
	// Kibo, Uktabi Prince's Banana (Jumpstart 2022, #5948).
	printedGapB154BananaToken,
	// Koma and Toski, Compleated's Toski's Coil (Unknown Event playtest, gap7 f061, #6479).
	printedF061TokisCoilToken,
	// Svella, Ice Shaper's Icy Manalith: a colorless snow artifact (Kaldheim, S82 OLD batch 071, #5505).
	printedOldB071IcyManalithToken,
	// Tezzeret the Schemer's Etherium Cell (Aether Revolt, S82 OLD batch 254, #5536).
	printedS82OldB254EtheriumCellToken,

	// Batch 34 (#5368): Rite of the Raging Storm's Lightning Rager and
	// Nettling Nuisance's Pirate that can't block.
	printedCmdr2S34LightningRagerToken,
	printedCmdr2S34PirateToken,

	// Thousand Moons Smithy's Gnome Soldier: a */* artifact creature whose
	// size is its controller's artifacts and creatures (#4470).
	printedGnomeSoldierToken,

	// Elephant Resurgence's Elephant: a green */* whose size is the creature
	// cards in its controller's graveyard (Prophecy, S82 OLD batch 675, #5617).
	printedS82OldB675ElephantToken,

	// Ajani Goldmane's Avatar: a white */* whose size is its controller's life
	// total (Secret Lair Drop, #5462).
	printedOldB007AvatarToken,

	// Saproling Burst's Saproling (Nemesis, #5802): a */* whose size is
	// the fade counters on the Saproling Burst that made it.
	printedSaprolingBurstToken,

	// Garruk, Cursed Huntsman's Wolf and Wrenn and Seven's Treefolk (batch 51).
	printedCmdr2S51WolfToken,
	printedCmdr2S51TreefolkToken,

	// Vernal Sovereign's Elemental (Lorwyn Eclipsed Commander, #5368): a green
	// and white */* whose size is the creatures its controller controls.
	printedCreatureCountElementalToken,

	// Outlaws of Thunder Junction's Mercenary (#4468): a 1/1 red Mercenary
	// with a sorcery-speed "+1/+0 to a creature you control".
	printedMercenaryToken,

	// Roxanne, Starfall Savant's Meteorite (Outlaws of Thunder Junction,
	// #4468): enters dealing 2 damage to any target, taps for any color.
	printedMeteoriteToken,

	// Bonny Pall, Clearcutter's Beau (Outlaws of Thunder Junction, #4468):
	// a legendary blue Ox whose power and toughness are the lands you control.
	printedBeauToken,

	// Final Fantasy's Chocobo Bird (#4462): a 2/2 green Bird that gets
	// +1/+0 on landfall.
	printedChocoboBirdToken,

	// Into the Fae Court's Faerie: flying, and it can block only
	// creatures with flying (Wilds of Eldraine, #4471).
	printedFlyingBlockerFaerieToken,

	// Desculpting Blast's Drone: flying, and it can block only creatures
	// with flying (Edge of Eternities, #4461).
	printedDroneToken,

	// Kaito, Dancing Shadow's Drone (Phyrexia: All Will Be One, #5479).
	printedS82OneB20DroneToken,

	// Vraska, Swarm's Eminence's Assassin: deathtouch, and it destroys a
	// planeswalker it damages (Secret Lair Drop, #5462).
	printedOldB007AAssassinToken,

	// Mabel, Heir to Cragflame's Cragflame (Bloomburrow, #4467): a
	// legendary Equipment token, +1/+1, vigilance, trample and haste,
	// equip {2}.
	printedCragflameToken,

	// Blacksmith's Talent's Sword (Bloomburrow, #4467): an Equipment
	// token, +1/+1, equip {2}.
	printedBlacksmithsSwordToken,
	// Icingdeath, Frost Tyrant's Icingdeath, Frost Tongue (AFR, S82): a
	// legendary white Equipment token that taps a defender's creature.
	printedIcingdeathFrostTongueToken,
	// Aplan Mortarium's Alien Angel (Doctor Who plane, #4870): a 2/2
	// artifact creature that stops being a creature when an opponent
	// casts a creature spell.
	printedAlienAngelToken,

	// Toby, Beastie Befriender's Beast (#5396): a 4/4 that can't attack
	// or block alone, the first token printed with an attack limit.
	printedTobyBeastToken,

	// AFR batch 15: Mordenkainen's Dog Illusion and Minn's Illusion.
	printedAfrB15DogIllusionToken,
	printedAfrB15IllusionToken,

	// Nahiri, the Lithomancer's Stoneforged Blade (Commander Masters,
	// #5948): an indestructible Equipment token, +5/+5 and double strike,
	// equip {0}.
	printedStoneforgedBladeToken,

	// Dragonbroods' Relic's Reliquary Dragon (Tarkir: Dragonstorm, #4463).
	printedReliquaryDragonToken,
	// Judith, Carnage Connoisseur's Imp (Murders at Karlov Manor, #4469):
	// "When this creature dies, it deals 2 damage to each opponent."
	printedImpDamageToken,

	// Mage's Attendant's Wizard (Streets of New Capenna, #5491): a 1/1 blue
	// Wizard that sacrifices itself to counter a noncreature spell unless paid.
	printedS82SncB18WizardToken,

	// Torens, Fist of the Angels' Human Soldier (Crimson Vow, #5495).
	printedHumanSoldierTrainingToken,
	// Jugan Defends the Temple (S82, NEO): the 1/1 green Human Monk with "{T}: Add {G}."
	printedNeoHumanMonkToken,
	// S82 NEO batch 20: Kamigawa: Neon Dynasty's Keimi (Tatsunari, Toad
	// Rider), Tamiyo's Notebook (Tamiyo, Compleated Sage) and Kaito
	// Shizuki's unblockable Ninja.
	printedNeoB20KeimiToken,
	printedNeoB20NotebookToken,
	printedNeoB20NinjaToken,
	// S82 GAP batch 93: The Eleventh Hour's Human (Doctor spells cost {1} less).
	printedGapDoctorHumanToken,
	// S82 GAP batch 94: The Girl in the Fireplace's Human Noble and Horse.
	PrintedGapHumanNobleToken,
	PrintedGapHorseToken,
	// S82 gap7 batch f069: Shroomsday, Feast Spoiler's Food.
	PrintedShroomsdayFoodToken,
	// S82 gap7 batch f072: The Bear Force Pilot's Vehicle.
	PrintedBearForcePilotVehicleToken,
	// ADR 0223 (#5910): Everquill Phoenix's Feather.
	printedFeatherToken,
	// S82 BNS batch 02: Outlaws' Merriment's Human Rogue.
	PrintedBnsHumanRogueToken,
	// S82 BNS batch 51: Ozox, the Clattering King's Jumblebones.
	printedBnsB51JumblebonesToken,
	// S82 GAP batch 05: Arzakon's Black Lotus and Thomil's Lord of the Pit.
	printedGapB05BlackLotusToken,
	printedGapB05LordOfThePitToken,
	// S82 gap7 seam S7-02: That's Enough Slices' Pizza.
	printedS702PizzaToken,
	// S82 gap7 batch f195: Grachtengordel's Rondvaartboot Vehicle.
	printedRondvaartbootToken,
	// S82 GAP batch 3: Selenia, the Cursed Heart's Selenia's Curse.
	printedSeleniasCurseToken,
	// S82 GAP batch 3: Zagorka, Mother of Sanctum's Sanctum.
	printedSanctumToken,
	// S82 OLD gap batch d099: Sengir Nosferatu's Bat.
	PrintedSengirNosferatuBatToken,
	// S82 GAP batch 06: Feroz's Ban, Greensleeves's Giant Badger and Worzel's Cat.
	printedGapB06FerozsBanToken,
	printedGapB06GiantBadgerToken,
	printedGapB06LoyaltyCatToken,
	// S82 C14 batch 1 (#5553): Freyalise, Llanowar's Fury's Elf Druid.
	printedC14ElfDruidToken,
	// Commander 2015 (#5546): Daxos the Returned's Spirit, a */* whose
	// size is its controller's experience counters.
	printedC15DaxosSpiritToken,
	// S82 GAP batch 43: Disa the Restless' Tarmogoyf (Modern Horizons 3
	// Commander), a */1+* Lhurgoyf with the card's characteristic-defining ability.
	printedGapB43TarmogoyfToken,
	printedOldB10VoiceElementalToken,

	// Anax, Hardened in the Forge's Satyr: a 1/1 red Satyr that can't block
	// (Commander Masters, S82 GAP batch 104, #5948).
	printedGapB104SatyrCantBlockToken,

	// S82 GAP batch 45: Tarmogoyf Nest's Tarmogoyf.
	printedGapB45TarmogoyfToken,
	// S82 GAP batch 194: Pink Horror's Blue Horror.
	printedGapB194BlueHorrorToken,
	// S82 GAP batch 56: Ral and the Implicit Maze's Spellgorger Weird.
	printedGapB56SpellgorgerWeirdToken,

	// The Prydwen, Steel Flagship's Human Knight (Fallout, #5948): 2/2 white,
	// +2/+2 while an artifact entered under its controller's control this turn.
	printedGapB61HumanKnightToken,

	// Preston Garvey, Minuteman's Settlement (Fallout, #5948): a green Aura
	// token with enchant land that gives the land a mana ability.
	printedGapB63SettlementToken,

	// Estrid, the Masked's Mask (S82 old sets batch 006, #5462): a white Aura
	// token with enchant permanent and umbra armor.
	printedOldB006MaskToken,

	// Moira Brown, Guide Author's Wasteland Survival Guide (Fallout, #5948).
	printedGapB64SurvivalGuideToken,

	// Wolf's Quarry's Boar (S82 GAP batch 176, #5948).
	printedBoarFoodToken,

	// Dwarven Confluencer's Mana Confluence (GAP2 batch 1, #5948).
	printedManaConfluenceToken,
	// The Rani's Mark of the Rani (S82 GAP2 batch 10, #5948).
	printedMarkOfTheRaniToken,
	// Volo, Itinerant Scholar's Volo's Journal (S82 GAP2 batch 10, #5948).
	printedVolosJournalToken,

	// Toggo, Goblin Weaponsmith's Rock (S82 OLD batch 77, #5507).
	printedS82OldB077RockToken,
	// Relic Robber's Goblin Construct (Zendikar Rising, S82 OLD batch 097, #5508).
	printedS82OldB097GoblinConstructToken,

	// Mesmerizing Benthid's Illusion: freezes the creature it blocks (S82 OLD b181).
	printedOldB181IllusionToken,
	// S82 OLD batch 207: Rite of Belzenlok's 6/6 Demon.
	printedOldB207BelzenlokDemonToken,
	// S82 OLD batch 228: Jace, Cunning Castaway's Illusion (sacrificed when targeted by a spell).
	printedOldB228IllusionToken,
	// S82 OLD batch 276: Make Mischief's Devil.
	printedS82OldB276DevilToken,
	// S82 OLD batch 450: Gutter Grime's Ooze.
	printedGutterGrimeOozeToken,
	// S82 OLD batch 516: Skeletonize's Skeleton ("{B}: Regenerate this creature.").
	printedOldB516SkeletonToken,
	// S82 OLD batch 560: Sound the Call's Wolf ("gets +1/+1 for each card named
	// Sound the Call in each graveyard").
	PrintedOldB560SoundTheCallWolf,
	// Splintering Wind's Splinter (S82 OLD batch 818, #5634).
	PrintedOldB818Splinter,
	// Faerie Aerie's Faerie Spy (S82 GAP7 f146, #6479).
	PrintedGap7F146FaerieSpy,
	// Critter, Behind the Camera's Camera (S82 GAP7 f280, #6479).
	printedGap7F280CameraToken,

	// Tetravus's Tetravite: flying and "This token can't be enchanted." (S82 OLD batch 888, #5640).
	PrintedOldB888Tetravite,

	// S82 OLD gap batch d086: Cloudseeder's Cloud Sprite (#5594).
	printedOldD086CloudSpriteToken,
	// S82 OLD gap batch d087: Goldmeadow Lookout's Goldmeadow Harrier (#5594).
	printedOldD087GoldmeadowHarrierToken,
	// Skirk Ridge Exhumer's Festering Goblin (Future Sight, S82 gap batch d090, #5594).
	printedOldD090FesteringGoblinToken,
	// Sparkspitter's Spark Elemental (Future Sight, S82 gap batch d091, #5594).
	printedOldD091SparkElementalToken,
	// S82 OLD gap batch d088: Llanowar Mentor's Llanowar Elves (#5594).
	printedOldD088LlanowarElvesToken,

	// GAP7 seam S7-01 (#6479): Omenpath Instability's Entropy and
	// Omenpath, colorless enchantments whose sacrifice makes chaos ensue
	// or planeswalks (s82_gap7_f102_helpers.go).
	printedEntropyToken,
	printedOmenpathToken,
	// GAP9 seam S9-17 (#6479): Clash Me Outside's Omenpath, whose
	// sacrifice planeswalks or makes chaos ensue (s82_seam9_17_helpers.go).
	printedClashMeOutsideOmenpathToken,
	// S82 gap7 batch f037: Celestine Cave Witch's Curse (#6479).
	printedF037CurseToken,
	// S82 gap7 batch f171: Incubob's Incubator that transforms into Dark
	// Confidant (#6479, s82_gap7_f171_helpers.go).
	printedF171IncubatorDarkConfidantToken,
	// S82 gap7 batch f238 (#6479): Huatli's and Saheeli's Notes
	// (s82_gap7_f238_notes.go).
	PrintedF238HuatliNote,
	PrintedF238SaheeliNote,
}

// tokenTemplatesBySlug indexes the list above. Written once by init
// and read-only afterwards; the tests walk it, and nothing in the
// production path needs it (a constructor holds its own builder).
var TokenTemplatesBySlug = map[string]tokenTemplateBuilder{}

// buildTokenDef projects one template into the engine's view of it.
// Split out of init so the registration rule can be exercised on a
// template that is not in the list.
func BuildTokenDef(t TokenTemplate) *game.CardDef {
	return &game.CardDef{
		ManaAbilities: t.Mana,
		Activated:     t.Activated,
		Triggered:     t.Triggered,
		Static:        t.Static,
		Targets:       t.Enchant,
		Replacements:  game.WithPreventionReach(t.Replacements),
		CostModifiers: t.CostModifiers,
		BlockRules:    t.BlockRules,
		AttackLimits:  t.AttackLimits,
		TokenText:     t.Text,
	}
}

// checkTokenTemplate is every rule a template must satisfy to be
// registrable, as one function so a test can state the rules rather
// than provoke them at boot. Returns the reason it is not, or "".
func CheckTokenTemplate(t TokenTemplate) string {
	if why := checkTokenBack(t); why != "" {
		return why
	}
	switch {
	case t.Slug == "":
		return "declares no slug — the slug is its catalog identity"
	case len(t.Mana) == 0 && len(t.Activated) == 0 && len(t.Triggered) == 0 && len(t.Static) == 0 && len(t.Replacements) == 0 && len(t.CostModifiers) == 0 && len(t.BlockRules) == 0 && len(t.AttackLimits) == 0:
		// A template with nothing to register would hand out a key
		// that resolves to an empty entry, which reads as "this
		// token's abilities were removed" everywhere downstream. A
		// vanilla token belongs in tokens_table.go, not here.
		return "declares no abilities — it needs no catalog key"
	case t.Text == "":
		// A token that DOES something the player cannot read is the
		// failure ADR 0083 decision 6 is about: a token has no
		// printing to fetch oracle text from, so if the template does
		// not say what it prints, nothing can.
		return "declares abilities but no printed text"
	case t.Card.OracleID != "":
		// Both identities on one object is the one shape
		// game.CatalogKey cannot express: it would silently prefer
		// the oracle ID and the token's own abilities would never be
		// found.
		return "declares an oracle ID as well as a token key"
	case t.Card.TokenKey != "":
		// The key is stamped by tokenFromCatalog, from the slug. A
		// second spelling on the Card is a second source of truth.
		return "stamps its own TokenKey — tokenFromCatalog does that, from the slug"
	case len(t.Card.ManaAbilities) > 0 || len(t.Card.ActivatedAbilities) > 0:
		// The whole point of the key: abilities belong in the slots,
		// never on the instance, or the snapshot cannot write the
		// board down (#521).
		return "carries abilities on the instance — declare them in the slots"
	}
	return ""
}

// checkTokenBack is the rules a double-faced token's second face must
// satisfy, "" when the template has none or the face is sound. It is
// checkTokenTemplate's first question because a malformed back would
// otherwise surface as a token that cannot transform.
func checkTokenBack(t TokenTemplate) string {
	b := t.Back
	if b == nil {
		return ""
	}
	switch {
	case b.Back != nil:
		// A third face is not a thing CR 712 describes: a transforming
		// permanent has exactly two.
		return "has a back face that has a back face of its own"
	case t.Card.TypeLine == "" || b.Card.TypeLine == "":
		// Both faces read their type line into the flat card on
		// SetFace; an empty one would turn the token into a blank.
		return "has a face with no type line"
	case b.Card.OracleID != "" || b.Card.TokenKey != "":
		return "has a back face that carries a catalog identity — the key is the front's, with a face suffix"
	case len(b.Card.ManaAbilities) > 0 || len(b.Card.ActivatedAbilities) > 0:
		return "has a back face that carries abilities on the instance — declare them in the slots"
	case b.hasAbilities() && b.Text == "":
		return "has a back face with abilities but no printed text"
	case t.Card.Layout != "" || len(t.Card.Faces) > 0 || t.Card.ActiveFace != 0:
		// tokenFromCatalog builds these from the two templates.
		return "spells its own Layout/Faces — tokenFromCatalog builds them from Back"
	}
	return ""
}

// hasAbilities reports whether the template declares any ability slot.
func (t TokenTemplate) hasAbilities() bool {
	return len(t.Mana) > 0 || len(t.Activated) > 0 || len(t.Triggered) > 0 ||
		len(t.Static) > 0 || len(t.Replacements) > 0 || len(t.CostModifiers) > 0 || len(t.BlockRules) > 0 || len(t.AttackLimits) > 0
}

// tokenBackKey is the catalog key of a double-faced token's back face:
// the token key with the "#<face>" suffix game.CatalogKey appends for a
// turned-over token (ADR 0185).
func tokenBackKey(slug string) string { return game.TokenKey(slug) + "#1" }

// tokenFace is one face of a double-faced token as game.Face data: the
// printed characteristics SetFace materialises when that face is up,
// and the printed text the hover overlay shows for a face with no
// printing behind it.
func tokenFace(t TokenTemplate) game.Face {
	return game.Face{
		Name:              t.Card.Name,
		TypeLine:          t.Card.TypeLine,
		ManaCost:          t.Card.ManaCost,
		Colors:            append([]string(nil), t.Card.Colors...),
		Power:             t.Card.Power,
		Toughness:         t.Card.Toughness,
		VariableToughness: t.Card.VariableToughness,
		OracleText:        t.Text,
		Keywords:          append([]string(nil), t.Card.Keywords...),
	}
}

func init() {
	for _, build := range TokenTemplates {
		t := build()
		if why := CheckTokenTemplate(t); why != "" {
			panic(fmt.Sprintf("effects: token template %q %s", t.Slug, why))
		}
		key := game.TokenKey(t.Slug)
		if _, taken := Defs[key]; taken {
			panic(fmt.Sprintf("effects: two token templates claim %q", key))
		}
		for i, ab := range t.Activated {
			CheckActivatedAnswers(t.Slug+" token", fmt.Sprintf("activated ability %d", i), ab, false)
		}
		for i, m := range t.Mana {
			CheckManaAnswers(t.Slug+" token", fmt.Sprintf("mana ability %d", i), m)
		}
		FileDef(key, BuildTokenDef(t))
		if b := t.Back; b != nil && b.hasAbilities() {
			for i, ab := range b.Activated {
				CheckActivatedAnswers(t.Slug+" token back face", fmt.Sprintf("activated ability %d", i), ab, false)
			}
			for i, m := range b.Mana {
				CheckManaAnswers(t.Slug+" token back face", fmt.Sprintf("mana ability %d", i), m)
			}
			backKey := tokenBackKey(t.Slug)
			if _, taken := Defs[backKey]; taken {
				panic(fmt.Sprintf("effects: two token templates claim %q", backKey))
			}
			FileDef(backKey, BuildTokenDef(*b))
		}
		CheckGrants(t.Slug, t.Grants)
		for _, gr := range t.Grants {
			FileDef(game.GrantKey(gr.Key), BuildGrantDef(gr))
		}
		TokenTemplatesBySlug[t.Slug] = build
	}
}

// tokenFromCatalog returns a registered token's template: the printed
// fields, with the abilities left in the catalog and the key that
// finds them stamped on.
//
// It takes the BUILDER rather than a slug, which is what keeps a
// token template free to name another token (the Goblin Shaman makes
// a Treasure) without the package-variable cycle tokenTemplate.Slug
// describes. The builder is the same value the list registers, so
// there is no second spelling of the slug to get wrong.
func TokenFromCatalog(build tokenTemplateBuilder) game.Card {
	t := build()
	c := t.Card
	c.TokenKey = game.TokenKey(t.Slug)
	if t.Back != nil {
		// CR 111.10i, CR 712: a double-faced token has a front and a
		// back face and enters with the front up (ADR 0185). The flat
		// fields above ARE the front, so Faces[0] and the card agree
		// by construction.
		c.Layout = game.LayoutTransform
		c.Faces = []game.Face{tokenFace(t), tokenFace(*t.Back)}
		c.ActiveFace = 0
	}
	return c
}
