# S82 GAP10 plan: the 129 cards still unregistered after roll-up 99 (#6479)

This plan covers `s82/gap10_leftovers.json`: the GAP9 cards that origin/develop still does not register after roll-up 99 (#6515). It re-reads each card in `all-cards.json.gz`, checks develop for anything built since its skip, applies the owner's existing answers, groups the missing engine pieces into seams `S10-01`–`S10-21`, and asks the owner what no answer covers. It is a plan only: no engine code, no card.

- **Leftovers:** 129. The 30 with status "ready" are being built on `feat/s82-gap10-unreached-a` and `-b` and are left out of this plan (listed in `gap10.json` as `in_flight`). The other **99** are planned here:
- **To build after a seam:** 73, over 21 seams (`S10-01`–`S10-21`), none waiting on an owner decision. Six of them are Q23 or Q24 cards: the answers stand and they are seam work.
- **Ready now:** 2 (Maelstrom Archangel Avatar, Remnants of Beleren). Their blockers are already on develop or checked in on work/s82-cards (batch j001).
- **Newly excluded by existing answers:** 7. Q15 3, Q19 2, Q18 1, Q14 1.
- **Needs an owner decision:** 16. Q27 14, Q28 2.
- **Data pending:** 1 ("Zekes, Acid Rock Fan": the dump still prints its power and toughness as "?").
- **Batches:** 25 (`j001`–`j025`) in `s82/gap10.json`, one seam per batch. Every seam has eight cards or fewer, so each seam is one batch.

The arithmetic: 73 + 2 + 7 + 16 + 1 = 99; with the 30 in flight, 129.

Develop was read at `dfbb09545` (2026-12-08: roll-up 99 plus a Dependabot bump). No ADR number is reserved here. S10-01, S10-03, S10-12 and S10-13 are likely to need one; run the `docs/decisions/README.md` sweep when each starts (the range is 0001–0227 today). Every CR number below is quoted from a worker's clause or GAP9; none was checked against the CR text in this session, and none defines a seam.

## How the cards were checked

1. **Still unregistered.** No oracle ID in `gap10_leftovers.json` appears in any non-test `.go` file on origin/develop `dfbb09545` (only test files, `coverage/planar_cards.txt` and an import test mention a few).
2. **Clause.** Each card's clause is the latest bullet naming it (or its oracle-ID prefix) in the bodies of roll-ups 92–99 (#6507–#6515), which carry the S9 seam and h-batch workers' skips. Where they hold none, the clause in `gap10_leftovers.json` stands. `gap10.json` keeps the clause in `why` and says which in `source`. Clauses are quoted as the workers wrote them, so some still say a seam (S9-01, S9-07, S8-03, S8-12, S8-14) has "not landed"; step 4 says what has landed since.
3. **Oracle text.** Re-read for every card from `all-cards.json.gz` on work/s82-cards.
4. **Built since.** For each named piece the planner searched develop for it. What changed a card's status:
   - S9-01 (text-defined tokens) is on develop (`dungeon_master.go`, `elvish_champion_avatar.go`), so the Hat (Preston's Stage), Jimothy (The Tale of Jimothy) and Syr Acha (The Value Knight) tokens are no longer blockers.
   - Pools of Becoming is now a catalog card (`cards/effects/cards/p/pools_of_becoming.go`), so Seek Bolas's Counsel needs only the planeswalk and its two emblems.
   - `TurnTally.DamageDealers` keeps controller and mana cost, and S8-03's catalog copies (`game/catalog_card_copy.go`, `SameManaCost`) are on develop: Maelstrom Archangel Avatar is ready.
   - `s82/spellbooks.json` on work/s82-cards already holds the Remnants of Beleren spellbook (batch f209, Scryfall's `spellbook:` search, the source of every S7-18 list): Remnants is ready.
   - `EventManaPoolEmptied` (`game/mana.go`) exists, which halves Jace's Zendikar's piece. `ManifestFromHandsKeyedForEffect` exists, so "Manifest your hand" is no longer missing for The Battle of Dragon Brothers. The S8-03 set filter (`CatalogCardFilter`, `random_catalog_card.go`) covers its Legends Elder Dragon.
   - The Q24 land-commander seam is on develop (`CatalogLandCommander`), but `OracleFacts` (`game/oracle_facts.go`) still has no "can create Food tokens" fact, so The Waffle Restaurant waits on S10-11.
   - Still missing: pausable coin flips, cards underneath, multi-kind counters, per-emblem keys, a commander swap or token commander, super haste, activation of another player's objects, a type-equivalence read, and an all-zones overlay. No identifier for any of them exists on develop.
5. **Classification.** As GAP9: an existing answer is applied where the clause shows the card is the kind it leaves out; a card goes to a new owner question only when its text admits more than one reading and no answer settles it.

The triage is a plan, not a ruling. A worker who finds a piece its seam does not list names it in the batch's commit message, and the roll-up corrects `gap10.json`.

## Newly excluded by existing answers (not work)

Each card below hit text that an answer already leaves out. The planner applied that answer instead of asking again. If the owner reads one differently, it moves to a seam.

**Q14** (1)

- **Modular Monstrosity** (ulst): Modular Monstrosity: "a keyword you haven't chosen for a card named Modular Monstrosity today" is a record of a player's choices that reaches other games. Q14 (a) reads C2's own game history only for games won or lost, and leaves the rest out; keeping this record would also be a new store of data about a person (ADR 0149).

**Q15** (3)

- **Scavenger Hunt** (unf): Scavenger Hunt (8eae6e13): "five or more creatures" is a count of figures in the art and "words or numbers" is not a Tagger tag. S9-08 left each variant whose items are not exact tags out under Q15 (b), decided per variant.
- **Scavenger Hunt** (unf): Scavenger Hunt (7affe0f9): "a liquid other than water" is not a tag (the liquid tag without water misses an artwork with both water and another liquid). Q15 (b), as S9-08 decided per variant.
- **Scavenger Hunt** (unf): Scavenger Hunt (6783711c): "a metallic creature": Tagger's metallic tag is also on artworks with no creature (Darksteel Ingot, Mana Screw), so it is not that item. Q15 (b), as S9-08 decided per variant.

**Q18** (1)

- **Treizeci, Sun of Serra** (ph22): Treizeci, Sun of Serra: "create a Serra Angel token" names a token with no printed token card (all-cards.json.gz has Angel tokens but no Serra Angel token) and does not describe it. Q18 (a) leaves named-only tokens out, as Wurmcoil Broodmother and The Paradise Bird.

**Q19** (2)

- **Blue Screen of Death** (unk): Blue Screen of Death: "Legendary Instant Artifact Enchantment ... enters with 108 curse counters." An instant can't enter the battlefield (CR 304.4), so it works only under a rule rewrite letting an instant be a permanent. The S9-09 worker applied Q19 (a); its priority clock falls with it.
- **Trash Panda** (unk): Trash Panda: "When Trash Panda dies, put it into target opponent's graveyard" puts a card in a graveyard that is not its owner's, against CR 404.2, and "Opponent dredge 4" returns it from there to that opponent's hand. A one-card rewrite of where cards live, the kind GAP9 left out under Q19 (Split into Three Parts, The Sprinkler of Stardust).

## Ready now: 2 cards, j001

- **Maelstrom Archangel Avatar** (pmoa): Maelstrom Archangel Avatar's two blockers are now on develop: `TurnTally.DamageDealers` keeps the dealer's controller and mana cost (`TestDamageDealersKeepControllerAndManaCost`), and S8-03's catalog copies are in `game/catalog_card_copy.go` (`RandomCatalogCardsForEffect` with `CatalogCardFilter`'s mana-cost filter, `SameManaCost`; `CopyCatalogCardsAndOfferCastForEffect`). A token copy of a chosen card copy and a free cast of an instant or sorcery copy are on that seam. If the worker finds a piece missing, it names it in the commit.
- **Remnants of Beleren** (yfra): Remnants of Beleren: the worker skipped it because no Beleren Spellbook list was on develop, but the list is checked in on work/s82-cards: `s82/spellbooks.json` ("Remnants of Beleren", batch f209, from Scryfall's `spellbook:` search, the source every S7-18 list came from; 15 Jace names, each a catalog card). Add it to `cards/effects/spellbooks.go` and its conjurable records; the empower replacement fits `cards/effects/empower_jace.go`.

## Seams

| Seam | Title | Cards | Batch | Joins if the owner answers build |
|---|---|---|---|---|
| S10-01 | Characteristics and copies that outlast a zone change: a card's own conditional characteristics, deck-choice costs and abilities, and copy effects that last in every zone | 6 | j002 | The Faction Dragon; Your Favorite Missing Character |
| S10-02 | Type and subtype equivalence | 2 | j003 | — |
| S10-03 | Commanders III: a commander swap, a token commander, secret commanders, granted disguise from the command zone, a companion cast from outside the game | 4 | j004 | Barce, Friend Finder; The Good Gamers |
| S10-04 | Activating abilities of another player's objects | 2 | j005 | — |
| S10-05 | Several emblems from one card, and a planeswalk outside Planechase | 2 | j006 | — |
| S10-06 | One-offs: planes | 6 | j007 | Circus of the Sun; Event Horizon |
| S10-07 | Coins and dice IV: a pausable coin flip, rolls inside replacements, the roll's cause | 4 | j008 | Pippa, Duchess of Dice; Saga of Krark Losing His Thumb |
| S10-08 | Putting a card onto the battlefield in combat from the hand: super haste and blocking ninjutsu | 3 | j009 | — |
| S10-09 | Random targets II: a chosen number of random targets, dependent random targets and a random opponent | 2 | j010 | — |
| S10-10 | Choose-one spells that perform several modes | 2 | j011 | — |
| S10-11 | Token data from Scryfall: the tokens a card can make and a token's own Oracle text | 3 | j012 | — |
| S10-12 | Cards underneath a permanent | 2 | j013 | — |
| S10-13 | Counters II: a counter that is two kinds at once, and counters read as another kind | 2 | j014 | Wrath of Sod |
| S10-14 | Lending abilities: borrowed statics and keywords, keyword-ability marks, grantable ingest and devoid | 6 | j015 | The Kami Knight |
| S10-15 | One-offs: costs and announcements | 6 | j016 | — |
| S10-16 | One-offs: casting | 4 | j017 | Standard Procedure; Niv-Mizzet's Diary |
| S10-17 | One-offs: library and search | 2 | j018 | — |
| S10-18 | One-offs: triggers and replacements | 3 | j019 | Trigger Happy; The No Mana Bard |
| S10-19 | One-offs: combat | 3 | j020 | — |
| S10-20 | One-offs: players | 5 | j021 | The Zonian Brawler |
| S10-21 | One-offs: faces and face-down cards | 4 | j022 | — |

Every seam follows AGENTS.md. Snapshot changes stay additive within `SnapshotSchemaVersion` (re-record the shape), and fixtures are never edited. A new route from `Game` to a func is classified in `closure_fields.txt`, and the census only falls. Effect keys are never renamed or reused, and stack items name their catalog row. A wire change updates `docs/protocol.md` and `client/src/lib/protocol.ts`, and labels go through `L.<key>`. A seam is its own branch (`feat/s82-seam10-NN-<slug>`), opened as a `seam` issue under #6479 before work starts. A one-offs seam (S10-06, S10-15–S10-21) is built inside its batch, one card's piece at a time, as S9-17–S9-22 were. A card whose piece turns out to need more than its seam lists is skipped with the exact clause, not shipped weaker.

### S10-01 Characteristics and copies that outlast a zone change: a card's own conditional characteristics, deck-choice costs and abilities, and copy effects that last in every zone (6 cards, j002)

A characteristic overlay stored on the Card (not a battlefield static) and read in every zone, on the shape `game/perpetual.go` already uses for perpetual changes (S7-04): a conditional name, base P/T and keywords keyed to the card's intensity (Awestruck Cygnet; `perpetual.go`, the intensity record from S7-14), a type added to your artifacts and enchantments everywhere (Valko; its Rulebreaker deck rule is `deck/rulebreaker.go`), a mana-cost increase and abilities switched on by the deck-list choice stored by S9-07 (`cards/effects/deck_choices.go`; Built Bear), and a copy effect that survives zone changes instead of falling back to `Card.PrintedSelf` (CR 400.7): Banned Eldraine Card (a pay-one-of-N additional cost naming the copied card, then a rest-of-game copy in all zones), Enolc (a copy of your other commander, name kept, read by the deck checker; its cast clause rides S9-11's `cast_as.go`) and Kallist Rhoka (a copy effect made while it is a spell that carries to the permanent, plus a simultaneous two-way exchange of copiable values; `game/copy.go`, `duration_copy.go`). Snapshot: an additive overlay field on Card. Probably an ADR (run the `docs/decisions/README.md` sweep). The Faction Dragon (Q27) and Your Favorite Missing Character (Q28) join this seam if their answers say build.

Cards and the clause that put them here:

- **Awestruck Cygnet**: Awestruck Cygnet: "As long as this card's intensity is 3 or more, it has base power and toughness 4/4, has flying and vigilance, and is named Radiant Swan." "This card" makes it a characteristic change in every zone, its name included (its own "cards you own named Awestruck Cygnet" reads it). Statics apply on the battlefield only, and no seam changes a card's name or P/T in a hand or a library.
- **Valko Indorian, Researcher**: Valko Indorian, Researcher: "Artifacts and enchantments you own everywhere become both types." Missing: a type change on cards in every zone (statics apply on the battlefield only), and the Rulebreaker deck rule reading those types.
- **Built Bear**: Built Bear (9a422c31): "Legacy (During deckbuilding, circle any number of the following...)". A per-card deck-building choice carried into the game (S8-14, not landed): deck format, importer and client.
- **Banned Eldraine Card**: Banned Eldraine Card (g009): "As an additional cost ... pay {B}, {3}{R}{G}, ... It becomes a copy respectively of <card> for the rest of the game in all zones": no pay-one-of-N additional cost that picks a card, and no copy effect on a spell that lasts in every zone.
- **Enolc, Perfect Clone**: Enolc, Perfect Clone: "If Enolc is one of two partner commanders, it's a copy of your other commander except it retains its name. (Including mana cost.)" is a layer-1 copy that lasts in every zone and reaches deck building (S9-10, not built). Its second ability ("cast it as though it was a copy of any of your commanders") could ride S9-11, but the card cannot ship without the first.
- **Kallist Rhoka**: Kallist Rhoka: "When you cast Kallist Rhoka ... Kallist Rhoka becomes a copy of that creature or planeswalker, and that creature or planeswalker becomes a copy of Kallist Rhoka": no copy effect on a spell that carries to the permanent it becomes (CR 400.7), and no simultaneous two-way swap of copiable values.

### S10-02 Type and subtype equivalence (2 cards, j003)

An as-though equivalence between two types read by every type check: Food and Junk tokens for Bin Chicken (optional per use: sacrifice choices, counts, the tokens' own abilities), and two creature types chosen as the game begins for The Convincing General ("among your creatures and creature cards everywhere", so it is read off the battlefield too, and its commander-only choice sits beside S8-14's `commander_variants.go`). One predicate (`HasSubtype` and the type-line readers in `game/characteristic.go`) consulting a per-player equivalence table, snapshot additive. No partial version: a check that misses one reader ships it weaker than printed.

Cards and the clause that put them here:

- **Bin Chicken**: Bin Chicken: "You may treat Food tokens as though they were Junk tokens and vice versa" needs an optional as-though subtype equivalence read by every Food/Junk check (sacrifice choices, counts, token abilities); no such seam, and a partial one would be weaker than printed.
- **The Convincing General**: The Convincing General: "treat those two types like they're the same among your creatures and creature cards everywhere" needs a type-equivalence read in every creature-type check (layered and off the battlefield), plus an as-the-game-begins commander choice.

### S10-03 Commanders III: a commander swap, a token commander, secret commanders, granted disguise from the command zone, a companion cast from outside the game (4 cards, j004)

On `game/commander_followups.go`, `commander_tax_reset.go`, `companion.go` and `deck/companion*.go`: making a card a commander mid-game and ending another's status (The Tale of Jimothy's token commander; its Jimothy token is an S9-01 text-defined row, now on develop), per-viewer redaction of the command zone with lobby and pregame not naming commanders and a reveal on first cast (Command From the Shadows; lobby, protocol and client), a static-granted face-down cast from the command zone with tax whose turn-face-up cost comes from the grant, not the catalog row (Disguise Agent; ADR 0118's `GrantedAlternativeCost` refuses `Offer.FaceDown`, ADR 0082 decision 4 reads `FaceDownCast.FaceUpCost` off the row), and a companion cast directly from outside the game without the {3} (The Companion of the Wilds; its deck check by printing set is `deck/deck_by_printing.go`). Wire: additive command-zone view fields. Probably an ADR. Barce (Q27) and The Good Gamers (Q28) join if answered build.

Cards and the clause that put them here:

- **The Tale of Jimothy**: The Tale of Jimothy: "I — Create Jimothy, a legendary 2/1 green Raccoon with ..." is a token defined only by the card's text (S9-01, not built; no branch), and "If it is, Jimothy is also your commander" needs a token made a commander.
- **Command From the Shadows**: Command From the Shadows: "Players play with each of their commanders face down and secret until they cast them for the first time." Needs a per-viewer redaction of the command zone, a lobby and pregame that do not name commanders, and a first-cast reveal: lobby, protocol and client work beyond this seam.
- **Disguise Agent**: Disguise Agent: "Commanders you own have disguise. Their disguise cost is equal to their mana cost." A face-down cast granted by a static (ADR 0118's GrantedAlternativeCost refuses Offer.FaceDown), from the command zone with the tax, and a turn-face-up whose cost comes from a grant: FaceDownCast.FaceUpCost is read off the card's own catalog row (ADR 0082 decision 4), so a face-down commander with a granted disguise …
- **The Companion of the Wilds**: The Companion of the Wilds: "Old Companion — Your starting deck contains only cards from WOE, WOC, and playtest cards. (You may cast this from outside the game if this is companion without paying {3} first.)" Needs S9-07's deck check by printing (on feat/s82-seam9-07-deck-choices, not on develop) and a companion cast directly from outside the game.

### S10-04 Activating abilities of another player's objects (2 cards, j005)

An activation permission "as though you controlled it" for a permanent or command-zone object you do not control: the engine permission beside `game/any_player_activation.go` (which covers only abilities that say any player may activate them), per-viewer ability rows stamped on another seat's object the way S9-02 stamps a plane's rows for its controller, the legal-move enumerator walk, and the client's activate affordance on an object you do not control. First Officer (Rank) activates another player's rank ability once (Q23 reading); The Fearsome Flock activates opponents' artifacts' abilities, and also needs split second on an activated ability (`game/split_second.go` keys on spells today).

Cards and the clause that put them here:

- **First Officer (Rank)** *(built under owner answer Q23)*: First Officer (Rank) (6291b9e4): "activate another player's rank ability" — needs another seat's rank activation: an engine permission, per-viewer ability rows on another seat's rank in the view, and the client's activate affordance there. Not small.
- **The Fearsome Flock**: The Fearsome Flock (de5b1984-205f-481b-9c42-d72d69e65308): "split second level up {2}{U}" and "You may activate abilities of artifacts your opponents control as though you control them." Missing: split second on an ACTIVATED ability (split_second.go keys on spells), and activating another player's permanents' abilities as though you controlled them (any_player_activation.go covers only abilities that say any player …

### S10-05 Several emblems from one card, and a planeswalk outside Planechase (2 cards, j006)

A per-emblem key so one card can file several different emblems (`game/emblem.go`, `cards/effects/emblem.go`; `CreateEmblemForEffect` keys on the source's catalog key): Davriel, Soul Broker (seven of the sixteen Q16 offers and conditions in `s82/data/q16_digital_definitions.json` are emblems, one granting "+2: Draw a card" to Davriel planeswalkers only) and Seek Bolas's Counsel (two different emblem modes). Seek Bolas's Counsel also planeswalks to Pools of Becoming outside a Planechase game as its Q23 reading says (face up in the command zone, no planar deck, no planar die); Pools of Becoming is now a catalog card (`cards/effects/cards/p/pools_of_becoming.go`), and the planar zone is `game/planechase_slice6.go` / `planechase_sources.go`.

Cards and the clause that put them here:

- **Davriel, Soul Broker**: Davriel, Soul Broker: "−2: Accept one of Davriel's offers, then accept one of Davriel's conditions." Missing: a per-offer emblem key (the engine files one emblem per card, game.CreateEmblemForEffect keyed on the source's catalog key; seven of the sixteen offers and conditions are different emblems), an emblem static that grants "+2: Draw a card" to Davriel only, and the sixteen Q16 definitions as engine effects.
- **Seek Bolas's Counsel** *(built under owner answer Q23)*: Seek Bolas's Counsel (022667d0): "Planeswalk to Pools of Becoming" — planeswalking with no planar deck outside Planechase is not built, and its two different emblems need more than the one Spec.Emblem a card has.

### S10-06 One-offs: planes (6 cards, j007)

Each plane's own piece on the planar zone of S9-02 (on develop: plane activations stamped per seat, `L.planeAbility`): plane mana abilities, walking the planar zone in `game.supportedManaAbilityZones`, the auto-tapper and the view's mana rows (The Food Court); a static on `EventManaPoolEmptied` (`game/mana.go`) that turns lost mana into life loss, and "drain target player's mana" (Jace's Zendikar); a crime gate applied at announcement only, not at resolution (`game/crime.go`), and an exile that lasts until the game leaves the plane (Jace's Thuuuuunder Junction); a library card that is an artifact with an ability activated from the top of the library (Stroopwafel Cafe); a gate at every tap site (costs, convoke, crew, mana abilities, autotap) plus a planar walk in the convoke cost (Ood Sphere; `convoke_grant.go`); a duration-limited flash grant to the cards in a hand and the "magic trick" event, with the Hat token as an S9-01 text-defined row (Preston's Stage, Q23 reading). Event Horizon and Circus of the Sun (Q27) join if answered build.

Cards and the clause that put them here:

- **The Food Court**: The Food Court: "Sacrifice three Foods: Add {W}{U}{B}{R}{G}. Activate only once each turn and only during your turn." is a mana ability (CR 605.1a) of a face-up plane; the mana path, its enumerator walk, the view's mana rows and the client do not walk the planar zone (game.supportedManaAbilityZones). Missing piece: plane mana abilities.
- **Jace's Zendikar**: Jace's Zendikar: "A player losing unspent mana causes that player to lose that much life." (no hook when a mana pool empties) and "drain target player's mana" (untap their lands, activate a mana ability of each, they lose it, you add it: no such action).
- **Jace's Thuuuuunder Junction**: Jace's Thuuuuunder Junction: "Players can't commit crimes" must stop the act of targeting (CR 700.13) at announcement only, but target legality is one function for announcement and resolution (a resolution-time gate would wrongly fizzle spells cast before the plane); and "exile all outlaws until the game leaves this plane" needs a plane-leaves duration.
- **Stroopwafel Cafe**: Stroopwafel Cafe: "The top card of each player's library is a Food artifact ... Activate this ability from the top of the library." and "may play cards from the top of their library": a library card as an artifact with an ability activated from the library (enumerator, protocol, client).
- **Ood Sphere**: Ood Sphere: "those creatures can't become tapped unless they're being declared as attackers" needs a gate at every tap site (costs, convoke, crew, mana abilities, autotap, effects), and "Noncreature spells have convoke" from a plane needs a planar walk in the convoke cost.
- **Preston's Stage** *(built under owner answer Q23)*: Preston's Stage (804c913e): "they create a Hat token" — the Hat is a text-defined token (no printed token); needs S9-01, not on develop.

### S10-07 Coins and dice IV: a pausable coin flip, rolls inside replacements, the roll's cause (4 cards, j008)

On S8-04's modify window (`game/dice_roll.go`) and the coin doors (`coin_flip_keyed.go`, `coin_flip_rules.go`, `effect_api_random.go`): route uncalled flips (`FlipCoinsForEffect`, about 80 callers) through a door that can park, so a reflip window (Goblin Bookie) and a flip-to-d20 replacement (Pokey, both directions, "counts as" the other) can ask; a damage replacement that pauses for the dice door (Goblin Bowling Team); and a roll event naming the spell, ability or Attraction visit that caused it, copied from last known information after it has left the stack (Goblin Blastronauts). Keyed stream as ADR 0054. Saga of Krark Losing His Thumb and Pippa (Q27) join if answered build.

Cards and the clause that put them here:

- **Goblin Bookie**: Goblin Bookie (5160e929-48ea-4620-be54-20ea7b6fc964): "{R}, {T}: Reflip any coin or reroll any die." Missing: a window after a coin flip in which a coin can be reflipped. Uncalled flips return their faces synchronously to ~78 callers (FlipCoinsForEffect, FlipCoinForEffect), so no flip can pause; the die half alone is weaker than printed.
- **Pokey, the Scallywagg**: Pokey, the Scallywagg (146fe477-129f-42af-825d-6e524089fd5a): "If you would flip a coin, you may instead roll a d20. ... If you would roll a d20, you may instead flip a coin. (It counts as flipping a coin, not rolling a die.)" Missing: the same pausable coin-flip door for the mid-flip choice, and a way for the dice door to hand a roll to the coin door so it counts as a flip.
- **Goblin Bowling Team**: Goblin Bowling Team (29d6b745-97be-4f38-88f7-9408302aae74): "it deals that much damage plus the result of a six-sided die roll to that permanent or player instead." Missing: a damage replacement that pauses for the dice door. The damage window settles inline, and a settled roll would deny the players whose ignore question or modifier the roll can ask.
- **Goblin Blastronauts**: Goblin Blastronauts (d6581fa6-d2a2-4a19-8a7a-1de7e236e3bf): "copy the spell, ability, or Attraction visit that caused you to roll that die." Missing: a roll event that names the stack object that caused it, and a copy of a spell or ability that has finished resolving (a die is rolled as its spell or ability resolves, so the trigger resolves after it has left the stack; the engine copies only an item still on the …

### S10-08 Putting a card onto the battlefield in combat from the hand: super haste and blocking ninjutsu (3 cards, j009)

A declare-attackers special action from the hand (super haste: tapped and attacking, then a deferred mana payment window during your next turn with a loss at that turn's end step if unpaid) for Rocket-Powered Turbo Slug and Need for Speed (which grants it at speed 4); and the mirror of ninjutsu for blockers (Reverse Ninja's Ustujnin: return a blocking creature, put this card onto the battlefield blocking the same creature). Files: `game/ninjutsu.go`, `special_action.go`, the combat declaration; a new wire action, a legal move and a client button each (labels through `L.<key>`).

Cards and the clause that put them here:

- **Rocket-Powered Turbo Slug**: Need for Speed (Not the Odyssey One) (0979b529-7427-4d5e-9bc7-6909ad4e8853) and Rocket-Powered Turbo Slug (8b7368a1-ac21-4bf4-a598-8f20c4ca5cb0): "super haste (You may put this card from your hand onto the battlefield tapped and attacking during your declare attackers step ... you lose the game at the beginning of your next turn's end step unless you pay this card's mana cost during that turn.)" Missing: a …
- **Need for Speed (Not the Odyssey One)**: Need for Speed (Not the Odyssey One) (0979b529-7427-4d5e-9bc7-6909ad4e8853) and Rocket-Powered Turbo Slug (8b7368a1-ac21-4bf4-a598-8f20c4ca5cb0): "super haste (You may put this card from your hand onto the battlefield tapped and attacking during your declare attackers step ... you lose the game at the beginning of your next turn's end step unless you pay this card's mana cost during that turn.)" Missing: a …
- **Reverse Ninja**: Reverse Ninja (ef59c3c6-4e99-4d84-9a94-878cc02326b9): "Ustujnin {B} ({B}, Return a blocking creature you control to hand: Put this card onto the battlefield from your hand blocking the same creature.)" Missing: a declare-blockers special action from the hand; the ninjutsu door returns an unblocked attacker only. Needs a new wire action and the client.

### S10-09 Random targets II: a chosen number of random targets, dependent random targets and a random opponent (2 cards, j010)

On `game/random_target_announce.go` (one random target per printed clause today): a player-chosen count of random targets announced with the activation and priced per target in coloured mana, with its wire field and client control (Goblin Polka Band); and a target walk that rolls a card type and a random opponent before drawing a second random target that depends on the first (Power Struggle, Q23 reading: "the same type" is the type rolled for the first target).

Cards and the clause that put them here:

- **Goblin Polka Band**: Goblin Polka Band (ca1bc31a-2cb1-4630-8513-a68816938c8a): "{2}, {T}, Pay {R} for each target: Tap any number of random target creatures." Missing: a player-chosen NUMBER of random targets announced with the activation and priced in red mana per target. random_target_announce.go draws one target per printed clause; a variable clause count tied to a coloured per-target cost has no announce seam, no wire field for the …
- **Power Struggle** *(built under owner answer Q23)*: Power Struggle (159789a3): "random target ... of the same type that a random opponent controls" — the trigger target walk cannot roll a card type and a random opponent before drawing two dependent random targets.

### S10-10 Choose-one spells that perform several modes (2 cards, j011)

Run a modal spell's resolution once per chosen mode, each pass seeing only its mode and its own target group and parked behind that pass's prompts the way `game/mode_walk.go` walks `ModeDoing` bullets, or move every choose-one catalog card's bullets to per-bullet `ModeDoing` effects (108 catalog cards resolve through one `OnResolve` reading `ctx.HasMode`). Then Far Out's mode-count rule (built and reverted once) and Your Wish Is My Command's extra mode (on `feat/s82-seam6-h-your-wish-is-my-command`) can switch on without a choose-one spell silently dropping a mode. Bot enumerator and the client mode picker take the new count.

Cards and the clause that put them here:

- **Far Out**: Far Out (562b4a2f): "Rather than choose the indicated number of modes for spells and abilities you control, you may choose one or more modes." The mode-count rule was built and reverted: 108 catalog modal cards resolve through one OnResolve that reads ctx.HasMode (50 of them with a switch that runs a single bullet), so extra modes Far Out lets a choose-one spell take would be silently dropped. Missing piece: every …
- **Your Wish Is My Command**: Your Wish Is My Command (47a6a5e9-61a2-45a8-b2b9-90d12d16658d): "If you cast a modal spell this way, you may choose an additional mode." The extra-mode permission exists on the unmerged feat/s82-seam6-h-your-wish-is-my-command, but a choose-one catalog spell written with an OnResolve that switches on its first mode (Rakdos Charm) would accept a second mode and silently not perform it. Missing: the engine running a …

### S10-11 Token data from Scryfall: the tokens a card can make and a token's own Oracle text (3 cards, j012)

Data, then small readers. Extend `game/oracle_facts.go` (`OracleFacts.MakesToken` today) with the token rows a card can create, from Scryfall's `all_parts` matched to C2 token templates (`cards/effects/tokens_table.go`, `token_catalog.go`): The Waffle Restaurant's "cards that can create Food tokens" deck rule (its land-commander half is on develop, `CatalogLandCommander`, Q24 a) and The Traveling Postman's "a token of the type of your choice that card can create" over random catalog picks (`game/random_catalog_card.go`). Give a token row its printed token's Oracle text facts (the token printing the Q25 work now records for art), so capital offense can count a token's capital letters (`OracleFacts.CapitalLetters` exists for cards). The lead regenerates the facts with the Scryfall refresh; snapshot untouched.

Cards and the clause that put them here:

- **The Waffle Restaurant** *(built under owner answer Q24)*: The Waffle Restaurant: "your deck can contain any basic land cards and cards of any color identity that can create Food tokens" needs S8-12's "can create Food tokens" Oracle fact, which is not on origin/develop (it is on feat/s82-seam8-12-printed-facts-2, being merged in roll-ups 94/95).
- **The Traveling Postman**: The Traveling Postman: "choose Magic cards at random until you find one that creates a token other than a copy. Create a token of the type of your choice that card can create." Missing: a per-card list of the token rows a card can create (Scryfall all_parts matched to C2 token templates), a checked-in data file this seam has no source for.
- **capital offense**: capital offense: "x is the number of times a capital letter appears in its rules text". Missing: rules text for tokens that are not copies (no oracle ID; token rows carry no printed token Oracle text, ADR 0078), so a Treasure's or a Bird's text cannot be read.

### S10-12 Cards underneath a permanent (2 cards, j013)

A new object relation: cards held underneath a permanent, carried by every zone move, the snapshot (additive) and the client (shown on the permanent). Mountain Mover puts a Mountain card from outside the game underneath it and puts them all onto the battlefield when it leaves; Weaponized Scrap's upgrade covers another artifact, which every rule then ignores, and takes it along wherever it goes. Not linked exile: the cards are in no zone. An ADR (run the sweep).

Cards and the clause that put them here:

- **Mountain Mover**: Mountain Mover (5801dc62-dfc7-47bb-b824-7ca33021869e): "put a Mountain card from outside the game underneath it" / "When Mountain Mover leaves the battlefield, put all cards underneath it onto the battlefield." Missing: cards underneath a permanent. C2 has no such object relation; modelling it as linked exile would put the cards in a zone the card does not, and the client has nowhere to show them. Needs a new …
- **Weaponized Scrap**: Weaponized Scrap (0f79d896-6e17-41d7-8078-0627f7e1b71b): "Upgrade (This creature enters covering another artifact you control ... Ignore the artifact it's covering. Anywhere this card goes, cards underneath it also go.)" Missing: the same pile underneath, plus a covered permanent that every rule ignores.

### S10-13 Counters II: a counter that is two kinds at once, and counters read as another kind (2 cards, j014)

Counters are a map of one kind to a count; Oozeavite's keyword counters that are also +1/+1 counters need a counter carrying a second kind (counters, snapshot and wire, a schema bump if not additive), plus moving a counter as a damage replacement. Takesies // Backsies needs a turn-long reading of every counter as -1/-1 by every reader (P/T, the CR 704.5q cancel, +1/+1 checks, loyalty, defense). Files: `game/counters*.go`, the layer pass. Wrath of Sod (Q27) joins if answered build. Likely an ADR.

Cards and the clause that put them here:

- **Oozeavite**: Oozeavite (165d3bf9-6cdc-4866-895b-60306accaeef): "a vigilance, reach, trample, and hexproof counter ... These are also +1/+1 counters." Missing: a counter that is two kinds at once; counters are a map of one kind to a count, so it is a model change across counters, snapshots and the wire.
- **Takesies // Backsies**: Takesies // Backsies (248dce5e-a217-4dde-90b1-c68e4ed09ba7): "Until end of turn, treat all counters as -1/-1 counters." Missing: a turn-long rewrite of every counter's kind for every reader (P/T, the CR 704.5q cancel, every "+1/+1 counter" check, loyalty and defense). Takesies alone cannot ship without the fused half.

### S10-14 Lending abilities: borrowed statics and keywords, keyword-ability marks, grantable ingest and devoid (6 cards, j015)

Extend the borrow seam (`game/borrowed_abilities.go`, `cards/effects/borrowed_abilities.go`, ADR 0155; activated and triggered rows only today) to statics and keywords in layer 6: Do-It-Yourself Seraph (the text boxes of cards exiled with it), Polis the Planeshifter (all abilities of a randomly chosen plane, and "do its chaos ensues effect"), Huge Truck (a permanent grant of the backup abilities a backup trigger shares; today they live inside `effects.BackupAlso`'s closure, so the trigger must publish them). Mark catalog rows that are keyword abilities so they can be lent (Brigid's thoughtweft; only a few `TriggeredAbility.Keyword` rows are marked) and listed (Some Disassembly Required, which also needs a prompt dividing a set of abilities among targets). Convert the ingest cards to a grantable keyword as flanking was in #5784, and let a granted devoid make a creature colourless from the grant's timestamp (Oddric, Q23 reading). The Kami Knight (Q27) joins if answered build.

Cards and the clause that put them here:

- **Do-It-Yourself Seraph**: Do-It-Yourself Seraph: "This creature has the text box of each card exiled with this creature in addition to its own": the borrow seam (ADR 0155, game.AbilityBorrow) lends activated and triggered rows only; the exiled cards' static abilities and keywords have no layer-6 borrow.
- **Polis the Planeshifter**: Polis the Planeshifter: "Polis the Planeshifter has all abilities of the last chosen plane." and "do Polis the Planeshifter's chaos ensues effect": a creature that borrows a random plane's abilities has no seam.
- **Huge Truck**: Huge Truck: "Whenever another creature you control becomes the target of a backup ability, Huge Truck permanently gains all of the backup abilities shared this way": what a backup trigger shares lives inside its resolution closure (effects.BackupAlso's grant key, mods and keywords), so nothing a watcher of the targeting can read names it.
- **Brigid, Who's Seen Some Stuff**: Brigid, Who's Seen Some Stuff (f4bf3077): "A creature with thoughtweft has all printed keyword abilities of other creatures you control with thoughtweft." The engine's keywords are tokens; champion, ward and other keyword abilities written as catalog rows carry no "keyword ability" mark, so they can't be lent; a token-only thoughtweft is weaker than printed. Needs a seam tagging catalog rows as keyword abilities.
- **Some Disassembly Required**: Some Disassembly Required: "Distribute the sacrificed creature's keyword abilities among any number of other target creatures" needs a prompt dividing a set of abilities among targets: protocol and client work.
- **Oddric, Lunar Marquis** *(built under owner answer Q23)*: Oddric, Lunar Marquis (99db3404): "...ingest..." — ingest is a per-card trigger (OldB305Ingest), not a grantable keyword; needs the flanking-style (#5784) conversion of the ingest cards.

### S10-15 One-offs: costs and announcements (6 cards, j016)

Each card's own cost piece on the cast and activation path, with its wire field and client picker: loyalty spent as mana of any colour (Ashiok, Genderfear: a payment source on `cast_spell`, the auto-tapper and preview); the {D} land-drop symbol in a mana cost and in "you may pay {D}" (Boulder Jockey: cost parser, payment from `land_drops.go`, client mana symbol); Cleaver Blow's multicleave, whose bracket combinations each need their own target clause (TargetSpecUnderOptionalCosts takes the first paid cost's clause); an additional cost paid from the outside-the-game pools with a same-artist, different-names set rule (Greatest Show in the Multiverse; ADR 0191/0198, `cast_outside.go`); three announced variables, two fixing target counts (The Ultimate Nightmare of Wizards of the Coast Customer Service); and mana tagged by whether its activation made you lose life, with a source restriction on a granted graveyard-cast permission honoured by the pool solver and auto-tapper (Yawgmoth's Day Planner).

Cards and the clause that put them here:

- **Ashiok, Genderfear**: Ashiok, Genderfear (addc7c0e): "cast cards your opponents own in exile with deceit counters on them by spending loyalty from planeswalkers you control as though it were mana of any color." Missing: loyalty as a payment source on cast_spell (a new payment list, the auto-tapper and preview, and a client picker for how much loyalty from which planeswalker).
- **Boulder Jockey**: Boulder Jockey (e8b11347): "{D} is a land drop. You may give up one potential land drop this turn to pay for {D}." Missing: a {D} symbol in the cost parser, payment from the land-drop count in a mana cost and in a triggered "you may pay {D}", and the client's mana-symbol rendering.
- **Cleaver Blow**: Cleaver Blow (fd92bb50): "Multicleave {1} (... For each time you do, choose a paired set of square brackets and remove the words in between.)" The six brackets fit six {1} optional costs, but three of them rewrite the one target clause together: TargetSpecUnderOptionalCosts takes the first paid cost's clause, so the 8 combinations need a per-combination clause on the engine side and a per-combination legal set on …
- **Greatest Show in the Multiverse**: Greatest Show in the Multiverse (9f020b18): "As an additional cost to cast this spell, exile five instant and/or sorcery cards you own with the same artist and different names from outside the game." Missing: a cast-time additional cost paid from the outside-the-game pools (ADR 0191/0198) with a same-artist, different-names set rule, and its client picker.
- **The Ultimate Nightmare of Wizards of the Coast® Customer Service**: The Ultimate Nightmare of Wizards of the Coast® Customer Service (9adc9df1-bab0-4458-9453-7028f23693b8): "{X}{Y}{Z}{R}{R}: deals X damage to each of Y target creatures and Z target players or planeswalkers." Missing: three independently announced variables, two of them fixing target counts; the cast path announces one X.
- **Yawgmoth's Day Planner**: Yawgmoth's Day Planner (22f5e27d): "Only mana produced by abilities that caused you to lose life may be spent to cast spells this way." Mana is not tagged by whether its ability made its controller lose life.

### S10-16 One-offs: casting (4 cards, j017)

A cast permission that fixes the spell's target (Ring Out: its library trigger exists in `trigger_zones.go`; `CastPermission` carries no target and the client's target picker must honour it); casting from another player's outside-the-game container, shown to one viewer (Command the Chaff: the foreign-pile branch the hand has, #5457, in `cast_outside.go`); a granted Adventure face on any creature card in hand (Starting Town NPC: a granted-face model beside the printed faces, ADR 0034, with client work); and a random catalog card cast with every choice made at random, plus mana counters spendable as any colour during your turn and a commander-conditional starting hand size (The Snapstone Wielder; `random_catalog_card.go`, `player_counters.go`). Standard Procedure and Niv-Mizzet's Diary (Q27) join if answered build.

Cards and the clause that put them here:

- **Ring Out**: Ring Out: "cast it without paying its mana cost targeting that Sol Ring". Missing: a cast permission that fixes the spell's target (CastPermission carries none, and the client's target picker would need it); the library trigger itself exists (trigger_zones.go).
- **Command the Chaff**: Command the Chaff (c1b8145a-7c54-49fb-b1be-9c745a581e56): "Look at target opponent's sideboard. You may cast a card from that sideboard without paying its mana cost." Missing: casting from ANOTHER player's outside-the-game container. castSourceZoneLocked and the permission lookup open only the caster's own container (cast_outside.go), and the client's sideboard tab shows only the viewer's own sideboard, so the …
- **Starting Town NPC**: Starting Town NPC (88309ff4): "Each creature card in your hand has a {1}{G} Adventure sorcery named Fetch Herbs". Adventures are printed faces keyed by layout and face 1 (engine and client); granting one to any creature card (incl. MDFC/split/prototype/adventurer cards) needs a granted-face model and client work.
- **The Snapstone Wielder**: The Snapstone Wielder (405df512): "Whenever The Snapstone Wielder enters or attacks, cast a random nonland Magic card without paying its mana cost. If it has targets, choose the targets at random." Missing piece: casting a card from the catalog, outside the game, with every cast choice (targets, modes, X) made at random; the engine has random targets only for an activation's "chosen at random" clause. Its other two …

### S10-17 One-offs: library and search (2 cards, j018)

An all-card-names flag read by every name comparison, including the many readers that compare `Card.Name` directly, and a search that may admit the card outside its criteria (Omnipresent Impostor; `game/legend_rule.go` and `CardNameMatches` today); an activation routed through the open search prompt with a "shuffle a permanent into its owner's library" cost (Panglacial Shinobi's library ninjutsu; `search_cast.go` carries casts only).

Cards and the clause that put them here:

- **Omnipresent Impostor**: Omnipresent Impostor (fef7369d): "Basic Creature", "has all card names", "As you search your library for one or more cards, you may choose Omnipresent Impostor as one of those cards." A name predicate matching every name and a search that admits a card outside its criteria.
- **Panglacial Shinobi**: Panglacial Shinobi (0b60ea9f): "Library ninjutsu {1}{U} (... Activate only while searching your library.)" The search prompt carries casts only (CastWhileSearchingLibrary); activating an ability mid-search needs a new prompt field, an activate_ability parameter and client UI.

### S10-18 One-offs: triggers and replacements (3 cards, j019)

A choice inside a mana ability that may run mid-payment (CR 605.3a) and an untap-outside-the-untap-step event (Ham Sandwich); a trigger harvest that waits on the controller's choice of Fish to tap before fixing the doubling count (The Fish Brewer; `game/trigger_doubling.go`); an until-end-of-turn draw replacement granted by a resolving ability on a text-defined token (The Value Knight's Syr Acha; S9-01 on develop, the `ModDrawsGoToController`-style record). The No Mana Bard and Trigger Happy (Q27) join if answered build.

Cards and the clause that put them here:

- **Ham Sandwich**: Ham Sandwich (b4663692-439d-4eb8-9992-9816fd8c03e3): "{T}: Add one mana of any color. This artifact deals 1 damage to each opponent. You may remove a counter from a permanent you control." The "you may remove a counter from a permanent you control" is a choice of permanent and counter inside a mana ability with no instant-speed restriction, so it may run mid-payment (CR 605.3a) where nothing can ask; and "Whenever …
- **The Fish Brewer**: The Fish Brewer: "tap any number of Fish you control. That ability triggers an additional time for each Fish tapped this way." The doubler count is fixed synchronously in the harvest (triggerDoublersLocked), and doubling by copying items is ruled out; needs a harvest step that waits on the player's choice.
- **The Value Knight**: The Value Knight: "create Syr Acha, a 1/1 legendary red artifact creature Food Knight token with ..." is a token defined only by the card's text (Q18 a), which waits on seam S9-01 (not landed). Its "Until end of turn, if you would draw a card, draw two cards instead" would be a ModDrawsGoToController-style record; not built without its card.

### S10-19 One-offs: combat (3 cards, j020)

Combat damage divided freely among the defending player and any of their creatures, with an answer field for an attacked planeswalker or battle and the client's damage row (Butcher Orgg); an undeclare-attacker action and a parity checkpoint with CR 508.1d requirement maximisation, read from a command-zone conspiracy (Rule with an Even Hand; `attack_not_alone.go`); and a group of creatures blocked together whose targeting spreads to all of them (Log Flume: a target-set rewrite at announcement on every cast and activation path, and a block requirement over a group).

Cards and the clause that put them here:

- **Butcher Orgg**: Butcher Orgg (6656d47a-9490-46ee-a6ed-7cbcab7539c8): "You may assign this creature's combat damage divided as you choose among defending player and/or any number of creatures they control." Missing: a combat damage assignment that divides among the defending player and creatures that are not blocking it, with an answer field saying which reading is used against an attacked planeswalker or battle; the client's damage …
- **Rule with an Even Hand**: Rule with an Even Hand (23a31434-6923-47bb-9d6e-ae774573116e): "You can't attack with an odd number of creatures." Missing: the engine's attack declaration is incremental and has no verb to take back a declared attacker, so an odd declaration that no free creature can make even has no legal answer the player chooses (the "can't attack alone" checkpoint can only drop its one lone creature; a parity checkpoint would …
- **Log Flume**: Log Flume (24981a69-c5a2-4e79-877c-eccc179efa03): "Creatures in a log together can't be blocked unless they're all blocked. If a spell or ability you control targets one of them, it targets all of them." Missing: a rewrite of every spell's and ability's target set at announce (every cast and activation path, and the client's target picker) and a block requirement over a group. Not a one-off.

### S10-20 One-offs: players (5 cards, j021)

Psychic damage as a per-player tally with a state-based loss at 20, shown on the table, and "spells that would counter a spell" classified before they resolve (The Countering Runner; its Ready to run variant is `deck/commander_variants.go`); a player's displayed name changed until end of turn and read by "whose name begins with" (Stet); a per-player favourites list with a nonland card-name typeahead (The Keeper of Favorite Cards; S8-35's typeahead); the first turn handed to another seat after the opening-hand prompts (Impatient Iguana; ADR 0133 decision 3, `starting_player_conspiracy.go`, `opening_hand_reveal.go`); and an ability noted by identity off a creature spell and later granted to a token, plus "white-bordered" as a fact of tokens (The Whiteboarder). The Zonian Brawler (Q27) joins if answered build.

Cards and the clause that put them here:

- **The Countering Runner**: The Countering Runner: "deals 2 psychic damage to that player. (Psychic damage doesn't cause loss of life, but a player who's been dealt 20 psychic damage loses the game.)" Missing: a psychic damage kind, a new per-player tally with a state-based loss that the table must show (protocol and client). Also "Spells you cast that would counter a spell cost {U}{U} less" (nothing reads "would counter a spell" before the …
- **Stet, Draconic Proofreader**: Stet, Draconic Proofreader: "Delete the first letter of target permanent or player's name" needs a name-changing effect for players (a player's name is their display name; protocol and client), and "any target whose name begins with ..." reads players' names.
- **The Keeper of Favorite Cards**: The Keeper of Favorite Cards: "choose a nonland card name and add it to your favorites list for this game". Missing: a nonland card name prompt checked against the card database with a typeahead (a game prompt flag, the lobby search route, the client picker and the bot's answers, the creature-name prompt's shape: protocol and client work) and a per-player favorites list (a new Player field).
- **Impatient Iguana**: Impatient Iguana (h014): "If Impatient Iguana is in your opening hand and you're not the starting player, you may reveal it. If you do, you become the starting player." ADR 0133 decision 3 begins turn one while the opening-hand prompts are open, so handing the first turn to another seat afterwards needs a pregame change to the turn order (and an order for several reveals); not built.
- **The Whiteboarder**: The Whiteboarder: "note its power, toughness, or one of its abilities ... up to two noted abilities. Erase whatever text you use this way." Missing: an ability noted by identity off a creature spell and later granted to a token, and "white-bordered" as a fact of permanents and tokens.

### S10-21 One-offs: faces and face-down cards (4 cards, j022)

Another exiled card made a permanent's back face (Werewhat; ADR 0034 faces are the printing's own); a face-down body that is a noncreature Food artifact with an ability and can't be turned face up (You're Toast!; every face-down body is a 2/2 creature in `FaceDownKind` and the view's listing); a choice remembered across a battle's transform into a Saga, with "Manifest your hand" on `ManifestFromHandsKeyedForEffect` (The Battle of Dragon Brothers // Fate Reforged; its Legends Elder Dragon token copy is on S8-03, now on develop); and casting a face-down permanent from the battlefield as a spell for its spellmorph cost (Spellmorph Raise Dead). New Magic Game Plus (Q27) would be its own restart.go variant if answered build.

Cards and the clause that put them here:

- **Werewhat**: Werewhat (660ac55e): "that card becomes this creature's back face and that back face has nightbound". A permanent whose back face is another exiled card; no seam.
- **You're Toast!**: You're Toast!: "manifests bread ... face down as a Food artifact with '{2}, {T}, Sacrifice this artifact: You gain 3 life.' It can't be turned face up." Missing: a face-down body that is a noncreature artifact with an ability. Every face-down body is a 2/2 creature (FaceDownKind and the view's face-down listing), so it needs protocol and client work.
- **The Battle of Dragon Brothers // Fate Reforged**: The Battle of Dragon Brothers // Fate Reforged (g010): "choose Bolas or Ugin" remembered across both faces, "Manifest your hand", and "a copy of any Elder Dragon from the Legends expansion" chosen by the player; the mode memory across a transform and manifesting a hand are not built.
- **Spellmorph Raise Dead**: Spellmorph Raise Dead (d8f5c632-48d2-416a-9bdd-59f9b8bcd212): "Spellmorph {B} (You may cast this card face down as a 2/2 creature for {3}. Cast it any time for its spellmorph cost.)" Missing: casting a face-down PERMANENT from the battlefield as a spell (a new cast path from the battlefield, with its own wire action and client button).

## Owner questions (new)

GAP7's Q0–Q15, GAP8's Q16–Q22 and GAP9's Q23–Q26 are answered and stand. Q0's "Casual: any card" table option still decides where all of these cards may be played. The numbering continues. The planner's recommendation is marked.

- **Q27 — Readings for Un text II (14 cards).** As with Q23, each card has one plain reading, but its worker stopped because the text admits two or leaves a referent undefined. The planner's proposed reading for each:
  - *Circus of the Sun* (would join S10-06): "Whenever one or more creatures you control with flying deal combat damage to a player, you may return it to your hand": "it" is each such creature. For each, you may return it; if you do, you draw cards equal to its power. The Performer tokens are S9-01 rows.
  - *Pippa, Duchess of Dice* (would join S10-07): "Reroll any die (Activate only any time it makes sense)" rerolls one die roll while S8-04's modify window for it is open, as Goblin Bookie does; the Die token is an S9-01 text-defined row whose P/T is the result when it is created, and a reroll does not change a Die token already made.
  - *Saga of Krark Losing His Thumb* (would join S10-07): "Flip a coin with them. The loser of the flip ...": you flip; if you lose, you are the loser, and if you win, the target opponent is. Flip Ahead replaces each lore counter with a flip (a counter replacement that parks on the coin door of S10-07).
  - *Trigger Happy* (would join S10-18): The chosen triggered ability goes on the stack under your control as though its trigger event had happened with no event objects: words that refer to the event ("that creature", "that player", "that much") refer to nothing and count as 0, and an intervening "if" is checked as usual. Delayed and reflexive triggers can't be chosen.
  - *Wrath of Sod* (would join S10-13): "{T}: Add one mana of this card's color": a multicoloured land adds one mana of any one of its colours, and a colourless one adds {C}. The manabond counter keeps the creature a land with only that ability for as long as the counter stays.
  - *The No Mana Bard* (would join S10-18): The replacement is per Treasure: for each Treasure a player would create, an opponent of your choice loses 2 life instead (three Treasures at once: 6 life, one opponent chosen per Treasure).
  - *Standard Procedure* (would join S10-16): "Becomes that card until end of turn" lasts while it is cast: it is cast as the chosen card (its mana cost, text and types) and stays that card on the stack until end of turn or until it leaves the stack. "Currently legal in Standard" is Scryfall's `legalities.standard` at the catalog's last refresh.
  - *The Zonian Brawler* (would join S10-20): A "fighting or biting creature" is one dealing damage because a fight or bite effect told it to (the damage event tagged by its cause); combat damage does not count. The commander rule sets starting life to 30 and the minimum deck to 60 in place of Commander's numbers.
  - *The Kami Knight* (would join S10-14): "Bonuses conferred by equipment" are the parts of an attached Equipment's equipped-creature effects that raise power or toughness or grant a keyword or an ability; restrictions and penalties are not bonuses. "Can't be goaded": goad effects do nothing to those creatures.
  - *Event Horizon* (would join S10-06): "Nonbasic lands are Wastes": each nonbasic land loses its land types and abilities, is named Wastes and has "{T}: Add {C}". It does not become basic.
  - *New Magic Game Plus* (would need its own restart.go seam): The kept lands and Equipment stay as the same objects with their counters, tapped state and attachments to each other; an Equipment attached to anything else becomes unattached; each returns to its owner's control. Everything else restarts as `restart.go` does today.
  - *Niv-Mizzet's Diary* (would join S10-16): "Niv-Mizzet, Firemind" means Niv-Mizzet, the Firemind (no card has the printed name; the Firemind is a catalog card). "It can't cause you to take extra turns": the copy's extra-turn effects give you no extra turn.
  - *The Faction Dragon* (would join S10-01): A faction is a watermark with a fixed colour set: the ten Ravnica guilds, the five Alara shards, the five Tarkir clans and the five Strixhaven colleges. Its mana cost is one coloured symbol of each of that faction's colours (the Abzan example). The faction is a deck-list choice (S9-07) and the watermark comes from `PrintedFacts.Watermark`.
  - *Barce, Friend Finder* (would join S10-03): "It replaces one of your commanders": the dead creature goes to your command zone and becomes your commander even if another player owns it (ownership does not change). The replaced commander stops being a commander; if it is in the command zone it goes to its owner's graveyard. Commander tax and commander damage are counted per commander, so the new one starts at zero.

  (a) Adopt these readings. Add them to `s82/data/q23_readings.md` under a Q27 heading, and build the cards, each naming its reading in a one-sentence caveat. **Recommended:** each is the plain reading, none touches an ordinary game, and it is how Q23 was settled. (b) Leave all 14 out under Q20. (c) The owner picks per card. The planner would leave New Magic Game Plus out even under (a) if the owner prefers: it is a `restart.go` variant, the heaviest piece in this plan, for one card.
- **Q28 — Names a player gives a card (2 cards: Your Favorite Missing Character, The Good Gamers).** "During deckbuilding, choose ... a new name" and "Give this creature and the tokens unique names." A name is free text that every seat sees and that name checks read (the legend rule, "named", "whose name begins with"). The S8-35 word prompt takes letters only, is matched against Oracle text, and is not a name. (a) A name prompt of letters and spaces, length-capped, on the S8-35 word-prompt shape: in the deck editor for Your Favorite Missing Character (a deck-list choice, S9-07), at resolution for The Good Gamers. (b) The Good Gamers' names are assigned by the engine ("The Good Gamers", "The Good Gamers 2", …), since its text needs only that they differ. Your Favorite Missing Character takes its name from the (a) prompt in the deck editor, where only its owner types it, before the game. **Recommended:** no stranger types free text into a live game, and both cards ship as printed. (c) Leave both out under Q20.

**Q27 cards** (14):

- **Circus of the Sun** (ounk): Circus of the Sun (fb061505): "Whenever one or more creatures you control with flying deal combat damage to a player, you may return it to your hand. If you do, draw cards equal to its power." "It" has no single referent after "one or more creatures"; needs an owner ruling (as S8-36 reported). The Performer tokens and the chaos ability are otherwise buildable.
- **Pippa, Duchess of Dice** (ulst): Pippa, Duchess of Dice (10d52b6f): "{2}{U}, {T}: Reroll any die. (Activate only any time it makes sense.)" gives no defined timing and no defined object ("any die": a die on the table, a roll in progress, a Die token), and "It becomes a green Die creature token" makes the physical die an object. Text with no defined rule (Q20-class); needs an owner ruling.
- **Saga of Krark Losing His Thumb** (unk): Saga of Krark Losing His Thumb: Flip Ahead ("If you would put a lore counter on this saga, instead flip a coin ... repeat the current chapter") replaces the precombat-main lore counter, which is placed through addCounterMustSettleNowLocked and cannot wait on a coin call; needs a counter replacement that can park. Also "Flip a coin with them. The loser of the flip ..." has no …
- **Trigger Happy** (unf): Trigger Happy: "Choose a triggered ability of target permanent. It triggers." There is no trigger event, so what the chosen ability reads from its event ("that creature", "that player", "that much") is undefined by the printed text: needs an owner reading (Q23-style), plus a prompt over another permanent's triggered abilities.
- **Wrath of Sod** (cmb2): Wrath of Sod (69909846-94f9-4b2c-918f-274ba2aa4279): "Put a manabond counter on all creatures. (They lose all other abilities and become lands with '{T}: Add one mana of this card's color.')" Missing: a counter that drives layered effects (type-setting to land, losing all other abilities) with a granted mana ability whose colour is read from the permanent; and "this card's …
- **The No Mana Bard** (unk): The No Mana Bard: "If a player would create a Treasure token, instead an opponent of your choice loses 2 life." Missing: a token-creation replacement that cancels part of the creation and asks its controller for an opponent inside the window (no stack). The text also does not settle whether three Treasures created at once cost 2 or 6 life.
- **Standard Procedure** (unf): Standard Procedure: "{1}, Reveal Standard Procedure from your hand: Choose an instant or sorcery card with mana value 3 or less currently legal in the Standard format. Standard Procedure becomes that card until end of turn." A duration effect on a card in hand, not a cast as another card: CR 400.7 ends it as the card moves to the stack, after which the spell is Standard …
- **The Zonian Brawler** (unk): The Zonian Brawler (h015): "Whenever a fighting or biting creature you control deals lethal damage to a creature" needs a damage event tagged by its cause (fight, bite) and a lethal-damage read; "(Biting is when a creature deals damage equal to its power to another creature.)" is also open on whether combat damage counts. The set-not-add starting life and minimum deck size …
- **The Kami Knight** (unk): The Kami Knight: "Other creatures you control gain all bonuses conferred by equipment attached to this creature." Missing: the layer pass has no route that applies an Equipment's equipped-creature effects to other creatures, and which of an Equipment's effects count as "bonuses" (a restriction or a -N/-N does not) has no rules definition. Also "Creatures you control can't be …
- **Event Horizon** (ounk): Event Horizon: "Nonbasic lands are Wastes." Wastes is a card name, not a land type; the engine has no layer-4 "is that named basic land" set, and no rule says what a land becoming a named card is.
- **New Magic Game Plus** (unk): New Magic Game Plus (02ce84cf-a79d-4f1c-97b1-913c519d6a0e): "restart the game, except leave lands and Equipment on the battlefield and leave this card in exile." Missing: a restart (restart.go) that keeps chosen permanents as the same objects across the new game's setup (mulligans, starting hands, commander zone reset), which also needs an owner reading of what happens to …
- **Niv-Mizzet's Diary** (unk): Niv-Mizzet's Diary (g010): "It can't cause you to take extra turns" (no such rider on a cast copy) and "a token that's a copy of Niv-Mizzet, Firemind" (not a catalog card).
- **The Faction Dragon** (unk): The Faction Dragon (h014): "choose a faction during deck building. This card's mana cost is that faction's mana symbols." "Faction" has no closed list (which watermarks are factions, and their symbols, is undefined), and a mana cost set by a deck choice in every zone has no engine form.
- **Barce, Friend Finder** (unk): Barce, Friend Finder: "Whenever another legendary creature you control dies, you may put it into your command zone. It replaces one of your commanders." No engine path makes a card a commander mid-game or ends one's commander status; the creature may be owned by an opponent, and the command zone, commander casts and tax are keyed by the owner; and nothing says what the …

**Q28 cards** (2):

- **Your Favorite Missing Character** (unk): Your Favorite Missing Character (h015): "During deckbuilding, choose ... a new name" is a free-text card name (outside Q17 (a)'s closed vocabularies), and a name, colours and types set by a deck choice in every zone have no engine form.
- **The Good Gamers** (unk): The Good Gamers: "Give this creature and the tokens unique names" (an object-naming choice no seam defines) and "All damage dealt by this creature to an opponent counts as commander damage for your commander"; with two commanders CR 702.124e asks which at each damage event, a prompt inside the damage tail the engine does not have.

## Owner answers (2026-12-08)

- **Q27:** (a) for 13 cards: adopt the planner's readings above, add them to `docs/rulings/un-readings.md` (S9's Q23 file) under a Q27 heading, and build each card with a one-sentence caveat naming its reading. **New Magic Game Plus stays out** (owner: the restart variant is too heavy for one card); it is excluded under Q20.
- **Q28:** (b). The Good Gamers' unique names are assigned by the engine ("The Good Gamers", "The Good Gamers 2", ...). Your Favorite Missing Character is named in the deck editor (a deck-list choice, S9-07), by its owner only, before the game, on a letters-and-spaces, length-capped name prompt; nobody types free text into a live game.

## Data pending

- **"Zekes, Acid Rock Fan"** (nac): all-cards.json.gz on work/s82-cards (re-checked for this plan) still prints power and toughness "?". Re-check after the next Scryfall refresh.

## Batches

Batches are in `gap10.json` (`batches`), one seam per batch in plan order. A batch's `after` lists the seams that must land first. A `needs_owner: true` batch waits until the answer is recorded below; its `after` lists the seams its cards would then need.

| Batch | Seam | Cards | Waits on |
|---|---|---|---|
| j001 | ready now | 2 | — |
| j002 | S10-01 | 6 | S10-01 |
| j003 | S10-02 | 2 | S10-02 |
| j004 | S10-03 | 4 | S10-03 |
| j005 | S10-04 | 2 | S10-04 |
| j006 | S10-05 | 2 | S10-05 |
| j007 | S10-06 | 6 | S10-06 |
| j008 | S10-07 | 4 | S10-07 |
| j009 | S10-08 | 3 | S10-08 |
| j010 | S10-09 | 2 | S10-09 |
| j011 | S10-10 | 2 | S10-10 |
| j012 | S10-11 | 3 | S10-11 |
| j013 | S10-12 | 2 | S10-12 |
| j014 | S10-13 | 2 | S10-13 |
| j015 | S10-14 | 6 | S10-14 |
| j016 | S10-15 | 6 | S10-15 |
| j017 | S10-16 | 4 | S10-16 |
| j018 | S10-17 | 2 | S10-17 |
| j019 | S10-18 | 3 | S10-18 |
| j020 | S10-19 | 3 | S10-19 |
| j021 | S10-20 | 5 | S10-20 |
| j022 | S10-21 | 4 | S10-21 |
| j023 | Q27 | 7 | owner answer Q27; then S10-06, S10-07, S10-13, S10-16, S10-18 |
| j024 | Q27 | 7 | owner answer Q27; then S10-01, S10-03, S10-06, S10-14, S10-16, S10-20; New Magic Game Plus a restart.go seam of its own |
| j025 | Q28 | 2 | owner answer Q28; then S10-01, S10-03 |

## Worker rules for j-batches

As `s82/GAP6.md` (and through it `s82/BRIEF.md`), with these names:

- One branch per batch, `feat/s82-gap10-jNNN`, fresh from origin/develop. Subject `feat(server): gap10 cards, batch jNNN`. Trailers `Sprint: S82 — Card coverage: sets outside Standard, newest first` and `Issue: #6479`. Push only; never open a PR.
- A batch whose `after` names a seam waits until that seam has landed. A seam branch is `feat/s82-seam10-NN-<slug>`. A one-offs seam (S10-06, S10-15–S10-21) is built inside its batch.
- A `needs_owner: true` batch waits until the owner's answer is recorded in this file.
- Every card ends Full with no caveats, or is skipped with the exact clause. The exceptions are the Q23 cards (First Officer, Oddric, Power Struggle, Preston's Stage, Seek Bolas's Counsel), which carry their Q23 reading's one-sentence caveat, and any Q27 card if (a) is chosen. Text-defined tokens follow S9-01. Generate oracle fixtures only for the batch's IDs.

## Owner answers

(none recorded yet)
