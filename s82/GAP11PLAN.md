# S82 GAP11 plan: every game card still not Full on develop (#6479)

A certainty check of every oracle ID in `all-cards.json.gz` (work/s82-cards) against what origin/develop `8a0e425d6` registers, after roll-ups 100 (#6521) and 101 (#6522) landed every GAP10 branch. It classifies what is left, groups the missing engine pieces into seams `S11-01`–`S11-16`, and asks the owner what no answer covers. It is a plan only: no engine code, no card. Batches are in `s82/gap11.json`.

## Counts

- **Oracle IDs in all-cards.json.gz:** 39,412. **Not game objects:** 3,885 (rules below). **Game cards:** 35,527.
- **Registered on develop:** 35,864 specs (35,862 Full, 2 CompletenessCaveats); 34,990 of the game cards are registered. **Unregistered game cards: 537.**
- **Excluded by the owner's answers:** 480 (by question below). **Data pending:** 1 ("Zekes, Acid Rock Fan").
- **Left to build: 56**, in 20 batches (`k001`–`k020`) over 16 seams. **Buildable now with no new engine piece: 0.** 43 need only a seam; 13 also wait on an owner question (Q29–Q33).
- **Registered but not Full:** 2 (Wrath of Sod, Topdeck the Halls). Both carry an owner-adopted reading filed as `CompletenessCaveats`; a fix-up batch, `k021`, re-files them.
- **Registered with a Caveats sentence other than a Q27 reading:** 16 (14 Q23 readings, Topdeck the Halls' Q26 reading, and Wrath of Sod's Q27 reading under the wrong flag). Listed below.

The arithmetic: 56 to build + 480 excluded + 1 data pending = 537 unregistered game cards; with 1 unregistered non-game object (Mechtitan), the 538 oracle IDs in the target with no registration.

## How the check was made

1. **Registered** = `effects.All()` on origin/develop `8a0e425d6` (2026-12-08, after roll-up 101 and a census refresh), dumped by a throwaway `go run` that links every card shard (not committed). 35,864 specs. Every one of the 35,008 oracle fixtures under `server/internal/cards/coverage/testdata/oracle/` is a registered spec; 856 specs are keyed by an ID that is not an oracle ID in the dump (face and digital keys). This is stricter than the 2026-12-07 check in `gap8b.json` (quoted IDs in non-test files), and it reads `Completeness`, `Caveats` and `CaveatIsReading` as the server does.
2. **Target** = every oracle ID in `all-cards.json.gz`, minus objects that are not game cards, by GAP9's rules (GAP9PLAN.md, step 2):
   - every printing is a token, double-faced token, emblem, art-series card or Jumpstart front card: 3810;
   - a type line that starts with "Token": 6 (five double-faced token cards such as Wicked // Cursed, and Mechtitan, whose `sld` printing is a reversible token and whose other printing is a `tneo` token);
   - helper "Card" objects (Experience, Poison Counter, Red Mana, Storm Counter, Acorn Stash, Ticket Bucket-Bot, Double-Faced Substitute Card): 7;
   - Theros hero and challenge-deck cards printed only in thp1–thp3, tfth, tbth, tdag (Hero's Path and the boss decks): 49 (GAP9 counted 33; 16 more are registered anyway and do not matter);
   - the dungeons and Dungeon Master, already handled: 5; the 8 memorabilia-only Celebration cards (pcel): 8.
   Memorabilia that earlier plans took into scope keeps its status (the Secret Lair planes under Q1; Chaos Orb under Q9).
3. **Classified.** Each unregistered card was matched to `gap9.json` and `gap10.json`, then to the GAP10 roll-up bodies (#6521, #6522), whose branch sections name every skip with its exact clause. For each, develop was grepped for the named missing piece (identifiers and files are cited per seam). Nothing a skip named has been built since: roll-up 101 merged after the roll-up 100 skips were written, and none of its seams supplies a roll-up 100 card's piece.
4. **Oracle text** re-read for every card from `all-cards.json.gz`. "Zekes, Acid Rock Fan" still prints power and toughness "?".

The triage is a plan, not a ruling. A worker who finds a piece its seam does not list names it in the batch's commit message, and the roll-up corrects `gap11.json`.

## Registered but not Full, and caveats

Every Q27 card that was built carries its reading as a one-sentence caveat with `CaveatIsReading` (Full), except Wrath of Sod. The other caveats:

| Card | Completeness | CaveatIsReading | Basis |
|---|---|---|---|
| Ass Whuppin' | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Concert Kaboomist | full | true | Q23 reading (docs/rulings/un-readings.md) |
| First Officer (Rank) | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Guilded Lotus | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Guildmark | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Interrogation Robot | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Mojave Desert | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Oddric, Lunar Marquis | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Power Struggle | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Preston's Stage | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Ral, Smitten with Order | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Seek Bolas's Counsel | full | true | Q23 reading (docs/rulings/un-readings.md) |
| The Archenemy's Charm | full | true | Q23 reading (docs/rulings/un-readings.md) |
| The Sabertooth Wizard | full | true | Q23 reading (docs/rulings/un-readings.md) |
| Topdeck the Halls | caveats | false | Q26 reading (GAP9 owner answer), filed CompletenessCaveats |
| Wrath of Sod | caveats | false | Q27 reading, but filed CompletenessCaveats without CaveatIsReading |

The 14 Q23 readings are owner-adopted (GAP9 answer Q23) and stay. Wrath of Sod and Topdeck the Halls are the two cards on develop that are not Full; each caveat is an owner-adopted reading, so batch `k021` re-files them as Full with `CaveatIsReading: true`, adding Topdeck the Halls' Q26 reading to `docs/rulings/un-readings.md` (Register requires exactly one sentence and Full). Tier 1; no seam.

## Seams

| Seam | Title | Cards | Batches | Depends on | Owner question |
|---|---|---|---|---|---|
| S11-01 | Borrowed statics, keywords and triggers | 4 | k001 | — | — |
| S11-02 | Spells that become other cards | 3 | k002 | — | — |
| S11-03 | Granted abilities that carry a cost or a replacement | 4 | k003 | — | — |
| S11-04 | Printing facts that change: artist, expansion symbol, a hidden credit | 3 | k004, k015 | — | — (Squirrel Farm: Q32) |
| S11-05 | Windows that pause for a choice: damage, token creation, trigger harvest, mana abilities | 5 | k005, k016 | — | — (Goblin Blastronauts: Q30) |
| S11-06 | Announcement-time target rules and tap gates | 3 | k006 | — | — |
| S11-07 | Taking back a declared attacker | 1 | k007 | — | — |
| S11-08 | Costs and payment sources | 5 | k008 | — | — |
| S11-09 | Casting from new places | 5 | k009 | — | — |
| S11-10 | Faces and face-down cards III | 5 | k010 | — | — |
| S11-11 | Type reads that depend on who asks or on commander status | 2 | k011 | — | — |
| S11-12 | Keyword abilities as lendable rows | 2 | k012 | S11-01 | — |
| S11-13 | Activating another player's abilities II | 2 | k017 | — | Q30 |
| S11-14 | Names: all names, names in every zone, naming tokens | 4 | k013, k018 | — | Q29 |
| S11-15 | One-offs | 6 | k014, k019 | — | Q30, Q32, Q33 |
| S11-16 | Counters with identity | 2 | k020 | — | Q31 |

Independent seams come first: S11-01 to S11-11 need no other seam and no answer (one card each in S11-04 and S11-05 waits on a question, in its own batch). S11-12 builds on S11-01. S11-13 waits on Q30; S11-14 and S11-15 have cards that need no answer (batches k013 and k014) and cards that wait (k018, k019); S11-16 is built only if Q31 says so.

Every seam follows AGENTS.md §5: snapshot changes stay additive within `SnapshotSchemaVersion` (re-record the shape with `-update-shape`; never edit a fixture); a new route from `Game` to a func or interface is classified in `closure_fields.txt` and the `census:` and `transient` counts only fall, so each seam below is data read by catalog key, not a stored closure; effect keys are added, never renamed or reused, and a stack item names its catalog row; no `make()` capacity hint with arithmetic (`make([]T, 0, len(a)+len(b))` is out; append without a hint). A wire change updates `docs/protocol.md` and `client/src/lib/protocol.ts`, and labels go through `L.<key>`. A seam is its own branch, `feat/s82-seam11-NN-<slug>`. S11-15 is built inside its batches, one card's piece at a time. CR numbers below were checked against `cr.txt` (the pinned 2026-09-25 edition) on work/s82-cards.

**ADR numbers.** Checked on 2026-12-08 across all 2,056 remote branches (`git branch -r`, the `docs/decisions/README.md` loop): the highest used is 0237, so **0238** is the next free number, then 0239. S11-02 drafts ADR 0238 and S11-05 drafts ADR 0239. Numbers are claimed by the branch that merges first: re-run the sweep when a seam starts and renumber yours if taken.

### S11-01 Borrowed statics, keywords and triggers (4 cards)

- **Exists:** `game/borrowed_abilities.go` and `cards/effects/borrowed_abilities.go` (ADR 0155: `game.AbilityBorrow` lends another card's activated rows only; its file says triggers, statics and cost modifiers are never lent); `game/zone_layers.go` and the layer pass; S9-02's per-seat plane rows (`planechase_slice6.go`, `planar_activation.go`); `effects.BackupAlso` (`game/backup.go`); `PrintedFacts` (`game/printed_facts.go`) with Scryfall's `border_color` (Ass Whuppin').
- **Missing:** A layer-6 borrow of another card's static abilities and keywords, read by catalog key (never a func stored on the Game), and triggers lent by catalog ref so a stack item still names its catalog row (#1497). A planar controller stand-in so a borrowed plane trigger or chaos ability runs under the borrowing creature's controller (Polis). The backup trigger publishing the rows it shares as data (grant key, mods, keywords) so a watcher can read them (Huge Truck). A noted-ability record on the source (catalog ref plus row index) and a white-bordered fact on the token it makes (The Whiteboarder).
- **Smallest additive form:** Additive: `AbilityBorrow` gains a `Statics`/`Keywords` row kind and a `NotedRefs []AbilityRef` on the Card (omitempty, snapshot additive, re-record the shape). Borrowed statics are resolved through the catalog row in the layer pass, so the closure census does not grow. Effect keys new only.
- **ADR:** Amend ADR 0155 (the borrow seam); no new number.

Cards and the clause that put them here:

- **Do-It-Yourself Seraph** (ulst, `d69a899e-a77b-40eb-a9e0-2d9c5056122d`, k001): "This creature has the text box of each card exiled with this creature in addition to its own." Missing: a layer-6 borrow of the exiled cards' static abilities, keywords and triggers (ADR 0155 lends activated rows only).
- **Huge Truck** (unk, `1fc6eb23-45ab-42fd-820e-b5dd5dbaef80`, k001): "Whenever another creature you control becomes the target of a backup ability, Huge Truck permanently gains all of the backup abilities shared this way." Missing: the backup trigger publishing what it shares (it lives inside effects.BackupAlso's closure) and a permanent borrow of those rows.
- **Polis the Planeshifter** (unk, `0392f4ee-0614-4330-96ba-36d310c818e4`, k001): "Polis the Planeshifter has all abilities of the last chosen plane." / "do Polis the Planeshifter's chaos ensues effect". Missing: a creature borrowing a plane's static and triggered abilities (planeswalk-to and chaos triggers keyed to the planar controller) and running a borrowed chaos ability on demand.
- **The Whiteboarder** (unk, `ad0f1851-695e-44b0-ad91-9ed6489713f6`, k001): "note its power, toughness, or one of its abilities ... It has noted power and toughness and up to two noted abilities. Erase whatever text you use this way." Missing: an ability noted by identity off a creature spell and lent to a token when it is a static or triggered ability; "white-bordered" for tokens it makes.

### S11-02 Spells that become other cards (3 cards)

- **Exists:** `game/cast_as.go` (S8-25: `Card.CastAs` keeps the card's own values while it is cast as another), `game/cast_as_until_eot.go` (S10-16, Standard Procedure: an effect writes the cast-as record), `game/copy.go`, `duration_copy.go`, `game/catalog_card_copy.go` (S8-03), `game/all_zones_self.go` and `zone_layers.go` (S10-01), `game/perpetual.go`.
- **Missing:** An effect that makes a spell already on the stack a catalog card (its characteristics, resolution and target spec replaced; CR 707.10 copiable values) followed by the controller's new-targets choice (Transcantation). A cast-as record that lasts for the rest of the game in every zone, chosen by a pay-one-of-N additional cost (Banned Eldraine Card; a perpetual cast-as on the all-zones overlay). A copy effect made while the card is a spell that carries to the permanent it becomes, and a simultaneous two-way exchange of copiable values (Kallist Rhoka; CR 400.7's exceptions).
- **Smallest additive form:** Data on the Card: reuse `CastAs` with a `Duration` field (`until_eot` exists; add `rest_of_game`) and a stack-item flag for "became X on the stack"; the copy carried to the permanent is a copy record keyed by catalog ref. Snapshot additive; no new func route from Game.
- **ADR:** Draft ADR 0238 (free on all 2,056 remote branches at plan time; re-run the `docs/decisions/README.md` sweep before writing it).

Cards and the clause that put them here:

- **Banned Eldraine Card** (unk, `196becd7-6872-4955-8fce-75bf879e7585`, k002): "As an additional cost to play Banned Eldraine Card, pay {B}, {3}{R}{G}, {3}{R}, {2}, {0}, or {1}{G}. It becomes a copy respectively of Cauldron Familiar, Escape to the Wilds, Fires of Invention, Lucky Clover, Mystic Sanctuary, Once Upon A Time for the rest of the game in all zones." Missing: a pay-one-of-N additional cost that picks the card, and a cast-as that lasts for the rest of the game in every zone (a perpetual cast-as).
- **Kallist Rhoka** (unk, `ff7f4b1c-792f-483d-881c-eabc2cba9408`, k002): "When you cast Kallist Rhoka ... Kallist Rhoka becomes a copy of that creature or planeswalker, and that creature or planeswalker becomes a copy of Kallist Rhoka." Missing: a copy effect made on a spell that carries to the permanent it becomes, and a simultaneous two-way exchange of copiable values.
- **Transcantation** (cmb2, `0855d618-4bfb-4536-8ffa-b61dc56c270f`, k002): "Target instant or sorcery spell becomes a copy of Lightning Bolt. Its controller may choose new targets for it." Missing: a spell on the stack becoming a catalog card (characteristics, resolution and target spec, CR 707.10's copiable values) with a new-targets choice; cast_as.go writes Card.CastAs only before or during a cast.

### S11-03 Granted abilities that carry a cost or a replacement (4 cards)

- **Exists:** `game/perpetual.go`, `perpetual_cost.go`, `perpetual_mana_cost.go` (perpetual changes on the Card, S7-04), `game/unearthed.go`, `game/speed.go` (max speed), `game/mutate.go`, `cards/effects/ability_grant.go` (`effects.AbilityGrant`), `game/replacements.go` and `replacement_resume_keyed.go`.
- **Missing:** A perpetual keyword that carries its own cost (`Card.PerpetualKeywords` holds names only): unearth {mana cost} (Highway Reaver) and mutate {4} (Ikori), offered by the same paths as a printed keyword; an alternative cost for an unearth activation (only equip has `EquipCostAlternatives`). A perpetual replacement ability, gathered while the card is a spell on the stack (Conductive Current; the pipeline gathers none there). Replacements in an `AbilityGrant` bundle so a copy keeps an "as this enters" choice (The Zabulous Cosplayer).
- **Smallest additive form:** Additive: `PerpetualKeywordCosts map[string]string` beside `PerpetualKeywords`, a perpetual replacement row keyed by catalog ref (an effect key, never renamed), `AbilityGrant.Replacements`. Snapshot additive.
- **ADR:** None expected; follows S7-04's perpetual shape.

Cards and the clause that put them here:

- **Conductive Current** (ymid, `e99b0bf8-054a-4fa6-ad67-58ccb7cba004`, k003): "It perpetually gains 'If this spell would deal noncombat damage to a permanent or player, it deals that much damage plus 2 instead.'" Missing: a perpetual replacement ability, and the replacement pipeline gathering a replacement from a spell on the stack.
- **Highway Reaver** (ydft, `7dc02e86-eb1a-4364-95b3-503b021cad30`, k003): "target creature card in your graveyard without unearth perpetually gains unearth. The unearth cost is equal to its mana cost." / "Max speed — You may pay {0} rather than pay the unearth cost of the first unearth ability you activate each turn." Missing: a perpetual keyword that carries a per-card cost (Card.PerpetualKeywords holds names only) and an alternative cost for an unearth activation.
- **Ikori-All-You-Can-Eat** (ounk, `84f94351-0400-4a67-affa-a4d348ef88c5`, k003): "Put that card into your hand. It perpetually gains mutate {4}." Missing: a mutate offer from a perpetual grant; mutate is read only off a printed Mutate cost.
- **The Zabulous Cosplayer** (unk, `87b644f5-904b-4917-bb8c-c2c19aa576aa`, k003): "The Zabulous Cosplayer becomes a copy of that card, except it has this ability." Missing: replacements in an ability-grant bundle (effects.AbilityGrant has no Replacements), so the kept "As ... enters" choice is lost on a copy.

### S11-04 Printing facts that change: artist, expansion symbol, a hidden credit (3 cards)

- **Exists:** `game.ArtistsOf` and `PrintedFacts` (`game/printed_facts.go`), the Q17 (a) typeahead over Scryfall artists (S8-35), `sets-index.json.gz` for set codes, Greater Morphling's other rows (keyword grants, colour and creature-type choices).
- **Missing:** A layer-free printing override (artist, expansion symbol) until end of turn, read by `ArtistsOf` and a set reader; a wire field on the permanent so every seat sees the changed credit and symbol; a set chooser. Greater Morphling also needs one modal grant over thirteen keywords with "landwalk of your choice" and "protection from a color of your choice". Squirrel Farm (if Q32 says build): a reveal shown without the artist credit and an artist guess from the typeahead.
- **Smallest additive form:** Additive `Card.PrintingOverride {Artist, SetCode, Until}` (omitempty), a `CardView` field and the client's credit line; labels through `L.<key>`; `docs/protocol.md` and `client/src/lib/protocol.ts` updated.
- **ADR:** None expected.

Cards and the clause that put them here:

- **Brushstroke Paintermage** (unh, `b5a2a995-ccbc-4c5d-a055-cbe2497f7740`, k004): "{T}: Target permanent's artist becomes the artist of your choice until end of turn." Missing: a layered artist override read by game.ArtistsOf and a wire field so the table sees the changed credit.
- **Greater Morphling** (unh, `772bcee1-ab91-4fd6-afb1-1125620c74a8`, k004): "This creature's expansion symbol becomes the symbol of your choice until end of turn." / "This creature's art becomes by the artist of your choice until end of turn." Missing: the artist override, an expansion-symbol override with a set chooser, and one modal grant over the thirteen keywords including "landwalk of your choice" and "protection from a color of your choice".
- **Squirrel Farm** (und, `8673cc01-7d5d-41ee-aede-f21efc74216c`, k015) *(waits on Q32)*: "Reveal a card in your hand, covering the artist credit. Target opponent guesses the artist." Missing: a reveal that hides the artist credit (the client shows the card image, credit included); Q13 if read as a physical act.

### S11-05 Windows that pause for a choice: damage, token creation, trigger harvest, mana abilities (5 cards)

- **Exists:** S8-04's dice modify window (`game/dice_roll.go`), the coin doors (`coin_flip_keyed.go`), keyed replacement resumes (`replacement_resume_keyed.go`), `trigger_doubling.go`, the #3665 damage-assignment hold, `game/mana.go`.
- **Missing:** A damage event that parks for the dice door (Goblin Bowling Team). A token-creation replacement that asks its controller for an opponent per Treasure, ordered by the creator under CR 616.1 (The No Mana Bard, Q27 reading). A harvest step that parks for a choose-permanents prompt before extra trigger instances are made (The Fish Brewer). A "may" choice inside a mana ability that can run mid-payment (CR 605.3a) and an untap event that names who untapped it and whether it was their untap step (Ham Sandwich). Goblin Blastronauts (after Q30): a roll event naming its cause and an ability copy from last-known information.
- **Smallest additive form:** One resume frame per window kind, snapshotted additively (pending choice, frame, source catalog ref), each with a prompt row in `docs/protocol.md`. No func on Game: the frame names its continuation by key.
- **ADR:** Draft ADR 0239 (free at plan time; re-run the sweep): one resumable-window shape for events that settle inline today.

Cards and the clause that put them here:

- **Goblin Blastronauts** (unf, `d6581fa6-d2a2-4a19-8a7a-1de7e236e3bf`, k016) *(waits on Q30)*: "Whenever you roll a 6, you may copy the spell, ability, or Attraction visit that caused you to roll that die." Missing: a roll event naming its cause, a copy of an ability from last-known information after it resolved (only spells have lastKnownStack), and a reading of "copy the Attraction visit".
- **Goblin Bowling Team** (ugl, `29d6b745-97be-4f38-88f7-9408302aae74`, k005): "it deals that much damage plus the result of a six-sided die roll to that permanent or player instead." Missing: a damage replacement that pauses for the dice door (combat and noncombat damage settle inside one inline window).
- **Ham Sandwich** (unk, `b4663692-439d-4eb8-9992-9816fd8c03e3`, k005): "{T}: Add one mana of any color. This artifact deals 1 damage to each opponent. You may remove a counter from a permanent you control." / "Whenever you untap another non-Food permanent outside of your untap step". Missing: a choice inside a mana ability that may run mid-payment (CR 605.3a), and an untap event naming who untapped it and whether it was their untap step.
- **The Fish Brewer** (unk, `5e5264df-4dd5-4068-b828-0b33ec4d4636`, k005): "tap any number of Fish you control. That ability triggers an additional time for each Fish tapped this way." Missing: a trigger harvest that pauses for the controller's choice of Fish before the extra instances are dispatched (triggerDoublersLocked fixes the count synchronously).
- **The No Mana Bard** (unk, `369d7e9c-ad11-4d06-a4a8-cdc65fe62141`, k005): "If a player would create a Treasure token, instead an opponent of your choice loses 2 life." (Q27 reading: per Treasure, one opponent chosen per Treasure.) Missing: a token-creation replacement that pauses to ask its controller for an opponent per Treasure, ordered under CR 616.1 against Doubling Season-style effects.

### S11-06 Announcement-time target rules and tap gates (3 cards)

- **Exists:** `game/crime.go` (crimes are judged by shared legality functions), `ExileUntil`, the planar zone, convoke and crew paths, the auto-tapper, the block-requirement checks (`game/attack_requirements.go` for attacks).
- **Missing:** A target rule applied at announcement only, on every target-choosing path (cast, activation, trigger placement, modal, random and opponent-chosen targets, the enumerator, the view): "can't commit crimes" (Jace's Thuuuuunder Junction) and "targets one of them, it targets all of them" (Log Flume, with a block requirement over a group). A tap gate at every tap site (Ood Sphere: costs, convoke, crew, mana abilities, the auto-tapper, effects) and convoke granted by a plane.
- **Smallest additive form:** One announcement-gate list on the Game as data (rows naming a catalog ref and a rule kind), consulted by the shared target-choice entry; a `CantBecomeTapped` record with a duration. Snapshot additive.
- **ADR:** Amend ADR 0216 (planes) for the plane-leaves duration; the announcement gate may want its own ADR if it touches every target path (sweep then).

Cards and the clause that put them here:

- **Jace's Thuuuuunder Junction** (ounk, `696d5111-6549-4155-a79a-5d72a70f1174`, k006): "Players can't commit crimes." Missing: a crime refused as targets are chosen and never at resolution, on every target-choosing path (cast, activation, trigger placement, modal, random and opponent-chosen targets, the enumerator, the view). "Exile all outlaws until the game leaves this plane" rides ExileUntil.
- **Log Flume** (unf, `24981a69-c5a2-4e79-877c-eccc179efa03`, k006): "Creatures in a log together can't be blocked unless they're all blocked. If a spell or ability you control targets one of them, it targets all of them." Missing: a rewrite of the target set at announcement on every cast and activation path (and the client picker), and a block requirement over a group.
- **Ood Sphere** (who, `8bf638e5-8325-48ca-9039-37a19761ef56`, k006): "Until your next turn, those creatures can't become tapped unless they're being declared as attackers." / "Noncreature spells have convoke." Missing: a gate at every tap site (costs, convoke, crew, mana abilities, the auto-tapper, effects).

### S11-07 Taking back a declared attacker (1 cards)

- **Exists:** Incremental attack declaration, `game/attack_not_alone.go` (the "can't attack alone" checkpoint), `attack_requirements.go` (CR 508.1d maximisation), command-zone conspiracies (`conspiracy_pregame.go`).
- **Missing:** A player action that undeclares an attacker (engine retraction of the declaration and anything paid for it, protocol, client button) and a parity checkpoint at lock-in with CR 508.1d requirement maximisation.
- **Smallest additive form:** A new wire action and legal move; the checkpoint is data on the conspiracy row.
- **ADR:** None expected; amend the attack-declaration ADR if one covers incremental declaration.

Cards and the clause that put them here:

- **Rule with an Even Hand** (mb2, `23a31434-6923-47bb-9d6e-ae774573116e`, k007): "You can't attack with an odd number of creatures." Missing: a verb to take back a declared attacker (engine, protocol, client) and a parity checkpoint at lock-in with CR 508.1d requirement maximisation, read from a command-zone conspiracy.

### S11-08 Costs and payment sources (5 cards)

- **Exists:** `game/spend_any_color.go`, `spend_only.go`, `mana_restriction*.go`, `mana_spend_rider.go`, `cast_outside.go` and `outside_collection.go` (ADR 0191/0198), `PrintedFacts.ReminderText` (per printing), the S8-19 cost parser ({Z} as rainbow mana).
- **Missing:** Loyalty as a payment source on `cast_spell` with its auto-tapper, preview and client picker (Ashiok). Mana tagged by whether its ability made you lose life, and a per-ability source restriction on a granted graveyard cast honoured by the pool solver and auto-tapper (Yawgmoth's Day Planner). {Y} and {Z} as announced variables fixing target counts, read card-aware at every mana-cost reader (The Ultimate Nightmare). A cast-time additional cost paid from the outside-the-game pool with a same-artist, different-names rule over chosen printings (Greatest Show). A per-ability reminder-text fact from the Oracle text (a parenthesised sentence in that ability's line, CR 207.2) for spend and target restrictions (The Gaming Explainer).
- **Smallest additive form:** Additive payment-list entries and mana-unit tags (snapshot additive), a card-aware variable list on the stack item, an `OracleFacts.ReminderTextAbilities` bitmap regenerated with the Scryfall refresh.
- **ADR:** None expected; the {Y}/{Z} parse may amend S8-19's.

Cards and the clause that put them here:

- **Ashiok, Genderfear** (punk, `addc7c0e-7c68-4189-9335-9f69e6ce36e5`, k008): "cast cards your opponents own in exile with deceit counters on them by spending loyalty from planeswalkers you control as though it were mana of any color." Missing: loyalty as a payment source on cast_spell (payment list, auto-tapper, preview, client picker).
- **Greatest Show in the Multiverse** (unf, `9f020b18-83dd-4e95-a0a3-4e4f5d0dc6d0`, k008): "As an additional cost to cast this spell, exile five instant and/or sorcery cards you own with the same artist and different names from outside the game." Missing: a cast-time pick from the outside-the-game pool (ADR 0191/0198; only a resolution prompt mints cards today) with a same-artist, different-names rule over chosen printings.
- **The Gaming Explainer** (unk, `f541febe-c0bb-4e52-ae6b-b5d436bada1f`, k008): "Spend this mana only to cast spells or activate abilities that have reminder text." / "...nonland permanent that player controls without reminder text" / "Cast any number of spells from among them with reminder text". Missing: a per-ability reminder-text fact (PrintedFacts.ReminderText is per printing, so an activation cannot be judged).
- **The Ultimate Nightmare of Wizards of the Coast® Customer Service** (ugl, `9adc9df1-bab0-4458-9453-7028f23693b8`, k008): "deals X damage to each of Y target creatures and Z target players or planeswalkers." Missing: {Y} and {Z} as announced variables (ParseCost reads {Z} as rainbow mana, S8-19, and has no {Y}); a card-aware cost parse at every reader of the mana cost and the client's variable picker.
- **Yawgmoth's Day Planner** (mb2, `22f5e27d-dc22-4acc-9189-c00d912c49e8`, k008): "Only mana produced by abilities that caused you to lose life may be spent to cast spells this way." Missing: mana tagged by its ability's life loss, and a per-ability source restriction on a granted graveyard cast honoured by the pool solver and auto-tapper.

### S11-09 Casting from new places (5 cards)

- **Exists:** `cast_outside.go` (own container only), `game/cast_random_outside.go` (S9-15 random catalog cast), `random_target_announce.go` (random targets for activations), `player_counters.go`, `illusionary_mask.go` (granted face-down cast), `search_activate.go` (S10-17), the face-down cast paths.
- **Missing:** Casting from another player's outside-the-game container, shown to one viewer (Command the Chaff). A granted Adventure face on any creature card in hand (Starting Town NPC). Casting a face-down permanent from the battlefield as a spell for its spellmorph cost (Spellmorph Raise Dead). A random catalog cast whose every choice is made at random, mana counters spendable as any colour on your turn and a conditional starting hand size (The Snapstone Wielder). A library card that is a Food artifact with an ability activated from the library, and playing cards from the top of the library (Stroopwafel Cafe).
- **Smallest additive form:** Additive permission rows and wire actions; per-viewer redaction for the foreign sideboard.
- **ADR:** None expected; the granted face amends ADR 0034.

Cards and the clause that put them here:

- **Command the Chaff** (cmb2, `c1b8145a-7c54-49fb-b1be-9c745a581e56`, k009): "Look at target opponent's sideboard. You may cast a card from that sideboard without paying its mana cost." Missing: casting from another player's outside-the-game container, shown to one viewer (cast_outside.go opens only the caster's own).
- **Spellmorph Raise Dead** (cmb2, `d8f5c632-48d2-416a-9bdd-59f9b8bcd212`, k009): "Spellmorph {B} (You may cast this card face down as a 2/2 creature for {3}. Cast it any time for its spellmorph cost.)" Missing: casting a face-down permanent from the battlefield as a spell (a new cast path, wire action and client button).
- **Starting Town NPC** (mb2, `88309ff4-a49f-4a16-b3ac-4fc1710e5223`, k009): "Each creature card in your hand has a {1}{G} Adventure sorcery named Fetch Herbs with 'You gain 2 life.'" Missing: a granted Adventure face on any creature card (ADR 0034 faces are the printing's own) and its client cast surface.
- **Stroopwafel Cafe** (ounk, `152e7c62-e18b-40a8-b224-9e45732e029b`, k009): "Players may look at the top card of their library at any time and may play cards from the top of their library." / "The top card of each player's library is a Food artifact ... Activate this ability from the top of the library." Missing: a library card that is an artifact with an ability activated from the library (enumerator, protocol, client).
- **The Snapstone Wielder** (unk, `405df512-6739-4ad7-a3e4-43196545ce43`, k009): "cast a random nonland Magic card without paying its mana cost. If it has targets, choose the targets at random." / "your starting hand size is four ... you get a mana counter. During each of your turns, you can spend mana of any color equal to the number of mana counters you have." Missing: a random cast (cast_random_outside.go, S9-15) whose every choice (targets, modes, X) the engine makes at random; mana counters spendable as any colour on your turn; a commander- and deck-conditional starting hand size.

### S11-10 Faces and face-down cards III (5 cards)

- **Exists:** `game/face_down.go` (`FaceDownKind`, `FaceDownBody`), `manifest_bread.go` (S10-21: a listed noncreature body with an ability), `manifest_library.go`, `ManifestFromHandsKeyedForEffect`, `game/transform.go`, `battle.go`, the Q17 card-name typeahead, `attractions.go`.
- **Missing:** A back face taken from another exiled card (Werewhat). A battle's choice remembered across its transform into a Saga with chapter variants keyed to it (The Battle of Dragon Brothers). A listed face-down creature body with abilities and a noted name (Magar; bread is the precedent). A multi-card manifest from a shuffled face-down pile with a granted turn-face-up cost and a hidden per-object choice (The Good Time Sleuth). Exiled cards turned face down afterwards, linked to an Attraction, with a five-name prompt chain (Memory Test).
- **Smallest additive form:** New `FaceDownKind` values (strings, additive), a per-face catalog ref on the Card, choice memory as data. Snapshot additive.
- **ADR:** Amend ADR 0034 (faces) and ADR 0082 (face-down).

Cards and the clause that put them here:

- **Magar of the Magic Strings** (unf, `f6fee76b-5c34-4e95-962d-d2b38fcef540`, k010): "put it onto the battlefield face down. It's a 3/3 creature with 'Whenever this creature deals combat damage to a player, you may create a copy of the card with the noted name...' and 'If this creature would leave the battlefield, exile it instead...'" Missing: a face-down body whose listed characteristics include abilities (CR 708.2; S10-21's bread body is the precedent) and a noted name kept after the card left.
- **Memory Test** (unf, `4f37171c-a435-4de0-86c8-3d721d276816`, k010): "turns those nonland cards face down. Visit — Name the exiled face-down cards, then look at them. If you named them correctly, turn them face up". Missing: exiled cards turned face down afterwards and linked to the Attraction, and a five-name prompt chain (Q17 card-name typeahead) judged against that group.
- **The Battle of Dragon Brothers // Fate Reforged** (unk, `8d75c41f-8318-4944-ac20-b12904c7883f`, k010): "choose Bolas or Ugin" remembered across the transform into Fate Reforged, "I — (Ugin) Manifest your hand", "II — Create a token that's a copy of any Elder Dragon from the Legends expansion". Missing: a mode memory carried across a battle's transform and chapter variants keyed to it.
- **The Good Time Sleuth** (unk, `3ee92331-5c48-4941-997b-11229298fca7`, k010): "exile the top card of your library and each nontoken creature you control in a face-down pile, shuffle that pile, then manifest those cards ... Those creature gain 'Sacrifice a Blood: Turn this creature face up.' Secretly choose one of them. As that creature is turned face up, reveal the choice and it becomes a 5/5 black Demon." Missing: a multi-card manifest from a shuffled face-down pile, a granted turn-face-up cost, and a turned-face-up hook keyed to a hidden per-object choice.
- **Werewhat** (mb2, `660ac55e-023e-4153-bfc1-42995cb9cd77`, k010): "that card becomes this creature's back face and that back face has nightbound." Missing: a back face taken from another exiled card (per-face catalog key and client face rendering).

### S11-11 Type reads that depend on who asks or on commander status (2 cards)

- **Exists:** S10-02's type equivalence (`game/player.go`, `layers.go`), `zone_layers.go` and Valko's three every-zone layer-4 statics, Kindred handled by `become_named.go`, `card_type_loss.go`, `copy.go`.
- **Missing:** An optional, asker-aware subtype read (Food as Junk and back) used only for the card's controller at each use (Bin Chicken). A static that functions while the card is its owner's commander in any zone, adding Kindred Goblin to permanents, spells and cards in every zone (The Goblin Mastermind).
- **Smallest additive form:** An asker parameter on the subtype reader (default unchanged), a commander-status condition on static rows. Snapshot untouched.
- **ADR:** None expected; extends S10-02 and S10-01.

Cards and the clause that put them here:

- **Bin Chicken** (unk, `1aaff371-bf7b-4abb-bdf6-3799f57a06a6`, k011): "You may treat Food tokens as though they were Junk tokens and vice versa." Missing: an asker-aware, per-use optional subtype read across every Food and Junk check (S10-02's stamped equivalence is forced and reaches opponents).
- **The Goblin Mastermind** (unk, `6662d30d-6ca5-4c32-a1c1-43fe4de2b96b`, k011): "As long as you control The Goblin Mastermind or it's your commander, permanents you control are Kindred Goblins ... The same is true for spells you control and cards that you own that aren't on the battlefield." Missing: a static that works while the card is your commander in any zone, adding the Kindred card type (CR 308.1) on the zone layer step.

### S11-12 Keyword abilities as lendable rows (2 cards)

- **Exists:** Engine keyword tokens; flanking converted to a grantable keyword in #5784; S11-01's statics and keywords borrow.
- **Missing:** A mark on catalog rows that are keyword abilities (ward, champion and the rest written as rows) so they can be listed and lent; a nimble keyword; a prompt dividing a set of abilities among targets (Some Disassembly Required: protocol and client).
- **Smallest additive form:** A `Keyword string` field on row types that lack it (additive), a new prompt kind.
- **ADR:** Amend ADR 0155.
- **Depends on:** S11-01.

Cards and the clause that put them here:

- **Brigid, Who's Seen Some Stuff** (mb2, `f4bf3077-b06b-4cb8-8ff4-3adf4f9da8e9`, k012): "Nimble (This creature can't be blocked by creatures with power 3 or greater.)" / "A creature with thoughtweft has all printed keyword abilities of other creatures you control with thoughtweft." Missing: a nimble keyword, and catalog rows marked as keyword abilities so a borrow limited to printed keywords can lend them.
- **Some Disassembly Required** (hho, `26eb864c-da34-4896-9e67-32efe441d28d`, k012): "Distribute the sacrificed creature's keyword abilities among any number of other target creatures until end of turn." Missing: the keyword-ability marks, and a prompt dividing a set of abilities among targets (protocol and client).

### S11-13 Activating another player's abilities II (2 cards)

- **Exists:** `game/any_player_activation.go`, `other_rank_activation.go` (S10-04), `split_second.go`.
- **Missing:** Split second on an activated ability (CR 702.61a). Activating opponents' artifacts' abilities as though you controlled them, mana abilities included (the mana enumerator, view and payment path). An effect that activates another permanent's activated ability (The Kinnan Hirer). Both cards need Q30's readings.
- **Smallest additive form:** Additive permission rows; mana-ability rows stamped per viewer.
- **ADR:** Amend S10-04's notes; no new number.
- **Owner question:** Q30.

Cards and the clause that put them here:

- **The Fearsome Flock** (unk, `de5b1984-205f-481b-9c42-d72d69e65308`, k017) *(waits on Q30)*: "split second level up {2}{U}" / "gain control of target noncreature artifact that player controls. It becomes a Treasure." / "You may activate abilities of artifacts your opponents control as though you control them." Missing: split second on an activated ability (CR 702.61a; split_second.go keys on spells), the battlefield half of S10-04 for opponents' artifacts including mana abilities, and a reading of "It becomes a Treasure".
- **The Kinnan Hirer** (unk, `82b968a3-8ee5-46cb-93d4-e0ee1a9c6494`, k017) *(waits on Q30)*: "{5}{G}{U}: Activate the 5GU ability of each creature named Kinnan, Bonder Prodigy you control." Missing: an effect that activates another permanent's activated ability, and a reading of whether each activation's {5}{G}{U} is paid again (CR 602.2).

### S11-14 Names: all names, names in every zone, naming tokens (4 cards)

- **Exists:** Spy Kit's flag (#6257) in `CardNameMatches`, `PermanentHasName` and `game/legend_rule.go`; `ModSetName` (layer 3); `as_enters_others.go`; `search_cast.go`; the station gates (`effects.SpacecraftAt`).
- **Missing:** An all-names fact read by every name comparison, an audit of about 34 pairwise comparisons and 75 name tallies through one helper, and a search that admits the card (Omnipresent Impostor). A name change that holds in every zone and an ability activated from any zone, the library included, outside priority (_____). An as-enters replacement on another permanent's entry and a naming the owner allows (Naming Screen, Q29). A fully-stationed event with each Spacecraft's highest station number as data (Pirk, Q29 and Q30).
- **Smallest additive form:** Data: a name-set on the Card (omitempty), one `NamesEqual` helper the audit routes through; station thresholds from the catalog rows.
- **ADR:** None expected.
- **Owner question:** Q29.

Cards and the clause that put them here:

- **Naming Screen** (unk, `7f7cae48-b811-4e23-b273-6b7626bce40d`, k018) *(waits on Q29)*: "As a creature token you control enters, name it using up to four letters." Missing: an as-enters replacement on ANOTHER permanent's entry (Spec.AsEnters runs for the entering card only) and a way to name it that the owner allows in a live game (Q28 (b): nobody types free text into a live game).
- **Omnipresent Impostor** (mb2, `fef7369d-ebd6-4616-8a37-1f57b12bf2c8`, k013): "Omnipresent Impostor has all card names." / "As you search your library for one or more cards, you may choose Omnipresent Impostor as one of those cards." Missing: an all-names fact read by every name comparison (Spy Kit's flag, #6257, reaches CardNameMatches, PermanentHasName and the legend rule only; about 34 pairwise comparisons and 75 name tallies do not), and the search admission.
- **Pirk, Heroic Captain** (unk, `e8e2cd4d-c0b0-4a4f-bbc9-2d51c99ed5b7`, k018) *(waits on Q29, Q30)*: "create a legendary Spacecraft token. It's a 2/2 with flying at 6+. Name it." / "Whenever you fully station a Spacecraft, draw a card." Missing: a fully-stationed event and each Spacecraft's highest station number as data, a naming the owner allows, and a reading of whether the token has station.
- **_____** (unh, `4e536142-4ebe-4062-887b-5dd123c41d39`, k013): "{1}: This card's name becomes the card name of your choice. Activate anywhere, anytime." Missing: an ability activated from every zone (library included) and outside priority, and a name change that holds in every zone.

### S11-15 One-offs (6 cards)

- **Exists:** Spec.MoreEmblems (S10-05), `s82/data/q16_digital_definitions.json`, keyed choice prompts, the Q17 typeaheads.
- **Missing:** Davriel: the offer/condition picks, resolution-time "exile two cards from your hand" and "sacrifice two permanents", seven emblems. B.F.M.: a two-card cast (after Q30). Spike: a banned-or-restricted history fact (after Q33, data). Guess Who it Is! and The Fact Checker: structured answers (after Q32).
- **Smallest additive form:** Each card's piece inside its batch, as S9-17 to S9-22 were.
- **ADR:** None expected.
- **Owner question:** Q30, Q32, Q33.

Cards and the clause that put them here:

- **B.F.M. (Big Furry Monster)** (ugl, `8fd7503b-e722-49a7-a8ac-786e7354bc95`, k019) *(waits on Q30)*: "You must cast both B.F.M. cards to put B.F.M. onto the battlefield. If one B.F.M. card leaves the battlefield, sacrifice the other." Missing: a two-card cast (protocol and client) and a reading of whether B.F.M. is one object or two.
- **B.F.M. (Big Furry Monster)** (ugl, `d0bd00f2-91bb-4c9c-a8e7-f8aeadc0bbb9`, k019) *(waits on Q30)*: The right half of B.F.M.: "B.F.M. onto the battlefield. If one B.F.M. card ... more creatures." Built with its left half.
- **Davriel, Soul Broker** (j21, `22b5721d-c187-4e0f-b752-52c2a26f3505`, k014): "−2: Accept one of Davriel's offers, then accept one of Davriel's conditions." (Q16 definitions in s82/data/q16_digital_definitions.json.) Missing: the pick of one among three of eight offers drawn at random, then of three of eight conditions, as a keyed prompt; resolution-time "exile two cards from your hand" and "sacrifice two permanents"; and the seven emblems (per-emblem keys are on develop, Spec.MoreEmblems).
- **Guess Who it Is!** (unk, `4e1c2afa-a9e1-4f31-9213-5c2a3113f365`, k019) *(waits on Q32)*: "That opponent asks you five yes or no questions about that creature. (Answer truthfully!)" Free-form questions between players that the engine cannot answer.
- **Spike, Tournament Grinder** (ulst, `004b2032-0d29-4361-b9c8-a3c0c7b63e2c`, k019) *(waits on Q33)*: "Reveal a card you own from outside the game that has been banned or restricted in a Constructed format and put it into your hand." Missing: a banned-or-restricted fact with history ("has been"); the catalog pool records current legality only and PrintedFacts carries no legalities.
- **The Fact Checker** (unk, `2a5d55a4-94fa-4e50-be86-b44b7e4e1d53`, k019) *(waits on Q32)*: "They tell you its mana cost, type line, power, and toughness ... If they got anything wrong, draw a card." A free-text answer judged for correctness; neither Q17 (a) vocabulary nor the word prompt covers a mana cost or a type line.

### S11-16 Counters with identity (2 cards)

- **Exists:** Counters are a map of kind to count (`game/counter_types.go`, `keyed`, `pt_counters.go`); S10-13's counter statics (`counter_statics.go`, ADR 0236).
- **Missing:** A counter that is two kinds at once (Oozeavite) and a turn-long reading of every counter as -1/-1 by every reader (Takesies // Backsies): about 259 +1/+1 readers and 129 sums or walks of the counter map.
- **Smallest additive form:** Only if Q31 (a): an additive alias table on the Card (kind to also-kinds), every reader routed through one accessor. Otherwise the two cards stay out.
- **ADR:** If Q31 (a): an ADR (take the next free number then).
- **Owner question:** Q31.

Cards and the clause that put them here:

- **Oozeavite** (unk, `165d3bf9-6cdc-4866-895b-60306accaeef`, k020) *(waits on Q31)*: "Oozeavite enters with each of a vigilance, reach, trample, and hexproof counter on it. These are also +1/+1 counters." Missing: a counter that is two kinds at once for every reader (259 non-test sites read +1/+1 counters by kind, 129 sum or iterate the counter map).
- **Takesies // Backsies** (unk, `248dce5e-a217-4dde-90b1-c68e4ed09ba7`, k020) *(waits on Q31)*: "Until end of turn, treat all counters as -1/-1 counters." Missing: every counter read as -1/-1 by every reader for the turn, each keeping its own kind afterwards; Takesies cannot ship without the fused half.

## Owner questions

GAP7's Q0–Q15, GAP8's Q16–Q22, GAP9's Q23–Q26 and GAP10's Q27–Q28 are answered and stand; Q0's "Casual: any card" table option still decides where all of these cards may be played. The numbering continues. The planner's recommendation is marked.

- **Q29 — Naming a token in a live game (Naming Screen, Pirk).** "name it using up to four letters" (Naming Screen) and "create a legendary Spacecraft token ... Name it." (Pirk). Q28 (b) settled that nobody types free text into a live game. The names matter to the game only through whether they match another object's name (Naming Screen's "+1/+1 for each creature that doesn't share a name", the legend rule for Pirk's legendary token).
  (a) **Recommended.** A closed choice, no typing: the prompt offers "a new name", which the engine fills with a unique one (Naming Screen: four letters from a fixed, reviewed word list; Pirk: "Spacecraft 1", "Spacecraft 2", ...), or the name of any creature (Naming Screen) or legendary permanent (Pirk) you control. Every game-relevant choice (share a name or not) stays the player's, and no stranger types text.
  (b) A letters-only prompt, up to four letters for Naming Screen and length-capped for Pirk, shown to every seat (the S8-35 word-prompt shape). Against Q28 (b)'s principle.
  (c) Leave both out under Q20.

- **Q30 — Readings for Un text III (6 cards).** As Q23 and Q27: each card has one plain reading but its worker stopped on text that admits two. The planner's proposed readings:
  - *Goblin Blastronauts:* "Copy the ... Attraction visit that caused you to roll that die": rolling to visit is a turn-based action that does not use the stack (CR 505.5, 701.52a), so you copy each visit ability that triggered from that roll (CR 702.159a), prize included, and may choose new targets. For a spell or ability, it is copied from last-known information if it has already left the stack.
  - *The Fearsome Flock:* "It becomes a Treasure": its artifact subtypes become Treasure (CR 205.1a: a set subtype replaces the existing ones of that set) and it gains "{T}, Sacrifice this artifact: Add one mana of any color" (the Treasure ability of CR 111.10a); it stays a noncreature artifact and keeps its other abilities.
  - *The Kinnan Hirer:* "Activate the 5GU ability of each creature named Kinnan": each activation is a real activation and its {5}{G}{U} is paid again (CR 602.2: to activate an ability is to put it on the stack and pay its costs); one you can't pay is not activated.
  - *Pirk, Heroic Captain:* The Spacecraft token has station (CR 702.184a) and "{6+}: flying, 2/2" (CR 721.2b), since a Spacecraft without station can never reach 6; "fully station" is reaching the highest {N+} on the Spacecraft.
  - *B.F.M. (Big Furry Monster), both halves:* B.F.M. is one permanent made of two cards: you cast the left half and the right half together as one spell (both in hand, paying both costs), it enters as one 99/99 object represented by both cards, and when it leaves both cards go to the same zone. "If one B.F.M. card leaves the battlefield, sacrifice the other" then never has a lone half to sacrifice.
  (a) **Recommended.** Adopt these readings, add them to `docs/rulings/un-readings.md` under a Q30 heading, and build each card with a one-sentence caveat naming its reading (`CaveatIsReading`). Each is the plain reading and touches no ordinary game, as Q23 and Q27.
  (b) Leave all six out under Q20.
  (c) The owner picks per card (B.F.M. is the heaviest: a two-card cast is protocol and client work for one card).

- **Q31 — Counters with identity (Oozeavite, Takesies // Backsies).** "These are also +1/+1 counters" and "Until end of turn, treat all counters as -1/-1 counters" need every counter reader (about 259 sites that read +1/+1 counters by kind and 129 that sum or walk the counter map) routed through one accessor that knows a counter's other kinds. The S10-13 worker judged it a model change, not a one-off.
  (a) Build it: an ADR (next free number at the time), an additive alias table on the Card, and the audit of every reader. About 390 sites for two Un cards.
  (b) **Recommended.** Leave both out under Q19, as the owner left New Magic Game Plus out under Q27: the piece is far heavier than the two cards, and a partial audit would make every +1/+1 reader a place for a silent bug in ordinary games.
  (c) Build only a read-only alias for Oozeavite (its keyword counters count as +1/+1 for P/T and "+1/+1 counter" checks) and leave Takesies // Backsies out.

- **Q32 — Hidden information and table talk (Squirrel Farm, The Fact Checker, Guess Who it Is!).** Each asks a player to guess or answer about a card. C2 can make each answer a closed choice, which Q17 (a) already allows for artists and card names.
  (a) **Recommended.** Squirrel Farm: the revealed card is shown as a text-only card view without image or artist, and the opponent picks an artist from the Q17 artist typeahead. The Fact Checker: the opponent answers with a mana-symbol picker, a type-line typeahead over Scryfall's type lines and two number fields (or "none"); the engine compares. Its replacement ("if you would guess a card, instead just choose the outcome") applies to every guess prompt the engine has. Guess Who it Is!: left out under Q10 (free-form questions answered aloud).
  (b) As (a), and Guess Who it Is! too, with a fixed menu of yes/no questions the engine answers truthfully (colour, card type, mana value, power, toughness, keyword). Narrower than "any yes or no question", so it is weaker than printed.
  (c) Leave all three out (Q13 for Squirrel Farm's covering, Q17 for The Fact Checker, Q10 for Guess Who it Is!).

- **Q33 — "Has been banned or restricted" (Spike, Tournament Grinder).** "Reveal a card you own from outside the game that has been banned or restricted in a Constructed format." Scryfall's `legalities` give current status only; "has been" includes cards banned once and later unbanned.
  (a) **Recommended.** The lead checks in a data file of every card ever banned or restricted in a sanctioned Constructed format, from Wizards' banned and restricted announcements (as Q16's file), and the outside-the-game pick filters on it. Spike waits on the file.
  (b) Current Scryfall legalities only (banned or restricted now in any Constructed format). Weaker than printed.
  (c) Leave it out under Q21 (a real-world classification).

## Owner answers

Recorded 2026-12-08 (owner, via the question prompt):

- **Q29: (a).** A closed choice with no typing. The prompt offers "a new name", which the engine fills with a unique one: Naming Screen draws four letters from a fixed, reviewed word list; Pirk's tokens are "Spacecraft 1", "Spacecraft 2" and so on. It also offers the name of any creature (Naming Screen) or legendary permanent (Pirk) you control. Batch k018 is unblocked.
- **Q30: (a).** All six readings are adopted as written above (Goblin Blastronauts, The Fearsome Flock, The Kinnan Hirer, Pirk, B.F.M. both halves). They go in `docs/rulings/un-readings.md` under a "Q30" heading, and each card is built with one caveat sentence naming its reading, flagged `CaveatIsReading`. B.F.M.'s two-card cast is in scope (protocol and client work included). Batches k016, k017, k018 and k019's B.F.M. are unblocked.
- **Q31: (b).** Oozeavite and Takesies // Backsies are left out under Q19. Batch k020 is not built. S11-16 is not built.
- **Q32: (a).** Squirrel Farm: the revealed card is shown as a text-only card view without image or artist, and the opponent picks an artist from the Q17 artist typeahead. The Fact Checker: the opponent answers with a mana-symbol picker, a type-line typeahead over Scryfall's type lines and two number fields (or "none"), and the engine compares. Its replacement applies to every guess prompt. Guess Who it Is! is left out under Q10. Batch k015 and The Fact Checker in k019 are unblocked.
- **Q33: (a).** A checked-in data file lists every card ever banned or restricted in a sanctioned Constructed format, built from Wizards' banned and restricted announcements, with the source URL for each entry. The outside-the-game pick filters on it. The worker building Spike builds the file too. Spike in k019 is unblocked.

## Data pending

- **"Zekes, Acid Rock Fan"** (nac, `b08dc5e4-04fc-48ae-a5f8-7d6cbad00a74`): all-cards.json.gz on work/s82-cards (re-checked for this plan) still prints power and toughness "?". Its text needs no seam (granted emerge with a cost equal to the mana cost, and a cast-for-emerge enters trigger, the shape develop already has for Herigast, Erupting Nullkite, `game/emerge.go` and `cards/effects/granted_alternative_cost.go`); build it after the next Scryfall refresh gives its P/T.
- **Q33 (a)** would add one: Spike, Tournament Grinder waits on the lead's banned-and-restricted history file.

## Excluded by the owner's answers (not work)

| Answer | Cards |
|---|---|
| Q10 | 87 |
| Q19 | 81 |
| Q12 | 72 |
| Q9 | 51 |
| Q13 | 49 |
| Q20 | 48 |
| Q8 | 25 |
| Q14 | 18 |
| Q21 | 13 |
| Q17 | 7 |
| Q15 | 6 |
| ADR 0226 | 5 |
| Q15 (owner answer Q25 (b)) | 5 |
| Q18 | 5 |
| MLP (SKIPPED2) | 4 |
| Q16 | 3 |
| Q20 (owner answer Q27) | 1 |
| **All** | **480** |

Every excluded card is in `gap11.json` (`excluded`) with its question and the clause that put it there. Newly applied since GAP10 (each from a GAP10 roll-up skip that names an answered question, or the owner's Q27 answer):

- **New Magic Game Plus** (unk): Q20 (owner answer Q27). "restart the game, except leave lands and Equipment on the battlefield": the owner kept it out of Q27 (a) (2026-12-08): the restart variant is too heavy for one card.
- **The Playful Winners** (unk): Q14. "If you win a game while you control The Playful Winners or it's your commander, put a tally mark on it.": a mark carried across games (Q14).
- **The Fifth Alias** (unk): Q10. "you may reveal it, show it was on the list, and exclaim its name": voice (Q10), as the unreached-a worker recorded.
- **The Mox Painter** (unk): Q8. "Then if you control all ten, create a Mox Lotus token.": Mox Lotus ("{T}: Add {∞}") is left out under Q8 and is not a catalog card, so the card cannot ship as printed.
- **The Game-Changing Host** (unk): Q20. "Anything that could have changed The Game-Changing Host on the turn it enters applies retroactively.": no rule defines a retroactive effect (Q20).

The five sticker-reading cards (Goblin Haberdasher, T.A.P.P.E.R., Park Re-Entry, Rat in the Hat, Haberthrasher) stay out under Q15 (b), as GAP9's answer to Q25 said.

## Batches

| Batch | Seam | Cards | Waits on |
|---|---|---|---|
| k001 | S11-01 | 4: Do-It-Yourself Seraph, Polis the Planeshifter, The Whiteboarder, Huge Truck | S11-01 |
| k002 | S11-02 | 3: Transcantation, Banned Eldraine Card, Kallist Rhoka | S11-02 |
| k003 | S11-03 | 4: Highway Reaver, Ikori-All-You-Can-Eat, Conductive Current, The Zabulous Cosplayer | S11-03 |
| k004 | S11-04 | 2: Brushstroke Paintermage, Greater Morphling | S11-04 |
| k005 | S11-05 | 4: Goblin Bowling Team, The No Mana Bard, The Fish Brewer, Ham Sandwich | S11-05 |
| k006 | S11-06 | 3: Ood Sphere, Jace's Thuuuuunder Junction, Log Flume | S11-06 |
| k007 | S11-07 | 1: Rule with an Even Hand | S11-07 |
| k008 | S11-08 | 5: Ashiok, Genderfear, Yawgmoth's Day Planner, The Ultimate Nightmare of Wizards of the Coast® Customer Service, Greatest Show in the Multiverse, The Gaming Explainer | S11-08 |
| k009 | S11-09 | 5: Command the Chaff, Starting Town NPC, Spellmorph Raise Dead, The Snapstone Wielder, Stroopwafel Cafe | S11-09 |
| k010 | S11-10 | 5: Werewhat, The Battle of Dragon Brothers // Fate Reforged, Magar of the Magic Strings, The Good Time Sleuth, Memory Test | S11-10 |
| k011 | S11-11 | 2: Bin Chicken, The Goblin Mastermind | S11-11 |
| k012 | S11-12 | 2: Brigid, Who's Seen Some Stuff, Some Disassembly Required | S11-12, S11-01 |
| k013 | S11-14 | 2: Omnipresent Impostor, _____ | S11-14 |
| k014 | S11-15 | 1: Davriel, Soul Broker | — |
| k015 | S11-04 | 1: Squirrel Farm | S11-04, Q32 |
| k016 | S11-05 | 1: Goblin Blastronauts | S11-05, Q30 |
| k017 | S11-13 | 2: The Fearsome Flock, The Kinnan Hirer | S11-13, Q30 |
| k018 | S11-14 | 2: Naming Screen, Pirk, Heroic Captain | S11-14, Q29, Q30 |
| k019 | S11-15 | 5: B.F.M. (Big Furry Monster), B.F.M. (Big Furry Monster), Spike, Tournament Grinder, Guess Who it Is!, The Fact Checker | Q30, Q32, Q33 |
| k020 | S11-16 | 2: Oozeavite, Takesies // Backsies | S11-16, Q31 |
| k021 | fix-up | 2: Wrath of Sod, Topdeck the Halls | — |

## Worker rules for k-batches

As `s82/GAP6.md` (and through it `s82/BRIEF.md`), with these names:

- One branch per batch, `feat/s82-gap11-kNNN`, fresh from origin/develop. Subject `feat(server): gap11 cards, batch kNNN`. Trailers `Sprint: S82 — Card coverage: sets outside Standard, newest first` and `Issue: #6479`. Push only; never open a PR.
- A batch whose `after` names a seam waits until that seam has landed (`feat/s82-seam11-NN-<slug>`, opened as a `seam` issue under #6479 before work starts). S11-15's pieces are built inside k014 and k019.
- A `needs_owner: true` batch waits until the answer is recorded under "Owner answers" above.
- Every card ends Full with no caveats, or is skipped with the exact clause. The exception is a card built under a Q30 reading, which carries that reading as one sentence with `CaveatIsReading`. Generate oracle fixtures only for the batch's IDs.

## What the plan settles on each issue

- **#6479 (GAP6 umbrella):** not done when this plan lands. It remains: 56 cards in batches k001–k020 over 16 seams, Q29–Q33, the k021 fix-up (Wrath of Sod, Topdeck the Halls), and Zekes's data.
- **#5465 (MB2):** not done. Its 6 remaining mb2 cards are all seam work with no owner question: Brigid, Who's Seen Some Stuff (S11-12), Omnipresent Impostor (S11-14), Rule with an Even Hand (S11-07), Starting Town NPC (S11-09), Werewhat (S11-10), Yawgmoth's Day Planner (S11-08). Its other 12 unregistered mb2 cards are excluded by answers (Q13, Q19, Q20). Its "Done when" also accepts a card listed with the seam issue it waits on, so it can close once the S11 seam issues exist and those six are listed on it with them.
- **#5458 (epic):** stays open until #6479 and #5465 close; nothing outside them is left (every other unregistered card is excluded or data pending).
