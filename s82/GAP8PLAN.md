# S82 GAP8 plan: the GAP7 cards still unbuilt (#6479)

GAP7 is fully rolled up (roll-ups 75–90, PRs #6481–#6502, all merged to `develop`). Of its 2,637 cards, 1,651 are registered on `origin/develop` and **986** are not. This plan records why for every one of the 986, clusters the missing pieces into seams, drafts the owner questions they raise, and batches the buildable cards. It is a plan only: no engine code, no card.

- **Unbuilt:** 986.
- **Excluded by the owner's answers:** 297 (Q8 24, Q9 49, Q10 83, Q12 72, Q13 47, Q14 16, Q15 2, ADR 0226 4). Recorded, not batched.
- **Buildable without an owner decision:** 512: 35 ready now (their blocker has landed, or the worker named no missing piece) and 477 after one of seams S8-01–S8-33.
- **Waiting on a new owner question (Q16–Q22):** 177. Most of these (S8-37, S8-38, S8-39) are the cards that do not have a faithful digital form; the recommendation is to leave them out.
- **Seams:** 39 (`S8-01`–`S8-39`). 33 need no owner decision (S8-14 has one card that does); 6 wait on Q16–Q21.
- **Batches:** 77 (`g001`–`g077`) in `s82/gap8.json`, about 10 cards each, one seam per batch.

Develop was read at `origin/develop` on 2026-12-07. No ADR number is reserved here; a seam that needs one (S8-16, S8-17, S8-37 if built) runs the `docs/decisions/README.md` sweep when it starts.

## How the 986 were found and classified

1. **Unbuilt.** Every `oracle_id` in `s82/gap7.json` was looked for as a quoted string in any non-test `.go` file under `server/internal/cards/effects` on `origin/develop` (cards register as `OracleID: "..."` or `const oracle = "..."`). 986 are absent, which matches the roll-up totals.
2. **Why.** Each card's skip clause was taken from the roll-up PR bodies (#6481–#6502) and from every commit on the 264 `feat/s82-old-f*` and `feat/s82-seam7-*` branches not on develop (bullets naming the card or its oracle ID). 931 matched by name or oracle ID; the other 55 were in batches no worker ran (f176, f182, f244, and the owner-excluded f246–f262), for which the GAP7 triage clause is used. `gap8.json` keeps the worker's clause in `why` and the source PR or branch in `source`.
3. **Cluster.** Each clause was read and the card given one seam (the piece that blocks it longest) or an exclusion. Pieces that at least two cards share became a seam; a missing piece unique to one card went to a one-off bucket by engine area (S8-27–S8-33), where the worker builds the card's small seam inside the batch, as S7-12 did. A card the worker reclassified ("not a Q10 card") follows the worker.
4. **Stale skips.** A card skipped because a GAP7 seam had not landed yet (S7-11, S7-15, S7-17, Ready to run, OriginalSet, the specialized cards) is **ready**: those have all landed since.

The triage is a plan, not a ruling. A worker reads each card from the dump; if it needs a piece its seam does not list, it says so in the batch's commit message and the roll-up corrects `gap8.json`.

## Excluded by the owner's answers (not work)

| Answer | What it leaves out | Cards |
|---|---|---|
| Q8 | fractional, irrational and infinite numbers (½, π, ∞, 2.5 power) | 24 |
| Q9 | dexterity and physical acts on the table (ADR 0226 for Chaos Orb and Falling Star) | 49 |
| Q10 | body, voice and appearance (say, sing, wear, stand, high-five, age, location) | 83 |
| Q12 | people outside the game, judges, event teams and real-world events (the "all players agree" votes were built in S7-28) | 72 |
| Q13 | physical objects (booster packs, signatures, sleeves, food, folding a card) | 47 |
| Q14 | the match and later games (bank, next game, sideboards across games, history across games) | 16 |
| Q15 | art facts Tagger has no tag set for (figure counts, legs) | 2 |
| ADR 0226 | subgames (owner decision 2026-11-30: Shahrazad left out for good; the same reasoning covers these) | 4 |

The full list, with each card's clause, is the appendix and `gap8.json` (`status: excluded`, `excluded_by`).

## Ready now (no new seam): 35 cards, g001–g004

- **Nephalia** (opca, was f008): Worker named no missing engine piece ("not built in this pass"); a random graveyard pick uses the keyed stream.
- **Seatower Imprisonment** (hbg, was f030): Soldiers of the Watch is now a catalog card (S7-15, roll-up 84, #6492).
- **The Five Stages of Grief** (unk, was f073): Not attempted; no missing piece named. Check epic and "loses all abilities until your next turn" exist before starting.
- **The Lorwyn Lizard** (unk, was f075): Not attempted; a changeling-aware count of distinct creature types is a small helper.
- **The Rebellious Intelligence** (unk, was f077): S7-17 (random catalog card) landed in roll-up 86 (#6494).
- **Twenty Lessons** (unk, was f079): S7-17 (random catalog card) landed in roll-up 86 (#6494).
- **Urza's Hot Dog Stand** (unk, was f080): Not started; the worker named no missing engine piece. If no printed Hot Dog token exists, move it to S8-36.
- **Teyo, Aegis Adept** (j21, was f117): Lumbering Lightshield is now a catalog card.
- **Pep, Raucous Raider** (yecl, was f122): Not written; ModAddTypes (perpetual artifact) and the exile play permission both exist.
- **Tend to the Kiln** (yecl, was f122): Not written; Flamebraider has a conjurable record and ModAddTypes covers "Elemental kindreds".
- **Thorna and Twigtooth** (yecl, was f122): Not written; ModModifyPT exists.
- **Antique Collector** (ymid, was f124): Not written; no missing piece named.
- **Assemble from Parts** (ymid, was f125): Not written; no missing piece named.
- **Gitrog, Horror of Zhava** (ymid, was f125): Not written; seek and opponent-may-sacrifice exist.
- **Alora, Rogue Companion** (hbg, was f138): All five specialized cards are now on develop.
- **Ambergris, Citadel Agent** (hbg, was f138): All five specialized cards are now on develop.
- **Gale, Conduit of the Arcane** (hbg, was f138): All five specialized cards are now on develop.
- **Klement, Novice Acolyte** (hbg, was f140): All five specialized cards are now on develop.
- **Lulu, Forgetful Hollyphant** (hbg, was f141): All five specialized cards are now on develop.
- **Rasaad, Monk of Selûne** (hbg, was f141): All five specialized cards are now on develop.
- **Sarevok the Usurper** (hbg, was f142): All five specialized cards are now on develop.
- **Shadowheart, Sharran Cleric** (hbg, was f142): All five specialized cards are now on develop.
- **Skanos, Dragon Vassal** (hbg, was f142): All five specialized cards are now on develop.
- **Sheoldred's Terror** (unk, was f165): PrintedFacts.OriginalSet (f164) is on develop.
- **Sandbox Black Market** (ounk, was f197): Not attempted; no missing piece named.
- **Serra's Jace's Realm** (ounk, was f197): Not attempted; no missing piece named.
- **Ureni's Lair** (ounk, was f198): Not attempted; no missing piece named.
- **You Encounter a Beholder!** (ounk, was f198): Not attempted; no missing piece named.
- **Finally! Left-Handed Magic Cards** (pssc, was f199): Not attempted; no missing piece named.
- **Math is for Blockers (Plane)** (pssc, was f199): Not attempted; no missing piece named.
- **Mycosynthwave** (pssc, was f199): Not attempted; no missing piece named.
- **Svega, the Unconventional** (ph22, was f237): S7-11 (non-token card creation) landed in roll-up 84 (#6492).
- **The Bus Runner** (unk, was f242): Its only blocker was the Ready to run pairing, which landed with f241 (roll-up 89, #6499).
- **The Goblin Sparring Grounds** (unk, was f242): Not built; no missing piece named.
- **Xyru Specter** (cmb2, was f269): Not written; the worker named no missing engine piece.

## Seams

| Seam | Title | After | Owner | Cards | Batches |
|---|---|---|---|---|---|
| S8-01 | Perpetual kinds II | — | no | 13 | g005 |
| S8-02 | Perpetual grants that work off the battlefield (cast triggers, alternative and optional costs, graveyard and exile abilities, enters replacements, mana triggers) | S8-01 | no | 34 | g006–g008 |
| S8-03 | A copy of a card by name | — | no | 38 | g009–g012 |
| S8-04 | Dice II | — | no | 18 | g013–g014 |
| S8-05 | Entry rolls and entry choices for any entry (not only a resolving spell's X) | — | no | 8 | g015 |
| S8-06 | Mana abilities that roll a die or flip a coin | — | no | 4 | g016 |
| S8-07 | Planechase slice 6 | — | no | 16 | g017–g018 |
| S8-08 | Triggers and effects whose targets or picks are made by another player | — | no | 8 | g019 |
| S8-09 | Keyword and permission grants to cards in hand, graveyard or library top, with a cost derived from the card | — | no | 20 | g020–g021 |
| S8-10 | Drawing from another player's library | — | no | 4 | g022 |
| S8-11 | Outside the game II | — | no | 10 | g023 |
| S8-12 | Printed-card facts II | — | no | 12 | g024 |
| S8-13 | Player affiliations and resources | — | no | 10 | g025 |
| S8-14 | Deck-construction rules and deck-building choices (Q7 a), per-player starting life and hand size | — | Q22 for Witty Demon only | 29 | g026–g028 |
| S8-15 | Command-zone follow-ups | — | no | 17 | g029–g030 |
| S8-16 | More than one winner | — | no | 2 | g031 |
| S8-17 | Extra combat damage steps | — | no | 4 | g032 |
| S8-18 | Merged objects made of unrelated cards (on ADR 0223) | — | no | 6 | g033 |
| S8-19 | Rainbow mana {Z} and "this card is all colors" | — | no | 5 | g034 |
| S8-20 | Timed prompts and timer-ended triggers (Q11 a) | — | no | 3 | g035 |
| S8-21 | Hidden picks and guesses | — | no | 10 | g036 |
| S8-22 | Art tag data | — | no | 23 | g037–g038 |
| S8-23 | Copy effects with exceptions (minus one ability, a kept name, an added counter, a different type) | — | no | 8 | g039 |
| S8-24 | Augment follow-ups | — | no | 2 | g040 |
| S8-25 | Cast or play a card as though it were another card | S8-03 | no | 6 | g041 |
| S8-26 | Missing spellbook lists (Q3 a) | — | no | 5 | g042 |
| S8-27 | One-offs | — | no | 26 | g043–g045 |
| S8-28 | One-offs | — | no | 9 | g046 |
| S8-29 | One-offs | — | no | 8 | g047 |
| S8-30 | One-offs | — | no | 34 | g048–g050 |
| S8-31 | One-offs | — | no | 19 | g051–g052 |
| S8-32 | One-offs | — | no | 41 | g053–g056 |
| S8-33 | One-offs | — | no | 26 | g057–g059 |
| S8-34 | Digital-only definitions that are not in Scryfall | — | Q16 | 30 | g060–g062 |
| S8-35 | Free-text and vocabulary prompts | — | Q17 | 29 | g063–g065 |
| S8-36 | Tokens defined only by a card's own text (no printed token) | — | Q18 | 9 | g066 |
| S8-37 | Table-wide rule rewrites and things that are not objects (stack order, turn order, who chooses targets, text rewriting, libraries and graveyards as permanents, a card in two zones) | — | Q19 | 64 | g067–g072 |
| S8-38 | Text with no defined rule | — | Q20 | 29 | g073–g075 |
| S8-39 | Real-world classifications and printing finishes | — | Q21 | 15 | g076–g077 |

Every seam follows AGENTS.md: snapshot changes additive within `SnapshotSchemaVersion` (re-record the shape), fixtures never edited, a new route from `Game` to a func classified in `closure_fields.txt` with the census only falling, effect keys never renamed or reused, stack items name their catalog row, `docs/protocol.md` and `client/src/lib/protocol.ts` updated with any wire change, labels through `L.<key>`. A seam is its own branch (`feat/s82-seam8-NN-<slug>`) and is opened as a `seam` issue under #6479 before work starts.

### S8-01 Perpetual kinds II: cost changes, a set mana cost, incorporate, supertypes, loss of one ability (13 cards, g005)

Add the kinds S7-04 left out to `perpetualModKinds` (game/perpetual.go): `ModCostDelta` (generic and coloured, "costs {N} less/more"), `ModSetManaCost` ("its mana cost perpetually becomes {5}"), `ModIncorporate` (adds mana symbols, so colour and mana value follow), `ModAddSupertypes` (Basic), and `ModRemoveAbility` (one named catalog ability, keyed by its catalog ref). The cost pass reads the cost kinds in every zone; they are data, no func on the card. Additive snapshot fields; re-record the shape.

Cards: Absorb Energy; Construction Arsonist; Discover the Formula; Fearsome Whelp; Fountainport Charmer; Geistchanneler; Guildpact Greenwalker; Hydroponics Architect; Lurking Spinecrawler; Mapping the Maze; Plunderer's Prize; Runeblade Raiser; Thought Partition.

### S8-02 Perpetual grants that work off the battlefield (cast triggers, alternative and optional costs, graveyard and exile abilities, enters replacements, mana triggers) (34 cards, g006–g008), after S8-01

`ModGrantAbilities` is skipped off the battlefield today. Let a perpetual grant name the zone it works in, as printed abilities do: a cast trigger ("When you cast this spell") harvested from the stack, an alternative or optional additional cost offered by the cast path (blitz, casualty, offspring, evoke, "pay {0} rather than", mutate), a graveyard or exile triggered or activated ability (unearth with a derived cost, Renew, "if this card is exiled"), an enters-tapped or dies-exile replacement read by the replacement window, a mana trigger, a damage replacement on a spell. Each is a registered catalog row (ADR 0093 bundles), never a func on the card. Also the grant on a card in an opponent's hand (Wingbright Thief) and a random card in a hand (keyed pick stream).

Cards: Aquatic Subtlety; Boareskyr Tollkeeper; Brittle Blast; Conductive Current; Consuming Oni; Cottontail Caretaker; Darigaaz, Shivan Champion; Divine Purge; Fallaji Antiquarian; Flames of Moradin; Forgeborn Phoenix; Goblin Trapfinder; Highway Reaver; Ikori-All-You-Can-Eat; Indris, the Hydrostatic Surge; Inspiring Easel; Kami of Mourning; Melt Through; Mine Security; Oglor, Devoted Assistant; Painful Bond; Putrefying Rotboar; Riveteers Provocateur; Sanguine Soothsayer; Sarkhan, Wanderer to Shiv; Scrutiny of the Guildpact; Sibsig's Artisan; Skullpiercer Gnat; Spelldrain Assassin; Tawnos Endures; Veko, Death's Doorkeeper; Vigorous Farming; Wagon Wrecker; Wingbright Thief.

### S8-03 A copy of a card by name: token copy, enter or become a copy, copy and cast; catalog-pool filters (legality, type, colour, set, game changer) (38 cards, g009–g012)

One seam for "a copy of <a card that is not in the game>": `game.CatalogTemplateForEffect(oracleID)` builds a copiable-values template from a catalog card (no conjurable record needed, as S7-13 did for duplicates), used by: a token copy ("create a token that's a copy of <name>", random or chosen), enter-as-a-copy-of-<name> (The Inspector Inspector), becomes-a-copy (Ensoul Ring, Killer Cosplay, Happy Yargle Day!), and copy-then-cast-free (Mysterious Confluence, Really Charming Prince, Jhoira Avatar). Extend the S7-17 pool filter with `Legalities` (already in `cards.index`: "tournament-legal", "Eternal-legal", "Vintage-legal"), type, colour, set membership per oracle ID, and Scryfall's `game_changer` flag. The result must be a catalog card (Q2 a).

Cards: Banned Eldraine Card; Blu, Mansion Prince; Ensoul Ring; Form of the Stax Player; Gallery of Legends; Happy Yargle Day!; Interrogation Robot; Investi-Gate; Jhoira of the Ghitu Avatar; Killer Cosplay; Limitless Rekindling; Maelstrom Archangel Avatar; Momir Vig, Simic Visionary Avatar; Mysterious Confluence; Niv-Mizzet's Diary; Oko, Lord of the Fae; Pandora's Box; Really Charming Prince; The Ash Lizard; The Battle of Dragon Brothers // Fate Reforged; The Crab Queen; The Disciple of Nissa; The Disciple of Vess; The Dogronmaster; The Game-Changing Host; The Goblin Mastermind; The Inspector Inspector; The Joiner of Cats; The King of Grixis; The Kinnan Hirer; The Mox Painter; The Mysterious Sphere; The Playful Winners; The Queen of Wolves; The Urza Finder; The Wheeling Runner; The Wizardly Barge; The Zabulous Cosplayer.

### S8-04 Dice II: change or reroll a rolled result, the roll's cause, rolls inside replacements, durations ended by a roll (18 cards, g013–g014)

A window in the dice door (`game/dice_roll.go`) between the roll and the rest of the effect (CR 706.2b-style): a source may reroll a die, change its result by N, or swap it, with a cost (mana, tap, life, a counter) and once-per-turn limits; the roll event names the stack object that caused it (Goblin Blastronauts); rolls inside a replacement (Goblin Bowling Team), two dice summed into one result (The Big Idea), every player rolling with ties rerolled (Ricochet), dice results stored on a permanent (Centaur of Attention, Socketed Sprocketer), and a duration that ends on a roll (Drop Tower, Ferris Wheel). Keyed stream as ADR 0054.

Cards: Centaur of Attention; Clam-I-Am; Drop Tower; Ferris Wheel; Goblin Blastronauts; Goblin Bookie; Goblin Bowling Team; Monitor Monitor; Night Shift of the Living Dead; Pippa, Duchess of Dice; Ricochet; Scooch; Snickering Squirrel; Socketed Sprocketer; The Big Idea; Vedalken Squirrel-Whacker; Wall of Fortune; Xenosquirrels.

### S8-05 Entry rolls and entry choices for any entry (not only a resolving spell's X) (8 cards, g015)

An as-enters roll or choice for a permanent however it enters (`EntryCountersFromCast.RollXSides` covers only a resolving spell's X): fixed dice, counters from the result, base P/T from two results (Elvish Impersonators and the token the two Elvish Impersonation Contest planes make), and a choice of counter as it enters (Red and Black Legac).

Cards: Dungeon Master; Elvish Impersonation Contest; Elvish Impersonation Contest (Phenomenon); Elvish Impersonators; Hammer Jammer; Jumbo Imp; Red and Black Legac; Temp of the Damned.

### S8-06 Mana abilities that roll a die or flip a coin (4 cards, g016)

A mana ability whose effect needs a die or coin (CR 605.3: resolves at once). The dice door must not pause inside a mana ability; the planner's proposal is to resolve the roll without the replacement window (no source can modify it mid-payment) and to refuse undo across it. Ham Sandwich's riders are a mana ability with a damage and counter-removal rider.

Cards: Everythingamajig; Ham Sandwich; Jack-in-the-Mox; Mana Screw.

### S8-07 Planechase slice 6: activated abilities of planes, mana triggers from planes, until-a-player-planeswalks durations, planar-deck reveals, two planes at once (16 cards, g017–g018)

ADR 0216 slice 6: activated abilities of a face-up plane (the legal-move enumerator walks `planechase_sources.go`; station on a plane), mana triggers from planes (`manaTriggerFiringsLocked` walks the face-up plane), a duration `UntilAPlayerPlaneswalks`, reveal and order the top of the planar deck and trigger a revealed plane's chaos ability, a planeswalk replacement keyed to counters on the plane, planeswalking to two planes at once (Fractured Realities), and a creature that borrows a plane's abilities (Polis).

Cards: Celestine Reef; Eloren Wilds; Event Horizon; Fractured Realities; Jace's Zendikar; Mysterious Planet; No Way Out; Polis the Planeshifter; Pools of Becoming; Stairs to Infinity; Stroopwafel Cafe; Talon Gates; The Fertile Lands of Saulvinia; The Food Court; Unyaro; Waffle Hovel.

### S8-08 Triggers and effects whose targets or picks are made by another player (8 cards, g019)

A trigger or effect whose choice belongs to a player other than its controller: targets picked by the dying or entering creature's controller (Grand Ossuary, Immersturm, Jace's Capenna), one target clause per opponent restricted to that opponent's zone (Orzhova), targets bound to the player a creature hit (Glen Elendra), a copy made by the caster from a plane trigger (Izzet Steam Maze), each opponent answering their own leg of a permanents pick (Gilded Ambusher), and a modal spell whose mode the targeted opponent chooses (Truth or Dare).

Cards: Gilded Ambusher; Glen Elendra; Grand Ossuary; Immersturm; Izzet Steam Maze; Jace's Capenna; Orzhova; Truth or Dare.

### S8-09 Keyword and permission grants to cards in hand, graveyard or library top, with a cost derived from the card (20 cards, g020–g021)

A static that grants a keyword or cast permission to cards in a hand, graveyard or the top of a library, with a cost derived from each card (unearth = mana cost, fossilize = mana cost minus {2}, miracle minus {4}, spectacle minus {2}, sneak, squad, jump-start, cycling {2}); a per-card, until-end-of-turn granted alternative cost (Gravitic Herald), a one-shot "spend mana as though any colour" on a card in hand (Five-Finger Discount), flash granted to the cards in a hand for a duration (Preston's Stage), a card's own permission from the top of its library (Chittering Illuminator, Pearl Lake Warden), and "cast spells from the top of any player's library" (Windriddle Palaces).

Cards: Bicycle Rack; Bobby, Another Dwarf; Chittering Illuminator; Falko, Showoff Pilot; Five-Finger Discount; Gravitic Herald; Grixis; Jace's Bloomburrow; Jiffy, Vehicle Repairer; Neon Graveyard; Overstuffed Bicycle Rack; Pearl Lake Warden // Nesting Instinct; Preston's Stage; Ral, Smitten with Order; Robby, Another Dwarf; Sue, Everlasting Dinosaur; Terminus, End of the Line; The Grand Goatnapper; Valgavoth, the Lifeline; Windriddle Palaces.

### S8-10 Drawing from another player's library (4 cards, g022)

A draw whose source library is another player's (Centrifuge, Spy Eye, Very Cryptic Command): a source-library field on the draw event, read by the draw replacements, limits and payoffs.

Cards: Centrifuge; Spy Eye; Very Cryptic Command.

### S8-11 Outside the game II: sideboard to exile or hand, exchanges, gifts that change owner, cards underneath a permanent (10 cards, g023)

Outside the game II: cast or exchange a card in another player's sideboard (Command the Chaff), move a card from the game to outside it (Wizened Arbiter), bring a sideboard card into exile face down (Compleated Clone Shell), wishes whose destination is exile (Fear of the Unknown, Playtest Wish), gifting a card so the recipient owns it (The Charitable Kids), a filter over owned outside cards by artist (Greatest Show in the Multiverse), banned-or-restricted from `Legalities` (Spike, after S8-12), and a pile of cards underneath a permanent that moves with it (Mountain Mover, Weaponized Scrap).

Cards: Command the Chaff; Compleated Clone Shell; Fear of the Unknown; Greatest Show in the Multiverse; Mountain Mover; Playtest Wish; Spike, Tournament Grinder; The Charitable Kids; Weaponized Scrap; Wizened Arbiter.

### S8-12 Printed-card facts II: Oracle-derived facts (counter kinds named, keywords and ability words, makes tokens, rolls dice, reminder text, hybrid symbols, legalities, frame, release year) (12 cards, g024)

Extend `PrintedFacts` (S7-10) with facts derived from Scryfall data the importer already reads: the counter kinds a card's Oracle text names, its keyword and ability-word names, "creates a token", "rolls a die", reminder text present, hybrid symbols in its mana cost, legalities, frame, release year, a land's name for "nonland card name" prompts, and a per-card token-maker flag. Data only, computed at import; protection and filter qualities read them.

Cards: By Gnome Means; Everythingamajig; Giant Fan; Mise; Proper Laboratory Attire; Second Stage of Magic Design; The Brewing Chef; The Gaming Explainer; The Horizon Seeker; The Traveling Postman; Tinfoil Helm; capital offense.

### S8-13 Player affiliations and resources: guilds, clans, colleges, roles, head chef, no monarch, new player resources (10 cards, g025)

Per-player affiliation state (`Player.Affiliations`, additive, `omitempty`): a guild (pledge, join, leave), a Tarkir clan, a Strixhaven college, a Super Hero or Super Villain role (secret until revealed), the head chef designation (the monarch's shape with a Food), "players can't become the monarch" and clearing it, and new spendable player resources shown in the player view (The Merch Booth's ❖ and @). Wire: additive player-view fields.

Cards: Fioran Reformist; Goldengrave; Guilded Lotus; Guildmark; Ms. Bumbleflower, No Longer Kind; Showdown of the Supers; Strixhaven Rivalry; The Merch Booth; The Roaming Guild Pack; Your Turn at the Merch Booth.

### S8-14 Deck-construction rules and deck-building choices (Q7 a), per-player starting life and hand size (29 cards, g026–g028), Q22

Owner answer Q7 (a) already covers these: the deck checker accepts what the card permits. Pieces: colour-identity rulebreakers (Arvad, Hadran, Daxiver, The Paradise Bird), singleton and deck-size waivers, minimum deck size, "partner with any legendary Knight" and "any other legend" pairings, nostalgic and companion rules (frame from S8-12), a year chosen during deck building (release year from S8-12), per-card deck-building choices stored in the deck list (colour, faction, name, types, a Nephilim to copy), "before the game begins" choices stored on the card, and a per-player starting life total and starting hand size set by a commander (S7-06 left the sixteen `StartingLifeOf(g)` readers; this replaces them together). Client: deck editor fields for the per-card choices.

Cards: Arvad of the Weatherlight; Awoken Nephilim; Barce, Friend Finder; Daxiver, Izzet Electromancer; Hadran, Naya Sunseeder; Impatient Iguana; Mister Cheddar, Cheese Sliver; The Companion of the Wilds; The Convincing General; The Covert Blue Mage; The Faction Dragon; The Generational Historian; The Knight of Land Drops; The Magical City, New; The Mystery Booster; The Paradise Bird; The Snapstone Wielder; The Strixhaven-Lorwyn Rover; The Tale of Jimothy; The Vegetable Car; The Waffle Restaurant; The Wondrous Architect; The Zonian Brawler; Theopholos, Order Acolyte; Treizeci, Sun of Serra; Unknown Event Shores; Witty Demon; Your Favorite Character; Your Favorite Missing Character.

### S8-15 Command-zone follow-ups: Commander enchantments, commander suspend and ninjutsu with tax, hidden and promoted commanders, commander-count and commander-damage rules, companions mid-game (17 cards, g029–g030)

Owner answer Q7 (a). The Commander enchantment rule (an Aura that stays attached to a commander across face-up zones and can be cast on a commander in the command zone), commander suspend and fixed commander ninjutsu with tax, commanders face down until first cast, promoting a card to commander mid-game, a maximum commander count, companions added mid-game, damage that counts as commander damage or is tripled, "stop being commanders", disguise granted to commanders, and a copy of the other partner commander.

Cards: Command From the Shadows; Disguise Agent; Enolc, Perfect Clone; Groaaaaag, Hungry Monster; Monet, Sensei of the Sewers; Spice Rack; Taught by Bruce Tarl; Taught by Narset; Taught by Serra; Taught by Surrak; Taught by Vito; The Good Gamers; The Highland Runner; The Keeper of Kaldra; The Multifaceted Phyrexian; Triple Threat; Year-End Review.

### S8-16 More than one winner (2 cards, g031)

`GameOutcome` with several winners (Team-Up!, Princess Twilight Sparkle): gamestats, the end-of-game view and the Discord result post.

Cards: Princess Twilight Sparkle; Team-Up!.

### S8-17 Extra combat damage steps: last strike, firstest strike, triple strike (4 cards, g032)

A third and fourth combat damage step in the turn plan: firstest strike before first strike, last strike after regular damage, triple strike. The Step enum, turn plan, combat-damage resolution, protocol step names and the client's step bar.

Cards: Extremely Slow Zombie; Garbage Elemental; Three-Headed Goblin; Throat Wolf.

### S8-18 Merged objects made of unrelated cards (on ADR 0223) (6 cards, g033)

ADR 0223's merged permanent generalised to unrelated cards: combine two cards into one creature (names, types, text, P/T combined; they separate on leaving), the two-card B.F.M. that is cast in halves, enter as a copy of several creatures at once, meld a creature with a spell on the stack.

Cards: B.F.M. (Big Furry Monster); Grusilda, Monster Masher; It Came from Planet Glurg; Monster Mash-Up; The Meld Hound.

### S8-19 Rainbow mana {Z} and "this card is all colors" (5 cards, g034)

The {Z} mana symbol ("one mana from any source that could produce two or more colours"): cost parsing, a flag on mana from such a source, and "this card is all colors".

Cards: Experiment Five; Gigi Wellplayed; The Alien Spellslayer; The Sayer of Don't; The Stylish Spellslayer.

### S8-20 Timed prompts and timer-ended triggers (Q11 a) (3 cards, g035)

Owner answer Q11 (a): a trigger when a server-clock timer ends (Noyd), a per-player priority clock (Blue Screen of Death), and a short timed prompt whose countdown the client shows (Modular Monstrosity). Protocol and client work.

Cards: Blue Screen of Death; Modular Monstrosity; Noyd, Keeper of the Void.

### S8-21 Hidden picks and guesses: secret numbers and choices, an opponent guessing about a hidden card (10 cards, g036)

Secret per-player numbers and choices revealed later, an opponent's guess judged by the engine, and two-player simultaneous secret numbers (Power Level Analyzer, Identify the Culprit, Six-y Beast, The Good Time Sleuth, Memory Test, The Fifth Alias, Guess Who it Is!, The River Warlock, The Fact Checker, The Trivia Mastermind). The engine answers the factual questions about a hidden card, so nothing depends on a person telling the truth.

Cards: Guess Who it Is!; Identify the Culprit; Memory Test; Power Level Analyzer; Six-y Beast; The Fact Checker; The Fifth Alias; The Good Time Sleuth; The River Warlock; The Trivia Mastermind.

### S8-22 Art tag data: fill art_tags.json from Scryfall Tagger (Q15 b) (23 cards, g037–g038)

S7-31 landed the reader, but `server/internal/cards/art_tags.json` on develop is empty. Fill it from Scryfall Tagger's illustration tags for the tags these cards name (hat, moon, squirrel, fire, open mouth, tree, artifact creature, armor, blood, book ...), for every printing a deck can name, refreshed with the Scryfall refresh. Tagger is not on the session network allow-list today; the data pull may need the owner to run it or allow the host. **Data landed 2026-12-07: `s82/data/art_tag_lists.json`**, pulled by the lead from the Scryfall API (`art:<tag>`, unique=art): for 43 Tagger slugs (hat, open-mouth, armor, blood, book, bottle, fang, fire, scroll, spear, sword, water, tree, squirrel, facing-left, facing-right, explosion, lightning, teeth, tail, door, weapon, horns, tusks, food, robot, elf, goblin, vampire, zombie, alien, flying, metal, metallic, text, liquid, humanoid-animal, anthropomorphic, quadruped, construct, vehicle, hot, helmet), the sorted illustration_ids carrying it. `artifact-creature` is not a Tagger slug: read "an artifact creature in its art" as robot or construct, and note it. Build `server/internal/cards/art_tags.json` from it: vocabulary = the slugs the cards read; illustrations = every illustration_id that appears in at least one fetched list (Tagger has tagged that artwork), each with its vocabulary tags (possibly none). An artwork in no list is unknown. A card whose tag set Tagger does not have stays out under Q15 (b) (Garbage Elemental's figure count and Jermane's legs are already excluded).

Cards: Acornelia, Fashionable Filcher; Assembled Ensemble; Don't Try This at Home; Goblin Girder Gang; Goblin Haberdasher; Haberthrasher; Hat Trick; Ignacio of Myra's Marvels; Knight of the Kitchen Sink; Loose Lips; Our Market Research Shows That Players Like Really Long Card Names So We Made this Card to Have the Absolute Longest Card Name Ever Elemental; Park Re-Entry; Rat in the Hat; Scavenger Hunt; Selfie Preservation; Sly Spy; T.A.P.P.E.R..

### S8-23 Copy effects with exceptions (minus one ability, a kept name, an added counter, a different type) (8 cards, g039)

Copy effects with an exception: a token copy without one of the original's abilities (Mirrored Lotus, Inchblade Companion), keeping its own name (The Misty Stepper), an added counter and colours (Higher Level Zone Monster), a different card type (The Miniaturizer), a first-letter rename (The Cosplayzer), an exchange of copies (Kallist Rhoka), and "each creature token you control enters as a copy of this" (Thunderbond Vanguard). CR 707.9 exceptions as data on the copy effect.

Cards: Higher Level Zone Monster; Inchblade Companion; Kallist Rhoka; Mirrored Lotus; The Cosplayzer; The Miniaturizer; The Misty Stepper; Thunderbond Vanguard.

### S8-24 Augment follow-ups: activated augment halves, combine from the graveyard (2 cards, g040)

The augment half whose trigger is an activated ability (Steam-Powered, Zombified) and combining from the graveyard; on S7-09.

Cards: Steam-Powered; Zombified.

### S8-25 Cast or play a card as though it were another card (6 cards, g041), after S8-03

Cast or play a card as though it were another card (Form of the Mulldrifter, Richard Garfield, Ph.D., Fourth Stage of Magic Design, Imaginary Friends, Standard Procedure, Dakkon Blackblade Avatar). Uses the S8-03 template; the cast keeps the physical card.

Cards: Dakkon Blackblade Avatar; Form of the Mulldrifter; Fourth Stage of Magic Design; Imaginary Friends (Plane); Richard Garfield, Ph.D.; Standard Procedure.

### S8-26 Missing spellbook lists (Q3 a) (5 cards, g042)

Owner answer Q3 (a): transcribe the missing spellbook lists (Three Pigs, Giant Secrets, Tome of Gadwick) from Wizards' published Alchemy announcements into `spellbooks.json`, names only, each a catalog card. magic.wizards.com is not reachable from this session; the owner or a session with that host allowed fetches them.

Cards: Drover of the Swine; Porcine Portent // Lend a Ham; Stormkeld Curator // Giant Secrets; Swine Rebellion; Tome of Gadwick.

### S8-27 One-offs: stack and casting (26 cards, g043–g045)

Each card's own small seam, built inside its batch as S7-12 did, in the stack and cast path: scrycast inside the scry prompt, spellmorph, a spell's own countered-or-fizzled trigger, a spell becoming a copy of another card, Red Herring's exchange, an exact pawprint total, a random mode on a spell, three variable target counts, random targets for several clauses, split second on an activated ability, a mode memory scoped to the last combat, the prepared mechanic, copying a played land, a mobilize granted to a spell, a reveal-until-free-cast loop by mana value, and casts restricted by alternative cost.

Cards: Biting Remark; Blustering Barnyard; By Elspeth's Command; Far Out; Goblin Polka Band; Halana and Alena and Gisa and Geralf; Htbr, Racetrack Referee; Magar of the Magic Strings; Pick Your Poison; Power Struggle; Quicksilver Sea; Red Herring; Seek Bolas's Counsel; Spellmorph Raise Dead; Split into Three Parts; The Crimson Avenger; The Fearsome Flock; The Magic Bandit; The Sprinkler of Stardust; The Ultimate Nightmare of Wizards of the Coast® Customer Service; Trampled Lotus; Transcantation; Trial and Error; Waystone's Guidance; Yotian Courier; Zimone the Calculating // Simple Subtraction.

### S8-28 One-offs: combat and battles (9 cards, g046)

Combat one-offs: an attack trigger on exactly two attackers, "can't attack you during their next turn" per player, battlebond pairing with a battle, Control Point battles any opponent may attack, ninjutsu for blockers, super haste, and Log Flume's blocked-together group.

Cards: Azra Matchthrower; City Hall; Log Flume; Need for Speed (Not the Odyssey One); Occupation of Kulrath; Occupation of Llanowar; Reverse Ninja; Rocket-Powered Turbo Slug; Valor's Reach.

### S8-29 One-offs: counters (8 cards, g047)

Counter one-offs: a counter that drives layered effects (manabond), a counter that is two kinds at once, distribute N counters among your creatures, a counter-removal event, a trigger carried by a counter on another player's land, counters kept across a plot from exile, sign-flipped +1/+1 and -1/-1 counters, treat all counters as -1/-1.

Cards: Auntie Ant, Ant Auntie; Cloudsculpt Armorer; Impressive Rat; Oozeavite; Takesies // Backsies; Uh, Squen & Cragg Made a Card; Vamping Vampire; Wrath of Sod.

### S8-30 One-offs: triggers, events and tallies (34 cards, g048–g050)

Triggers, events and tallies: a seek event (Val, Vexyr, Lurker in the Deep), a station event naming the creature, a devour event, a "was unearthed" fact, a graveyard-watching cast trigger on warp (Cantor of the Refrain, then Song of Point Prime and Voidcalled Devotee), triggers that function from the library, a two-time boon, a reflexive modal trigger, declined-payment and additional-cost-paid events, per-player tallies across turns (lands entered last turn, damage sources last turn, spells since your last turn, non-starting-deck casts this game, the largest stack), replacing empower, flip-ahead on lore counters, and forcing a chosen triggered ability to trigger.

Cards: Bloodrage Alpha; Cantor of the Refrain; Champions of Tyr; Concert Kaboomist; Etali, Primal Garden; Geometric Weird; Herald of Vengeance; Kresh the Bloodbraided Avatar; Lupine Harbingers; Lurker in the Deep; Malfegor Avatar; Mirrored Depths; Monoist Gravliner; Myra the Magnificent; Priority Boarding; Remnants of Beleren; Ring Out; Saga of Krark Losing His Thumb; Simic, Value Engine; Song of Point Prime; Spare Changeling; Sunimret; Syr Konrad's Squire; Tasteful Offering; The Caffeinated Runner; The Cobra King; The Fish Brewer; The Rhystic Friends; The Vast Scrier; Trigger Happy; Unicycling Automaton; Val, Marooned Surveyor; Vexyr, Ich-Tekik's Heir; Voidcalled Devotee.

### S8-31 One-offs: costs and special actions (19 cards, g051–g052)

Costs and special actions: ransom (an owner's special action to pay and return), motivate, a combined optional tap-a-Bird-and-sacrifice payment, ordered repeated tap and untap costs, widening bargain, loyalty-style abilities on battles, untap convoke, affinity for affinity and affinitycycling, ward that gives poison, a variable Blight X cost, a perpetual loyalty-cost increase with behold, a chosen-action tax, a chosen coloured cost reduction, teamwork, paying a spell with loyalty, tap creatures with total power 8 as a may-pay, and an "as you set this scheme in motion" choice.

Cards: A Golden Opportunity; Ashiok, Genderfear; Blighted Nightmare; Bow to My Command; Dan, Shrewd Trader; Frogkin Kidnapper; Invasion Specialist; Lazier Goblin; Lona, Tracker of the Known; Prophet of the Planeswalker; Shadowmoor Draw Spell; Snow Mercy; Sojourner's Enforcermite; Squidnapper; That Which Was Compleated; The Bloodbile Swarm; The Pleasant Taxer; Traverse Valley; Ultimate Team-Up.

### S8-32 One-offs: continuous effects and layers (41 cards, g053–g056)

Continuous effects and layers: static prevention keyed to the source, game-long prevention keyed to a plane name, reveal every draw, cast bans by the type of a library's top card, a can't-become-tapped rule, "can't gain abilities", a 1/1 lock against later layer-7 effects, a self-protection from its controller, copy-equipment bonuses onto other creatures, a turn-long draw replacement, a mana value override in a graveyard, type changes on cards outside the battlefield, "loses all abilities except mana abilities" as a one-shot, conditional characteristics in all zones (intensity 3), psychic damage, a name change for players, ward on one permanent with no duration, and more.

Cards: A Good Thing; Awestruck Cygnet; Bin Chicken; Captain Rex Nebula; Do-It-Yourself Seraph; Haakon, Stromgald Scourge Avatar; Huge Truck; Irrefutable Evidence; Jace's Thuuuuunder Junction; Just a Li'l Guy; Kaya, Ghost Haunter; Kessig; Knight in _____ Armor; Louvaq, the Aberrant; Margle, Cousin of Yargle; Mount Keralia; Ood Sphere; Quest Compleated Beast; Quintorius, Fate Splitter; Roalesk, Prime Specimen; Sea of Sand; Skybreen; Solaflora, Intergalactic Icon; Some Disassembly Required; Stet, Draconic Proofreader; Surprise, Nerd!; Tasha, Unholy Archmage; The Countering Runner; The Judge of Height; The Kami Knight; The Keeper of Dark Pacts; The No Mana Bard; The Sad Creaturez; The Value Knight; The Whiteboarder; Tornellan Protector; Town-Razer Tyrant; Trash Panda; Valko Indorian, Researcher; Wickerwing Effigy; You're Toast!.

### S8-33 One-offs: choices, searches and zone moves (26 cards, g057–g059)

Choices, searches and zone moves: a multi-step per-player instruction list (Largepox), five-zone chains (The Grand Tour), choose two colours, a card on an adventure for another player, choose two of several abilities as it enters, searches with pairwise-distinct characteristics, hand-and-library-only search, reveal only nonland cards, a choice across two zones, a multiplayer clash, a stop prompt over a reveal loop (Zyym), activate another player's rank once, set a scheme in motion for a non-archenemy, Mojave Desert's per-player search with a per-player rider, today's games won from gamestats (Q14 a), and a restart that keeps lands and Equipment.

Cards: Adventurer Beguiler; Ano'thr, Equipment Commander; Cackling Observer; Clash Me Outside; Cogwork Progenitor; Dr. Julius Jumblemorph; Enigma Sphinx Avatar; First Officer (Rank); Ghazbán Ogress; Guild Pact; I'm Going On An Adventure!; Largepox; Main Event Horizon; Mojave Desert; New Magic Game Plus; Praetorhoof Behemoth; Smog Smasher; Sort of _____ and _____; The Archenemy's Charm; The Grand Tour; The Karst, Enchanted; The Keeper of Favorite Cards; The Sabertooth Wizard; The Tokenator; Unexpected Conversion; Zyym, Mesmeric Lord.

### S8-34 Digital-only definitions that are not in Scryfall: prismatic, covercast, Davriel's offers and conditions, Astral random-effect pools, Enter the Eternities' ability draft (30 cards, g060–g062), Q16

These cards use rules that exist only in Arena or the old Astral program and are not in Scryfall or the CR: the prismatic keyword (granted by 23 cards; two specialize parents wait on them), covercast, Davriel's offers and conditions, Enter the Eternities' ability draft, and the random-effect pools of Faerie Dragon and Whimsy. Q16.

Cards: Agent of Raffine; Bind to Secrecy; Change the Narrative; Clone Crafter; Davriel, Soul Broker; Enter the Eternities; Faerie Dragon; Futurist Spellthief; Grave Choice; Gutmorn, Pactbound Servant; Juggle the Performance; Lae'zel, Githyanki Warrior; Lae'zel, Illithid Thrall; Nantuko Slicer; Ominous Traveler; Snowborn Simulacra; Soul Servitude; Summitfest Closing Ceremony; Tome of the Infinite; Undercity Plunder; Vesuvan Mist; Viconia, Disciple of Arcana; Viconia, Disciple of Blood; Viconia, Disciple of Rebirth; Viconia, Disciple of Strength; Viconia, Disciple of Violence; Viconia, Nightsinger's Disciple; Vona de Iedo, the Antifex; Warzone Duplicator; Whimsy.

### S8-35 Free-text and vocabulary prompts: choose an artist, a word, a name, a typed answer (29 cards, g063–g065), Q17

Prompts the client does not have: choose an artist (over ~2,200 Scryfall illustrator names), choose a word, name a token or a card freely, guess an artist, and Trivia Contest's ten-second typed answer judged against categories. Q17.

Cards: Aesthetic Consultation; Brushstroke Paintermage; Circle of Protection: Art; Drawn Together; Fascist Art Director; Framed!; Goblin Cruciverbalist; Graphic Violence; Greater Morphling; Hangman; Ineffable Blessing; Mana Flair; Meddling Kids; Naming Screen; Nocturno of Myra's Marvels; Persecute Artist; Pirk, Heroic Captain; Squirrel Farm; Tainted Monkey; Third Stage of Magic Design; Trivia Contest; Xantcha, Contains Multitudes; Zombie Fanboy; _____.

### S8-36 Tokens defined only by a card's own text (no printed token) (9 cards, g066), Q18

Tokens the card describes in its own text with no printed token in Scryfall (Performer, Item Crate's Banana and Shells, Grek's random tokens, Gunk, Elvish Champion Avatar's Elf) and tokens it names without describing (Wurmcoil Broodmother's "Wurmcoil Engine token", Fleem). Q18.

Cards: Circus of the Sun; Elvish Champion Avatar; Fleem-for-All; Grek the Ogre; Gunk Slug; Item Crate; Jalira's Show; The Gunky Runner; Wurmcoil Broodmother.

### S8-37 Table-wide rule rewrites and things that are not objects (stack order, turn order, who chooses targets, text rewriting, libraries and graveyards as permanents, a card in two zones) (64 cards, g067–g072), Q19

Cards that rewrite a table-wide rule or treat something that is not an object as one: first-in-first-out stack, combat damage on the stack, reversed turn order, one player choosing every target, every doubling doubled, effects that never end, state-based actions not applying, a library or graveyard that is a permanent, a card on the battlefield and in a hand at once, rules-text numbers edited, an orange colour, a land with a mana cost, a creature attacked directly, and so on. Each is its own engine redesign with protocol and client work. Q19.

Cards: Abian, Luvion Usurper; Advanced Tactics; Animate Graveyard; Animate Library; Animate Spell; B-I-N-G-O; Bombardment; Chicago Loop; Chronobot; Clear, Fair Magic; Clocknapper; Curse of the Fire Penguin // Curse of the Fire Penguin Creature; Deceptive Divination; Do-Over; Five Kids in a Trenchcoat; Gleemax; Grand Marshal Macie; Graveyard Busybody; High Troller; Icing Manipulator; Incubation Triformer; Interplanar Brushwagg; Look at Me, I'm R&D; Loopy Lobster; Magical Hacker; Mana Abundance; Maro's Gone Nuts; Mary O'Kill; Masterful Ninja; More or Less; Over My Dead Bodies; Party Crasher; Phoebe, Head of S.N.E.A.K.; Pithing Spyglass; Problematic Volcano; Queue of Beetles; Rafi, Retro Racer; Rules Lawyer; Seasoned Weaponsmith; Seventh Stage of Magic Design; Shellephant; Slobad, Actually Just Fine; Sole Performer; Soulmates; Split Screen; Stack of Paperwork; Staying Power; The Asker of More Mana; The Bird Pool; The Grand Calcutron; The Multiplayer Nitpickers; The Octopus Official; Topsy Turvy; Truss, Chief Engineer; Vazal, the Compleat; Visitor from Planet Q; Water Gun Balloon Game; Whammy Burn; X; X, Mystery Racer; Yeah Nah // Nah Yeah; Yet Another Aether Vortex; You, Iterative Playtester; You, Magic Playtester.

### S8-38 Text with no defined rule: printed line counts, flavor lines, punctuation, misprints, undefined terms (29 cards, g073–g075), Q20

Text the engine cannot implement because no rule defines it: printed line counts and flavor-text lines (Scryfall has no layout), punctuation and capital-letter counts, numbers "in its text box", undefined Un keywords (Un-cost, landwalk with no type, "wins the fight"), misprints (Crow Scarer, Merfolk Surveyor, Ambiguity), the original printed text before errata, sticker placement on art, "a random number" with no range, and a free-text rule proposal. Q20.

Cards: A Chaotic Night in Vegas; Alexander Clamilton; Ambiguity; Archival Whorl; Astroquarium; Baron Von Count; Bucket List; Clamilton Estate; Crow Scarer; Evil Presents; Fabled Path of Searo Point; Frazzled Editor; Garbage Elemental; Genevieve, Conniving Dragon; Hardy of Myra's Marvels; Lexivore; Mad Labs; Meet and Greet "Sisay"; Merfolk Surveyor; Orcish Catapult; Priest of Possibility; Punctuate; Pygmy Giant; R&D's Secret Lair; Sharp Eraser; Skyshroud Ambush; The Clever Magician; Through the Wormhole; Underdome.

### S8-39 Real-world classifications and printing finishes: animals, horror monsters, characters, universes, foil or "decorated" printings (15 cards, g076–g077), Q21

Judgements about the real world or a printing the data cannot answer: "animals in real life", marine animals, horror-movie monsters, flavorful heroes and villains, Magic characters, Universes, trans characters, "Booster Fun", premium or decorated or shiny (finish) printings, and a mana-base/removal/win-condition classifier. Q21.

Cards: Alesha, Who Makes History; Byode, Inverse Sun; Collectigull // Only the Best; Hero's Uncle; Minnea, Planar Tourist; Multiversal High Council; Secret Lair; Sorin's Remastered Manor; Super Secret Tech; The Big Aquarium; The Flavormancer; The Salubrious Philosopher; Topdeck the Halls; Vorthos, Steward of Myth; Welcome to Valley.

## Owner questions (new)

GAP7's Q0–Q15 are answered and stand (see `s82/GAP7PLAN.md`, "Owner answers"); Q0's "Casual: any card" table option (S7-32) still
decides where all of these cards may be played. The new questions continue the numbering. The planner's recommendation is marked.

- **Q16 — Digital-only definitions (S8-34, 30 cards).** Prismatic (23 cards grant it, and two specialize parents wait on prismatic children), covercast, Davriel's
  offers and conditions, Enter the Eternities' ability draft, and the random-effect pools of the Astral cards Faerie Dragon and Whimsy
  are defined by Arena or the old Astral program, not by Scryfall or the CR. Building any of them from memory would guess the rule.
  (a) Transcribe the definitions Wizards has published (Arena/Alchemy release notes and announcements) into a checked-in data file with
  the source cited, as Q3 did for spellbooks; Faerie Dragon and Whimsy, whose pools Wizards never published, stay out.
  **Recommended.** (b) Leave all 30 out. (c) Prismatic and covercast only (single keywords), the list-based ones out.
  Either way someone with access to magic.wizards.com fetches the text; this session's network cannot.
- **Q17 — Free-text and vocabulary prompts (S8-35, 29 cards).** "Choose an artist" (12 cards; ~2,200 illustrators), "choose a word"
  (5), "name it" (4), Squirrel Farm's artist guess, and Trivia Contest's six cards (a ten-second typed answer judged against categories
  such as "a named mechanic" or "an expansion"). The option picker has no search or text input today. (a) Build a typeahead prompt over a
  closed vocabulary taken from Scryfall data (artists, card names, creature types) and a letters-only word prompt matched
  case-insensitively against Oracle text; leave out the cards that need a judge of open categories or a dictionary (Trivia Contest x6,
  Goblin Cruciverbalist). **Recommended.** (b) The artist and card-name typeahead only; no free-text words. (c) Leave all 29 out.
- **Q18 — Tokens the card defines only in its own text (S8-36, 9 cards).** C2 matches token rows to printed token cards. (a) Allow a
  token row defined by the card's own text when that text gives every characteristic (Performer 1/1 red flying haste, Item Crate's
  four, Grek's random tokens, Gunk "a colorless sorcery card with no mana cost that has cycling {4}", the Elvish Champion Avatar's
  Elf), and leave out tokens the text only names without describing (Wurmcoil Broodmother's "Wurmcoil Engine token", Fleem).
  **Recommended.** (b) Leave all 9 out.
- **Q19 — Table-wide rule rewrites and non-objects (S8-37, 64 cards).** First-in-first-out stack, combat damage on the stack, reversed
  turn order, one player choosing every target, doubled doublers, effects that never end, no state-based actions for one player, a
  library or graveyard as a permanent, a card in two zones at once, editing numbers in rules text, a sixth colour, a land with a mana
  cost, attacking a creature, and so on. Each needs its own ADR and changes code every game runs through; most also need protocol and
  client work. (a) Leave them out, recorded as skipped with this question. **Recommended:** the risk to every ordinary game is not
  worth one Un card each. (b) Case by case: the owner names the few worth an ADR and the rest are left out. (c) Build them all.
- **Q20 — Text with no defined rule (S8-38, 29 cards).** Printed line counts, lines of flavor text, punctuation and capital letters
  (Scryfall has no layout data), "a number in its text box", undefined Un terms (Un-cost, landwalk with no land type, "wins the
  fight", "a random number" with no range), misprints (Crow Scarer, Merfolk Surveyor, Ambiguity), the original printed text before
  errata, where a sticker sits on the art, and a free-text rule proposal. (a) Leave them out. **Recommended.** (b) The owner writes a
  ruling for each (for example "a line of rules text is one Oracle paragraph"), checked in, and the cards follow the ruling (not Full
  against the printed card, so the planner advises against it).
- **Q21 — Real-world classifications and finishes (S8-39, 15 cards).** "Animals in real life", marine animals, "could be a horror movie
  monster", flavorful heroes and villains, Magic characters, Universes, trans characters, "Booster Fun", a mana-base/removal/win-condition
  classifier, and premium / decorated / shiny (foil) printings. (a) Leave them out. **Recommended**, except as (c) allows.
  (b) Owner-curated lists checked in, one per card. (c) Add a foil mark to deck entries (Moxfield and Archidekt exports carry it) so
  Topdeck the Halls, Super Secret Tech and Secret Lair can read "premium" or "shiny"; leave the other 12 out.
- **Q22 — Witty Demon (S8-14, 1 card).** "If your starting library had at least 13 cards over the minimum." A Commander deck is
  exactly 100 with the commander outside the library. (a) The minimum is the format's deck size minus the commanders (99 or 98), so the
  condition holds only with a deck-size waiver such as The Covert Blue Mage's; build it reading the real starting library.
  **Recommended.** (b) Leave it out.


## Owner answers

Recorded 2026-12-07 (the owner, through the question prompt):

- **Q16:** (a). Transcribe the definitions Wizards published (prismatic, covercast, Davriel's offers and conditions, Enter the Eternities' ability draft) into a checked-in data file with sources. The lead fetches the text locally and commits it to this branch, because the cloud sandbox cannot reach magic.wizards.com. Faerie Dragon and Whimsy stay out. Until that file lands, g060–g062 wait. **Landed 2026-12-07: `s82/data/q16_digital_definitions.json`** (sources marked primary or secondary). Use it as the definition source for prismatic ("mana of any type can be spent to cast this spell", always granted perpetually), specialize, covercast (the card's own trigger), Davriel's eight offers and eight conditions (the −2), and the Bind to Secrecy and Ominous Traveler spellbooks. Wizards published no ability pool for Enter the Eternities, so skip it with "Q16: no published pool". Change the Narrative's random planeswalker card is drawn from the catalog's planeswalker cards (the Q2 (a) rule for random catalog picks).
- **Q17:** (a). A typeahead prompt over closed vocabularies from Scryfall data (artists, card names, creature types) and a letters-only word prompt matched case-insensitively against Oracle text. Trivia Contest (x6) and Goblin Cruciverbalist stay out.
- **Q18:** (a). A token row defined by the card's own text when that text gives every characteristic. Tokens the text only names (Wurmcoil Broodmother, Fleem) stay out.
- **Q19:** (a). Left out; recorded as skipped with Q19.
- **Q20:** (a). Left out; recorded as skipped with Q20.
- **Q21:** (c). A foil mark on deck entries (Moxfield and Archidekt exports carry it) so Topdeck the Halls, Super Secret Tech and Secret Lair can read "premium" or "shiny". The other 12 stay out.
- **Q22:** (a). Build Witty Demon reading the real starting library; the minimum is the format's deck size minus the commanders.

## Batches

Batches are in `gap8.json` (`batches`), grouped by seam in plan order. A batch's `after` lists the seams that must land first (its own seam and anything a card in it also needs). `needs_owner: true` batches wait for the answer to be recorded below.

| Batches | Seam | Cards | Waits on |
|---|---|---|---|
| g001–g004 | ready now | 35 | — |
| g005 | S8-01 | 13 | S8-01 |
| g006–g008 | S8-02 | 34 | S8-01, S8-02 |
| g009–g012 | S8-03 | 38 | S8-03 |
| g013–g014 | S8-04 | 18 | S8-04 |
| g015 | S8-05 | 8 | S8-05 |
| g016 | S8-06 | 4 | S8-06 |
| g017–g018 | S8-07 | 16 | S8-07 |
| g019 | S8-08 | 8 | S8-08 |
| g020–g021 | S8-09 | 20 | S8-09 |
| g022 | S8-10 | 4 | S8-10 |
| g023 | S8-11 | 10 | S8-11 |
| g024 | S8-12 | 12 | S8-12 |
| g025 | S8-13 | 10 | S8-13 |
| g026–g028 | S8-14 | 29 | S8-14 + Q22 |
| g029–g030 | S8-15 | 17 | S8-15 |
| g031 | S8-16 | 2 | S8-16 |
| g032 | S8-17 | 4 | S8-17 |
| g033 | S8-18 | 6 | S8-18 |
| g034 | S8-19 | 5 | S8-19 |
| g035 | S8-20 | 3 | S8-20 |
| g036 | S8-21 | 10 | S8-21 |
| g037–g038 | S8-22 | 23 | S8-22 |
| g039 | S8-23 | 8 | S8-23 |
| g040 | S8-24 | 2 | S8-24 |
| g041 | S8-25 | 6 | S8-03, S8-25 |
| g042 | S8-26 | 5 | S8-26 |
| g043–g045 | S8-27 | 26 | S8-27 |
| g046 | S8-28 | 9 | S8-28 |
| g047 | S8-29 | 8 | S8-29 |
| g048–g050 | S8-30 | 34 | S8-30 |
| g051–g052 | S8-31 | 19 | S8-31 |
| g053–g056 | S8-32 | 41 | S8-32 |
| g057–g059 | S8-33 | 26 | S8-33 |
| g060–g062 | S8-34 | 30 | S8-34 + Q16 |
| g063–g065 | S8-35 | 29 | S8-35 + Q17 |
| g066 | S8-36 | 9 | S8-36 + Q18 |
| g067–g072 | S8-37 | 64 | S8-37 + Q19 |
| g073–g075 | S8-38 | 29 | S8-38 + Q20 |
| g076–g077 | S8-39 | 15 | S8-39 + Q21 |

## Worker rules for g-batches

As `s82/GAP7PLAN.md` "Worker rules for f-batches" (and through it `s82/GAP6.md` and `s82/BRIEF.md`), with these names:

- One branch per batch, `feat/s82-gap8-gNNN`, fresh from `origin/develop`. Subject `feat(server): gap8 cards, batch gNNN`. Trailers
  `Sprint: S82 — Card coverage: sets outside Standard, newest first` and `Issue: #6479`. Push only; never open a PR.
- A seam is its own branch, `feat/s82-seam8-NN-<slug>`, and may carry its first batch. A batch whose `after` lists a seam waits until
  that seam has landed (the landed test in BRIEF.md; `s82/LANDED.md` maps `S8-NN` to its issue once opened).
- A batch with `needs_owner: true` is not started until the answer is recorded under "Owner answers" in this file. A card left out by an
  answer is recorded as skipped with the question number, not built.
- Every card ends Full with no caveats or is skipped with the exact clause and the missing piece, in the batch's commit message. Never
  weaker than printed. Planes follow docs/adding-cards.md "Plane cards"; conjured or copied names must be catalog cards.
- One-off buckets (S8-27–S8-33): the worker builds the card's own small seam inside the batch, as data, not a func on `Game`. A card
  whose piece turns out to need protocol and client work or an owner call is skipped with the clause, and the roll-up moves it.
- Generate oracle fixtures only for the batch's ids. The roll-up corrects `gap8.json` (a card in the wrong seam, a seam it also needs).


## Appendix: excluded cards

#### Q8 (24 cards)

Assquatch; Bosom Buddy; Cheap Ass; City of Ass; Dumb Ass; Flaccify; Fraction Jackson; Infinity Elemental; Just Desserts; Letter Bomb; Little Girl; Mons's Goblin Waiters; Mox Lotus; Necro-Impotence; Nerf War; Octo Opus; Omniclown Colossus // Pie-roclasm; Sauté; Smart Ass; Stone-Cold Basilisk; Supersize; Urza's Fun House; Wet Willie of the Damned; Xerex Squire.

#### Q9 (49 cards)

A Real Handful; Bar Entry; Boomstacker; Cardpecker; Chaos Confetti; Charm School; Cheatyface; Clay Pigeon; Cover the Spot; Cramped Bunker; D00-DL, Caricaturist; Dart Throw; Deadhead; Entirely Normal Armchair; Focused Funambulist; Form of the Approach of the Second Sun; Get Your Head in the Game; Gluetius Maximus; Goblin Sleigh Ride; Handcuffs; Handy Dandy Clone Machine; Hazmat Suit (Used); Hoisted Hireling; Hot Fix; Jalum Grifter; Juggletron; Knife and Death; Landfill; Mouth to Mouth; Ol' Buzzbark; Orcish Paratroopers; Phyrexian Librarian; Plate Spinning; Pointy Finger of Doom; Psychic Network; S.N.O.T.; Skull Saucer; Slaying Mantis; Sly Spy; Squirrel Stack; Standing Army; Surprise Party; Touch and Go; Trapeze Artist; Very Cryptic Command; Vile Bile; Volrath's Motion Sensor; Welcome to Australia; Windmill Farm.

#### Q10 (83 cards)

"Ach! Hans, Run!"; "Brims" Barone, Midway Mobster; Atinlay Igpay; Avatar of Me; Bad Ass; Blurry Beeble; Bog Humbugs; Bronze Calendar; Bureaucracy; Carnivorous Death-Parrot; Censorship; Cheer; Clam Session; Creature Guy; Deal Damage; Demo Tables; Devil K. Nevil; Drive to Work; Eggnogger's 'Stache; Emcee; Everythingamajig; Exit Through the Grift Shop; Eye to Eye; Farewell to Arms; Fat Ass; Frankie Peanuts; Game Knights Live; Gimme Five; Goblin Mime; Goblin S.W.A.T. Team; Granny's Payback; Head to Head; High Noon At Thunder Junction; Hurloon Wrangler; I'm Rubber, You're Glue; Impounding Lot-Bot; Infernal Spawn of Evil; Infernal Spawn of Infernal Spawn of Evil; Infernius Spawnington III, Esq.; It That Gets Left Hanging; Keeper of the Sacred Word; Kill! Destroy!; Knight of the Hokey Pokey; Ladies' Knight; Land Aid '04; Laughing Hyena; LobbyCon; Magic Word; Man of Measure; Mesa Chicken; Miss Demeanor; Moniker Mage; Mother of Goons; My First Tome; Name Dropping; National Museum; New Player's Journey; Number Crunch; Ow; Pin Collector's Booth; Pin Trading; Prismatic Wardrobe; Question Elemental?; Red-Hot Hottie; Retto, Family Racer; Rings a Bell; Rod of Spanking; Save Life; Shoe Tree; Side to Side; Sorry; Souvenir T-Shirt; Spell Counter; Spelling Bee; Stop That; The Actualizer; The Big Top; The Local Guides; The Majestic Duo; The Secret Lair; Toy Boat; Urza's Contact Lenses; Working Stiff.

#### Q12 (72 cards)

A-Town; Agoraphobic Phyrexian; Art Appreciation; At Least It's a Dry Heat; Autograph Book; Bad Knight; Bag Check; Better Than One; Blue Ribbon; Blufferfish; Carnival Barker; Chandra's Dragonmech; Chivalrous Chevalier; Common Courtesy; Defective Detective; Delphia, Undecided; Draw Team Lines; Explore the Local Scene; Fear of Going 0-2 Drop; Fifth Stage of Magic Design; Flavor Judge; Furnace Oriflamme; Gobsmacked; Good Knight; Guess Your Fate; Join the Winning Team; Kindslaver; Last-Minute Chopping; Metagamer; Nightmare Moon // Princess Luna; Now THIS Is Aether Racing; Omega-Level Threat; Phila, Unsealed; Phone a Friend; Photo Op; Pietra, Crafter of Clowns; Point to the Scoreboard; Rock Star; Sacrifice Play; Seasonal Sequels; Sex Appeal; Side Quest; Squirrel Dealer; Subcontract; Take the High Ground; Team Acceleration; Team Mage; Team Perseverance; The Art of Magic; The Egotistical Velociraptor; The Knight of Commentary; The Mystery Raceway; The Policy Maker; The Superlatorium; Ticking Mime Bomb; Tricky Mage; Unclaimed Battle Axe; Unclaimed Bird; Unclaimed Blessing; Unclaimed Cat; Unclaimed Tanadon; Underdog Racer; Urza, Academy Headmaster; Windy City Aven; Windy City Elemental; Winter's Demonmech; ______.

#### Q13 (47 cards)

A Container of Booster Packs; Amped Up; Animate Object; Artist Alley; Booster Tutor; Cardboard Carapace; Chaos Wrap; Collector Protector; Common Curve Filler; Ersta, Friend to All; Evy, Fang Keeper; Face to Face; Fear of Unsleeved Decks; Grimlock, Dinobot Leader // Grimlock, Ferocious King; Heroes of Kamigawa; Inspirational Antelope; Mark Ritual; Mishra's Toy Workshop; Mistakes Were Made; Mobile Clone; Myntasha, Honored One; Mysterious Hero; Now You See Me . . .; Old-Fashioned Vampire; Opening Ceremony; Pie-Eating Contest; Planequake; Questionable Cuisine; Royal Booster; Shrinking Plane; Stocking Tiger; Summon the Pack; Super-Duper Lost; Syx, Robot Overlord; The Ancient Dingus; The Beleaguered Boxer; The Chaos Keeper; The Charitable Drafter; The Collector; The Convention Enthusiast; The Pro Tour; The Rhystic Storyteller; Thopter Pie Network; Unknown Event; Unstickerify; Your Mana Rock; Yule Ooze.

#### Q14 (16 cards)

Decorated Knight // Present Arms; Double Cross; Double Deal; Double Dip; Double Play; Double Take; Gold Mine; Jester's Sombrero; Look at Me, I'm the DCI; Memory Bank; Multiversal Field Trip; Ruff, Underdog Champ; Shahrazad and Sindbad; Snapsail Rider; The Commander Recommender; Time Machine.

#### Q15 (2 cards)

Garbage Elemental; Jermane, Pride of the Circus.

#### ADR 0226 (4 cards)

Enter the Dungeon; Rule 104.3a; The Countdown Is at One; Tug of War.
