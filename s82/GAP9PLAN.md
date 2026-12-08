# S82 GAP9 plan: every printed card still not registered after GAP8 (#6479)

This plan covers every real card in `all-cards.json.gz` (work/s82-cards) that is not registered on `origin/develop` or on any GAP8 branch still being rolled up. For each card it records the reason, groups the missing engine pieces into seams `S9-01`–`S9-24`, and lists the owner questions that are still open. It is a plan only: no engine code, no card.

- **Unregistered:** 757.
- **Excluded by an owner answer:** 463. Q8 24, Q9 51, Q10 86, Q12 72, Q13 49, Q14 16, Q15 3, Q16 3, Q17 7, Q18 4, Q19 79, Q20 47, Q21 13, ADR 0226 5, and 4 under the My Little Pony decision in `s82/SKIPPED2.md`. Of these, 414 were already excluded by GAP7 or GAP8. This plan applies the existing answers to 49 more, listed under "Believed unimplementable under the existing answers".
- **Ready now:** 49. Each card's seam is on develop or on a GAP8 branch in flight, and no worker named a missing piece (batches h001–h005).
- **After a seam:** 219, spread over 24 seams `S9-01`–`S9-24`. None of them needs an owner decision. S9-08 and S9-23 also wait on data that the lead fetches.
- **Needs an owner decision:** 25. Q23 14, Q24 2, Q25 9.
- **Data pending:** 1 ("Zekes, Acid Rock Fan": Scryfall still shows its power and toughness as "?").
- **Batches:** 42 (`h001`–`h042`) in `s82/gap9.json`, about 10 cards each, one seam per batch.

The arithmetic: 463 + 49 + 219 + 25 + 1 = 757.

Develop was read at `bd1409ba8` (2026-12-07, after roll-up 91, #6506). No ADR number is reserved here. S9-04 is likely to need an ADR; run the `docs/decisions/README.md` sweep when it starts. Every CR reference below is quoted from a worker's clause. No `data/cr/` text was available in this session, so none was checked against the CR, and none is used to define a seam.

## How the cards were found

1. **Registered.** A card is registered if its oracle ID appears as a quoted string in any non-test `.go` file under `server/internal/cards/effects` on `origin/develop` (35,414 IDs), or on any of the 39 branches `origin/feat/s82-seam8-*`, `feat/s82-gap8-*` and `feat/s82-gap8b-*` (290 more, 35,704 in all). Those branches are finished or in flight and will be rolled up. One card is registered outside that tree: Swirl the Mists, as `game.SwirlTheMistsOracleID`.
2. **Target.** Every oracle ID in `all-cards.json.gz` (39,412), minus objects that are not game cards: anything whose printings are all tokens, double-faced tokens, emblems, art-series cards or front cards; type lines that start with "Token"; the helper "Card" objects (Experience, Poison Counter, Red Mana, Storm Counter, Acorn Stash, Ticket Bucket-Bot, Double-Faced Substitute Card); the 33 Theros hero and challenge-deck cards (thp1–thp3, tfth, tbth, tdag); the four dungeons, already handled; and the 8 memorabilia-only Celebration cards (pcel: 1996 World Champion, Deb Thomas, Fraternal Exaltation, Phoenix Heart, Proposal, Robot Chicken, Shichifukujin Dragon, Splendid Genesis). Memorabilia that earlier plans took into scope keeps its earlier status: the Secret Lair planes (Q1) and Chaos Orb (Q9).
3. **Unregistered** = target − registered = **757**. That is the 986 GAP8 cards less those built since, 46 cards from `gap8b.json`, and 4 cards in no earlier plan (Ass Whuppin', Ashnod's Coupon, Barry's Land, Rarity); the other 707 are GAP8 cards.
4. **Why.** Each card's clause comes from the body of roll-up 91 (#6506, the only GAP8 roll-up merged so far) and from every commit on the 39 branches that is not on develop: the bullet naming the card or its oracle-ID prefix. A card no worker mentioned keeps its GAP8 triage. Cards that GAP8 excluded keep their exclusion. GAP8's `needs_owner` cards follow the recorded answers to Q16–Q22.
5. **Classification.** A card is **ready** when its seam is on develop or on an in-flight branch and no clause names a missing piece. A card is **after a seam** when a clause names a piece that nothing has built, or when its GAP8 seam was never started (S8-20, S8-23, S8-25, S8-36). The planner applied an existing answer where the clause shows the card is the kind the answer leaves out. A card goes to a new owner question only when a worker said an owner call was needed and no answer covers it.

The triage is a plan, not a ruling. A worker reads each card in the dump. If it needs a piece its seam does not list, the worker says so in the batch's commit message, and the roll-up corrects `gap9.json`.

## Excluded by the owner's answers (not work)

| Answer | What it leaves out | Excluded in GAP7/GAP8 | Applied here | Total |
|---|---|---|---|---|
| Q8 | fractional, irrational and infinite numbers | 24 | 0 | 24 |
| Q9 | dexterity and physical acts (ADR 0226) | 49 | 2 | 51 |
| Q10 | body, voice and appearance | 83 | 3 | 86 |
| Q12 | people outside the game, judges, events | 72 | 0 | 72 |
| Q13 | physical objects | 47 | 2 | 49 |
| Q14 | the match and later games | 16 | 0 | 16 |
| Q15 | art facts Tagger has no tag for | 2 | 1 | 3 |
| Q16 | digital pools never published (Faerie Dragon, Whimsy, Enter the Eternities) | 3 | 0 | 3 |
| Q17 | Trivia Contest x6, Goblin Cruciverbalist | 7 | 0 | 7 |
| Q18 | tokens the text only names | 2 | 2 | 4 |
| Q19 | table-wide rule rewrites and non-objects | 64 | 15 | 79 |
| Q20 | text with no defined rule | 29 | 18 | 47 |
| Q21 | real-world classifications (except the three foil cards) | 12 | 1 | 13 |
| ADR 0226 | subgames (Shahrazad) | 4 | 1 | 5 |
| MLP (SKIPPED2) | My Little Pony cards (owner decision, SKIPPED2.md) | 0 | 4 | 4 |
| **All** | | **414** | **49** | **463** |

The cards excluded in GAP7 and GAP8 are listed, with their clauses, in GAP8PLAN.md's appendix and in `gap9.json` (`status: excluded`, `decided_in`).

### Believed unimplementable under the existing answers (applied in this plan)

Each card below is unregistered because a worker hit text that an existing answer already leaves out. The planner applied that answer instead of asking again. If the owner reads any of them differently, the card moves to a seam.

**Q9** (2)

- **Chaos Orb** (30a): Q9 (ADR 0226), recorded in roll-up 91's gap8b skips.
- **Falling Star** (leg): Q9 (ADR 0226), recorded in roll-up 91's gap8b skips.

**ADR 0226** (1)

- **Shahrazad** (arn): ADR 0226 owner decision 2026-11-30 (subgames).

**Q10** (3)

- **Goblin Girder Gang** (unf): "any target without a hat" reaches players, and a player's hat is appearance (Q10).
- **Hat Trick** (unf): "If you and that creature each have a hat": a player's hat is appearance (Q10); the creature half is S8-22's.
- **Loose Lips** (unh): "that player may say the chosen sentence": voice (Q10).

**Q13** (2)

- **Ashnod's Coupon** (pal04): "Target player gets you target drink": a drink is a physical object (Q13).
- **Blurry Visionary** (mb2): "put them back-to-back in the same sleeve": a sleeve is a physical object (Q13).

**Q15** (1)

- **Our Market Research Shows That Players Like Really Long Card Names So We Made this Card to Have the Absolute Longest Card Name Ever Elemental** (unh): A figure count in the art, which Tagger does not record (Q15 b).

**Q18** (2)

- **The Paradise Bird** (unk): "Create a Birds of Paradise token" names a token without describing it; Q18 (a) leaves named-only tokens out, as Wurmcoil Broodmother. (Its deck rule is built on develop.)
- **The Rhystic Friends** (unk): "each player creates a Rhystic Study token. (C'mon, you know what it does.)" names a token without describing it; Q18 (a) leaves it out, as Wurmcoil Broodmother.

**Q19** (15)

- **All-You-Can-Eat Buffet** (pf25): All-You-Can-Eat Buffet: "The top card of your library is a Food token. It's still a card." A library card as a permanent (Q19, left out).
- **Defender of the Queue** (mb2): Defender of the Queue (14a40b09): "Positioning (... lock your creatures in order from left to right ...)". An ordered battlefield row with placement choices: protocol and client work.
- **Glimpse, the Unthinkable** (mb2): Glimpse, the Unthinkable (ab6b0048): "Glimpse, the Unthinkable can't be chosen. The name Glimpse, the Unthinkable can't be chosen." A filter on every choice the engine makes (picks, random choices, named-card prompts, searches); no such cross-cutting seam.
- **Intangible Vibes** (mb2): Intangible Vibes (f08383c6): "All creatures are tokens." Token-ness as a layered characteristic, and nontoken creature cards ceasing to exist when they leave the battlefield; every zone move reads IsToken directly.
- **Naturalize 2** (mb2): Naturalize 2 (ba1b998b): "Destroy target artifact, enchantment, emblem, or gameplay tracker." Q19 (things that are not objects: trackers, designations, emblems as targets).
- **Planeswalkerificate** (mb2): Planeswalkerificate (a2e4b83d): "Its toughness becomes its loyalty. (You change its toughness to activate loyalty abilities. Damage lowers toughness. Toughness doesn't heal at end of turn.)" Loyalty read as toughness and damage that permanently lowers toughness have no seam.
- **Runed Terror** (mb2): Runed Terror (bf1a8680): "Instead of taking turns as normal, players take their phases sequentially." Q19 (turn structure rewrite).
- **Scooch** (unf): Scooch: "target die roll's result." A die roll is not an object a spell can target.
- **Solaflora, Intergalactic Icon** (unf): Solaflora, Intergalactic Icon: attachments, counters and stickers acting on objects they are not on.
- **Space Beleren** (plst): Space Beleren: "Space sculptor" needs a sector model (every creature's sector, opponents assigning first, blocking by sector) with protocol and client work to show sectors: an ADR (Q19-class).
- **Split into Three Parts** (unk): Split into Three Parts: "Create two tokens that are copies of it in exile, with three and four time counters ... They all gain suspend." A token in exile ceases to exist (CR 704.5d), so this needs an owner call on the rule rewrite.
- **Spuzzem Strategist** (mb2): Spuzzem Strategist (209377f6): "You make all choices for Spuzzems you control." Q19 (one player making another's choices).
- **The Sprinkler of Stardust** (unk): The Sprinkler of Stardust: "put an instant or sorcery card ... onto the battlefield tapped and attacking. It becomes a 2/2 creature with 'Whenever this deals combat damage to an opponent, cast a copy of this card.'" An instant card can't enter the battlefield (CR 304.4), and the copy's payment is unstated: an owner call.
- **Very Cryptic Command** (ust): Very Cryptic Command (ust, 684dfe99-c957-4b91-bd14-867c20b4b3db, the Scry 3 / Rogue / "Add or subtract 1" / artifacts printing): it does not draw from another library. Its bullet "Add or subtract 1 or one from a number or number word on target spell or permanent until end of turn" edits numbers in rules text, which GAP8 Q19 (a) …
- **Zone of Flame** (mb2): Zone of Flame (b5fb9366): "Enchant zone" / "Whenever one or more cards enter or leave enchanted zone". Q19 (an Aura attached to a zone, not an object). Missing pieces:

**Q20** (18)

- **Blu, Mansion Prince** (unk): Blu, Mansion Prince (g009): "choose a Room card at random. Create a token that's a copy of one of its halves, then unlock it": a token copy of one half of a split Room is not an object the rules or the engine define.
- **Blustering Barnyard** (unk): Blustering Barnyard: "Storm (Pretend it works on a land.)". Storm on a played land (copying a land) is undefined: an owner call.
- **Convention Maro** (pf24): Convention Maro: "As you create your deck, choose an [A] and a [B]" (S8-14 deck-building choice), and "has a watermark or landscape orientation" needs a ruling for landscape orientation (Q20).
- **In Residence** (pf26): In Residence: "introduce the exiled card using an introduction you haven't used this game": no rules definition of introduce (Q20).
- **No Way Out** (ounk): No Way Out: "No Way Out enters with three dread counters." A planar card never enters the battlefield, and no rule says when a plane "enters". This is undefined text (GAP8 Q20, unanswered). Its counter-keyed planeswalk replacement depends on that clause.
- **Orb of Origin** (mb2): Orb of Origin (d911e3a0): "Poly Artifact" / "Other noncreature artifacts are mono and continuous." Poly/mono/continuous artifact supertypes have no engine form.
- **Red Herring** (cmb2): Red Herring: "Exchange Red Herring from your hand with ... a spell you control on the stack. If that permanent or spell was the target ... change that target to Red Herring." Undefined what Red Herring becomes on the stack (an owner call).
- **Sort of _____ and _____** (unk): Sort of _____ and _____: composes trigger halves of two random tournament-legal Sword cards. Needs an owner call on the pool and on how a trigger is split into "pieces".
- **Squidnapper** (cmb2): Squidnapper: "until Squidnapper leaves the battlefield or that player pays the ransom. Ransom — {6} and 2 life". The ransom has no timing and no object, so building it would invent the rule. Needs an owner ruling.
- **Tax Taker** (mb2): Tax Taker (b58e7316): "Whenever an opponent pays a tax from a spell or permanent you control". No event marks a payment as a tax; every taxing card's payment would need tagging.
- **The Magic Bandit** (unk): The Magic Bandit: "Whenever you cast a spell or play a land you don't own, copy it." Copying a played land is undefined (it is never a spell): an owner call.
- **The Pleasant Taxer** (unk): The Pleasant Taxer: "searching libraries, drawing a card beyond the first each turn ... Doing the chosen action costs players {1} more". A search or a draw carries no cost, and no rule says what happens to a player who does not pay. Needs an owner ruling.
- **The Vegetable Car** (unk): The Vegetable Car: "Onionfect (This creature deals damage in the form of giving you Food tokens.)" has no defined rule.
- **Throat Wolf** (cmb2): Throat Wolf (ec6bb300-f43f-4b29-a596-671338afaa2c): "Firstest strike (This creature deals combat damage to creatures before creatures with first strike.)" The reminder text does not say when, or whether, it deals combat damage to a player or planeswalker, so there is no rule to build a step from (a Q20-style undefined term); …
- **Toofer, Keeper of the Full Grip** (mb2): Toofer, Keeper of the Full Grip (d4389272): "Whenever a spell you control causes you to gain card advantage". No tally compares card counts across a resolution, and which cards count (hand, permanents, library?) is not defined by the CR.
- **Trampled Lotus** (unk): Trampled Lotus: "Tap up to three lands your opponents control for mana. This ability has splitter second." Who gets the mana from an opponent's land's mana ability is undefined (CR 106.12): an owner call. Also needs split second on an ability.
- **Ultimate Team-Up** (ounk): Ultimate Team-Up: "Whenever you cast a spell that one or more creatures you control helped to cast ... (Tapping a creature to pay a cost or for mana counts as helping. So does sacrificing it, if you're a monster.)" The engine keeps no record of which creatures' mana abilities were activated during a cast, and "if you're a …
- **Unicycling Automaton** (unk): Unicycling Automaton: Hand Backup's reminder text never names the granted ability nor how long the mark lasts: an owner ruling.

**Q21** (1)

- **Your Favorite Character** (unk): "Name a character from the Magic storyline": Magic characters are a Q21 classification the data cannot answer (no closed vocabulary under Q17 a).

**MLP (SKIPPED2)** (4)

- **Applejack** (sld): Owner decision in s82/SKIPPED2.md: the My Little Pony cards are left out (Rarity also reveals a toy, Q13).
- **Fluttershy** (sld): Owner decision in s82/SKIPPED2.md: the My Little Pony cards are left out (Rarity also reveals a toy, Q13).
- **Pinkie Pie** (sld): Owner decision in s82/SKIPPED2.md: the My Little Pony cards are left out (Rarity also reveals a toy, Q13).
- **Rarity** (ptg): Owner decision in s82/SKIPPED2.md: the My Little Pony cards are left out (Rarity also reveals a toy, Q13).

## Ready now: 49 cards, h001–h005

A ready card's seam is on develop or on a GAP8 branch that is still being rolled up. A batch's `after` lists the in-flight seams that must merge first. Gather those branches before starting.

- **S8-02** (7): Brittle Blast; Conductive Current; Darigaaz, Shivan Champion; Highway Reaver; Ikori-All-You-Can-Eat; Oglor, Devoted Assistant; Vigorous Farming. S8-02 is on feat/s82-seam8-02-perpetual-grants (29 cards built); this card was not reached and no missing piece was named.
- **S8-03** (18): Limitless Rekindling; Oko, Lord of the Fae; The Disciple of Vess; The Dogronmaster; The Game-Changing Host; The Goblin Mastermind; The Inspector Inspector; The Joiner of Cats; The King of Grixis; The Kinnan Hirer; The Mox Painter; The Mysterious Sphere; The Playful Winners; The Queen of Wolves; The Urza Finder; The Wheeling Runner; The Wizardly Barge; The Zabulous Cosplayer. S8-03 (CatalogTemplateForEffect, pool filters, name vocabulary) is on feat/s82-seam8-03-copy-by-name; batches g011-g012 were not run.
- **S8-03** (2): Magar of the Magic Strings; Transcantation. Skipped in roll-up 91 only because S8-03 had not landed; it is now on feat/s82-seam8-03-copy-by-name.
- **S8-12** (1): Spike, Tournament Grinder. Its only blocker was legalities in PrintedFacts (S8-12), now on feat/s82-seam8-12-printed-facts-2.
- **S8-14** (1): The Gaming Explainer. Waited on S8-14 ("can be your commander"), which merged in roll-up 91 (#6506).
- **S8-18** (2): B.F.M. (Big Furry Monster); B.F.M. (Big Furry Monster). S8-18 (combined creatures) is on feat/s82-seam8-18-merged-objects; B.F.M. was not reached and no missing piece was named.
- **S8-21** (5): Guess Who it Is!; Memory Test; The Fact Checker; The Fifth Alias; The Good Time Sleuth. S8-21 (hidden picks and guesses) is on feat/s82-seam8-21-hidden-picks; not reached, no missing piece named.
- **S8-24** (1): Dr. Julius Jumblemorph. Its only blocker was S8-24 (combine from the library or graveyard), now on feat/s82-seam8-24-augment-2.
- **S8-34** (1): The Bloodbile Swarm. Skipped because the Q16 prismatic file was not on work/s82-cards; it landed (s82/data/q16_digital_definitions.json) and prismatic is on feat/s82-seam8-34-digital-defs.
- **S8-34** (1): Ominous Traveler. Skipped on feat/s82-seam8-34-digital-defs only because it may not depend on S8-02 (perpetual cast trigger); both seams are now on branches.
- **S8-35** (9): Brushstroke Paintermage; Greater Morphling; Hangman; Naming Screen; Pirk, Heroic Captain; Squirrel Farm; Third Stage of Magic Design; Xantcha, Contains Multitudes; _____. S8-35 (typeahead over closed vocabularies, letters-only word prompt; Q17 a) is on feat/s82-seam8-35-word-prompts; not reached, no missing piece named.
- **no seam** (1): Barry's Land. Basic Land — Cloud, "{T}: Add {C}." Never in a GAP list; no missing piece.

## Seams

| Seam | Title | After | Cards | Batches |
|---|---|---|---|---|
| S9-01 | Tokens and cards defined only by a card's own text (Q18 a; S8-36 carried over, never started) | — | 18 | h006–h007 |
| S9-02 | Planar zone II: activated abilities and special actions of a face-up plane, library-top activations, a creature with a plane's abilities, plane-level mana hooks | — | 9 | h008 |
| S9-03 | Dice III: stored results, reflips, rolls inside replacements, summed and contested rolls, the roll's cause | S8-04 | 11 | h009–h010 |
| S9-04 | Attachments to objects off the battlefield: Commander enchantments and an Aura on a card in hand | — | 6 | h011 |
| S9-05 | Commanders and companions II: secret commanders, swapped and token commanders, granted disguise, several companions, commander damage by choice | — | 8 | h012 |
| S9-06 | Player resources and designations II: head chef, acorn and mana counters, ❖ and @ | — | 5 | h013 |
| S9-07 | Deck-list choices per card and deck checks by printing (Q7 a) | — | 13 | h014–h015 |
| S9-08 | Art tags II: every basic land and the remaining slugs | — | 7 | h016 |
| S9-09 | Timed prompts and timer-ended triggers (Q11 a; S8-20 carried over, never started) | — | 3 | h017 |
| S9-10 | Copy effects II: exceptions, static copies, copies that last in every zone, borrowed text (S8-23 carried over) | — | 13 | h018–h019 |
| S9-11 | Cast or play a card as though it were another card (S8-25 carried over, never started) | S8-03 | 7 | h020 |
| S9-12 | Cast-time and activation choices on the wire: cost branches, variable costs, new payment sources, mode-count rules | — | 12 | h021–h022 |
| S9-13 | Actions inside library and hand prompts: scrycast, library ninjutsu, casting at the start of a search, library-zone triggers, special searches, hand ordering, a mulligan action | — | 9 | h023 |
| S9-14 | Triggers and events III | — | 12 | h024–h025 |
| S9-15 | Spell marks, tallies and stamped facts | — | 11 | h026–h027 |
| S9-16 | Zone grants II: granted sneak and squad, per-colour graveyard casting, granted Adventure faces, keyword marks, abilities lost in graveyards | S8-09 | 7 | h028 |
| S9-17 | One-offs: stack, casting and control | — | 8 | h029 |
| S9-18 | One-offs: combat | — | 9 | h030 |
| S9-19 | One-offs: counters and piles | — | 7 | h031 |
| S9-20 | One-offs: continuous effects and layers II (cards with a named missing piece) | — | 14 | h032–h033 |
| S9-21 | One-offs: continuous effects and layers II (S8-32 cards no worker reached) | — | 18 | h034–h035 |
| S9-22 | One-offs: zones, emblems and printed facts | — | 7 | h036 |
| S9-23 | Spellbooks II: Giant Secrets and Tome of Gadwick (Q3 a, data) | — | 2 | h037 |
| S9-24 | A foil mark on deck entries (Q21 c) | — | 3 | h038 |

Every seam follows AGENTS.md. Snapshot changes stay additive within `SnapshotSchemaVersion` (re-record the shape), and fixtures are never edited. A new route from `Game` to a func is classified in `closure_fields.txt`, and the census only falls. Effect keys are never renamed or reused, and stack items name their catalog row. A wire change updates `docs/protocol.md` and `client/src/lib/protocol.ts`, and labels go through `L.<key>`. A seam is its own branch (`feat/s82-seam9-NN-<slug>`), opened as a `seam` issue under #6479 before work starts.

### S9-01 Tokens and cards defined only by a card's own text (Q18 a; S8-36 carried over, never started) (18 cards, h006–h007)

A token row (and, for Gunk, a non-token card) built from the creating card's own text when the text gives every characteristic: name, colours, types and subtypes, P/T, abilities (Q18 a). Register each as a data row beside the printed-token rows in `cards/effects/tokens_table.go` / `token_catalog.go` and the conjurable records in `conjurable_cards.go`, keyed by the creating card's oracle ID plus a slot, so an on-disk token key never needs a printed token. Choices made as the token is created (The Tokenator's colours, type and P/T split; Grek's random tokens on the keyed pick stream) are answers on the creating effect, not funcs. A text-defined card shuffled into a library (Fludge's Gunk) is a card row with no printing. Precedent: `role_tokens.go` (tokens the engine defines), `game/token_create.go`, `game/conjure.go`. Tokens the text only names (Wurmcoil Broodmother, Fleem, The Paradise Bird, The Rhystic Friends) stay out under Q18. Svega also needs S8-03, the Elvish Impersonation planes S8-05's entry roll, Pippa S8-04's dice.

Cards and the clause that put them here:

- **Circus of the Sun**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Circus of the Sun: the 1/1 red Performer token with flying and haste has no printed token card to match, and "Whenever one or more creatures you control with flying deal combat damage to a player, you may return it to your hand. If you do, draw cards equal to its power" needs a per-creature answer f
- **Dungeon Master**: Dungeon Master (6bbd0bf6-cb22-431f-be1b-e76febf68cfc): the entry roll is built ("1d4+1" is `EntryRoll{Sides: 4, N: 1, Counters: loyalty, Plus: 1}`), but "+1: Target opponent creates a 1/1 black Skeleton creature token with 'When this creature dies, each opponent gains 2 life.'" and "−6: You get an adventuring party" (3/3 red Fighter first strike, 1/1 white Cleric lifelink, 2/2 black Rogue hexproof, 1/1 blue Wizard …
- **Elvish Champion Avatar**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Elvish Champion Avatar (f226): "You begin the game with a 1/1 green Elf creature token on the battlefield. It has '{T}: Add {G}.'" No start-of-game action from a vanguard exists, and no printed token is a 1/1 green "Elf" with that ability (the printed ones are Elf Druids).
- **Elvish Impersonation Contest** *(also after S8-05)*: Elvish Impersonation Contest (Phenomenon) (55e61466-eda1-4079-95e7-05cf3a20f48f): "each player creates an Elvish Impersonators token": the same text-defined token, Q18 (S8-36).
- **Elvish Impersonation Contest (Phenomenon)** *(also after S8-05)*: Elvish Impersonation Contest (Phenomenon) (55e61466-eda1-4079-95e7-05cf3a20f48f): "each player creates an Elvish Impersonators token": the same text-defined token, Q18 (S8-36).
- **Fludge, Gunk Guardian**: Fludge, Gunk Guardian (f281fb62): "each opponent shuffles three Gunk cards into their library. (Gunk is a colorless sorcery card with no mana cost that has cycling {4}.)" Q18 (a) allows it, but S8-36 (text-defined cards/tokens) has not landed: no non-token card defined by another card's text can be created into a library.
- **Grek the Ogre**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Grek the Ogre: "Grek gets +1/+1 for each differently named token among permanents you control" and "create one of the following at random you don't already control: a 1/1 green Donkey ..., a 2/2 white Cat, a 3/3 green Ogre Noble, a Swamp token, a Food token, or a Gold token." Not built: token rows f
- **Gunk Slug**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Gunk Slug: "create three Gunk token cards and shuffle them into target opponent's library. (Gunk is a colorless sorcery card with no mana cost that has cycling {4}.)" Gunk has no card or token record in Scryfall, so there is no Oracle reference to build the token card from (the seam's contract: ever
- **Item Crate**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Item Crate: "Create a tapped colorless token at random with the listed name and ability" over Banana, Shell, Star and Best Shell. Missing: four token templates (no printed token card for any), a Banana mana ability with a life-gain rider, and a keyed random pick; not built.
- **Jalira's Show**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Jalira's Show: "Whenever you attack, create a 1/1 red Performer creature token with flying." Missing: a Performer token template (Scryfall prints no token card to match it); the chaos/planeswalk destroy-then-reveal-until-creature rider is otherwise buildable.
- **Monet, Sensei of the Sewers**: Monet, Sensei of the Sewers: "create four 1/1 green Turtle creature tokens with training" — no printed token matches (Scryfall has none), so it waits on GAP8 Q18. Its fixed commander ninjutsu is now buildable.
- **Pippa, Duchess of Dice** *(also after S8-04)*: Pippa, Duchess of Dice: "It becomes a green Die creature token with power and toughness each equal to its result." This token is defined only by the card's text (Q18 / S8-36, not landed).
- **Second City**: Second City: "Spend this mana only to cast your second spell in a turn. When that mana is spent, create a Deep Dish Pizza token." Needs a spells-this-turn spend restriction tag (ManaSpendContext has no spell count) and a Deep Dish Pizza token row defined only by the card's text (S8-36 / Q18 a, not built).
- **Serra's Jace's Realm**: Serra's Jace's Realm (36be0bcd-c5a7-4869-a999-795f87cb8032): "create a 4/4 blue Angel Illusion creature token named Phantasmal Angel with flying and 'When this token becomes the target of a spell or ability, sacrifice it.'" There is no printed Phantasmal Angel token in the dump, so the token row would be defined only by the card's own text. Waits on owner question Q18 (S8-36).
- **Svega, the Unconventional** *(also after S8-03)*: Svega, the Unconventional (fe68fca9-7975-4ad6-a49e-1ed78b815511): "-2: For each planeswalker type among planeswalkers you control, create a 1/1 Attendee creature token that's all colors." There is no printed Attendee token in the dump. Waits on Q18 (S8-36). Its "-X ... create a copy of the card with the chosen name" also needs S8-03 (a copy of a card by name, chosen from a pool filtered by type and mana value), …
- **The Covert Blue Mage**: The Covert Blue Mage: "create a colorless Equipment artifact token named Covert Sunglasses" is a token defined only by its text (Q18, S8-36 not landed). Its deck rule is built.
- **The Gunky Runner**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Bus Runner, The Caffeinated Runner ("Whenever it next becomes tapped this turn, untap it": no delayed watcher on one chosen creature's tap event found), The Gunky Runner (Gunk cards created and shuffled into libraries, "whenever an opponent loses life"), The Highland Runner (first-upkeep-as-comm
- **The Tokenator**: The Tokenator: a token whose colours, creature type and P/T split are chosen as it is created, defined only by the card's text. This is Q18 (S8-36), unanswered.

### S9-02 Planar zone II: activated abilities and special actions of a face-up plane, library-top activations, a creature with a plane's abilities, plane-level mana hooks (9 cards, h008)

What roll-up 91 left of S8-07. The planechase slice-6 seam on develop (`game/planechase_slice6.go`, `planechase_sources.go`) reads triggers and statics of the face-up plane but nothing activates from it: give the plane's CardView its `zone_abilities`, walk the planar zone in the legal-move enumerator, add the planar panel's button (labels through `L.<key>`), and let a granted special action come from a plane (Talon Gates; `special_action_grant.go`). Also: an ability activated from the top of a library (Stroopwafel Cafe), a creature that has the abilities of the last chosen plane (Polis), a plane trigger that counters its triggering spell on a lost flip and a free cast of another player's top card (Mirrored Depths), a hook when a mana pool empties plus "drain target player's mana" (Jace's Zendikar), and "nonbasic lands are Wastes" as a set name and basic type (Event Horizon). Protocol: additive fields in `docs/protocol.md` and `client/src/lib/protocol.ts`.

Cards and the clause that put them here:

- **Event Horizon**: Event Horizon: "Nonbasic lands are Wastes." Wastes is a card name, not a land type, and the engine has no layer-4 "is that named basic land" set. Its {C} mana trigger and three-mode chaos ability are buildable now.
- **Jace's Zendikar**: Jace's Zendikar: "A player losing unspent mana causes that player to lose that much life." (no hook when a pool empties) and "drain target player's mana" (untap their lands, activate a mana ability of each, they lose it, you add it: no such action). Its mana trigger is buildable now.
- **Mirrored Depths**: Mirrored Depths: "If the player loses the flip, counter that spell" and chaos "target player reveals the top card ... you may cast it without paying its mana cost": not built in this run; the planner's missing pieces (a plane trigger countering its triggering spell on a lost flip, a free cast of another player's top card) were not re-verified.
- **Mysterious Planet**: Mysterious Planet: "Station (Tap another creature you control: ...)" is an activated ability of a face-up plane. Its "6+:" row also needs station thresholds on a non-permanent.
- **Polis the Planeshifter**: Polis the Planeshifter: "Polis the Planeshifter has all abilities of the last chosen plane." and "do Polis the Planeshifter's chaos ensues effect": a creature that borrows a plane's abilities has no seam.
- **Stroopwafel Cafe**: Stroopwafel Cafe: "The top card of each player's library is a Food artifact ... Activate this ability from the top of the library." Needs an activated ability that works from a library (enumerator, protocol and client).
- **Talon Gates**: Talon Gates: "Any time you could cast a sorcery, you may exile a nonland card from your hand with X time counters on it ... it gains suspend." is a special action granted by a plane. The four cards above wait on the same missing piece, which needs protocol and client work: the activation verb could find a face-up plane the way it finds an emblem, but the plane's CardView carries no zone_abilities, the planar panel …
- **The Food Court**: The Food Court: "Sacrifice three Foods: Add {W}{U}{B}{R}{G}. Activate only once each turn and only during your turn." is an activated ability of a face-up plane.
- **Waffle Hovel**: Waffle Hovel: "{5}: Target creature you control fights target creature an opponent controls." is an activated ability of a face-up plane.

### S9-03 Dice III: stored results, reflips, rolls inside replacements, summed and contested rolls, the roll's cause (11 cards, h009–h010), after S8-04

On S8-04's modify window (`game/dice_roll.go`): dice results stored on a permanent and spent later (Centaur of Attention, Socketed Sprocketer, Vedalken Squirrel-Whacker after S8-05); a reflip window for coins (Goblin Bookie; uncalled flips return synchronously to ~88 callers, so the window needs the flip routed through the same door); a damage replacement that pauses for the dice door (Goblin Bowling Team); a roll replacement that sums two dice (The Big Idea); each player rolling with ties rerolled and a retarget to the engine-picked player (Ricochet; `random_retarget.go`); the roll event naming the stack object that caused it (Goblin Blastronauts); an Attraction phase-out ended by the visit roll (Ferris Wheel); a reveal trigger that reads the roll (Priority Boarding); coin and d20 swapped as the card defines (Pokey, "it counts as rolling a die"). Keyed stream as ADR 0054.

Cards and the clause that put them here:

- **Centaur of Attention**: Centaur of Attention: "roll five six-sided dice and store those results on it ... reroll any number of this creature's stored results." A permanent has no store of dice results.
- **Ferris Wheel**: Ferris Wheel: "that hasn't been phased out with this Attraction ... phases out until you roll a 3 or less while rolling to visit your Attractions." There is no per-Attraction memory and no phase-out that the roll to visit ends.
- **Goblin Blastronauts**: Goblin Blastronauts: "copy the spell, ability, or Attraction visit that caused you to roll that die." The roll event doesn't name the stack object that caused it.
- **Goblin Bookie**: Goblin Bookie: "{R}, {T}: Reflip any coin or reroll any die." A coin flip has no window after the flip in which a coin can be reflipped, and the die half alone is weaker than printed.
- **Goblin Bowling Team**: Goblin Bowling Team: "it deals that much damage plus the result of a six-sided die roll ... instead." A damage replacement can't pause for the dice door and its modify window.
- **Pokey, the Scallywagg**: Pokey, the Scallywagg (146fe477): "If you would flip a coin, you may instead roll a d20." Uncalled flips return their faces synchronously to ~88 callers, so a mid-flip choice can't pause; called flips' prompt has fixed heads/tails buttons (protocol + client). The d20-to-coin half needs an owner ruling on roll modifiers.
- **Priority Boarding**: Priority Boarding: "Whenever you reveal a card with mana value less than the result this way": no reveal-linked trigger that reads the die result.
- **Ricochet**: Ricochet: "each player rolls a six-sided die. Change the target of that spell to the player with the lowest result. Reroll to break ties." There is no chained per-player roll with a tie reroll, and no trigger that changes a spell's target to a player the engine picks.
- **Socketed Sprocketer**: Socketed Sprocketer: "Install the result on this creature ... uninstall a result from this creature to use it for a die you rolled." A permanent has no store of installed results.
- **The Big Idea**: The Big Idea: "The next time you would roll a six-sided die, instead roll two six-sided dice and use the total of those results." There is no roll replacement that sums two dice into one result, and nothing defines how the modify window rerolls such a die.
- **Vedalken Squirrel-Whacker** *(also after S8-05)*: Vedalken Squirrel-Whacker: "As this creature enters, roll a six-sided die twice. Its base power becomes the first result" (S8-05 entry rolls, not landed) and "you may exchange one result with this creature's base power or base toughness."

### S9-04 Attachments to objects off the battlefield: Commander enchantments and an Aura on a card in hand (6 cards, h011)

An attachment that survives its host's zone changes and new instance IDs and may sit on a card in the command zone, graveyard, exile, the stack or a hand: an exemption from the unattached-Aura state-based check for these Auras, an Aura spell that targets a card in the command zone, and a board view that draws an Aura whose host is not on the battlefield. Don't Worry About It enchants a hidden card in its controller's hand: the host is redacted to other viewers. Files: `game/attach.go`, `attach_graveyard.go`, `attach_transform.go`, the SBA pass; client board. Probably an ADR (run the docs/decisions/README.md sweep).

Cards and the clause that put them here:

- **Don't Worry About It**: Don't Worry About It (ff57cf4a): "Enchant card in your hand". An Aura attached to a hidden card in hand: protocol and client work.
- **Taught by Bruce Tarl**: Taught by Bruce Tarl, Taught by Narset, Taught by Serra, Taught by Surrak, Taught by Vito: "Commander enchantment (This aura enchants a commander creature, and remains attached to the creature as it moves between any face-up zones. You can cast it on a Commander in your command zone.)" — needs an Aura on the battlefield attached to a card in the command zone, graveyard, exile or stack: an attachment that survives …
- **Taught by Narset**: Taught by Bruce Tarl, Taught by Narset, Taught by Serra, Taught by Surrak, Taught by Vito: "Commander enchantment (This aura enchants a commander creature, and remains attached to the creature as it moves between any face-up zones. You can cast it on a Commander in your command zone.)" — needs an Aura on the battlefield attached to a card in the command zone, graveyard, exile or stack: an attachment that survives …
- **Taught by Serra**: Taught by Bruce Tarl, Taught by Narset, Taught by Serra, Taught by Surrak, Taught by Vito: "Commander enchantment (This aura enchants a commander creature, and remains attached to the creature as it moves between any face-up zones. You can cast it on a Commander in your command zone.)" — needs an Aura on the battlefield attached to a card in the command zone, graveyard, exile or stack: an attachment that survives …
- **Taught by Surrak**: Taught by Bruce Tarl, Taught by Narset, Taught by Serra, Taught by Surrak, Taught by Vito: "Commander enchantment (This aura enchants a commander creature, and remains attached to the creature as it moves between any face-up zones. You can cast it on a Commander in your command zone.)" — needs an Aura on the battlefield attached to a card in the command zone, graveyard, exile or stack: an attachment that survives …
- **Taught by Vito**: Taught by Bruce Tarl, Taught by Narset, Taught by Serra, Taught by Surrak, Taught by Vito: "Commander enchantment (This aura enchants a commander creature, and remains attached to the creature as it moves between any face-up zones. You can cast it on a Commander in your command zone.)" — needs an Aura on the battlefield attached to a card in the command zone, graveyard, exile or stack: an attachment that survives …

### S9-05 Commanders and companions II: secret commanders, swapped and token commanders, granted disguise, several companions, commander damage by choice (8 cards, h012)

Command From the Shadows (each commander face down and secret until first cast: per-viewer redaction of the command zone, lobby and pregame), Disguise Agent (a static-granted face-down cast from the command zone with tax; ADR 0118's GrantedAlternativeCost refuses FaceDown today), Barce (a commander swap effect), The Tale of Jimothy (a token made a commander), The Keeper of Kaldra and The Companion of the Wilds (several companions mid-game, and a companion cast from outside the game; PlayerView.companion becomes a list), The Good Gamers (damage that counts as commander damage, with the choice between two commanders asked in the damage tail), Enolc (a copy of the other commander keeping its name, and cast as though a copy of a commander: after S9-11). Files: `game/commander_followups.go`, `companion.go`, `commander_damage_effect.go`, `deck/companion.go`.

Cards and the clause that put them here:

- **Barce, Friend Finder**: Barce, Friend Finder: "It replaces one of your commanders" needs a commander swap effect (the pair rule alone would ship it weaker than printed).
- **Command From the Shadows**: Command From the Shadows: "Players play with each of their commanders face down and secret until they cast them for the first time" — needs a per-viewer redaction of the command zone, the lobby and pregame not naming commanders, and a first-cast reveal: protocol, client and lobby work.
- **Disguise Agent**: Disguise Agent: "Commanders you own have disguise. Their disguise cost is equal to their mana cost." — a static-granted face-down cast (refused by ADR 0118's GrantedAlternativeCost.Offer.FaceDown), from the command zone with the tax, with a face-up cost read off each card's own mana cost.
- **Enolc, Perfect Clone** *(also after S9-11)*: Enolc, Perfect Clone: "it's a copy of your other commander except it retains its name" (a layer-1 copy sourced from a card in another zone) and "you may cast it as though it was a copy of any of your commanders" (a cast priced as a chosen card): neither exists.
- **The Companion of the Wilds**: The Companion of the Wilds: "Old Companion ... (You may cast this from outside the game if this is companion without paying {3} first.)" needs casting a companion from outside the game and a deck check by printing set. g027
- **The Good Gamers**: The Good Gamers: "All damage dealt by this creature to an opponent counts as commander damage for your commander" — with two commanders CR 702.124e makes the player choose which at each damage event (a prompt inside the damage tail); and "Give this creature and the tokens unique names" is a naming choice (GAP8 Q17).
- **The Keeper of Kaldra**: The Keeper of Kaldra: "add Helm of Kaldra, Shield of Kaldra, and Sword of Kaldra as your companions" — PlayerView.companion and CompanionSlot carry one companion; three mid-game need a list on the wire and in the client.
- **The Tale of Jimothy**: The Tale of Jimothy: "can be your commander. If it is, Jimothy is also your commander" needs a token made a commander. g028

### S9-06 Player resources and designations II: head chef, acorn and mana counters, ❖ and @ (5 cards, h013)

Per-player resources on the `player_counters.go` / `player_counter_cost.go` shape that {E} energy already uses (`energy_cost.go`, `autotap_energy.go`): acorn counters with a pay-X cost (Acornelia), mana counters spendable as mana of any colour on your turn (The Snapstone Wielder, which also casts a random nonland card with random targets), ❖ and @ spent at will during your turn as a new action (The Merch Booth after S9-02; Your Turn at the Merch Booth after S9-01), and the head chef designation with its own end-step and combat-damage triggers and a leave-the-game rule mirroring the monarch (Ms. Bumbleflower). Wire: additive player-view fields.

Cards and the clause that put them here:

- **Acornelia, Fashionable Filcher**: Acornelia, Fashionable Filcher (c4edcdc0-91de-410c-95dd-219efcef692a): the squirrel art is now answerable, but "you get {A} (an acorn counter)" and "{2}{B}, Pay X {A}" need acorn counters as a player resource with a pay-X cost. Only {E} energy has that cost seam.
- **Ms. Bumbleflower, No Longer Kind**: Ms. Bumbleflower, No Longer Kind: "you become the head chef. (It's like the monarch but you create a Food token rather than draw a card.)" — the head chef needs its own inherent end-step and combat-damage triggers, a leave-the-game rule the card does not define, and a display on the wire and in the client; not built in this seam.
- **The Merch Booth** *(also after S9-02)*: The Merch Booth: "you get ❖. Spend ❖ only during your turn. ❖ — Create a Food token ..." — spending a new player resource at will during your turn is a new action (protocol and client work), and a plane's activated abilities are seam S8-07 (not landed).
- **The Snapstone Wielder**: The Snapstone Wielder: "you get a mana counter. During each of your turns, you can spend mana of any color equal to ..." needs player mana counters, and "cast a random nonland Magic card ... choose the targets at random".
- **Your Turn at the Merch Booth** *(also after S9-01)*: Your Turn at the Merch Booth: "Create a 1/1 Fblthp Toy artifact creature token" — a token defined only by the card's text (Q18, seam S8-36 not landed), plus the @ resource.

### S9-07 Deck-list choices per card and deck checks by printing (Q7 a) (13 cards, h014–h015)

What S8-14 left: a per-card choice stored in the deck list (colour, colours to circle, a faction, a college, a year, a Nephilim to copy, a name, types, a Legacy list), read by the deck checker and the game; deck editor fields; the importer (Moxfield/Archidekt) and snapshot carry it additively. Also a deck check by printing (Mystery Booster sets, nostalgic frames after S8-12, release year after S8-12), a commander that sets (not adds to) starting life and minimum deck size plus a bite damage tag (The Zonian Brawler), a deck rewrite before the game begins (The Wondrous Architect; its random pool is the catalog, so Chaos Orb is never in it), and handing the first turn to a player after the opening-hand prompts (Impatient Iguana; `starting_player_conspiracy.go`, `opening_hand_reveal.go`). Files: `deck/commander_deck_rules.go`, `deck/archidekt.go`, `game/deck_minimum.go`, `game/starting_deck.go`, client deck editor.

Cards and the clause that put them here:

- **Awoken Nephilim**: Awoken Nephilim: "During deck construction, name a Nephilim card ... is a copy of that card in all zones" needs a deck-list naming choice and a copy in every zone.
- **Built Bear**: Built Bear (9a422c31): "Legacy (During deckbuilding, circle any number of the following...)". A per-card deck-building choice carried into the game (S8-14, not landed): deck format, importer and client.
- **Cryptic Spires**: Cryptic Spires: "As you create your deck, circle two of the colors below." Needs S8-14's per-card deck-building choice stored in the deck list (deck editor fields, protocol and client).
- **Impatient Iguana**: Impatient Iguana: "you may reveal it. If you do, you become the starting player" needs the first turn handed over after the opening-hand prompts (ADR 0133 decision 3 begins turn one first).
- **The Faction Dragon**: The Faction Dragon: "choose a faction during deck building. This card's mana cost is that faction's mana symbols" needs a per-card deck-list choice and watermarks.
- **The Generational Historian** *(also after S8-12)*: The Generational Historian: "choose a year. Your deck can contain only cards released in that year" needs a per-card deck-building choice and release years (S8-12, not landed).
- **The Mystery Booster**: The Mystery Booster: "can have ONLY cards from any Mystery Booster set and playtest cards" needs a deck check by printing set.
- **The Strixhaven-Lorwyn Rover**: The Strixhaven-Lorwyn Rover: "Before the game beings, choose a Strixhaven college ... This card has the color identity of the college" needs a choice stored per card that the deck checker reads.
- **The Wondrous Architect**: The Wondrous Architect: "you may choose a basic land card to become that card before the game begins" needs a deck rewrite; its random pool includes Chaos Orb (Q9, left out).
- **The Zonian Brawler**: The Zonian Brawler: "your minimum deck size is 60 and your starting life total is 30" (a set, not an add) and "a fighting or biting creature" needs a bite damage tag.
- **Treizeci, Sun of Serra** *(also after S8-12)*: Treizeci, Sun of Serra: "Your starting deck contains only nostalgic cards. (Retro frames, ...)" needs the printing's frame (S8-12, not landed).
- **Unknown Event Shores**: Unknown Event Shores: "When building your deck, choose white, blue, black, red, or green" needs a per-card deck-list choice.
- **Your Favorite Missing Character**: Your Favorite Missing Character: "During deckbuilding, choose any two colors, up to three creature types, a new name, and one of the following abilities" needs per-card deck-list choices.

### S9-08 Art tags II: every basic land and the remaining slugs (7 cards, h016)

Data: extend `server/internal/cards/art_tags.json` (built from `s82/data/art_tag_lists.json`) so every basic land illustration a deck can name is known (Selfie Preservation), and add the slugs the Scavenger Hunt variants name. The lead runs the Scryfall pull as for S8-22, since the sandbox cannot reach Tagger. Scavenger Hunt also needs S9-09's timed prompt; a variant whose items are not exact tags ("a liquid other than water", "words or numbers", a creature count) stays out under Q15 (b), decided per variant by the worker.

Cards and the clause that put them here:

- **Scavenger Hunt** *(also after S9-09)*: Scavenger Hunt x6 (05b9c160-e160-455e-8939-6096fae31769, 6478d795-fcf1-4d4f-bc2d-bafd9433efbe, 6783711c-e1c4-45d0-bc5a-ebb3d1887d75, 4d919a53-6ec9-49be-8632-6b53eeabcfd7, 8eae6e13-f8ae-4b58-a655-fa6228212ff1, 7affe0f9-5464-4e33-912a-3aab0b5804f0): "You have ten seconds to search your library and reveal a card with the chosen item in its art." Needs S8-20's timed prompt, which has not landed. Also: "five or more …
- **Scavenger Hunt** *(also after S9-09)*: Scavenger Hunt x6 (05b9c160-e160-455e-8939-6096fae31769, 6478d795-fcf1-4d4f-bc2d-bafd9433efbe, 6783711c-e1c4-45d0-bc5a-ebb3d1887d75, 4d919a53-6ec9-49be-8632-6b53eeabcfd7, 8eae6e13-f8ae-4b58-a655-fa6228212ff1, 7affe0f9-5464-4e33-912a-3aab0b5804f0): "You have ten seconds to search your library and reveal a card with the chosen item in its art." Needs S8-20's timed prompt, which has not landed. Also: "five or more …
- **Scavenger Hunt** *(also after S9-09)*: Scavenger Hunt x6 (05b9c160-e160-455e-8939-6096fae31769, 6478d795-fcf1-4d4f-bc2d-bafd9433efbe, 6783711c-e1c4-45d0-bc5a-ebb3d1887d75, 4d919a53-6ec9-49be-8632-6b53eeabcfd7, 8eae6e13-f8ae-4b58-a655-fa6228212ff1, 7affe0f9-5464-4e33-912a-3aab0b5804f0): "You have ten seconds to search your library and reveal a card with the chosen item in its art." Needs S8-20's timed prompt, which has not landed. Also: "five or more …
- **Scavenger Hunt** *(also after S9-09)*: Scavenger Hunt x6 (05b9c160-e160-455e-8939-6096fae31769, 6478d795-fcf1-4d4f-bc2d-bafd9433efbe, 6783711c-e1c4-45d0-bc5a-ebb3d1887d75, 4d919a53-6ec9-49be-8632-6b53eeabcfd7, 8eae6e13-f8ae-4b58-a655-fa6228212ff1, 7affe0f9-5464-4e33-912a-3aab0b5804f0): "You have ten seconds to search your library and reveal a card with the chosen item in its art." Needs S8-20's timed prompt, which has not landed. Also: "five or more …
- **Scavenger Hunt** *(also after S9-09)*: Scavenger Hunt x6 (05b9c160-e160-455e-8939-6096fae31769, 6478d795-fcf1-4d4f-bc2d-bafd9433efbe, 6783711c-e1c4-45d0-bc5a-ebb3d1887d75, 4d919a53-6ec9-49be-8632-6b53eeabcfd7, 8eae6e13-f8ae-4b58-a655-fa6228212ff1, 7affe0f9-5464-4e33-912a-3aab0b5804f0): "You have ten seconds to search your library and reveal a card with the chosen item in its art." Needs S8-20's timed prompt, which has not landed. Also: "five or more …
- **Scavenger Hunt** *(also after S9-09)*: Scavenger Hunt x6 (05b9c160-e160-455e-8939-6096fae31769, 6478d795-fcf1-4d4f-bc2d-bafd9433efbe, 6783711c-e1c4-45d0-bc5a-ebb3d1887d75, 4d919a53-6ec9-49be-8632-6b53eeabcfd7, 8eae6e13-f8ae-4b58-a655-fa6228212ff1, 7affe0f9-5464-4e33-912a-3aab0b5804f0): "You have ten seconds to search your library and reveal a card with the chosen item in its art." Needs S8-20's timed prompt, which has not landed. Also: "five or more …
- **Selfie Preservation**: Selfie Preservation (905fead2-3f6b-48e7-89f4-db157569079d): "Otherwise, put it into your hand". A basic land artwork in none of the 43 lists is unknown, so the otherwise has no answer for it (docs: every artwork the question reaches must be known). This session cannot reach Scryfall to check every basic land printing.

### S9-09 Timed prompts and timer-ended triggers (Q11 a; S8-20 carried over, never started) (3 cards, h017)

Unchanged from S8-20: a trigger when a server-clock timer ends (Noyd), a per-player priority clock (Blue Screen of Death), and a short timed prompt whose countdown the client shows (Modular Monstrosity, then Scavenger Hunt). Server clock paused while the table is paused or a seat disconnected (Q11 a). Files: `game/wall_clock.go`, `calendar_clock.go`; protocol and client.

Cards and the clause that put them here:

- **Blue Screen of Death**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Blue Screen of Death: "Whenever a player spends more seconds with priority during their turn than the number of curse counters" needs a per-player priority clock and the same timer-ended trigger as Noyd (the clause fires while nobody acts).
- **Modular Monstrosity**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Modular Monstrosity: "you have five seconds to choose a keyword you haven't chosen for a card named Modular Monstrosity today". A five-second typed choice with a countdown the client shows (protocol and client work), and a record of keywords chosen "today" that outlives the game.
- **Noyd, Keeper of the Void**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Noyd, Keeper of the Void: "start a 30-minute timer. When it runs out, Noyd delivers himself and all Food tokens you control to exile" needs something that fires when a timer ends. S7-27 (#6496) timers are read only when a card's own clause is checked and nothing fires or shows them, so the delayed t

### S9-10 Copy effects II: exceptions, static copies, copies that last in every zone, borrowed text (S8-23 carried over) (13 cards, h018–h019)

S8-23's exceptions as data on the copy effect (minus one ability, a kept name, an added counter and colours, a different type, a first-letter rename, an exchange of copies, tokens entering as a copy of this), plus: a static layer-1 copy from an Aura (Ensoul Ring; `duration_copy.go` only materialises resolving effects), a spell that becomes a copy of a chosen card in every zone for the rest of the game paid by one of N additional costs (Banned Eldraine Card), an exiled card that becomes a permanent's back face (Werewhat), a permanent grant of all backup abilities shared (Huge Truck), and a layer-6 borrow of the text boxes of cards exiled with it (Do-It-Yourself Seraph). Files: `game/copy.go`, `duration_copy.go`, `enter_as_copy_static.go`, `copy_grants.go`.

Cards and the clause that put them here:

- **Banned Eldraine Card**: Banned Eldraine Card (g009): "As an additional cost ... pay {B}, {3}{R}{G}, ... It becomes a copy respectively of <card> for the rest of the game in all zones": no pay-one-of-N additional cost that picks a card, and no copy effect on a spell that lasts in every zone.
- **Do-It-Yourself Seraph**: Do-It-Yourself Seraph: "has the text box of each card exiled with this creature" needs a layer-6 borrow of static rows and keywords.
- **Ensoul Ring**: Ensoul Ring (g009): "Enchanted permanent is a Sol Ring. (It's no longer anything else.)": a static layer-1 copy effect from an Aura; the engine materialises copy effects only from timestamped resolving effects (duration_copy.go), and an attach trigger would not be the static ability.
- **Higher Level Zone Monster**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Higher Level Zone Monster: "enter as a copy of any creature on the battlefield, except it enters with an additional +1/+1 counter on it and it's the colors of your choice in addition to its other colors." Not built: a clone whose exception adds colours chosen by the controller as it enters.
- **Huge Truck**: Huge Truck: "permanently gains all of the backup abilities shared this way" needs a permanent copy-by-text grant.
- **Inchblade Companion**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Inchblade Companion: "create a token that's a copy of Inchblade Companion, except it doesn't have this ability" needs a copy exception that removes one of the original's triggered abilities from the copiable values (CR 707.9b); game.PrintedValues can only add or lose keywords and grant abilities.
- **Kallist Rhoka**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Kallist Rhoka: "When you cast Kallist Rhoka, you may choose a creature or planeswalker on the battlefield. Kallist Rhoka becomes a copy of that creature or planeswalker, and that creature or planeswalker becomes a copy of Kallist Rhoka." Missing piece: a copy effect on a spell on the stack that carr
- **Mirrored Lotus**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Mirrored Lotus: "Reflect {0} (As this enters, each opponent may pay {0}. When they do, they create a token copy of this except it lacks this ability.)". Missing piece: a token copy whose own replacement row is removed at creation (own-ability removal is not copiable, CR 707.2, so no seam makes the c
- **The Cosplayzer**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Cosplayzer: a copy "except ... the first letter of its name is Z" rewrites the copy's name, and "the first time each turn an ability of this creature is activated or triggered, copy it" is an ability-copy trigger on the copy; neither exception exists on the copy seam.
- **The Miniaturizer**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Miniaturizer: "soospect up to one target creature (It gains first strike and can't block)" and "Create a token that's a copy of the exiled card, except it's an Equipment artifact token instead of a creature ... equip cost is equal to its mana cost ... Equipped creature gets +X/+X": no soospect s
- **The Misty Stepper**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Misty Stepper: "You may have The Misty Stepper enter as a copy of a creature you control, except its name is The Misty Stepper and it has its other abilities" and "Spells you cast have split second": no copy-with-name-override-keeping-own-abilities replacement and no granted split second on spel
- **Thunderbond Vanguard**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Thunderbond Vanguard: "Each creature token you control enters as a copy of this creature" needs a replacement that makes a token enter as a copy of a specific permanent; no token-entry copy replacement exists.
- **Werewhat**: Werewhat (660ac55e): "that card becomes this creature's back face and that back face has nightbound". A permanent whose back face is another exiled card; no seam.

### S9-11 Cast or play a card as though it were another card (S8-25 carried over, never started) (7 cards, h020), after S8-03

As S8-25: on S8-03's `CatalogTemplateForEffect`, a cast or play that uses another card's characteristics while keeping the physical card (Form of the Mulldrifter, Richard Garfield Ph.D., Fourth Stage of Magic Design, Imaginary Friends, Standard Procedure, Dakkon Blackblade Avatar, The Colossal Dreadmaw). Files: `game/named_card_copy.go`, `cast_named_copy_now.go`.

Cards and the clause that put them here:

- **Dakkon Blackblade Avatar** *(also after S8-03)*: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Dakkon Blackblade Avatar (f226): "You may play any colored card from your hand as a copy of a basic land card chosen at random that can produce mana of one of the card's colors." The engine has no land play of a nonland card as a copy of another card.
- **Form of the Mulldrifter** *(also after S8-03)*: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Form of the Mulldrifter: "cast creature cards from your hand as though they were the card Mulldrifter" needs a cast-as-another-card seam (a cast permission that swaps the cast card's identity, evoke included) that develop lacks.
- **Fourth Stage of Magic Design** *(also after S8-03)*: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Richard Garfield, Ph.D. and Fourth Stage of Magic Design: "play/cast cards as though they were other cards with the same mana cost, not the same card twice" needs the cast-as-another-card seam above and per-source memory of the chosen cards.
- **Imaginary Friends (Plane)** *(also after S8-03)*: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Imaginary Friends (Plane): "Players may cast spells as though they were other cards legal in this game's format with the same type and mana cost." (a card pool question, Q2/S7-17).
- **Richard Garfield, Ph.D.** *(also after S8-03)*: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Richard Garfield, Ph.D. and Fourth Stage of Magic Design: "play/cast cards as though they were other cards with the same mana cost, not the same card twice" needs the cast-as-another-card seam above and per-source memory of the chosen cards.
- **Standard Procedure** *(also after S8-03)*: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Standard Procedure: needs a "currently legal in Standard" card list (no such data) and a becomes-that-card-until-end-of-turn effect on a card in hand.
- **The Colossal Dreadmaw** *(also after S8-03)*: The Colossal Dreadmaw: "You may cast creature cards from your hand as though they were the card Colossal Dreadmaw." Needs S8-25 (cast a card as though it were another card) on S8-03's catalog template, neither on develop.

### S9-12 Cast-time and activation choices on the wire: cost branches, variable costs, new payment sources, mode-count rules (12 cards, h021–h022)

Choices the cast and activation dialogs cannot carry today, each an additive field on the alternative/optional cost view and the client picker: an either/or branch on an optional cost (Traverse Valley; ADR 0100 refuses Either today), a variable Blight X on an ability (Blighted Nightmare), a chosen coloured cost reduction (Lona), loyalty spent as mana (Ashiok), ransom as an owner's special action on an exiled card (Frogkin Kidnapper; `special_action.go` offers hand and library-top only), a named-option additional cost (Main Event Horizon), the {D} land-drop symbol (Boulder Jockey), multicleave (Cleaver Blow), an escape with two exile components (Lunar Hatchling), an additional cost paid from outside the game (Greatest Show in the Multiverse), and mode-count rules (one or more modes none twice, Far Out; modes summing exactly to 4, Pick Your Poison; `mode_up_to_count.go`). Bot enumerator updated with each.

Cards and the clause that put them here:

- **Ashiok, Genderfear**: Ashiok, Genderfear: "by spending loyalty from planeswalkers you control as though it were mana of any color". Paying a spell with loyalty needs a new payment source on cast_spell and a client picker.
- **Blighted Nightmare**: Blighted Nightmare: "Blight X, Return this enchantment to its owner's hand: ... X can't be greater than the greatest toughness among creatures you control." A variable blight X on an activated ability needs the ability row's X prompt to size and open the blight picker. ActivatedAbilityView ships only a fixed `blight`, and Board.svelte opens the picker only for it. Needs protocol and client work.
- **Boulder Jockey**: Boulder Jockey (e8b11347): "{D} is a land drop. You may give up one potential land drop this turn to pay for {D}." A cost symbol paid from the land-drop count, in a mana cost and in a triggered "you may pay {D}"; the cost parser, payment and the client's mana-symbol rendering have no {D}.
- **Cleaver Blow**: Cleaver Blow (fd92bb50): "Multicleave {1} (... For each time you do, choose a paired set of square brackets and remove the words in between.)" A cast-time choice that rewrites the spell's target restrictions and effects before targeting; no cast parameter or client affordance carries it.
- **Far Out**: Far Out: "you may choose one or more modes. You can't choose any mode more than once." Needs a mode-count override in the protocol view, the client picker and the bot enumerator.
- **Frogkin Kidnapper**: Frogkin Kidnapper: "Ransom that card. (Exile it. Its owner may pay {3} at any time to return it to their hand.)" This is an any-time special action for a card's owner in exile. Special actions are offered only on hand and library-top cards (SpecialActionView). Needs protocol and client work.
- **Greatest Show in the Multiverse**: Greatest Show in the Multiverse: "As an additional cost to cast this spell, exile five instant and/or sorcery cards you own with the same artist and different names from outside the game" — an additional cost paid from outside the game during casting has no cast-time pick.
- **Lona, Tracker of the Known**: Lona, Tracker of the Known: "cost {W}, {U}, {B}, {R}, or {G} less to cast". The caster chooses which coloured symbol is removed (CR 601.2f), and cast_spell has no cost-reduction choice. Needs protocol and client work.
- **Lunar Hatchling**: Lunar Hatchling (SEAM5 group C): "Escape—{4}{G}{U}, Exile a land you control, Exile five other cards from your graveyard." An alternative cost carries one card component; a second, battlefield-exile component needs the alternative-cost view and a second client picker step.
- **Main Event Horizon**: Main Event Horizon: "As an additional cost to cast this spell, choose A through M or N through Z". There is no cast-time named-option choice (ChooseNumberCost would show a number). Needs protocol and client work.
- **Pick Your Poison**: Pick Your Poison: "Choose any number of modes that total exactly 4." The client mode picker only enforces a pawprint ceiling. An exact total needs a new wire field and a client picker change.
- **Traverse Valley**: Traverse Valley: "Kicker—Forage." This is an either/or branch on an optional cost. OptionalCostView has no branches (ADR 0100 refuses Either on an optional cost). Needs protocol and client work.

### S9-13 Actions inside library and hand prompts: scrycast, library ninjutsu, casting at the start of a search, library-zone triggers, special searches, hand ordering, a mulligan action (9 cards, h023)

A cast or activation offered inside a prompt: scrycast in the scry prompt (Biting Remark), an activation while searching (Panglacial Shinobi; the search prompt carries casts only, `search_cast.go`), a cast from the bottom of the library as a search begins (Sunimret), a trigger that works from the library and searches-then-casts at a fixed target (Ring Out); search rules: a card that may be chosen as one of the found cards regardless of criteria (Omnipresent Impostor; it already has all names, `all_names.go`), pairwise-distinct found cards and an opponent's split (The Karst, Enchanted), one reveal pick across library and hand with a revealed-cards record (Praetorhoof Behemoth); a prompt to order a hand and reveal until stopped (Zyym); a mulligan-window action on Serum Powder's shape (No-Regrets Egret; `mulligan_exile_hand.go`).

Cards and the clause that put them here:

- **Biting Remark**: Biting Remark: "Scrycast {0} (If you see this card while scrying, you may reveal it and cast it by paying {0}.)". Needs a cast action inside the scry prompt: protocol and client work.
- **No-Regrets Egret**: No-Regrets Egret: "Any time you could mulligan and No-Regrets Egret is in your hand, you may reveal No-Regrets Egret. If you do, look at the top two cards of your library." Needs a mulligan-window action like Serum Powder's mulligan_exile_hand (a new action type, legal move, client button and label), or an owner decision to instead force a yes/no prompt at every mulligan decision, which also needs new per-decision …
- **Omnipresent Impostor**: Omnipresent Impostor (fef7369d): "Basic Creature", "has all card names", "As you search your library for one or more cards, you may choose Omnipresent Impostor as one of those cards." A name predicate matching every name and a search that admits a card outside its criteria.
- **Panglacial Shinobi**: Panglacial Shinobi (0b60ea9f): "Library ninjutsu {1}{U} (... Activate only while searching your library.)" The search prompt carries casts only (CastWhileSearchingLibrary); activating an ability mid-search needs a new prompt field, an activate_ability parameter and client UI.
- **Praetorhoof Behemoth**: Praetorhoof Behemoth: "reveal any number of Praetors from among cards in your library and hand ... Praetors you have showing". Missing: one reveal pick across library and hand, and a record of which hidden cards were revealed.
- **Ring Out**: Ring Out: "if Ring Out is in your library, you may search your library for Ring Out, and cast it ... targeting that Sol Ring": no library-zone trigger with a search-then-cast at a fixed target.
- **Sunimret**: Sunimret: "If this card is on the bottom of your library as you begin searching it, you may cast it by paying its reverse miracle cost": no window at the start of a library search, and no cast from the library in the middle of one.
- **The Karst, Enchanted**: The Karst, Enchanted: "up to four cards that don't share a mana value, power, toughness, or card type ... Target opponent chooses two". Missing: a pairwise-distinct search rule and a prompt where an opponent splits the found cards.
- **Zyym, Mesmeric Lord**: Zyym, Mesmeric Lord: "chooses an order for the cards in their hand, then reveals them one by one until you say stop". There is no prompt for a player to order their hand (the order prompts are library or battlefield only). Needs protocol and client work.

### S9-14 Triggers and events III (12 cards, h024–h025)

Events and trigger shapes the GAP8 workers found missing: an additional-cost-paid fact on the cast record (Spare Changeling), one trigger over twelve kinds of move (Syr Konrad's Squire), a reflexive modal trigger with a target clause per mode (The Cobra King), a trigger made to trigger extra times per Fish tapped (The Fish Brewer), another creature's attack triggers triggering (The Vast Scrier), a chosen triggered ability triggering without its event (Trigger Happy), a repeating delayed trigger bound to an Attraction's visits (Myra), an unearthed fact stamped at entry (Malfegor Avatar), the seek event carrying the sought cards plus a manifest from the hand (Lurker in the Deep), an empower replacement (Remnants of Beleren), a lore-counter replacement (Flip Ahead) and "a quarter of their life, rounded up" (Saga of Krark), and an untap-outside-the-untap-step event plus a counter removal inside a mana ability (Ham Sandwich). Files: `turn_tally.go`, `seek_event.go`, `optional_trigger.go`, `attractions.go`.

Cards and the clause that put them here:

- **Ham Sandwich**: Ham Sandwich (b4663692-439d-4eb8-9992-9816fd8c03e3): "{T}: Add one mana of any color. This artifact deals 1 damage to each opponent. You may remove a counter from a permanent you control." The "you may remove a counter from a permanent you control" is a choice of permanent and counter inside a mana ability with no instant-speed restriction, so it may run mid-payment (CR 605.3a) where nothing can ask; and "Whenever …
- **Lurker in the Deep**: Lurker in the Deep: the seek event now exists, but "conjure a duplicate of each of those cards into your hand, then manifest those duplicates" needs the sought cards on the event and a manifest from the hand. g050:
- **Malfegor Avatar**: Malfegor Avatar: "if it was unearthed": needs a per-object unearthed fact stamped at the entry, before the enters trigger is harvested, and kept to the exile; unearth marks nothing and that is a Card-level snapshot change left for its own seam.
- **Myra the Magnificent**: Myra the Magnificent: "For as long as that Attraction is on the battlefield, whenever you visit it, copy the exiled card": no repeating delayed trigger bound to another permanent's visit.
- **Remnants of Beleren**: Remnants of Beleren: "If you would empower Jace, you may instead put that many loyalty counters on a Jace you control": no empower replacement window.
- **Saga of Krark Losing His Thumb**: Saga of Krark Losing His Thumb: Flip Ahead ("If you would put a lore counter on this saga, instead flip a coin"): no lore-counter replacement; and "loses a quarter of their life, rounded up". g049:
- **Spare Changeling**: Spare Changeling: "Whenever you pay an additional cost while casting a spell": the payment record spreads additional costs over many fields (kicker, optional costs, sacrifices, discards, behold, ...) with no single "an additional cost was paid" fact; needs a cast-path seam.
- **Syr Konrad's Squire**: Syr Konrad's Squire: twelve different moves ("leaves your graveyard", "is put into your library", "is phased out", ...) as one trigger.
- **The Cobra King**: The Cobra King: reflexive "When you do, if you control five or more Snakes and/or Serpents, choose one" with a target clause per mode.
- **The Fish Brewer**: The Fish Brewer: "tap any number of Fish you control. That ability triggers an additional time for each Fish tapped this way".
- **The Vast Scrier**: The Vast Scrier: "If it has any 'Whenever this creature attacks' triggers, those trigger": only that creature's own attack triggers.
- **Trigger Happy**: Trigger Happy: "Choose a triggered ability of target permanent. It triggers. You control that ability": no forced trigger without an event.

### S9-15 Spell marks, tallies and stamped facts (11 cards, h026–h027)

Facts recorded on a spell or the turn and read later: a boon mark that grants a targeted entry trigger (Bloodrage Alpha) or an entry counter chosen as it enters (Champions of Tyr), a type and entry counters pinned to a spell on the stack (Halana and Alena and Gisa and Geralf), a free cast with X fixed at 3 and a cast of a catalog card from outside the game during resolution (Twenty Lessons; `cast_outside.go`), mana tagged by whether its ability made you lose life (Yawgmoth's Day Planner; `mana_spend_rider.go`), the turn's damage records keeping the dealer's controller and mana cost (Maelstrom Archangel Avatar), a cast copy that can't cause extra turns plus Niv-Mizzet, Firemind as a catalog card (Niv-Mizzet's Diary), a mode remembered across a transform and manifesting a hand (The Battle of Dragon Brothers), a game-long count of spells not from the starting deck and a random conjure into exile (Etali), the turn count stamped by foretell (Lupine Harbingers), and the Ready to run deck pair plus "whenever it next becomes tapped this turn" (The Caffeinated Runner). Files: `turn_tally.go`, `foretell.go`, `mana_spend_rider.go`, `conjure.go`, `starting_deck.go`.

Cards and the clause that put them here:

- **Bloodrage Alpha**: Bloodrage Alpha: boon making a Wolf or Werewolf spell gain "When this creature enters, it fights up to one target creature you don't control": no targeted spell-gained entry trigger.
- **Champions of Tyr**: Champions of Tyr: the boon's "enters the battlefield with your choice of a +1/+1 counter, a flying counter, or a lifelink counter": the spell mark carries a fixed counter kind; a kind chosen as it enters needs a new mark field and an entry prompt.
- **Etali, Primal Garden**: Etali, Primal Garden: "costs {1} less ... for each spell you've cast this game that wasn't from your starting deck": no game-long count; and "conjure a random Dinosaur card into exile": the random catalog conjure lands only in hand, library, graveyard or battlefield.
- **Halana and Alena and Gisa and Geralf**: Halana and Alena and Gisa and Geralf: "When you do, it gains haste, becomes a Zombie in addition to its other types, and enters the battlefield with X +1/+1 counters". No engine API gives a spell on the stack a type or entry counters (only keywords and ability bundles). Needs two new spell-pinned effects plus a reflexive trigger over a cast.
- **Lupine Harbingers**: Lupine Harbingers: "X is the number of turns you've begun since it was foretold": the foretell exile stamps no turn count on the card.
- **Maelstrom Archangel Avatar**: Maelstrom Archangel Avatar (g009): "for each creature you controlled at the time it dealt combat damage to a player this turn, copy a random card with the same mana cost as that creature". The turn's damage records (TurnTally.DamageDealers) keep neither the dealer's controller nor its mana cost at the time of the damage; that, and the "choose one of those copies; a permanent card becomes a token, an instant or …
- **Niv-Mizzet's Diary**: Niv-Mizzet's Diary (g010): "It can't cause you to take extra turns" (no such rider on a cast copy) and "a token that's a copy of Niv-Mizzet, Firemind" (not a catalog card).
- **The Battle of Dragon Brothers // Fate Reforged**: The Battle of Dragon Brothers // Fate Reforged (g010): "choose Bolas or Ugin" remembered across both faces, "Manifest your hand", and "a copy of any Elder Dragon from the Legends expansion" chosen by the player; the mode memory across a transform and manifesting a hand are not built.
- **The Caffeinated Runner**: The Caffeinated Runner: "Ready to run (You can have two commanders if both have ready to run.)": no deck-construction rule for it (S8-14 territory); also "Whenever it next becomes tapped this turn, untap it".
- **Twenty Lessons**: Twenty Lessons ("Cast a random Lesson spell without paying its mana cost. If that spell has X in its mana cost, X is 3."). Two missing pieces: the engine cannot yet make an effect set X for a free cast (LocksXAtZero fixes X at 0 under CR 107.3b and has no CR 107.3c clause, so "X is 3" has no seam), and a random catalog Lesson cannot be cast during resolution from outside the game (conjure lands cards only in a hand, …
- **Yawgmoth's Day Planner**: Yawgmoth's Day Planner (22f5e27d): "Only mana produced by abilities that caused you to lose life may be spent to cast spells this way." Mana is not tagged by whether its ability made its controller lose life.

### S9-16 Zone grants II: granted sneak and squad, per-colour graveyard casting, granted Adventure faces, keyword marks, abilities lost in graveyards (7 cards, h028), after S8-09

On S8-09: a static-granted sneak offer over hand cards plus a "sneaks in" event (Bobby), a granted squad whose one entry trigger makes all copies (Robby), a per-colour cast budget from the graveyard and a mana restriction keyed to the cast's zone (Neon Graveyard), a granted Adventure face on any creature card in hand (Starting Town NPC), a hand grant that reads S8-35's chosen word (Bicycle Elemental), a "keyword ability" mark on catalog rows so thoughtweft can lend them (Brigid), and "cards in graveyards lose all abilities" read by every graveyard door (triggers, statics, activations, the card's own graveyard casts, dredge) (Yixlid Jailer, a Time Spiral card). Files: `zone_grants.go`, `graveyard_effect_grants.go`, `granted_alternative_cost.go`, `ability_removal.go`.

Cards and the clause that put them here:

- **Bicycle Elemental** *(also after S8-35)*: Bicycle Elemental: "As this creature enters, choose a word." Needs S8-35's letters-only word prompt (Q17 a), not on develop, and a hand grant reading the chosen word.
- **Bobby, Another Dwarf**: Bobby, Another Dwarf: "Dwarf creature cards, legendary creature cards, and Equipment cards in your hand have sneak {2}" and "When an Equipment you control sneaks in, attach it to a creature you control." Missing: a static granted sneak offer over hand cards (the granted-offer checker refuses Sneak; sneak's entry is built for creatures), and a "sneaks in" event.
- **Brigid, Who's Seen Some Stuff**: Brigid, Who's Seen Some Stuff (f4bf3077): "A creature with thoughtweft has all printed keyword abilities of other creatures you control with thoughtweft." The engine's keywords are tokens; champion, ward and other keyword abilities written as catalog rows carry no "keyword ability" mark, so they can't be lent; a token-only thoughtweft is weaker than printed. Needs a seam tagging catalog rows as keyword abilities.
- **Neon Graveyard**: Neon Graveyard: "During your turn, for each color, you may cast a spell of that color from your graveyard" and "Spend this mana only to cast spells from your graveyard." Missing: a per-colour cast budget (PerType knows card types only, and how a multicoloured spell spends it is unstated) and a mana restriction keyed to the cast's zone.
- **Robby, Another Dwarf**: Robby, Another Dwarf: "...spells you cast have squad 2. Tokens created this way aren't legendary." Missing: a granted squad whose one entry trigger makes all N copies in one creation (the granted entry-trigger door makes one trigger per payment, CR 702.175b's offspring shape).
- **Starting Town NPC**: Starting Town NPC (88309ff4): "Each creature card in your hand has a {1}{G} Adventure sorcery named Fetch Herbs". Adventures are printed faces keyed by layout and face 1 (engine and client); granting one to any creature card (incl. MDFC/split/prototype/adventurer cards) needs a granted-face model and client work.
- **Yixlid Jailer**: Yixlid Jailer: "Cards in graveyards lose all abilities." No graveyard-zone ability removal exists; it needs one check read by five doors (graveyard triggers, graveyard statics, graveyard activations, the card's own graveyard casts such as flashback and escape but not outside grants, and dredge) plus keywords and characteristic-defining abilities of graveyard cards read by other effects.

### S9-17 One-offs: stack, casting and control (8 cards, h029)

Each card's own small seam, built in its batch as S7-12 and S8-27 did: casting a face-down permanent from the battlefield as a spell (Spellmorph Raise Dead), split second on an activated ability and activating opponents' artifacts' abilities (The Fearsome Flock; `any_player_activation.go`), a player-chosen number of random targets priced per target (Goblin Polka Band; `random_target_announce.go`), The Ultimate Nightmare's random-target clauses (not attempted), every chosen mode of a choose-one spell resolving (Your Wish Is My Command: the planner recommends the engine walk every chosen mode, `mode_walk.go`, with an audit of choose-one spells), casting from another player's sideboard (Command the Chaff; `sideboard.go`), a multiplayer clash with one winner (Clash Me Outside; `clash.go` is two-player), and a restart that keeps lands and Equipment as the same objects (New Magic Game Plus; `restart.go`).

Cards and the clause that put them here:

- **Clash Me Outside**: Clash Me Outside: "clash with each opponent. The winner ... may cast the card they revealed". game/clash.go is two-player only. Missing: a multiplayer clash with one winner that carries the revealed cards.
- **Command the Chaff**: Command the Chaff: "Look at target opponent's sideboard. You may cast a card from that sideboard" — casting a card from ANOTHER player's sideboard needs the client to show and cast from an opponent's sideboard (protocol and client work); a database-pool opponent has no sideboard to look at.
- **Goblin Polka Band**: Goblin Polka Band: "Pay {R} for each target: Tap any number of random target creatures. Goblins tapped in this way do not untap ..." Random targets are drawn for one target per clause; a player-chosen count of random targets, priced in red mana per target, needs a new announce seam.
- **New Magic Game Plus**: New Magic Game Plus: a restart that leaves lands and Equipment on the battlefield as the same objects. This is a restart.go variant, not one-off sized.
- **Spellmorph Raise Dead**: Spellmorph Raise Dead: "Spellmorph {B} (You may cast this card face down as a 2/2 creature for {3}. Cast it any time for its spellmorph cost.)" Needs casting a face-down permanent from the battlefield as a spell: a new cast path, plus protocol and client work.
- **The Fearsome Flock**: The Fearsome Flock: "split second level up {2}{U}" and "You may activate abilities of artifacts your opponents control as though you control them." Needs split second on an activated ability and activating abilities of permanents you don't control.
- **The Ultimate Nightmare of Wizards of the Coast® Customer Service**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Ultimate Nightmare of Wizards of the Coast Customer Service: "{X}{Y}{Z}{R}{R}: deals X damage to each of Y target creatures and Z target players or planeswalkers." Missing piece: three independently announced variables; the engine announces one X, and Y and Z also fix two target counts.
- **Your Wish Is My Command**: Your Wish Is My Command (47a6a5e9): "If you cast a modal spell this way, you may choose an additional mode." The seam is on feat/s82-seam6-h-your-wish-is-my-command, but choose-one catalog spells perform only their first chosen mode; needs a decision (engine resolves each mode, or audit every choose-one spell).

### S9-18 One-offs: combat (9 cards, h030)

Combat one-offs: combat damage divided freely among the defending player and their creatures (Butcher Orgg, an Onslaught card; answer field, client damage row and the bot's split), a whole-declaration parity restriction read from a command-zone conspiracy (Rule with an Even Hand; `attack_not_alone`-style checkpoint), and the seven S8-28 cards no worker reached (Azra Matchthrower, Log Flume, Need for Speed, Occupation of Kulrath, Occupation of Llanowar, Reverse Ninja, Rocket-Powered Turbo Slug), whose pieces S8-28 lists.

Cards and the clause that put them here:

- **Azra Matchthrower**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Azra Matchthrower: "Battlebond (You may pair this creature with an unpaired battle you control when either enters the battlefield. They remain paired for as long as you control both of them.) As long as Azra Matchthrower is paired with a battle, each of those permanents has 'Whenever this permanent
- **Butcher Orgg**: Butcher Orgg: "You may assign this creature's combat damage divided as you choose among defending player and/or any number of creatures they control." Needs a combat damage frame that divides freely among the defending player and any of their creatures, while still offering the normal assignment to an attacked planeswalker or battle (an answer field saying which), with the client's damage-assignment row for the …
- **Log Flume**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Log Flume: "jump in a log" (creatures blocked together, targeting one targets all) has no seam; it is not a bodily act.
- **Need for Speed (Not the Odyssey One)**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Need for Speed (Not the Odyssey One): "super haste": put a creature from hand onto the battlefield tapped and attacking, pay its mana cost any time during your next turn or lose the game at the end step; there is no attack declaration from hand and no deferred-cost loss.
- **Occupation of Kulrath**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Occupation of Kulrath: "Battle — Control Point": an opponent may attack it with no protector chosen, and "when an opponent defeats it, exile it, then return it to the battlefield under their control". The engine's battle has a protector chosen on entry (CR 310.9a) and no defeated-by-an-opponent chan
- **Occupation of Llanowar**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Occupation of Llanowar: Control Point battle: "Any opponent may attack this battle. When an opponent defeats this, exile it, then put it onto the battlefield under that player's control"; battles' protector/attacker model lets only the protector's opponents attack and has no control transfer on defe
- **Reverse Ninja**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Reverse Ninja: "Ustujnin {B} ({B}, Return a blocking creature you control to hand: Put this card onto the battlefield from your hand blocking the same creature)" is ninjutsu mirrored onto blockers; the engine's ninjutsu door returns an unblocked attacker and puts the card in attacking, with no keywo
- **Rocket-Powered Turbo Slug**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Rocket-Powered Turbo Slug: "Super haste (put this card from your hand onto the battlefield tapped and attacking during your declare attackers step; you lose the game at the beginning of your next end step unless you pay its mana cost)". Needs a declare-attackers special action from hand, a pay-or-lo
- **Rule with an Even Hand**: Rule with an Even Hand (23a31434): "You can't attack with an odd number of creatures." A whole-declaration parity restriction: the incremental declaration needs a checkpoint like "can't attack alone" (attack_not_alone.go) plus CR 508.1d requirement maximisation under parity, and attack restrictions read from a command-zone conspiracy.

### S9-19 One-offs: counters and piles (7 cards, h031)

The four S8-29 cards no worker reached (Oozeavite, Takesies // Backsies, Vamping Vampire, Wrath of Sod; pieces as S8-29 lists), a pile of cards underneath a permanent that moves with it (Mountain Mover, Weaponized Scrap; a new object relation every zone move and the client carry), and a per-player six-type edict followed by a per-player counter pick (Largepox).

Cards and the clause that put them here:

- **Largepox**: Largepox: "sacrifices an artifact, a creature, an enchantment, a land, a planeswalker, and a tribal permanent ... removes a counter from a permanent they control". Missing: a per-player edict with one permanent standing for each of six types, and a per-player pick of a permanent and a counter kind, in a twelve-step chain.
- **Mountain Mover**: Mountain Mover: "put a Mountain card from outside the game underneath it" / "put all cards underneath it onto the battlefield" — C2 has no pile of cards underneath a permanent (a new object relation every zone move and the client would carry).
- **Oozeavite**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Oozeavite: "a vigilance, reach, trample, and hexproof counter ... These are also +1/+1 counters" needs a counter that is two kinds at once, and "move a counter from Oozeavite onto it" as a damage replacement; neither exists.
- **Takesies // Backsies**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Takesies // Backsies: "Move up to one counter from each permanent onto target permanent" and "Until end of turn, treat all counters as -1/-1 counters": a turn-long rewrite of every counter's kind.
- **Vamping Vampire**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Vamping Vampire: "When this creature enters, it deals damage equal to the number of stall counters that were on it" needs the counters on the plotted card in exile carried across the exile-to-battlefield move, and a cast trigger that works from exile.
- **Weaponized Scrap**: Weaponized Scrap: "Upgrade (enters covering another artifact ... Anywhere this card goes, cards underneath it also go.)" — same missing pile, plus ignoring the covered artifact.
- **Wrath of Sod**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Wrath of Sod: "Put a manabond counter on all creatures. (They lose all other abilities and become lands with '{T}: Add one mana of this card's color.')". Missing piece: a counter that drives layered effects (set land type, lose all abilities, a colour-dependent granted mana ability); only keyword an

### S9-20 One-offs: continuous effects and layers II (cards with a named missing piece) (14 cards, h032–h033)

Each from its worker's clause: a self-protection from its controller's own sources (A Good Thing), an as-though subtype or type equivalence read by every type check (Bin Chicken, The Convincing General), a type set to a noncreature Vehicle with granted crew (Captain Rex Nebula), a graveyard mana value override and a collect-evidence trigger (Irrefutable Evidence), a crime gate and a plane-leaves duration (Jace's Thuuuuunder Junction), a haunting link (Kaya, Ghost Haunter), a name-letter protection quality and an as-enters name sticker (Knight in _____ Armor), "modified" as its reminder text defines it, current versus printed P/T and abilities (Louvaq), a can't-become-tapped gate at every tap site (Ood Sphere), keyword abilities divided among targets (Some Disassembly Required), a player name change (Stet), a prevention shield drawing a random amount per event (Tornellan Protector; `budgeted_shields.go`), and a new evasion keyword, ratmanship (Mister Cheddar).

Cards and the clause that put them here:

- **A Good Thing**: A Good Thing: "Spells and abilities you control can't destroy, exile, target, or cause you to sacrifice A Good Thing." The engine gates only opponents' discard and sacrifice effects; a bar on its controller's own sources across the destroy, exile and targeting paths is missing.
- **Bin Chicken**: Bin Chicken: "You may treat Food tokens as though they were Junk tokens and vice versa" needs an optional as-though subtype equivalence.
- **Captain Rex Nebula**: Captain Rex Nebula: "it becomes a Vehicle artifact with base power and toughness each equal to its mana value, and it gains crew 2 and 'Crash Land — …'" (a type set to a noncreature Vehicle, a granted crew and a granted conditional any-target trigger); not built this run.
- **Irrefutable Evidence**: Irrefutable Evidence: "Treat its mana value as 10 while it's in your graveyard" and "When you collect it as evidence" need a graveyard mana value override and a collect-evidence exile trigger.
- **Jace's Thuuuuunder Junction**: Jace's Thuuuuunder Junction: "Players can't commit crimes" (no crime gate) and "exile all outlaws until the game leaves this plane" (no plane-leaves exile duration). g054:
- **Kaya, Ghost Haunter**: Kaya, Ghost Haunter: "Exile Kaya … haunting target creature" and "target haunted creature" need a haunting link from an exiled card to a creature and a haunted-creature predicate.
- **Knight in _____ Armor**: Knight in _____ Armor: "protection from names that start with the same letter as a name sticker on it" needs a name-letter protection quality and an as-enters sticker.
- **Louvaq, the Aberrant**: Louvaq, the Aberrant: "Protection from modified creatures" needs a diff of current abilities against printed ones.
- **Mister Cheddar, Cheese Sliver**: Mister Cheddar, Cheese Sliver: "have ratmanship (They can't be blocked except by Cats, Rats, or other creatures with ratmanship.)" needs a new keyword (keyword table, block legality, client badge). Its deck rule is built.
- **Ood Sphere**: Ood Sphere (SEAM5 group C): "Until your next turn, those creatures can't become tapped unless they're being declared as attackers." Nothing gates tapping; about twenty tap sites (costs, convoke, crew, mana abilities, autotap) would need the check. Convoke granted by a plane also needs a planar walk in TapPermanentsCostForCastLocked.
- **Some Disassembly Required**: Some Disassembly Required: "Distribute the sacrificed creature's keyword abilities among any number of other target creatures" has no seam dividing abilities among targets.
- **Stet, Draconic Proofreader**: Stet, Draconic Proofreader: "Delete the first letter of target permanent or player's name" needs a name-changing effect for players.
- **The Convincing General**: The Convincing General: "treat those two types like they're the same" needs a type-equivalence read in every type check.
- **Tornellan Protector**: Tornellan Protector: "prevent X of that damage, where X is a number from 1 to 3 chosen at random each time" needs a shield kind drawing a random amount per damage event (with the divide prompt and snapshot); not built this run.

### S9-21 One-offs: continuous effects and layers II (S8-32 cards no worker reached) (18 cards, h034–h035)

The 18 S8-32 cards the S8-32 branch did not reach; their pieces are as S8-32 describes in GAP8PLAN.md (static prevention keyed to a source, cast bans by the library's top card, "can't gain abilities", a 1/1 lock against later layer-7 effects, a turn-long draw replacement, type changes outside the battlefield, conditional characteristics in all zones, psychic damage, ward with no duration, and so on). The worker confirms each piece from the dump before building, as S8-32 did.

Cards and the clause that put them here:

- **Awestruck Cygnet**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Awestruck Cygnet: "As long as this card's intensity is 3 or more, it has base power and toughness 4/4, has flying and vigilance, and is named Radiant Swan." "This card" makes it a conditional characteristic change in every zone, its name included (so "cards you own named Awestruck Cygnet" and name-m
- **Quest Compleated Beast**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Quest Compleated Beast: "Your opponent can't gain life or remove poison counters" needs a restriction on removing poison counters that the engine has no door for, and "deals that much damage to target battle that player is protecting" needs a battle target scoped to a protecting player; neither exis
- **Quintorius, Fate Splitter**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Quintorius, Fate Splitter: "As long as Quintorius entered this turn, you may activate the loyalty abilities of planeswalkers you control twice this turn". Missing piece: a conditional form of the Oath of Teferi static (Spec.YourPlaneswalkersLoyaltyTwiceEachTurn is unconditional; game.yourPlaneswalke
- **Roalesk, Prime Specimen**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Roalesk, Prime Specimen: "It gains "{G/U}: Turn this creature face up" for as long as it remains face down." No seam grants an activated turn-face-up ability to a cloaked permanent for as long as it is face down.
- **Surprise, Nerd!**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Surprise, Nerd!: "If a creature would get + some amount of power or toughness until end of turn, instead it gets
- **The Countering Runner**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Countering Runner: "The Countering Runner deals 2 psychic damage ... a player who's been dealt 20 psychic damage loses the game" - the engine has no psychic damage (grep finds none); plus "Spells you cast that would counter a spell cost {U}{U} less".
- **The Judge of Height**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Judge of Height: "+1/+0 for each creature on the battlefield that it's taller than (toughness plus mana value)": reads every other creature's final toughness inside a layer-7 static, which the layer engine does not allow without a cycle; not attempted.
- **The Kami Knight**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Kami Knight: "Other creatures you control gain all bonuses conferred by equipment attached to this creature": no seam copies an Equipment's static bonuses onto other creatures; and "Creatures you control can't be goaded" has no static restriction.
- **The Keeper of Dark Pacts**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Keeper of Dark Pacts: "double the amount of life you lose and cards you draw for the rest of the game from this ability (even if this leaves the battlefield and returns)": no per-player persistent multiplier stored for an ability.
- **The No Mana Bard**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The No Mana Bard: "If a player would create a Treasure token, instead an opponent of your choice loses 2 life": no replacement of token creation by name with an opponent-of-your-choice rider; not attempted.
- **The Sad Creaturez**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Sad Creaturez: "Creatures that haven't shared their feelings can't attack or block" needs a per-object "shared its feelings" mark (not a counter) granted and read across creatures.
- **The Value Knight**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Value Knight: Syr Acha's "Until end of turn, if you would draw a card, draw two cards instead" needs an until-end-of-turn player draw replacement; only printed (static) replacements exist.
- **The Whiteboarder**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: The Whiteboarder:. Clauses "note its power, toughness, or one of its abilities" and "It has noted power and toughness and up to two noted abilities. Erase whatever text you use this way": a noted ability must be one printed ability of a creature spell, named by identity and later granted to a token;
- **Town-Razer Tyrant**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Town-Razer Tyrant: "target nonbasic land ... loses all abilities except mana abilities" as a one-shot effect needs a scoped-effect mod for "except mana abilities"; only the Blood Sun static form (KeepsManaAbilities) exists.
- **Trash Panda**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Trash Panda: "Opponent dredge 4" is a dredge replacement for an opponent's draws from this card in their graveyard, and "put it into target opponent's graveyard" on death; neither has a seam.
- **Valko Indorian, Researcher**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Valko Indorian, Researcher: "Artifacts and enchantments you own everywhere become both types. (This applies to your library, hand, battlefield, and so on.)" Missing: a continuous type change on cards outside the battlefield (StaticAbility effects apply to battlefield cards only), plus an "all artifa
- **Wickerwing Effigy**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Wickerwing Effigy: "it becomes a black Bird in addition to its other colors and types, has flying, and has base power and toughness 1/1" on a creature spell cast from the library needs a type, colour and base-P/T effect on a spell that passes to the permanent; only keyword grants to spells exist (Th
- **You're Toast!**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: You're Toast!: "manifests bread", a face-down permanent that is a Food artifact with "{2}, {T}, Sacrifice this artifact: You gain 3 life." and "can't be turned face up". FaceDownListing lists types, subtypes and P/T only, never an ability, and no face-down kind forbids turning up while carrying a gr

### S9-22 One-offs: zones, emblems and printed facts (7 cards, h036)

An "on an adventure" status for any card, a target predicate on it, and moving it to another player (Adventurer Beguiler, I'm Going On An Adventure!); a per-player favourites list read by a static and a cast trigger, with S8-35's card-name typeahead restricted to nonland names (The Keeper of Favorite Cards); a per-offer emblem key so one card can file several emblems (Davriel, Soul Broker; `game.CreateEmblemForEffect` keys by source today); an instant's own trigger that watches other casts while it is on the stack (Summitfest Closing Ceremony's covercast); token rows carrying their printed token's Oracle text (capital offense); and per-card token lists from Scryfall's `all_parts` matched to C2 token rows (The Traveling Postman).

Cards and the clause that put them here:

- **Adventurer Beguiler**: Adventurer Beguiler: "target creature card on an adventure. That card is now on an adventure for you". "On an adventure" is not a recorded status, only a labelled cast permission. Missing: a target predicate and a move of the permission to another player.
- **Davriel, Soul Broker**: Davriel, Soul Broker: "−2: Accept one of Davriel's offers, then accept one of Davriel's conditions." Seven of the sixteen offers and conditions are different emblems made by one card. The engine files only one emblem per card (game.CreateEmblemForEffect keys it on the source's catalog key), so a per-offer emblem key is missing. One offer also needs an emblem static that grants "+2: Draw a card" only to Davriel …
- **I'm Going On An Adventure!**: I'm Going On An Adventure!: "It's on an adventure. When it enters from being on an adventure, it explores". Missing: an adventure status for a non-Adventure card that survives the cast into an enters trigger.
- **Summitfest Closing Ceremony**: Summitfest Closing Ceremony: "Covercast — Whenever you cast another instant or sorcery spell, if five or more mana was spent to cast it, this card intensifies." Q16's file marks the all-zones behaviour as secondary, so the oracle text decides. Under the oracle text and CR 113.6, an instant's trigger works only while it is on the stack. The engine does not look at a spell's triggers when another spell is cast: …
- **The Keeper of Favorite Cards** *(also after S8-35)*: The Keeper of Favorite Cards: "add it to your favorites list for this game". Missing: a per-player favourites list (a new Player field read by a static and a cast trigger) and a name prompt restricted to nonland names.
- **The Traveling Postman**: The Traveling Postman: "choose Magic cards at random until you find one that creates a token other than a copy. Create a token of the type of your choice that card can create." The engine has no per-card list of the token rows a card can create (Scryfall's all_parts tokens matched to C2 token templates), so "a token of the type that card can create" cannot be offered.
- **capital offense**: capital offense: "x is the number of times a capital letter appears in its rules text": a token that is no copy has no oracle ID, so its rules text (a Treasure's "Sacrifice", a Bird's "Flying") cannot be read; token art printing IDs are art-only (ADR 0078) and not a text source. Needs token templates to carry their printed token's oracle text.

### S9-23 Spellbooks II: Giant Secrets and Tome of Gadwick (Q3 a, data) (2 cards, h037)

No code beyond S8-26's: the two lists must come from Wizards' published Alchemy: Eldraine material, transcribed into `spellbooks.json` (names only, each a catalog card). The S8-26 worker found only an unconfirmed third-party list. The lead fetches the lists locally and commits them to work/s82-cards, as for Q16; until then h-batches for S9-23 wait.

Cards and the clause that put them here:

- **Stormkeld Curator // Giant Secrets**: Stormkeld Curator // Giant Secrets (fa642294-f654-461a-834e-1d654365cb6c): "Conjure X random cards from Giant Secrets's spellbook" — the Giant Secrets list could not be sourced: one unlabelled third-party listing of 13 Aura names was found, not confirmed as this spellbook, and Q3 allows only a published list. Needs the list fetched from Wizards' Alchemy: Eldraine gallery by a session that can reach magic.wizards.com.
- **Tome of Gadwick**: Tome of Gadwick (4ea06221-47aa-4e16-8630-7b8039608436): "conjure a random card from Tome of Gadwick's spellbook" — no source for the list was reachable (only its theme, cantrips). Same missing piece.

### S9-24 A foil mark on deck entries (Q21 c) (3 cards, h038)

Owner answer Q21 (c): the importer keeps the foil marker Moxfield and Archidekt exports carry (`*F*`, `foil`), the deck list and snapshot store it additively, the deck editor shows and edits it, and a card query reads "premium" or "shiny" from it (Topdeck the Halls, Super Secret Tech, Secret Lair).

Cards and the clause that put them here:

- **Secret Lair**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Secret Lair: "(Foil cards and Secret Lair cards are shiny.)" A deck list carries no finish or printing set; what "shiny" means at C2 is an owner decision.
- **Super Secret Tech**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Super Secret Tech: "premium" means a foil printing; PrintedFacts carries no finish and the deck importer's printing choice names none, so there is nothing to read "premium" from.
- **Topdeck the Halls**: Not attempted in GAP8 (no worker clause); the GAP8 triage stands: Topdeck the Halls: "Decorated cards include premiums, promos, and cards with alternate frames or art" — a premium (foil) is a finish, which a C2 deck entry does not record.

## Owner questions (new)

GAP7's Q0–Q15 and GAP8's Q16–Q22 are answered and stand. Q0's "Casual: any card" table option still decides where all of these cards may be played. The numbering continues. The planner's recommendation is marked.

- **Q23 — Readings for Un text the workers could not settle (14 cards).** Each card has one plain reading, but a worker stopped because the text admits two or names something C2 has not defined. The planner's proposed reading for each:
  - *The Sabertooth Wizard*: "If you can't choose a creature card this way" is read literally. You get a Treasure when, after the mill, your graveyard holds no creature card whose name begins with "The". A planeswalker card may still be chosen and returned.
  - *First Officer (Rank)*: "activate another player's rank ability" means once this turn, as though you controlled it, paying its cost. This needs activation from another player's command zone (protocol and client).
  - *The Archenemy's Charm*: the chosen scheme comes from the catalog, outside the game, and is set in motion by its caster under ADR 0231's rules even when the caster is not the archenemy. Afterwards it leaves the game, since there is no scheme deck to return it to.
  - *Mojave Desert*: "that player" in the chaos ability is the player for whom chaos ensues.
  - *Power Struggle*: "the same type" is the card type rolled for the first target (artifact, creature or land). The second target must have that type.
  - *Interrogation Robot*: "hasn't been chosen" is scoped to this object for this game. The copy is the named half of the five-way split card, cast as that half.
  - *Concert Kaboomist*: on your own turn, "since the beginning of your last turn" counts from the start of the current turn.
  - *Guilded Lotus, Guildmark*: pledge happens as the permanent enters, once per player per game, as their reminder text says ("if you haven't already this game").
  - *Ral, Smitten with Order*: the −8's flashback and storm stay with each card as it is cast from the graveyard. The granted storm works on the stack, the way a granted flashback does.
  - *Preston's Stage*: a creature spell cast with the granted flash counts as "a spell with flash".
  - *Seek Bolas's Counsel*: outside Planechase, the planeswalk mode puts Pools of Becoming face up in the command zone as the current plane, with no planar deck and no planar die, as the reminder text allows. In a Planechase game it planeswalks normally. Pools of Becoming must be a catalog card (S8-07).
  - *Oddric, Lunar Marquis*: a creature granted devoid is colourless from the grant's timestamp. Ingest becomes a grantable keyword, converting the ingest cards as flanking was converted in #5784.
  - *Ass Whuppin'*: "in any game you can see from your seat" is this game. Silver-bordered comes from Scryfall's `border_color`, acorn from its security stamp.

  (a) Adopt these readings. Check them in as a short rulings file that each card names in a one-sentence caveat, and build the cards. **Recommended:** each reading is the plain one, and none touches an ordinary game. (b) Leave all 14 out under Q20. (c) The owner picks per card.
- **Q24 — Land commanders (2 cards: The Magical City, New; The Waffle Restaurant).** "Can be your Commander. (Commander tax still applies.)" A land in the command zone has no defined way to be played. (a) It may be played from the command zone as the turn's land play. The commander tax is paid in generic mana as an additional cost of that play, and it returns to the command zone as a commander does. **Recommended:** this is the only reading under which "commander tax still applies" means anything. (b) It may be the commander for colour identity and deck rules, but can't leave the command zone. That is weaker than printed, so the planner advises against it. (c) Leave both out. The Waffle Restaurant also needs S8-12's "can create Food tokens" fact (in flight).
- **Q25 — Art questions that reach tokens and art stickers (9 cards).** S8-22's art tags cover card illustrations only. Tokens have no Tagger row, and an art sticker's picture is not recorded (`deck/stickers.go` keeps an ordinal). Five cards read hats from art stickers: Goblin Haberdasher, T.A.P.P.E.R., Park Re-Entry, Rat in the Hat, Haberthrasher. Four reach only tokens: Knight of the Kitchen Sink, Sly Spy x2, Don't Try This at Home. (a) The lead also pulls Tagger tags for token illustrations, a token with no printed art reads as having nothing in its art, and the lead curates one tag list for each Unfinity art sticker. All 9 are built. (b) Tokens as in (a). The five sticker-reading cards stay out under Q15 (b), and the four token-only cards are built. **Recommended:** the token art is Scryfall data, but no source tags the stickers. (c) Leave all 9 out under Q15 (b).

**Q23 cards** (14):

- **Ass Whuppin'** (punh): Not attempted in GAP8 (no worker clause); the GAP8 triage stands:
- **Concert Kaboomist** (ymkm): Concert Kaboomist: "noncreature spells you've cast since the beginning of your last turn": no tally across turns, and on your own turn whether "your last turn" is this turn or the one before is an owner call.
- **First Officer (Rank)** (ounk): First Officer (Rank): "activate another player's rank ability". Needs activation from another player's command zone (protocol and client) and an owner ruling.
- **Guilded Lotus** (unk): Guilded Lotus, Guildmark: "Pledge (Join a two-colored guild if you haven't already this game.)" — pledge prints no timing (as it enters? as it is cast?); that is an owner decision not recorded.
- **Guildmark** (unk): Guilded Lotus, Guildmark: "Pledge (Join a two-colored guild if you haven't already this game.)" — pledge prints no timing (as it enters? as it is cast?); that is an owner decision not recorded.
- **Interrogation Robot** (unk): Interrogation Robot (g010): "Choose a card name that hasn't been chosen among Who, What, When, Where, and Why. Create a copy of the card with the chosen name": the "hasn't been chosen" memory has no stated scope, and a copy of the card named is the whole five-way split card, so the choice would not limit which half is cast.
- **Mojave Desert** (ounk): Mojave Desert: the chaos ability says "X is 1 plus the number of nonbasic land types among lands that player controls", and "that player" has no antecedent. Needs an owner call, and also a per-player search that feeds a per-player rider.
- **Oddric, Lunar Marquis** (mb2): Oddric, Lunar Marquis (99db3404): "...The same is true for ... devoid, ... ingest, ...". Ingest is a per-card catalog trigger, not a keyword the engine can read or grant (needs flanking's #5784-style conversion of every ingest card), and a devoid granted in layer 6 making a creature colourless needs an owner ruling (devoid is …
- **Power Struggle** (past): Power Struggle: "exchanges control of random target artifact, creature or land he or she controls, for control of random target permanent of the same type that a random opponent controls." Needs dependent random targets across two clauses and a random opponent, and "the same type" is undefined for a multi-typed permanent: an …
- **Preston's Stage** (ounk): Preston's Stage: "Whenever Chaos ensues, until your next turn, creature cards in your hand have flash." Missing: a duration-limited keyword grant to the cards in a hand; and an owner reading on whether a creature cast that way is "a spell with flash" for the magic trick trigger (CR 400.7).
- **Ral, Smitten with Order** (punk): Ral, Smitten with Order: "−8: Until end of turn, instant and sorcery cards in your graveyard gain flashback 1 and storm." Needs an owner reading: storm functions on the stack (CR 702.40a) and the spell cast is a new object (CR 400.7) the resolved grant does not reach (CR 611.2c).
- **Seek Bolas's Counsel** (cmb2): Seek Bolas's Counsel: "Planeswalk to Pools of Becoming. (Once there, you can roll the planar die only if you're playing Planechase.)" and "You can cast nonland cards from your sideboard." Pools of Becoming is not in the catalog, and planeswalking outside a Planechase game needs an owner call.
- **The Archenemy's Charm** (unk): The Archenemy's Charm: "Choose a scheme and set it into motion" by a non-archenemy from outside the game. Needs an owner call on ADR 0231 (scheme ownership outside Archenemy).
- **The Sabertooth Wizard** (unk): The Sabertooth Wizard: "If you can't choose a creature card this way" has two readings and no ruling. Needs an owner call.

**Q24 cards** (2):

- **The Magical City, New** (unk): The Magical City, New: "can be your Commander. (Commander tax still applies.)" A land in the command zone has no defined way to be played; not built.
- **The Waffle Restaurant** (unk): The Waffle Restaurant: a land commander (as The Magical City, New) and "cards of any color identity that can create Food tokens" needs that Oracle fact (S8-12).

**Q25 cards** (9):

- **Don't Try This at Home** (unf): Don't Try This at Home (850e5010-9cd1-42bf-9309-14058714cc75): "If a hot source you control would deal damage". A source can be a token, whose art the file cannot cover, and the slug "hot" is not in the file.
- **Goblin Haberdasher** (und): Goblin Haberdasher (6b390e06-e393-4ba5-aee6-6eb38bc0ee1c): "Other creatures you control wearing hats in their art have menace". It reaches tokens, which have no Tagger row, and art stickers, whose pictures the engine does not record.
- **Haberthrasher** (unf): Haberthrasher (84a2f2df-fcfd-4c50-8e54-283c03e0357d): "another creature you control that has a hat enters or a hat sticker is put on a creature". Art stickers do not record what they show (deck/stickers.go has only an ordinal), and tokens have no Tagger row.
- **Knight of the Kitchen Sink** (ust): Knight of the Kitchen Sink (2e4009bf-6afc-43b6-8812-1f1d3b20d8e2): "Nothing with an open mouth in its artwork can block, target, deal damage to, or attach to this creature." It reaches tokens, which have no Tagger row.
- **Park Re-Entry** (unf): Park Re-Entry (965d8b97-340d-4c9b-b75b-61ccbe9a54a3), Rat in the Hat (b18489a8-d5c1-4ae4-a419-ba0868cf2653), T.A.P.P.E.R. (6fe49c8d-478e-4240-92fd-8eac66b2e15e): "has a hat" includes a hat art sticker, and stickers stay on cards in public zones (CR 123.5). The engine does not record which art sticker shows a hat. T.A.P.P.E.R.'s …
- **Rat in the Hat** (unf): Park Re-Entry (965d8b97-340d-4c9b-b75b-61ccbe9a54a3), Rat in the Hat (b18489a8-d5c1-4ae4-a419-ba0868cf2653), T.A.P.P.E.R. (6fe49c8d-478e-4240-92fd-8eac66b2e15e): "has a hat" includes a hat art sticker, and stickers stay on cards in public zones (CR 123.5). The engine does not record which art sticker shows a hat. T.A.P.P.E.R.'s …
- **Sly Spy** (ust): Sly Spy x2 (8ca76d15-a3b8-424e-920a-66d28da6ef62, 25aa7281-faf7-44a0-8969-112f40419796): "target creature facing right/left in its art". Its targets include tokens, which have no Tagger row.
- **Sly Spy** (ust): Sly Spy x2 (8ca76d15-a3b8-424e-920a-66d28da6ef62, 25aa7281-faf7-44a0-8969-112f40419796): "target creature facing right/left in its art". Its targets include tokens, which have no Tagger row.
- **T.A.P.P.E.R.** (unf): Park Re-Entry (965d8b97-340d-4c9b-b75b-61ccbe9a54a3), Rat in the Hat (b18489a8-d5c1-4ae4-a419-ba0868cf2653), T.A.P.P.E.R. (6fe49c8d-478e-4240-92fd-8eac66b2e15e): "has a hat" includes a hat art sticker, and stickers stay on cards in public zones (CR 123.5). The engine does not record which art sticker shows a hat. T.A.P.P.E.R.'s …

## Owner answers (2026-12-07)

- **Q23:** (a). Adopt the planner's readings above. Check them into `s82/data/q23_readings.md` (the first worker to build one of these cards writes it from this plan's text) and build the 14 cards; each names its reading in a one-sentence caveat.
- **Q24:** (a). A land commander may be played from the command zone as the turn's land play, paying commander tax in generic mana as an additional cost of that play, and returns to the command zone as a commander does. Build both cards (The Waffle Restaurant also needs S8-12's Food fact).
- **Q25:** (b). The lead pulls Tagger tags for token illustrations too (`s82/data/art_tag_lists_tokens.json`, same shape as `art_tag_lists.json`); a token with no printed art reads as having nothing in its art. The four token-only cards (Knight of the Kitchen Sink, Sly Spy x2, Don't Try This at Home) are built. The five sticker-reading cards (Goblin Haberdasher, T.A.P.P.E.R., Park Re-Entry, Rat in the Hat, Haberthrasher) stay out under Q15 (b).

- **Data landed 2026-12-07 (lead fetch):** `s82/data/spellbooks_s9_23.json` (Giant Secrets 13 cards, Tome of Gadwick 12 cards, both from Wizards' Alchemy: Eldraine card image gallery; S9-23 can start) and `s82/data/basic_land_illustrations.json` (all 2,032 basic land illustration_ids, for S9-08: a basic land artwork in this file but in no `tree` list is known to show no tree).

- **Q26 (2026-12-07, raised by the S9-24 worker):** Topdeck the Halls' "decorated" (premiums, promos, alternate frames or art). Answer (a): read it from the printing's Scryfall data. Premium = the deck entry's foil mark (S8-39); promo = Scryfall's promo flag; alternate frame = a printing whose `frame_effects` include showcase, extendedart or inverted, or whose `border_color` is borderless, or `full_art` is true, or whose `frame` is older than its set's usual frame; alternate art = a printing whose `illustration_id` differs from the card's first printing's. Built with a one-sentence caveat naming this reading.

## Data pending

- **"Zekes, Acid Rock Fan"** (nac): all-cards.json.gz has its text but power and toughness are "?": the card data is not out yet. Re-check after the next Scryfall refresh.

## Batches

Batches are in `gap9.json` (`batches`), grouped by seam in plan order. A batch's `after` lists the seams that must land first: its own seam, and anything a card in it also needs. For ready batches, `after` lists the in-flight GAP8 seams. `needs_owner: true` batches wait until the answer is recorded below.

| Batches | Seam | Cards | Waits on |
|---|---|---|---|
| h001–h005 | ready now | 49 | S8-02, S8-03, S8-12, S8-18, S8-21, S8-24, S8-34, S8-35 |
| h006–h007 | S9-01 | 18 | S8-03, S8-04, S8-05, S9-01 |
| h008 | S9-02 | 9 | S9-02 |
| h009–h010 | S9-03 | 11 | S8-04, S8-05, S9-03 |
| h011 | S9-04 | 6 | S9-04 |
| h012 | S9-05 | 8 | S9-05, S9-11 |
| h013 | S9-06 | 5 | S9-01, S9-02, S9-06 |
| h014–h015 | S9-07 | 13 | S8-12, S9-07 |
| h016 | S9-08 | 7 | S9-08, S9-09 |
| h017 | S9-09 | 3 | S9-09 |
| h018–h019 | S9-10 | 13 | S9-10 |
| h020 | S9-11 | 7 | S8-03, S9-11 |
| h021–h022 | S9-12 | 12 | S9-12 |
| h023 | S9-13 | 9 | S9-13 |
| h024–h025 | S9-14 | 12 | S9-14 |
| h026–h027 | S9-15 | 11 | S9-15 |
| h028 | S9-16 | 7 | S8-09, S8-35, S9-16 |
| h029 | S9-17 | 8 | S9-17 |
| h030 | S9-18 | 9 | S9-18 |
| h031 | S9-19 | 7 | S9-19 |
| h032–h033 | S9-20 | 14 | S9-20 |
| h034–h035 | S9-21 | 18 | S9-21 |
| h036 | S9-22 | 7 | S8-35, S9-22 |
| h037 | S9-23 | 2 | S9-23 |
| h038 | S9-24 | 3 | S9-24 |
| h039–h040 | Q23 | 14 | owner answer Q23 |
| h041 | Q24 | 2 | owner answer Q24 |
| h042 | Q25 | 9 | owner answer Q25 |

## Worker rules for h-batches

As `s82/GAP6.md` (and through it `s82/BRIEF.md`), with these names:

- One branch per batch, `feat/s82-gap9-hNNN`, fresh from origin/develop (rebased on the in-flight branches its `after` names). Subject `feat(server): gap9 cards, batch hNNN`. Trailers `Sprint: S82 — Card coverage: sets outside Standard, newest first` and `Issue: #6479`. Push only; never open a PR.
- A batch whose `after` names a seam waits until that seam has landed. A seam branch is `feat/s82-seam9-NN-<slug>`, and a one-off seam (S9-17–S9-22) is built inside its batch.
- A `needs_owner: true` batch waits until the owner's answer is recorded in this file.
- Every card ends Full with no caveats, or is skipped with the exact clause. The one exception is a card built under a Q23 ruling, if (a) is chosen: it carries that one-sentence caveat. Text-defined tokens follow S9-01. Generate oracle fixtures only for the batch's IDs.

## Owner answers

(none recorded yet)
