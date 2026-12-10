package effects

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// spellbooks.go — "draft a card from <card>'s spellbook" and "conjure a
// card … from <card>'s spellbook" (S7-18, #6479; owner answer Q3 of
// s82/GAP7PLAN.md, 2026-12-02).
//
// A spellbook is an Alchemy card's fixed list of other cards. The lists
// are published by Wizards (each Alchemy card image gallery prints them)
// but are not in the Scryfall bulk data: `all_parts` is empty on every
// spellbook card. The owner's answer (Q3 (a)) is to check in the NAMES
// only, transcribed from those published lists; every card's data still
// comes from Scryfall, through the printed records conjure already builds
// its cards from (spellbook_cards.go beside conjurable_cards.go, held to
// the dump by TestConjurableRecordsMatchTheDump). Each name must also be
// a catalog card (TestEverySpellbookCardIsACatalogCard), or the card
// drafted would do nothing.
//
// The Comprehensive Rules do not define drafting from a spellbook (it is
// an Arena keyword action, like conjure); the cards' reminder text and
// Arena's rules for it do: three different cards are chosen at random
// from the spellbook, the player picks one of them, and it is conjured
// (a new card, not a token) into the named zone — the hand unless the
// card says otherwise.
//
// # Shape
//
// Data and keys only, nothing reachable from Game: the lists are a
// package-level map here, the three random names come from the keyed pick
// stream (Game.ConjureRandomNameForEffect, so a restore replays them),
// the pick is an ordinary keyed option pick (option_pick_keyed.go) whose
// prompt carries the offered names and the destination as words, and the
// chosen card is conjured through game.ConjureForEffect with the card's
// own keyed tail as its Then. A table waiting on a draft is a restore
// point. No wire change: an option's Label is the card name.

// spellbooks maps a spellbook's owner (the card whose text names it) to
// its cards, by name, in the published order. A double-faced card is
// named by its full name, as its conjurable record is. Add an owner when
// its card is built; never change a published list without a source.
var spellbooks = map[string][]string{
	// Adaptive Armorer: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Adaptive+Armorer%22&unique=cards&order=name
	"Adaptive Armorer": {
		"Amorphous Axe", "Citizen's Crowbar", "Cloudsteel Kirin", "Conqueror's Flail",
		"Fireshrieker", "Fishing Pole", "Krovod Haunch", "Leech Gauntlet",
		"Lion Sash", "Mace of the Valiant", "Maul of the Skyclaves", "Shield of the Realm",
		"Sigiled Sword of Valeron", "Thran Power Suit", "Thunder Lasso",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Arms+Scavenger%22&unique=cards&order=name
	"Arms Scavenger": {
		"Boots of Speed", "Ceremonial Knife", "Cliffhaven Kitesail", "Colossus Hammer",
		"Dueling Rapier", "Goldvein Pick", "Jousting Lance", "Mask of Immolation",
		"Mirror Shield", "Relic Axe", "Rogue's Gloves", "Scavenged Blade",
		"Shield of the Realm", "Spare Dagger", "Tormentor's Helm",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Big+Spender%22&unique=cards&order=name
	"Big Spender": {
		"Arcane Encyclopedia", "Daredevil Dragster", "Diamond Mare", "Filigree Familiar",
		"Fountain of Renewal", "Gilded Lotus", "Golden Egg", "Guild Globe",
		"Heraldic Banner", "Honored Heirloom", "Key to the City", "Prophetic Prism",
		"Stuffed Bear", "Treasure Vault", "Zephyr Boots",
	},
	"Bladehold Cleaver": {
		"Accorder Paladin", "Ardent Recruit", "Auriok Sunchaser", "Barbed Batterfist",
		"Blade-Tribe Berserkers", "Bladehold War-Whip", "Dragonwing Glider", "Goblin Gaveleer",
		"Hero of Bladehold", "Hero of Oxid Ridge", "Jor Kadeen, the Prevailer", "Mirran Crusader",
		"Oxidda Finisher", "Oxidda Scrapmelter", "Sunspear Shikari",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Blood+Age+Muster%22&unique=cards&order=name
	"Blood Age Muster": {
		"Blood Age General", "Charging Strifeknight", "Fuming Effigy", "Pillardrop Warden",
		"Spirit Mascot", "Stonebinder's Familiar", "Stonebound Mentor", "Stone Docent",
		"Stonerise Spirit", "Summoned Dromedary",
	},
	"Boseiju Pathlighter": {
		"Bonders' Enclave", "Boseiju, Who Endures", "Emergence Zone", "Field of Ruin",
		"Gingerbread Cabin", "Hall of Oracles", "Khalni Garden", "Memorial to Unity",
		"Mobilized District", "Radiant Fountain", "Roadside Reliquary", "Scavenger Grounds",
		"Secluded Courtyard", "Thriving Grove", "Treasure Vault",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Brazen+Boarding%22&unique=cards&order=name
	"Brazen Boarding": {
		"Admiral Beckett Brass", "Corsair Captain", "Spyglass Siren", "Staunch Crewmate",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Break+Expectations%22&unique=cards&order=name
	"Break Expectations": {
		"Colossal Plow", "Fifty Feet of Rope", "Gingerbrute", "Leather Armor",
		"Magistrate's Scepter", "Millstone", "Orazca Relic", "Pyre of Heroes",
		"Raiders' Karve", "Relic Amulet", "Replicating Ring", "Spiked Pit Trap",
		"Treasure Chest", "Weapon Rack", "Whirlermaker",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Brood+Astronomer%22&unique=cards&order=name
	"Brood Astronomer": {
		"Adagia, Windswept Bastion", "Evendo, Waking Haven", "Kavaron, Memorial World", "Susur Secundi, Void Altar",
		"Uthros, Titanic Godcore",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Celestial+Vault%22&unique=cards&order=name
	"Celestial Vault": {
		"Angel of Destiny", "Angel of Invention", "Angel of Sanctions", "Angel of Vitality",
		"Emancipation Angel", "Enduring Angel", "Resplendent Angel", "Resplendent Marshal",
		"Righteous Valkyrie", "Segovian Angel", "Serra Angel", "Sigardian Savior",
		"Stalwart Valkyrie", "Valkyrie Harbinger", "Youthful Valkyrie",
	},
	// Charged Conjuration: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Charged+Conjuration%22&unique=cards&order=name
	"Charged Conjuration": {
		"Empty the Warrens", "Galvanic Relay", "Grapeshot",
	},
	"Contagion Dispenser": {
		"Bloom Hulk", "Cankerbloom", "Contagion Clasp", "Contagion Engine",
		"Contentious Plan", "Evolution Sage", "Flux Channeler", "Inexorable Tide",
		"Merfolk Skydiver", "Pollenbright Druid", "Roalesk, Apex Hybrid", "Smell Fear",
		"Sword of Truth and Justice", "Tezzeret's Gambit", "Thrummingbird",
	},
	"Cursebound Witch": {
		"Black Cat", "Bloodhunter Bat", "Cauldron Familiar", "Cruel Reality",
		"Curse of Leeches", "Expanded Anatomy", "Sorcerer's Broom", "Torment of Scarabs",
		"Trespasser's Curse", "Unwilling Ingredient", "Witch's Cauldron", "Witch's Cottage",
		"Witch's Familiar", "Witch's Oven", "Witch's Vengeance",
	},
	// Darigaaz, Shivan Champion: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Darigaaz%2C+Shivan+Champion%22&unique=cards&order=name
	"Darigaaz, Shivan Champion": {
		"Black Dragon", "Bone Dragon", "Demanding Dragon", "Immersturm Predator",
		"Leyline Tyrant", "Manaform Hellkite", "Moonveil Regent", "Red Dragon",
		"Shivan Dragon", "Skarrgan Hellkite", "Skyship Stalker", "Terror of the Peaks",
		"Thunderbreak Regent",
	},
	// Dazzling Flameweaver: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Dazzling+Flameweaver%22&unique=cards&order=name
	"Dazzling Flameweaver": {
		"Blade Juggler", "Body Count", "Dead Revels", "Drill Bit",
		"Hackrobat", "Light Up the Stage", "Rafter Demon", "Rix Maadi Reveler",
		"Skewer the Critics", "Spawn of Mayhem", "Spikewheel Acrobat",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Dragon+Typhoon%22&unique=cards&order=name
	"Dragon Typhoon": {
		"Boltwing Marauder", "Caldera Pyremaw", "Magmatic Hellkite", "Neriv, Heart of the Storm",
		"Stormscale Scion", "Thunderbreak Regent", "Thundermane Dragon",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Dragonweave+Tapestry%22&unique=cards&order=name
	"Dragonweave Tapestry": {
		"Disruptive Stormbrood", "Purging Stormbrood", "Runescale Stormbrood", "Twinmaw Stormbrood",
		"Whirlwing Stormbrood",
	},
	"Emmara, Voice of the Conclave": {
		"Ancient Imperiosaur", "Conclave Tribunal", "Knight-Errant of Eos", "Loxodon Restorer",
		"March of the Multitudes", "Nissa's Expedition", "Overwhelm", "Triplicate Spirits",
		"Venerated Loxodon",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Eumidian+Lifeseed%22&unique=cards&order=name
	"Eumidian Lifeseed": {
		"Adagia, Windswept Bastion", "Blast Zone", "Cascading Cataracts", "Contested War Zone",
		"Deserted Temple", "Dust Bowl", "Evendo, Waking Haven", "Kavaron, Memorial World",
		"Mutavault", "Nesting Grounds", "Plaza of Heroes", "Sunken Citadel",
		"Susur Secundi, Void Altar", "Terrain Generator", "Uthros, Titanic Godcore",
	},
	"Experimental Pilot": {
		"Bomat Bazaar Barge", "Cultivator's Caravan", "Daredevil Dragster", "Demolition Stomper",
		"Futurist Sentinel", "High-Speed Hoverbike", "Mechtitan Core", "Mindlink Mech",
		"Mobile Garrison", "Ovalchase Dragster", "Raiders' Karve", "Reckoner Bankbuster",
		"Silent Submersible", "Thundering Chariot", "Untethered Express",
	},
	"Faithful Disciple": {
		"All That Glitters", "Angelic Exaltation", "Angelic Gift", "Anointed Procession",
		"Authority of the Consuls", "Banishing Light", "Cathars' Crusade", "Cleric Class",
		"Divine Visitation", "Duelist's Heritage", "Gauntlets of Light", "Glorious Anthem",
		"Sigil of the Empty Throne", "Spectral Steel", "Teleportation Circle",
	},
	// Follow the Tracks: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Follow+the+Tracks%22&unique=cards&order=name
	"Follow the Tracks": {
		"Gate of the Black Dragon", "Gate to Manorborn", "Gate to Seatower", "Gate to the Citadel",
		"Gate to Tumbledown",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Garruk%2C+Wrath+of+the+Wilds%22&unique=cards&order=name
	"Garruk, Wrath of the Wilds": {
		"Barkhide Troll", "Dawntreader Elk", "Dire Wolf Prowler", "Ferocious Pup",
		"Mosscoat Goriak", "Murasa Rootgrazer", "Nessian Hornbeetle", "Pestilent Wolf",
		"Scurrid Colony", "Sylvan Brushstrider", "Territorial Scythecat", "Trufflesnout",
		"Underdark Basilisk", "Wary Okapi",
	},
	// Giant Secrets (S9-23, #6479; owner answer Q3 (a)): Wizards' Alchemy: Eldraine
	// card image gallery, "Spellbooks" > "Giant Secrets" (s82/data/spellbooks_s9_23.json
	// on work/s82-cards, lead fetch 2026-12-07),
	// https://magic.wizards.com/en/news/mtg-arena/alchemy-eldraine-card-image-gallery
	// The book Stormkeld Curator's adventure, Giant Secrets, names.
	"Giant Secrets": {
		"All That Glitters", "Ethereal Armor", "Curiosity", "Staggering Insight",
		"On Serra's Wings", "Curator's Ward", "Celestial Mantle", "Metamorphic Alteration",
		"Aether Tunnel", "Face of Divinity", "Rousing Read", "Take Flight",
		"Knightly Valor",
	},
	// Glimmer Hoarder: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Glimmer+Hoarder%22&unique=cards&order=name
	"Glimmer Hoarder": {
		"Angel of Suffering", "Balemurk Leech", "Chitinous Crawler", "Defiler of Flesh",
		"Gravebreaker Lamia", "Mindwrack Harpy", "Puppet Raiser", "Starving Revenant",
	},
	// Goblin Influx Array: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Goblin+Influx+Array%22&unique=cards&order=name
	"Goblin Influx Array": {
		"Battle Cry Goblin", "Beetleback Chief", "Brash Taunter", "Ember Hauler",
		"Fanatical Firebrand", "Goblin Arsonist", "Goblin Chieftain", "Goblin Instigator",
		"Goblin Trashmaster", "Goblin Warchief", "Legion Warboss", "Reckless Ringleader",
		"Relic Robber", "Skirk Prospector", "Wily Goblin",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Hinterland+Chef%22&unique=cards&order=name
	"Hinterland Chef": {
		"Almighty Brushwagg", "Brushstrider", "Deathbonnet Sprout", "Frilled Sandwalla",
		"Gilded Goose", "Highland Game", "Ironshell Beetle", "Kazandu Nectarpot",
		"Lotus Cobra", "Moldgraf Millipede", "Moss Viper", "Nessian Hornbeetle",
		"Scurrid Colony", "Spore Crawler", "Territorial Boar",
	},
	"Imperial Blademaster": {
		"Adamant Will", "Akki Ronin", "Ancestral Katana", "Asari Captain",
		"Eater of Virtue", "Eiganjo Exemplar", "Eiganjo Uprising", "Heiko Yamazaki, the General",
		"Imperial Subduer", "Norika Yamazaki, the Poet", "Peerless Samurai", "Reinforced Ronin",
		"Selfless Samurai", "Sunblade Samurai", "Tempered in Solitude",
	},
	"Ishkanah, Broodmother": {
		"Arachnoform", "Brood Weaver", "Drider", "Glowstone Recluse",
		"Gnottvold Recluse", "Hatchery Spider", "Mammoth Spider", "Netcaster Spider",
		"Prey Upon", "Sentinel Spider", "Snarespinner", "Spider Spawning",
		"Spidery Grasp", "Sporecap Spider", "Twin-Silk Spider",
	},
	// Kayla's Kindling: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Kayla%27s+Kindling%22&unique=cards&order=name
	"Kayla's Kindling": {
		"Abrade", "Banefire", "Cleansing Wildfire", "Crackle with Power",
		"Dualcaster Mage", "Electrodominance", "Explosive Singularity", "Guttersnipe",
		"Lightning Bolt", "Seasoned Pyromancer", "Siege-Gang Commander", "Terror of the Peaks",
		"Unexpected Windfall", "Volcanic Fallout", "Young Pyromancer",
	},
	"Key to the Archive": {
		"Approach of the Second Sun", "Claim the Firstborn", "Counterspell", "Day of Judgment",
		"Demonic Tutor", "Despark", "Doom Blade", "Electrolyze",
		"Growth Spiral", "Krosan Grip", "Lightning Bolt", "Lightning Helix",
		"Putrefy", "Regrowth", "Time Warp",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Loose+in+the+Park%22&unique=cards&order=name
	"Loose in the Park": {
		"Bristling Boar", "Enraged Ceratok", "Exuberant Wolfbear", "Gaea's Protector",
		"Master Symmetrist", "Ornery Dilophosaur", "Overgrown Armasaur", "Predatory Wurm",
		"Prized Unicorn", "Sabertooth Mauler", "Spike-Tailed Ceratops", "Spore Crawler",
		"Thrashing Brontodon", "Wardscale Crocodile", "World Shaper",
	},
	"March Toward Perfection": {
		"Archfiend of the Dross", "Bilious Skulldweller", "Diminished Returner", "Entomber Exarch",
		"Myr Convert", "Phyrexian Fleshgorger", "Phyrexian Gargantua", "Phyrexian Obliterator",
		"Phyrexian Rager", "Phyrexian Revoker", "Scrapwork Rager", "Soulless Jailer",
		"Toxic Abomination", "Vault Skirge", "Zenith Chronicler",
	},
	// Masterpiece Vault: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Masterpiece+Vault%22&unique=cards&order=name
	"Masterpiece Vault": {
		"Champion's Helm", "Lightning Greaves", "Sword of Body and Mind", "Sword of Feast and Famine",
		"Sword of Fire and Ice", "Sword of Light and Shadow", "Sword of War and Peace",
	},
	// Oyaminartok, Polar Werebear: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Oyaminartok%2C+Polar+Werebear%22&unique=cards&order=name
	"Oyaminartok, Polar Werebear": {
		"Archipelagore", "Junk Winder", "Moat Piranhas", "Mystic Skyfish",
		"Nadir Kraken", "Nezahal, Primal Tide", "Pouncing Shoreshark", "Pursued Whale",
		"Riptide Turtle", "Ruin Crab", "Sea-Dasher Octopus", "Sigiled Starfish",
		"Spined Megalodon", "Stinging Lionfish", "Voracious Greatshark",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Paradigm+Shifter%22&unique=cards&order=name
	"Paradigm Shifter": {
		"Decorum Dissertation", "Echocasting Symposium", "Germination Practicum", "Improvisation Capstone",
		"Restoration Seminar",
	},
	// Protean War Engine: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Protean+War+Engine%22&unique=cards&order=name
	"Protean War Engine": {
		"Benalish Marshal", "Blade Historian", "Captivating Crew", "Duelcraft Trainer",
		"Falconer Adept", "Manaform Hellkite", "Moonveil Regent", "Ogre Battledriver",
		"Resplendent Angel", "Seraph of Dawn", "Serra Angel", "Serra Paragon",
		"Skyship Stalker", "Star-Crowned Stag", "Steel-Plume Marshal",
	},
	// Raddic, Tal Zealot: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Raddic%2C+Tal+Zealot%22&unique=cards&order=name
	"Raddic, Tal Zealot": {
		"Acclaimed Contender", "Benalish Marshal", "Blacklance Paragon", "Cavalier of Dawn",
		"Cavalier of Night", "Dauntless Bodyguard", "Guardian of Faith", "History of Benalia",
		"Knight of the Ebon Legion", "Midnight Reaper", "Murderous Rider", "Order of Midnight",
		"Smitten Swordmaster", "The Circle of Loyalty", "Valiant Knight",
	},
	// Razor Demon: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Razor+Demon%22&unique=cards&order=name
	"Razor Demon": {
		"Demonic Bargain", "Demonic Pact", "Ever After",
	},
	// Recruit Instructor: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Recruit+Instructor%22&unique=cards&order=name
	"Recruit Instructor": {
		"Angelfire Ignition", "Barge In", "Become Brutes", "Boon of Safety",
		"Cheeky House-Mouse", "Crumb and Get It", "Defiant Strike", "Embercleave",
		"Feather of Flight", "Mabel's Mettle", "Might of the Meek", "Moment of Heroism",
		"Unleash Fury", "War Squeak",
	},
	"Relics of the Rubblebelt": {
		"Azorius Signet", "Boros Signet", "Dimir Signet", "Golgari Signet", "Gruul Signet",
		"Izzet Signet", "Orzhov Signet", "Rakdos Signet", "Selesnya Signet", "Simic Signet",
	},
	"Saint Elenda": {
		"Faith's Fetters", "Inspiring Cleric", "Invoke the Divine", "Ritual of Rejuvenation",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Scalespeaker+Shepherd%22&unique=cards&order=name
	"Scalespeaker Shepherd": {
		"Ancient Imperiosaur", "Burning Sun's Avatar", "Carnage Tyrant", "Charging Monstrosaur",
		"Etali, Primal Conqueror", "Ghalta, Primal Hunger", "Gishath, Sun's Avatar", "Quartzwood Crasher",
		"Regisaur Alpha", "Ripjaw Raptor", "Shifting Ceratops", "Territorial Allosaurus",
		"Tranquil Frillback", "Verdant Sun's Avatar", "Zacama, Primal Calamity",
	},
	// Skywriter Djinn: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Skywriter+Djinn%22&unique=cards&order=name
	"Skywriter Djinn": {
		"Befuddle", "Bury in Books", "Choking Tethers", "Contentious Plan",
		"Flood of Recollection", "Ghostform", "Hampering Snare", "Hard Evidence",
		"Keep Safe", "Majestic Metamorphosis", "See the Truth", "Startle",
		"Stifle", "Suit Up", "Teferi's Time Twist",
	},
	"Slayer's Bounty": {
		"Bound in Gold", "Bounty Agent", "Bring to Trial", "Collar the Culprit",
		"Compulsory Rest", "Expel", "Fairgrounds Warden", "Glass Casket",
		"Iron Verdict", "Luminous Bonds", "Outflank", "Raise the Alarm",
		"Reprobation", "Seal Away", "Summary Judgment",
	},
	// Slimefoot, Thallid Transplant: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Slimefoot%2C+Thallid+Transplant%22&unique=cards&order=name
	"Slimefoot, Thallid Transplant": {
		"Deathbloom Thallid", "Deathbonnet Sprout", "Fungal Plots", "Rhizome Lurcher",
		"Saproling Migration", "Spore Crawler", "Sporecrown Thallid", "Sporemound",
		"Spore Swarm", "Swarm Shambler", "Thallid Omnivore", "Thallid Soothsayer",
		"Verdant Embrace", "Verdant Force", "Yavimaya Sapherd",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Sliver+Weftwinder%22&unique=cards&order=name
	"Sliver Weftwinder": {
		"Belligerent Sliver", "Bladeback Sliver", "Blur Sliver", "Bonescythe Sliver",
		"Cleaving Sliver", "Cloudshredder Sliver", "Diffusion Sliver", "Dregscape Sliver",
		"Enduring Sliver", "First Sliver's Chosen", "Hollowhead Sliver", "Lancer Sliver",
		"Lavabelly Sliver", "Leeching Sliver", "Manaweft Sliver", "Predatory Sliver",
		"Scuttling Sliver", "Sentinel Sliver", "Sliver Hivelord", "Spiteful Sliver",
		"Steelform Sliver", "Striking Sliver", "Tempered Sliver", "The First Sliver",
	},
	// Support Skyforge: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Support+Skyforge%22&unique=cards&order=name
	"Support Skyforge": {
		"Aethersphere Harvester", "Air Response Unit", "Heart of Kiran", "High-Speed Hoverbike",
		"Hulldrifter", "Sky Skiff", "Skysovereign, Consul Flagship", "Smuggler's Copter",
	},
	"Tajic, Legion's Valor": {
		"Aurelia, the Law Above", "Boros Recruit", "Skyknight Legionnaire", "Spark Trooper",
		"Swiftblade Vindicator",
	},
	// The Hourglass Coven: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22The+Hourglass+Coven%22&unique=cards&order=name
	"The Hourglass Coven": {
		"Hag of Ceaseless Torment", "Hag of Dark Duress", "Hag of Death's Legion", "Hag of Inner Weakness",
		"Hag of Mage's Doom", "Hag of Noxious Nightmares", "Hag of Scoured Thoughts", "Hag of Syphoned Breath",
		"Hag of Twisted Visions",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22The+Mystical+Archive%22&unique=cards&order=name
	"The Mystical Archive": {
		"Abrade", "Ad Nauseam", "Armageddon", "Berserk",
		"Big Score", "Bulk Up", "Crackle with Power", "Deduce",
		"Disdainful Stroke", "Empty the Warrens", "Force of Will", "Giant Growth",
		"Hop to It", "Knockout Maneuver", "Pick Your Poison", "Pongify",
		"Prismatic Ending", "Reprieve", "Requisition Raid", "Shamanic Revelation",
		"Sheoldred's Edict", "Smallpox", "Stargaze", "Stock Up",
		"Zombify",
	},
	// Three Pigs (S8-26, #6479; owner answer Q3 (a)): the spellbook that
	// Drover of the Swine, Porcine Portent and Swine Rebellion name (Alchemy:
	// Eldraine, 2023). It is named for itself, not for a card, since three
	// cards share it. Its three cards are the set's three Boars, the Arena
	// spellbook-only cards First, Second and Third Little Pig (Scryfall
	// prints them in ywoe as the spellbook's cards; secondary sources: the
	// Wizards Alchemy: Eldraine card image gallery, mtgazone's
	// drover-of-the-swines-spellbook page and the mtg.wiki Spellbook table,
	// which records it as the smallest spellbook, three cards). Swine
	// Rebellion's "three or more Boars with different names ... conjure each
	// card" reads the same three.
	"Three Pigs": {
		"First Little Pig", "Second Little Pig", "Third Little Pig",
	},
	// Thoughtsteal Sprites: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Thoughtsteal+Sprites%22&unique=cards&order=name
	"Thoughtsteal Sprites": {
		"Bitterblossom", "Brazen Borrower", "Faebloom Trick", "Faerie Fencing",
		"Faerie Mastermind", "Flitterwing Nuisance", "Glen Elendra Guardian", "High Fae Prankster",
		"Hypnotic Sprite", "Likeness Looter", "Pestermite", "Picklock Prankster",
		"Spell Stutter", "Vendilion Clique", "Voracious Tome-Skimmer",
	},
	"Tibalt, Wicked Tormentor": {
		"Brimstone Vandal", "Chained Brute", "Charmbreaker Devils", "Devil's Play",
		"Festival Crasher", "Forge Devil", "Frenzied Devils", "Havoc Jester",
		"Hellrider", "Hobblefiend", "Pitchburn Devils", "Sin Prodder",
		"Spiteful Prankster", "Tibalt's Rager", "Torch Fiend",
	},
	"Tireless Angler": {
		"Archipelagore", "Fleet Swallower", "Moat Piranhas", "Mystic Skyfish",
		"Nadir Kraken", "Pouncing Shoreshark", "Riptide Turtle", "Ruin Crab",
		"Sea-Dasher Octopus", "Serpent of Yawning Depths", "Sigiled Starfish", "Spined Megalodon",
		"Stinging Lionfish", "Voracious Greatshark", "Wormhole Serpent",
	},
	// Tome of Gadwick (S9-23, #6479; owner answer Q3 (a)): Wizards' Alchemy: Eldraine
	// card image gallery, "Spellbooks" > "Tome of Gadwick" (s82/data/spellbooks_s9_23.json
	// on work/s82-cards, lead fetch 2026-12-07),
	// https://magic.wizards.com/en/news/mtg-arena/alchemy-eldraine-card-image-gallery
	// Its cards are cantrips.
	"Tome of Gadwick": {
		"Preordain", "Ponder", "Opt", "Consider", "Serum Visions", "Brainstorm",
		"Thought Scour", "Sleight of Hand", "Peek", "Quicken", "Obsessive Search",
		"Piece It Together",
	},
	// Tome of the Infinite: Scryfall search of the published list,
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Tome+of+the+Infinite%22&unique=cards&order=name
	"Tome of the Infinite": {
		"Assault Strobe", "Dark Ritual", "Duress", "Fog",
		"Force Spike", "Giant Growth", "Lightning Bolt", "Light of Hope",
		"Ponder", "Swords to Plowshares",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Volatile+Orbit%22&unique=cards&order=name
	"Volatile Orbit": {
		"Adagia, Windswept Bastion", "Evendo, Waking Haven", "Kavaron, Memorial World", "Susur Secundi, Void Altar",
		"Uthros, Titanic Godcore",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Vv%27viza%2C+Orbital+Overseer%22&unique=cards&order=name
	"Vv'viza, Orbital Overseer": {
		"Adagia, Windswept Bastion", "Evendo, Waking Haven", "Kavaron, Memorial World", "Susur Secundi, Void Altar",
		"Uthros, Titanic Godcore",
	},
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Xander%27s+Wake%22&unique=cards&order=name
	"Xander's Wake": {
		"Acquisitions Expert", "Asylum Visitor", "Blade Juggler", "Bloodthirsty Aerialist",
		"Boneclad Necromancer", "Hoard Robber", "Malakir Blood-Priest", "Malakir Cullblade",
		"Morbid Opportunist", "Slaughter Specialist", "Tavern Swindler", "Thieves' Guild Enforcer",
		"Tithebearer Giant", "Vengeful Warchief", "Yuan-Ti Fang-Blade",
	},
	// S82 GAP8 seam S8-34 (#6479; owner answer Q16 of s82/GAP8PLAN.md):
	// names transcribed from the Wizards card image galleries cited in
	// s82/data/q16_digital_definitions.json; every card's data still comes
	// from Scryfall (spellbook_cards_s8_34.go).
	// Alchemy: New Capenna card image gallery, "Bind to Secrecy's
	// spellbook includes the following cards:"
	// https://magic.wizards.com/en/news/card-image-gallery/alchemy-new-capenna-card-image-gallery
	"Bind to Secrecy": {
		"Reassembling Skeleton", "Unmarked Grave", "Strategic Planning", "Corpse Churn",
		"Corpse Hauler", "Durable Coilbug", "Necrotic Wound", "Obsessive Stitcher",
		"Gorging Vulture", "Liliana's Elite", "Courier Bat", "Locked in the Cemetery",
		"Fear of Death", "Naga Oracle", "Wonder",
	},
	// Alchemy: Innistrad card image gallery, "Ominous Traveler's
	// spellbook includes the following cards:" (a double-faced card
	// by its front face, the name its record is filed under).
	// https://magic.wizards.com/en/news/card-image-gallery/alchemy-innistrad
	"Ominous Traveler": {
		"Dominating Vampire", "Vampire Socialite", "Stromkirk Bloodthief", "Falkenrath Pit Fighter",
		"Wolfkin Outcast", "Howlpack Piper", "Tovolar, Dire Overlord", "Patrician Geist",
		"Shipwreck Sifters", "Steelclad Spirit", "Heron-Blessed Geist", "Archghoul of Thraben",
		"Champion of the Perished", "Headless Rider", "Bladestitched Skaab",
	},
	// Remnants of Beleren (S82 GAP10 batch j001; checked in on work/s82-cards
	// as s82/spellbooks.json, batch f209):
	// https://api.scryfall.com/cards/search?q=spellbook%3A%22Remnants+of+Beleren%22&unique=cards&order=name
	"Remnants of Beleren": {
		"Jace, Arcane Strategist", "Jace, Architect of Thought", "Jace Beleren", "Jace, Ingenious Mind-Mage",
		"Jace, Memory Adept", "Jace, Mirror Mage", "Jace, Reality Sculptor", "Jace Reawakened",
		"Jace, the Living Guildpact", "Jace, the Mind Sculptor", "Jace, the Perfected Mind", "Jace, Unraveler of Secrets",
		"Jace, Vryn's Prodigy", "Jace, Wielder of Mysteries", "The Theorist, Jace Beleren",
	},
}

// SpellbookDraftSize is how many cards a draft offers: "three random
// cards from the spellbook; you choose one".
const SpellbookDraftSize = 3

// Spellbook is the named owner's spellbook, a fresh copy; nil when no
// list is checked in.
func Spellbook(owner string) []string {
	return slices.Clone(spellbooks[owner])
}

// SpellbookOwners lists every owner with a checked-in spellbook, sorted.
func SpellbookOwners() []string {
	out := make([]string, 0, len(spellbooks))
	for k := range spellbooks {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// CheckSpellbook is the boot guard for a card that names a spellbook:
// the list must be checked in, and every name in it must have a printed
// record to conjure from. It returns owner, so a card writes
// `Book: CheckSpellbook("Cursebound Witch")`.
func CheckSpellbook(owner string) string {
	registerConjurables()
	names, ok := spellbooks[owner]
	if !ok || len(names) == 0 {
		panic(fmt.Sprintf("effects: no spellbook is checked in for %q (spellbooks.go)", owner))
	}
	for _, n := range names {
		if _, ok := game.ConjurableTemplate(n); !ok {
			panic(fmt.Sprintf("effects: %s's spellbook names %q, which has no printed record (spellbook_cards.go)", owner, n))
		}
	}
	return owner
}

// DraftFromSpellbook is "draft a card from <Book>'s spellbook": three
// different cards are chosen at random from the list, the drafting player
// picks one, and that card is conjured into Zone (the hand when zero).
// Tapped enters a battlefield draft tapped. ThenTail, when set, runs once
// the card has landed, with its ID as the outcome's only ID ("then exile
// it", "it perpetually becomes …", "then discard a card"), as a keyed tail
// carrying the effect's controller and source.
type DraftFromSpellbook struct {
	Book     string
	Zone     game.ZoneKind
	Tapped   bool
	ThenTail game.TailRef
	// Carry and N ride on the ThenTail's KeyedTail, for a tail that needs
	// more than the card it is handed (Relics of the Rubblebelt's second
	// draft carries the first card).
	Carry []uuid.UUID
	N     int
	// Asked carries the resolving item with the tail, for a tail that
	// queues a reflexive trigger ("When an Equipment enters this way,
	// attach it to up to one target creature you control").
	Asked bool
	// Player drafts, when it is not the effect's controller ("that player
	// drafts a card from Break Expectations's spellbook"): they pick the
	// card and own it. Zero is the controller.
	Player uuid.UUID
	// Reveal reveals a card drafted into a hand ("and reveals it").
	Reveal bool
}

func (d DraftFromSpellbook) Apply(ctx *Context) error {
	var then game.KeyedTail
	if d.ThenTail != (game.TailRef{}) {
		then = ctx.Tail(d.ThenTail)
		if d.Asked {
			then = ctx.ItemTail(d.ThenTail)
		}
		then.Carry = slices.Clone(d.Carry)
		then.N = d.N
	}
	who := d.Player
	if who == uuid.Nil {
		who = ctx.Controller()
	}
	names := DrawFromSpellbookFor(ctx, who, d.Book, SpellbookDraftSize)
	return offerSpellbookCards(ctx, who, "Draft a card from "+d.Book+"'s spellbook", names, spellbookEntry{Zone: d.Zone, Tapped: d.Tapped, Reveal: d.Reveal}, then)
}

// ConjureFromSpellbookOfYourChoice is "conjure a card of your choice from
// <Book>'s spellbook into <Zone>" (Saint Elenda): the whole list is
// offered, the controller picks one, and it is conjured. ThenTail as for
// DraftFromSpellbook. Tapped and CounterKind/CounterN are for a battlefield
// conjure ("onto the battlefield tapped with eight charge counters on it").
type ConjureFromSpellbookOfYourChoice struct {
	Book        string
	Zone        game.ZoneKind
	Tapped      bool
	CounterKind string
	CounterN    int
	ThenTail    game.TailRef
	// Carry rides on the ThenTail's KeyedTail, for a second conjure that
	// carries the first card (Swine Rebellion's "two cards of your choice
	// ..., then put one of them onto the battlefield").
	Carry []uuid.UUID
}

func (c ConjureFromSpellbookOfYourChoice) Apply(ctx *Context) error {
	var then game.KeyedTail
	if c.ThenTail != (game.TailRef{}) {
		then = ctx.Tail(c.ThenTail)
		then.Carry = slices.Clone(c.Carry)
	}
	return offerSpellbookCards(ctx, ctx.Controller(), "Conjure a card of your choice from "+c.Book+"'s spellbook", Spellbook(c.Book),
		spellbookEntry{Zone: c.Zone, Tapped: c.Tapped, CounterKind: c.CounterKind, CounterN: c.CounterN}, then)
}

// SpellbookCardsWithManaValue lists the cards of `owner`'s spellbook whose
// mana value is mv, read from their printed records ("a card with mana
// value N from Tajic, Legion's Valor's spellbook").
func SpellbookCardsWithManaValue(owner string, mv int) []string {
	var out []string
	for _, n := range spellbooks[owner] {
		if t, ok := game.ConjurableTemplate(n); ok && t.ManaValue() == mv {
			out = append(out, n)
		}
	}
	return out
}

// DrawFromSpellbook chooses up to n different names from `owner`'s
// spellbook at random, on the keyed pick stream (a restore replays it).
// Caller holds g.mu.
func DrawFromSpellbook(ctx *Context, owner string, n int) []string {
	return DrawFromSpellbookFor(ctx, ctx.Controller(), owner, n)
}

// DrawFromSpellbookFor is DrawFromSpellbook for the draw `who` makes.
func DrawFromSpellbookFor(ctx *Context, who uuid.UUID, owner string, n int) []string {
	pool := Spellbook(owner)
	var out []string
	for len(out) < n && len(pool) > 0 {
		name := ctx.Game.ConjureRandomNameForEffect(who, ctx.Source(), pool)
		out = append(out, name)
		pool = slices.DeleteFunc(pool, func(s string) bool { return s == name })
	}
	return out
}

// spellbookPickZone is the zone a pick conjures into when the card
// names none.
func spellbookPickZone(z game.ZoneKind) game.ZoneKind {
	if z == "" {
		return game.ZoneHand
	}
	return z
}

// spellbookEntry is where a spellbook card goes and how it enters.
type spellbookEntry struct {
	Zone        game.ZoneKind
	Tapped      bool
	Reveal      bool
	CounterKind string
	CounterN    int
}

// flags is the entry as the pick prompt's second word: "" , "tapped" (the
// first shape of the key) or comma-joined "tapped", "reveal" and
// "counters:<kind>:<n>".
func (e spellbookEntry) flags() string {
	var f []string
	if e.Tapped {
		f = append(f, "tapped")
	}
	if e.Reveal {
		f = append(f, "reveal")
	}
	if e.CounterKind != "" && e.CounterN > 0 {
		f = append(f, fmt.Sprintf("counters:%s:%d", e.CounterKind, e.CounterN))
	}
	return strings.Join(f, ",")
}

func spellbookEntryFromWords(zone, flags string) spellbookEntry {
	e := spellbookEntry{Zone: game.ZoneKind(zone)}
	for _, f := range strings.Split(flags, ",") {
		switch {
		case f == "tapped":
			e.Tapped = true
		case f == "reveal":
			e.Reveal = true
		case strings.HasPrefix(f, "counters:"):
			parts := strings.Split(f, ":")
			if len(parts) == 3 {
				if n, err := strconv.Atoi(parts[2]); err == nil {
					e.CounterKind, e.CounterN = parts[1], n
				}
			}
		}
	}
	return e
}

// offerSpellbookCards asks `chooser` to pick one of names and conjures it.
// The prompt's Words are the destination zone, the entry's flags, then the
// offered names, which is everything the keyed answer reads.
func offerSpellbookCards(ctx *Context, chooser uuid.UUID, question string, names []string, entry spellbookEntry, then game.KeyedTail) error {
	if len(names) == 0 {
		return nil
	}
	opts := make([]game.ChoiceOption, len(names))
	for i, n := range names {
		opts[i] = game.ChoiceOption{Label: n}
	}
	words := append([]string{string(spellbookPickZone(entry.Zone)), entry.flags()}, names...)
	return PickOption{
		Player:   chooser,
		Question: question,
		Options:  opts,
		ThenKey:  spellbookPicked,
		Words:    words,
		Tail:     then,
	}.Apply(ctx)
}

// spellbookPicked conjures the picked card for the player who picked it.
// Nobody picking (the chooser left the game) conjures nothing. An on-disk
// key: never renamed, never reused.
var spellbookPicked = OptionPickThen("option-pick/spellbook-draft", func(ctx *Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Words) < 2 {
		return nil
	}
	name := r.Option.Label
	if !slices.Contains(r.Words[2:], name) {
		return fmt.Errorf("%w: spellbook pick %q was not offered", game.ErrInvalidParam, name)
	}
	e := spellbookEntryFromWords(r.Words[0], r.Words[1])
	who := r.Chooser
	if who == uuid.Nil {
		who = ctx.Controller()
	}
	spec := game.ConjureSpec{
		Player: who,
		Source: ctx.Source(),
		Names:  []string{name},
		Zone:   e.Zone,
		Tapped: e.Tapped,
		Reveal: e.Reveal,
		Then:   r.Tail,
	}
	if e.CounterKind != "" && e.Zone == game.ZoneBattlefield {
		spec.Counters = map[string]int{e.CounterKind: e.CounterN}
	}
	_, err := ctx.Game.ConjureForEffect(spec)
	return err
})
