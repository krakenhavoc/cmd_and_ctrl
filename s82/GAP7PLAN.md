# S82 GAP7 plan: planes, schemes, vanguards, Un and digital-only cards (#6479)

The owner decided on 2026-12-02 to build every remaining card, Full, with no caveats, including the three
groups in `s82/gap6_all.json` that earlier passes left out: `pv` (437 planes, phenomena, schemes, vanguards
and ranks), `un` (1,391 Un-set, acorn, silver-border and playtest cards) and `digital` (809 Arena and
MTGO-only cards). This is the plan only. No card is built here.

- **Cards:** 2,637 (pv 437, un 1,391, digital 809). Every oracle ID in the three groups is in
  `all-cards.json.gz`.
- **Batches:** 286 (`f001`–`f286`) in `s82/gap7.json`, up to 10 cards each, one mechanic family per batch.
- **Seams:** 31 (`S7-01`–`S7-31`). 15 need no owner decision. 16 wait on an owner question (below).
- **Buildable now (no new seam):** 975 cards in 101 batches (`f001`–`f101`).
- **Buildable after an engine seam with no owner question:** 838 cards in 92 batches (`f102`–`f193`).
- **Waiting on an owner decision:** 824 cards in 93 batches (`f194`–`f286`). 330 of them (`f249`–`f286`) are
  the cards that may not work at a digital table at all (questions Q9–Q15), and 21 more (`f246`–`f248`) need
  fractional numbers (Q8).

Develop was read at `origin/develop` on 2026-12-02. ADR numbers were checked on all 1,637 remote heads (the
loop in `docs/decisions/README.md`); the highest is 0230, so the two draft ADRs below take **0231** and
**0232**. Whoever lands them reruns the loop first and renumbers if either is taken by then.

## How the cards were classified

1. A regex triage over each card's oracle text (all faces, reminder text stripped, the card's own name
   replaced by `~`) and its Scryfall `keywords`, with the type line for planes, phenomena, schemes,
   vanguards and ranks.
2. The 711 Un cards that no regex placed were each read and coded by hand (in four chunks), with the codes
   DEX, BODY, TIME, SOCIAL, OBJECT, MATCH, ART, PRINT, FRACTION, CMDR, ANYCARD, RANDOM, NEWZONE, RULEBEND,
   CARDGEN, MODE or NONE, mapped to the seams below. 409 came back NONE (ordinary cards).
3. A card lists **every** new seam it needs (`seams`, with a short `why` quoting the clause). Its batch is
   the family of the seam that blocks it longest (real-world questions first, then game modes, then owner
   pool questions, then dependent seams, then independent ones), so a batch can start when that seam and
   the ones it depends on have landed.

The triage is a plan, not a ruling. A worker reads each card from the dump. If a card needs a seam its row
does not list, or needs none of the ones listed, the worker says so in the batch's commit message and the
roll-up corrects `gap7.json`. Words like "second", "touching" and "team" were checked by hand where the
regex was ambiguous, but some false positives and misses remain, mostly in the Un group.

## What develop already has (no new seam)

| Family | Develop | Batches | Cards |
|---|---|---|---|
| Plane cards | ADR 0216 slices 1–4: the table option, the communal deck, the planar die, planeswalking, chaos (`WheneverChaosEnsues`), `WhenYouPlaneswalkToThis`, `UntilYouPlaneswalkAway`, `PlanarChoices`, `ReplacePlaneswalkOrderTopTwo`; the registration pattern in docs/adding-cards.md "Plane cards". 53 planes are catalogued. | f001–f014 | 135 |
| Attractions | ADR 0207, `cards/effects/attractions.go` (open, roll to visit, visit, claim the prize, junkyard). | f015–f018 | 35 |
| Stickers and tickets | ADR 0208, `cards/effects/stickers.go`; all 48 sheets. | f019 | 5 |
| Dice and coins | ADR 0054, `game/dice_roll.go`, `dice_cost.go`. | f020–f029 | 86 |
| Conjure a named card, perpetual keyword, boon | ADR 0099 amendment 2026-11-24, `cards/effects/conjure.go`, `game/conjure.go`, `Card.PerpetualKeywords`, `EmblemSpec{Boon: true}`. Each conjured name needs a record in `conjurable_cards.go` and must itself be a catalog card. | f030–f036 | 68 |
| Ordinary cards | Everything else: keywords, counters, tokens, random targets (`announceRandomTargetsLocked`), secret choices and votes (`council_vote.go`), the starting player, speed, day and night, Roles. | f037–f101 | 646 |

Planes outside `coverage/planar_cards.txt` (the Unknown Event playtest planes and the Secret Lair planes) are
not here: they wait on S7-02.

## Seams

Ordered so the independent ones come first. "Cards" is how many cards need the seam (a card can need
several); "batched" is how many have it as their batch family.

| Seam | Title | Depends on | Owner decision | Cards | Batched |
|---|---|---|---|---|---|
| S7-01 | Phenomena (ADR 0216 slice 5) | — | no | 31 | 17 |
| S7-03 | Seek | — | no | 114 | 89 |
| S7-04 | Perpetual changes beyond a keyword | — | no | 266 | 203 |
| S7-05 | Heist (Arena) | — | no | 9 | 8 |
| S7-06 | Starting-deck provenance, start-of-game rules | — | no | 42 | 18 |
| S7-07 | Specialize | S7-04 | no | 64 | 58 |
| S7-08 | Contraptions | — | no | 72 | 71 |
| S7-09 | Host and augment | — | no | 40 | 40 |
| S7-10 | Printed-card facts on game cards | — | no | 179 | 141 |
| S7-11 | Non-token card creation | — | no | 14 | 11 |
| S7-12 | Un rule-bending one-offs | — | no | 104 | 92 |
| S7-13 | Conjure a duplicate | S7-04 | no | 51 | 44 |
| S7-14 | Intensity | S7-04 | no | 20 | 20 |
| S7-15 | Double team | S7-13 | no | 24 | 23 |
| S7-16 | Empower, actualize | S7-06, S7-04 | no | 6 | 3 |
| S7-02 | Playtest and Secret Lair planes in the planar deck | — | **Q1** | 62 | 61 |
| S7-17 | A random card from a card pool | S7-04 | **Q2** | 66 | 52 |
| S7-18 | Spellbooks | — | **Q3** | 65 | 65 |
| S7-19 | Archenemy (draft ADR 0231) | — | **Q4** | 102 | 102 |
| S7-20 | Vanguard (draft ADR 0232) | — | **Q5** | 107 | 107 |
| S7-21 | Rank cards | S7-20 | **Q6** | 6 | 6 |
| S7-22 | Commander-rule variants | — | **Q7** | 78 | 72 |
| S7-23 | Cross-mode references | S7-19 | **Q4/Q1** | 12 | 8 |
| S7-24 | Fractional, irrational, infinite numbers | — | **Q8** | 24 | 21 |
| S7-25 | Real world: dexterity | — | **Q9** | 45 | 45 |
| S7-26 | Real world: body, voice, appearance | — | **Q10** | 97 | 91 |
| S7-27 | Real world: wall-clock time | — | **Q11** | 35 | 29 |
| S7-28 | Real world: people and agreement | — | **Q12** | 97 | 82 |
| S7-29 | Real world: physical objects | — | **Q13** | 46 | 41 |
| S7-30 | Real world: other games, the match | — | **Q14** | 31 | 26 |
| S7-31 | Printed art contents | — | **Q15** | 26 | 16 |

(The counts are from `gap7.json`'s `seams` list, which is authoritative.)

Every seam follows AGENTS.md: snapshot changes additive within `SnapshotSchemaVersion` (re-record the shape
with `-update-shape`), fixtures never edited, new routes from `Game` to a func classified in
`closure_fields.txt` with the census only falling, effect keys and body keys never renamed, stack items name
their catalog row. A seam is its own branch and PR (`feat/<issue>-...`), opened as a `seam` issue under #6479
before work starts. A seam that touches the wire updates `docs/protocol.md` and `client/src/lib/protocol.ts`
in the same PR.

### S7-01 Phenomena (17 batched, f102–f103)

- **Exists:** `PlanarPhenomena` kind in `game/planechase.go`, the CR 901.5 setup loop that bottoms a
  phenomenon, the 901.15a phenomenon cap, `planar_cards.txt` rows for 12 phenomena.
- **Missing:** everything ADR 0216 §7 and slice 5 list: `PlanarPhenomena` in the deck the lobby asks for,
  `EventEncounter`, `effects.WhenYouEncounterThis`, the planeswalk away once the phenomenon is face up and
  no ability it is the source of is waiting or on the stack (the `dungeonCompletionSBALocked` /
  `roomAbilityOutstandingLocked` shape), CR 312 quoted verbatim.
- **Seam:** slice 5 as ADR 0216 designs it. No new container: the phenomenon sits in `FaceUp`. Additive
  wire: `EventEncounter` in the log.
- **Owner decision:** none (ADR 0216 decided it). The 19 Unknown Event phenomena wait on S7-02 as well.

### S7-02 Playtest and Secret Lair planes (61 batched, f194–f200), Q1

- **Exists:** `deck.Collection.PlanarCards` keeps `Playable()` printings with layout `planar`;
  `planar_cards.txt` (200 rows) is the denominator and `TestPlanarCardListMatchesTheDump` checks it.
- **Missing:** 50 Unknown Event (`ounk`) planes, 10 of its phenomena and 10 Secret Lair (`pssc`) planes
  ("Finally! Left-Handed Magic Cards", "sAnS mERcY" whose type line is `pLAnE — sECreT LaIR`) are not in
  the list, so they never reach a communal deck.
- **Seam:** add the rows to `planar_cards.txt`, accept the case-mangled type line in `PlanarCards` and
  `isPhenomenonCard`, and (if Q1 says so) a table-level choice of which planar pool the communal deck draws
  from. The cards themselves are ordinary plane batches on the slice 4 pattern once listed; their own
  clauses may also need S7-10, S7-17 or a real-world seam (listed per card).

### S7-03 Seek (89 batched, f104–f112)

- **Exists:** nothing named seek. Random draws come from keyed streams (`randForLocked`), and "exile a
  random card from your library" exists in places.
- **Missing:** "seek a card with <filter>" / "seek N <filter> cards" / "seek ... and put it onto the
  battlefield": choose a random card in the player's library that matches, put it into the hand (or the
  named zone), with nothing found when none matches. "Whenever you seek" is not printed on these cards.
- **Seam:** `effects.Seek{Filter, N, Zone}` over a `game.SeekForEffect(player, filter, n, zone)` that draws
  from the keyed pick stream (ADR 0054: a restore and undo replay the same card), moves through the
  ordinary zone door and emits one move event per card. The filter is the existing card predicate
  vocabulary (`CardFilter`), so no func is stored. Purpose: a seek is a tutor (ADR 0126), declared.

### S7-04 Perpetual changes beyond a keyword (203 batched, f113–f133)

- **Exists:** `Card.PerpetualKeywords`, `GainKeywordPerpetuallyForEffect`, carried through zones and in the
  printed cache and snapshot.
- **Missing:** "perpetually gets +X/+Y", "perpetually has base power and toughness X/Y", "perpetually costs
  {N} less / more", incorporate (adding mana symbols to a cost), "perpetually gains '<text ability>'",
  types and colours ("perpetually becomes a <type> in addition"), "loses all abilities", and the same applied
  to "each card in your hand / library / graveyard" and to "a random card in your hand".
- **Seam:** one additive record on the card, `Card.Perpetual []PerpetualMod` (persisted, applied in
  timestamp order wherever the card is), each mod a closed data kind: `PTDelta`, `BasePT`, `CostDelta`
  (generic and coloured, incorporate as a coloured add), `GrantAbility` (a catalog key, as ADR 0093 grants
  name bundles: a gained ability is a registered row, never a func on the card), `AddTypes`, `SetColors`,
  `LoseAllAbilities`. The layer pass reads them as layer-1-adjacent characteristics of the card (Alchemy's
  rule: a perpetual change is part of the object in every zone); the cost pass reads `CostDelta`. Keep
  `PerpetualKeywords` as is (on-disk) and read both. "A random card in your hand" uses the keyed pick
  stream.
- **Cards:** most Alchemy cards (`y*`, `hbg`), 266 in all.

### S7-05 Heist (8 batched, f134)

- **Exists:** paper "heist"-named cards (Arcane Heist) unrelated to the Arena keyword.
- **Missing:** "Heist target opponent's library: look at three random nonland cards in it, exile one face
  down; you may cast it for as long as it stays exiled and spend mana as though any type; it perpetually
  gains ..." (some cards).
- **Seam:** `effects.Heist{}` built on the keyed pick stream, an option pick among the three (the controller
  sees them), the existing exile-face-down with a cast permission (`exile_play.go`, ADR 0066) and "mana as
  though any type". Perpetual riders wait on S7-04.

### S7-06 Starting-deck provenance and start-of-game rules (18 batched, f135–f137)

- **Exists:** `Card.Conjured`, the starting player, opening-hand actions (ADR 0133), `max_hand_size.go`.
- **Missing:** "a spell that isn't from your starting deck" (a card that began the game in the deck vs.
  conjured, drafted, made from outside), "cards you own named X" across all zones, "start the game at N
  life", "your starting and maximum hand size is N", "starting library had at least 13 cards over the
  minimum".
- **Seam:** `Card.FromStartingDeck bool` stamped at game start (additive; a card without it on restore is
  read as from the starting deck only when the game began on a version that stamped it, so the field is
  written as `NotFromStartingDeck` with the zero value meaning "from it"); an "owned cards named" walk over
  every zone; a start-of-game life and hand-size modifier read from the command zone (shared with S7-20).

### S7-07 Specialize (58 batched, f138–f143)

- **Exists:** transform, `all_parts` in the dump (each specialize card lists its six specialized cards).
- **Missing:** "Specialize {cost}: discard a card of a colour (or a land) to specialize; this becomes the
  matching specialized card", "when this specializes", "unspecializes".
- **Seam:** a sorcery-speed activated ability whose cost includes "discard a card"; the resolution picks the
  specialized card by the discarded card's colour (land → the colourless/land version per the card) and
  changes the object into that card's printed characteristics (the convert/transform door, ADR 0152, keyed
  by oracle ID from `all_parts`, never by Scryfall ID). Unspecialize reverses it. The specialized cards
  are their own oracle IDs in this group and ship with their parent.

### S7-08 Contraptions (71 batched, f144–f151)

- **Exists:** ADR 0207's second deck in the command zone (`Player.AttractionDeck`, `Player.Junkyard`), its
  importer path and closure classification; a few cards name Contraptions in text only.
- **Missing:** the Contraption deck, the scrapheap, the three sprockets, assemble (put the top Contraption
  onto the battlefield on a sprocket), the turn-based sprocket advance at the beginning of the precombat
  main phase, and "crank" abilities that trigger for the Contraptions on the current sprocket.
- **Seam:** an amendment to ADR 0207 (no new mode): `Player.ContraptionDeck` and `Player.Scrapheap` built
  as Attractions are (outside the card index, `census:IntrinsicAbilityCards`, which needs the owner's +2 on
  that ceiling as Attractions and Planechase did), `Card.Sprocket int` (additive), `effects.Assemble{N}`,
  `effects.WheneverYouCrankThis`. The importer seats cards with the Contraption subtype in the Contraption
  deck. Contraptions are in no CR edition C2 pins; the worker quotes Unstable's release-notes text in the
  file header and says so.
- **Owner decision:** only the census ceiling (+2), the same kind of approval given for #4361 and ADR 0216.

### S7-09 Host and augment (40 batched, f152–f155)

- **Exists:** mutate as merged permanents (ADR 0223).
- **Missing:** augment cards are cast only by "augmenting" a host creature; the result is one merged creature
  whose name and text combine the host's and the augment's halves.
- **Seam:** augment as a special cast mode reusing the mutate merge with the augment on top, a `Host` flag
  read from the type line, and the combined name for "named" checks. Unstable release notes quoted as for
  S7-08.

### S7-10 Printed-card facts (141 batched, f156–f170)

- **Exists:** `Card.Name`, `TypeLine`, a few name-letter helpers; flavor names in `cards` (not on game cards).
- **Missing:** artist, watermark (Unstable factions), rarity, set code, collector number, flavor text,
  frame and border (full art, borderless, acorn stamp), "lines of rules text", reminder text present,
  "playtest card".
- **Seam:** `game.Card.Printed PrintedFacts` (additive, filled by `deck.ToGameCard` from the printing the
  deck names, ADR 0192), read by predicates such as `WithWatermark`, `ByArtist`, `WithRarity`. All from the
  Scryfall record, so no owner question. Tokens and conjured cards take their template's facts.

### S7-11 Non-token card creation (11 batched, f171–f172)

- **Exists:** `game/conjure.go` makes a real card from a registered template.
- **Missing:** "create N <name> token cards and shuffle them into a library" (Gunk Slug), "scatter the
  Dragonstorm Globes", tokens named in unusual ways.
- **Seam:** reuse the conjure template path for a "token card" (a card that is a token for rules that ask,
  CR 111 token rules applying on the battlefield), plus `ConjureInto{Library, Shuffle}` for another player.

### S7-12 Un rule-bending one-offs (92 batched, f173–f182)

Each card here bends a rule its own way (last strike, "this creature enters with two arms and two legs",
"enchanted library is an artifact creature", chip counters on numbers, "it is on the battlefield and in your
hand", "enter as a copy of X different creatures", cards with no mana cost that must be suspended, "play
cards as written, ignore all errata", seasons, rewinding a turn). Batches are ordinary set-ordered groups;
the worker builds each card's small seam inside the batch (data, not a func on `Game`). A card whose seam
turns out to need protocol and client work, or an owner call, is skipped with the clause, never weakened.

### S7-13 Conjure a duplicate (44 batched, f183–f187), after S7-04

- **Missing:** "conjure a duplicate of <object> into <zone>": a new card with the object's printed
  characteristics and its perpetual mods (S7-04), not its counters or copy effects.
- **Seam:** `game.ConjureDuplicateForEffect(objectID, zone)` building the template from the object's card
  rather than the name registry, so no conjurable record is needed.

### S7-14 Intensity (20 batched, f188–f189), after S7-04

- **Missing:** "Starting intensity N", "cards you own named X intensify by N", "X's intensity".
- **Seam:** an intensity value as a perpetual mod on the card (`PerpetualMod{Kind: Intensity}`), set at game
  start or when conjured, raised for every owned card with the name in every zone (the S7-06 walk).

### S7-15 Double team (23 batched, f190–f192), after S7-13

- **Missing:** "When this creature attacks, if it's not a token, conjure a duplicate of it into your hand.
  Then both cards perpetually lose double team."
- **Seam:** one inherent keyword trigger (`effects.DoubleTeam()`), a duplicate (S7-13), and a perpetual
  keyword loss (S7-04's `LoseKeyword`).

### S7-16 Empower and actualize (3 batched, f193), after S7-06 and S7-04

Empower Jace N (perpetual buffs to Jace cards you own, S7-04 + the S7-06 named walk) and actualize ("a spell
that isn't from your starting deck", S7-06). Small catalog helpers once those land.

## Seams that need an owner decision

### S7-17 A random card from a card pool (52 batched, f201–f206), Q2

"Conjure a random creature card with mana value X", "a random instant or sorcery card from the Lorwyn
Eclipsed expansion", "create a token that's a copy of a random creature card with mana value X", and the Un
cards that choose "any Magic card" or "a random Magic card". Arena draws from its own card pool; C2 has no
Arena pool.

- **Exists:** the Discord, Lord of Disharmony decision (ADR 0099 amendment 2026-11-30): a random nonland name
  is drawn from the C2 catalog, so whatever is chosen can be cast.
- **Seam:** `game.RandomCatalogCardForEffect(filter)` over the catalog pool `deck.Collection` already wires
  (`CatalogNonlandCardNames` generalised to a filtered list of catalogued oracle IDs, with set membership
  from the index), then the ordinary conjure path. Keyed pick stream; a restore replays it.

### S7-18 Spellbooks (65 batched, f207–f213), Q3

"Draft a card from <card>'s spellbook": the player sees three random cards from a fixed list of about 15
and takes one. The lists are not in the Scryfall data (`all_parts` is empty on every such card), and
AGENTS.md §8 says card data comes from Scryfall.

- **Seam (if Q3 allows a source):** `spellbooks.go`, one checked-in list of card names per spellbook owner
  (names only; every card's data still comes from Scryfall), each name a catalog card (as conjurable records
  are); `effects.DraftFromSpellbook{N, Zone}` draws three on the keyed stream and asks a keyed option pick.

### S7-19 Archenemy (102 batched, f214–f224), Q4: draft ADR 0231 below

### S7-20 Vanguard (107 batched, f225–f235), Q5: draft ADR 0232 below

### S7-21 Rank cards (6, f236), Q6

The Unknown Event's six Rank cards (Captain, First Officer, Navigator, Chief Engineer, Chief Medical Officer,
Head of Security): each player has one, with a static and a once-per-game activated ability ("Activate only
once"), some changing start-of-game rules ("you choose the starting player", "you start at 50 life"). The
shape is Vanguard's (a per-player card in the command zone whose abilities function from there), so it
builds on S7-20. There are no CR rules for ranks; the cards' own text is the rule.

### S7-22 Commander-rule variants (72 batched, f237–f244), Q7

"Spell commander" (an instant or sorcery that can be your commander and is cast from the command zone),
"Commander enchantment" (an Aura that stays attached to a commander across face-up zones and can be cast on
a commander in the command zone), planeswalkers and other non-creatures that "can be your commander",
"maximum Commander size is one", "add ... as your companions", "you can't cast this unless all of your
commanders have been revealed", Mystery Booster 2 playtest legends that change deck construction. They touch
the deck checker and the command-zone rules (CR 903), which is format policy.

### S7-23 Cross-mode references (8, f245), after S7-19, Q4/Q1

Ordinary cards that set a scheme in motion ("The Archenemy's Charm"), enter "the interplanar battlefield", or
open a plot booster. They follow S7-19 and need Q1's answer for the interplanar ones.

### S7-24 Fractional, irrational and infinite numbers (21, f246–f248), Q8

½ power, half a life point, π damage, "∞". Life, damage, power and toughness are integers everywhere in
the engine, the wire and the snapshot.

### S7-25 to S7-31 Cards that may not work at a digital table (330 batched, f249–f286), Q9–Q15

Listed in full in the appendix with the clause that triggers each. They are planned in batches so nothing is
dropped silently, but no worker builds them until the owner answers.

## Draft ADR 0231 — Archenemy as a table option (CR 904)

> **Status:** Proposed · 2026-12-02 · S82 — Card coverage: sets outside Standard, newest first (#6479).
> **Numbering:** checked 2026-12-02 on 1,637 remote heads: highest 0230. Rerun before landing.
> **Builds on:** ADR 0216 (a table option, a deck in the command zone outside the card index, the planar
> controller), ADR 0207 (a second deck per player), ADR 0064/0140 (abilities that function from the command
> zone), ADR 0203 (a command-zone object with triggered abilities), ADR 0041 (additive snapshots), ADR 0075
> (TableSettings).
>
> **Context.** 102 scheme cards (Archenemy, Archenemy: Nicol Bolas, Duskmourn Commander, the Duels
> schemes, the Unknown Event) are uncatalogued. CR 314 defines schemes and ongoing schemes; CR 904 the
> Archenemy variant: one player is the archenemy and plays against a team, the archenemy has a scheme deck of
> at least twenty schemes with at most two of any name, starts at 40 life in the standard variant, and at the
> beginning of their precombat main phase sets the top scheme in motion. Ongoing schemes stay face up until
> abandoned; a non-ongoing scheme goes to the bottom once its "When you set this scheme in motion" ability
> leaves the stack. CR 904.12 describes Supervillain Rumble (every player an archenemy). The slice that builds
> it quotes CR 314 and 904 verbatim from the pinned text before writing code.
>
> **Decision (proposed).**
> 1. *Option.* `TableSettings.Archenemy` (`omitempty`), chosen in the lobby, locked at `Start` like
>    `Planechase`. Values: `""` (off), `"archenemy"` (one archenemy, the others a team), `"rumble"`
>    (Supervillain Rumble: every player has a scheme deck). Planechase and Archenemy can be on together.
> 2. *Who is the archenemy.* The host picks a seat in the lobby, or "random" (the keyed opening stream).
> 3. *The scheme deck.* As Planechase's: built by C2 from every scheme card in the card database, one per
>    oracle ID, shuffled per game, 20 drawn (CR 904.4's minimum), no deckbuilding in the first slice. A
>    per-player scheme deck from a deck list is a later option the design does not block.
> 4. *State.* `Game.Archenemy *ArchenemyState{Archenemy, Deck, FaceUp (ongoing), Rumble per-player decks}`
>    outside the card index, classified `census:IntrinsicAbilityCards` (owner approval for the ceiling, as for
>    ADR 0216). Snapshot additive in v9.
> 5. *Set in motion.* A turn-based action at the archenemy's precombat main phase (CR 904.7), a
>    `planechase/planeswalk`-style registered body for "When you set this scheme in motion", `EventSetInMotion`,
>    `effects.WhenYouSetThisSchemeInMotion`, `effects.SetSchemeInMotionForEffect` for cards that say so.
>    Ongoing: `effects.AbandonThisScheme`. The non-ongoing scheme returns to the bottom with the dungeon
>    completion shape.
> 6. *Teams and life.* The team in CR 904 shares nothing but sides: in four-seat Commander the three others are
>    opponents of the archenemy and *not* opponents of each other for "each opponent" purposes, which C2's
>    `opponentsOf` must learn as a table-level team map (also needed by Two-Headed Giant, which stays out of
>    scope). Archenemy starting life: the owner chooses (Q4c).
> 7. *Wire and client.* `GameView.archenemy` (archenemy seat, deck count, face-up ongoing schemes), a landscape
>    card beside the planar zone, labels and a hint, `EventSetInMotion` log line.
> 8. *Bot.* The bot as archenemy needs no choice beyond the schemes' own prompts; the bot as a team member
>    treats the archenemy as its only opponent.
>
> **Slices.** (1) option, state, deck, wire with no automation; (2) set in motion, ongoing, abandon, the team
> map; (3) client; (4) scheme cards in batches f214–f224; (5) bot.
>
> **Questions for the owner (Q4).** (a) Build Archenemy at all, or leave the 102 schemes out? (b) The team map:
> is "each opponent" for a team member only the archenemy (CR 904's reading) — yes/no? (c) Archenemy life
> in a Commander game: 40 like everyone, or more (60, or 40 + 20 per extra opponent)? (d) Supervillain Rumble
> in the first slices or later? (e) The census ceiling +1 or +2 (deck and face-up).

## Draft ADR 0232 — Vanguard as a table option (CR 902)

> **Status:** Proposed · 2026-12-02 · S82 (#6479). **Numbering:** as ADR 0231, the next number.
> **Builds on:** ADR 0216, ADR 0140 (statics from the command zone), ADR 0168 (the London mulligan; Vanguard
> hand modifiers were left out there), ADR 0075.
>
> **Context.** 107 vanguard cards (the 1997–2002 Vanguard sets, the 74 MTGO avatars, one Mystery Booster 2
> card) are uncatalogued. CR 313 defines vanguards (a hand modifier and a life modifier, abilities that
> function from the command zone); CR 902 the Vanguard variant: each player has one vanguard face up in the
> command zone from the start; the starting and maximum hand size and starting life are adjusted by its
> modifiers. `cards.isPlayablePrint` drops set_type `vanguard`, so the index does not even serve these cards
> today. The slice quotes CR 313 and 902 verbatim first.
>
> **Decision (proposed).**
> 1. *Option.* `TableSettings.Vanguard bool`, lobby-only, locked at `Start`.
> 2. *Choosing.* Each player picks a vanguard in the lobby (a seat field, as decks are chosen), or "random"
>    from every vanguard card. A deck list cannot name one in the first slice.
> 3. *Modifiers.* `Card.HandModifier`, `Card.LifeModifier` from the Scryfall `hand_modifier` / `life_modifier`
>    fields (additive on the card record and on `game.Card`). Starting life = the format's starting life
>    (40) + modifier; starting hand = 7 + modifier for the opening draw and the mulligan (the ADR 0168
>    amendment); maximum hand size = 7 + modifier unless another effect says otherwise.
> 4. *State.* `Player.Vanguard *Card` in a command-zone container outside the card index (census as above).
>    Its statics join `emblemContinuousEffectsLocked`'s walk, its triggers the harvester, its activated
>    abilities the activation door with a command-zone source (ADR 0140's pattern). It never leaves.
> 5. *Index.* `isPlayablePrint` admits set_type `vanguard` for the vanguard pool only (the collection's
>    `notInACollection` list still keeps them out of wishes and decks).
> 6. *Wire and client.* `PlayerView.vanguard` (card ID, modifiers), drawn beside the commander.
> 7. *Bot.* Picks at random; plays the abilities through the ordinary activation search.
>
> **Questions for the owner (Q5).** (a) Build Vanguard at all, or leave the 107 out? (b) Life modifier on top of
> Commander's 40, or the variant's 20 base (CR 902 is written for 20)? (c) The MTGO avatars (pmoa, 74 cards)
> are digital-only Vanguard: include them in the pool? (d) Allow a deck list to name a vanguard later?

## Owner questions

Each question names the cards it blocks and the options. The planner's recommendation is the first option
unless said otherwise.

- **Q0 — Where these cards may be played.** Un, acorn, playtest and Alchemy cards are not Commander-legal.
  (a) Any C2 table accepts them (C2's deck checker does not enforce Scryfall legality today); (b) only a table
  with a new "casual / anything goes" option; (c) only in cube and draft (ADR 0222). This does not block
  building them; it decides whether a player meets them in an ordinary game.
- **Q1 — Playtest and Secret Lair planes (S7-02, 61 cards + 8 in S7-23).** (a) Put them in the communal
  planar deck like any plane; (b) a table option chooses "official planes only" (default) or "all planes";
  (c) leave them out. Several also have real-world text (LobbyCon "hours", Pin Trading "wearing").
- **Q2 — Which pool a random card comes from (S7-17, 52 cards).** (a) The C2 catalog, as for Discord, Lord of
  Disharmony (whatever is chosen can be played); (b) the whole card database, with an uncatalogued result
  played manually; (c) the Arena pool, which C2 has no data for. "From the <set> expansion" uses the set's
  catalogued cards under (a).
- **Q3 — Spellbook lists (S7-18, 65 cards).** The lists are published by Wizards on Arena but are not in
  Scryfall. (a) Check in the names only, transcribed from Wizards' published Alchemy announcements, with all
  card data still from Scryfall; (b) leave the 65 cards out; (c) substitute a random pool (Q2), which is not
  Full.
- **Q4 — Archenemy (S7-19, 102 cards; S7-23).** The five sub-questions in draft ADR 0231.
- **Q5 — Vanguard (S7-20, 107 cards).** The four sub-questions in draft ADR 0232.
- **Q6 — Rank cards (S7-21, 6 cards).** (a) A table option on the Vanguard shape (S7-20): each player is dealt a
  random rank; (b) leave them out (they were a one-event playtest mode).
- **Q7 — Commander-rule variants (S7-22, 72 cards).** (a) Implement each as the card says, with the deck
  checker accepting what the card permits (a spell commander, a Commander enchantment in the command zone),
  and commander damage and tax rules unchanged; (b) build the cards but refuse them as commanders (not
  Full); (c) leave them out.
- **Q8 — Fractions (S7-24, 21 cards).** (a) A half-point representation for life, damage, P/T and counters
  (a snapshot bump: every integer becomes a count of halves, a large cross-cutting change); (b) leave them
  out; π and ∞ are left out under either answer. Recommendation: (b).
- **Q9 — Dexterity (S7-25, 45 cards).** ADR 0226 left Chaos Orb and Falling Star out for good. (a) Same for
  these; (b) a seeded random stand-in (not Full). Recommendation: (a).
- **Q10 — Body, voice and appearance (S7-26, 91 batched).** "Says the chosen word", singing, standing,
  high-fives, hats. (a) Leave out; (b) map speech to table chat ("a player says X" = a chat message containing
  X) and gestures to a button the player presses on the honour system, accepting that it is not verifiable;
  (c) case by case. Recommendation: (c), with chat for the speech cards only.
- **Q11 — Wall-clock time (S7-27, 29 batched).** "Start a 30-minute timer", "in the next 10 seconds".
  (a) The server clock, with the clock paused while the table is paused or a seat disconnects; (b) leave out.
- **Q12 — People and agreement (S7-28, 82 batched).** "Ask a person outside the game", "propose a new rule; if
  every player agrees", event teams, judges. (a) Leave out; (b) build the "all players agree" ones as a table
  vote prompt and leave the outside-person and event ones out.
- **Q13 — Physical objects (S7-29, 41 batched).** Booster packs, signed cards, sleeves, real food. (a) Leave out
  (recommendation; no digital meaning without inventing one).
- **Q14 — Other games and the match (S7-30, 26 batched).** "Games you have lost to this opponent", "this match",
  bank to a later game. (a) Read C2's own game history (`gamestats`) for "games won/lost" and leave the match
  ones out; (b) leave all out.
- **Q15 — Illustration contents (S7-31, 16 batched).** "If there's a tree in its art". Scryfall's bulk data has
  no art tags. (a) Leave out; (b) source Scryfall Tagger's illustration tags (an external data set C2 does not
  use today).

## Owner answers (2026-12-02, Ian)

Recorded by the coordinator from the owner's answers. Workers read this section as the decision for each
question; a batch whose question is answered "build" is no longer `needs_owner`.

- **Q0 — where they may be played: (b).** Un, acorn, playtest, Alchemy and other non-Commander-legal cards
  are legal only at a table with a new lobby option, "Casual: any card" (off by default). This is a new seam,
  **S7-32 Casual table option**: `TableSettings.Casual` (`omitempty`, locked at Start like Planechase), the
  deck checker refusing a non-Commander-legal card at a table without it (with a clear message), and the
  bot and lobby honouring it. Building the cards does not wait on S7-32; only their legality does.
- **Q1 — playtest and Secret Lair planes: (a).** They join the communal planar deck like any plane (S7-02 builds).
- **Q2 — random card pool: (a).** The C2 catalog (S7-17 builds).
- **Q3 — spellbooks: (a).** Names only, transcribed from Wizards' published Alchemy spellbook lists; every
  card's data still from Scryfall; each name must be a catalog card (S7-18 builds).
- **Q4 — Archenemy: build (draft ADR 0231).** (a) yes; (b) yes, a team member's only opponent is the
  archenemy (a table-level team map); (c) the archenemy starts at 60 life in a four-seat game; (d) Supervillain
  Rumble in a later slice; (e) the census ceiling may rise by what the ADR needs (+1 or +2), noted in the PR.
- **Q5 — Vanguard: build (draft ADR 0232).** (a) yes; (b) the life modifier is added to Commander's 40;
  (c) the MTGO avatars are in the pool; (d) a deck list naming a vanguard is a later option.
- **Q6 — Rank cards: (a).** Built on the Vanguard shape, dealt at random (after S7-20).
- **Q7 — Commander-rule variants: (a).** Each as the card says; the deck checker accepts what the card permits.
- **Q8 — fractions: (b).** Left out. π and ∞ left out.
- **Q9 — dexterity: (a).** Left out for good (as ADR 0226).
- **Q10 — body, voice, appearance: (a).** Left out (the owner did not choose chat or honour buttons).
- **Q11 — wall-clock time: (a).** The server clock, paused while the table is paused or a seat disconnected.
- **Q12 — people and agreement: (b).** "Every player agrees" ones as a table vote prompt; outside-person,
  judge and event ones left out.
- **Q13 — physical objects: (a).** Left out.
- **Q14 — other games and the match: (a).** Read C2's own game history (`gamestats`) for games won or lost;
  match ones left out.
- **Q15 — illustration contents: (b).** Source Scryfall Tagger illustration tags as a checked-in data file
  (tags only, refreshed with the Scryfall refresh); a card whose tag set is missing stays out.

A card left out by these answers is recorded as skipped with the question number, not built.

## Worker rules for f-batches

As `s82/GAP6.md` (and through it `s82/BRIEF.md`), with these names:

- One branch per batch, `feat/s82-old-fNNN`, fresh from origin/develop. Subject
  `feat(server): gap7 cards, batch fNNN`. Trailers `Sprint: S82 — Card coverage: sets outside Standard,
  newest first` and `Issue: #6479`. Push only; never open a PR.
- A batch whose `after` lists a seam waits until that seam has landed (the landed test in BRIEF.md: the
  git log grep, `s82/LANDED.md`, or a merged `feat/<issue>-` PR). The seam issues are opened when each seam
  starts; LANDED.md maps `S7-NN` to its issue.
- A batch with `needs_owner: true` is not started until the owner's answer is recorded in this file.
- Every card ends Full with no caveats or is skipped with the exact clause. Planes follow docs/adding-cards.md
  "Plane cards"; conjured names need a conjurable record and must be catalog cards themselves.
- Generate oracle fixtures only for the batch's ids.

## Appendix: cards behind each owner question

Generated from `gap7.json` (the batch family, with the clause that put it there). Names repeat where Scryfall
has several oracle IDs (the Unfinity Attraction variants).

#### S7-25 (45 cards)

Goblin Sleigh Ride (hho: dexterity: a physical act on the table: "touched"); Chaos Confetti (ugl: dexterity: a physical act on the table: "Throw the pieces onto the battlefield from a distance of at least five feet"); Charm School (ugl: dexterity: a physical act on the table: "balance"); Clay Pigeon (ugl: dexterity: a physical act on the table: "Throw this creature into the air at least two feet"); Deadhead (ugl: dexterity: a physical act on the table: "touching"); Handcuffs (ugl: dexterity: a physical act on the table: "touching"); Jalum Grifter (ugl: Shuffle itself and two lands face down; opponent picks); Landfill (ugl: dexterity: a physical act on the table: "Drop those cards, one at a time, onto the playing area from a height"); Psychic Network (ugl: Top card held against forehead); Volrath's Motion Sensor (ugl: dexterity: a physical act on the table: "balances"); Cramped Bunker (ulst: dexterity: a physical act on the table: "touch"); Handy Dandy Clone Machine (ulst: dexterity: a physical act on the table: "fingers"); Hot Fix (ulst: dexterity: a physical act on the table: "touching"); Ol' Buzzbark (ulst: dexterity: a physical act on the table: "touching"); Cheatyface (und: Sneak onto battlefield; if opponent catches you); Entirely Normal Armchair (und: Hide it on the battlefield; opponents must see it); Hoisted Hireling (und: flying while being held above the battlefield); Pointy Finger of Doom (und: dexterity: a physical act on the table: "finger"); Skull Saucer (und: dexterity: a physical act on the table: "touching"); Slaying Mantis (und: dexterity: a physical act on the table: "touched"); A Real Handful (unf: dexterity: a physical act on the table: "touching"); Bar Entry (unf: Head higher than the bar; align tops of both cards); Cover the Spot (unf: dexterity: a physical act on the table: "Drop three cards you own from outside the game one at a time onto the playing area from a height"); Dart Throw (unf: dexterity: a physical act on the table: "Throw a card you own from outside the game onto the playing area from a distance of three feet"); Focused Funambulist (unf: dexterity: a physical act on the table: "balancing"); Form of the Approach of the Second Sun (unf: dexterity: a physical act on the table: "balancing"); Get Your Head in the Game (unf: dexterity: a physical act on the table: "touch"); Juggletron (unf: dexterity: a physical act on the table: "touching"); Knife and Death (unf: dexterity: a physical act on the table: "throw ten cards you own from outside the game onto the playing area"); Plate Spinning (unf: dexterity: a physical act on the table: "balance"); Surprise Party (unf: dexterity: a physical act on the table: "touching"); Trapeze Artist (unf: Enters by being flipped from a height of one foot); Cardpecker (unh: dexterity: a physical act on the table: "touches"); Gluetius Maximus (unh: dexterity: a physical act on the table: "fingers"); Mouth to Mouth (unh: dexterity: a physical act on the table: "breath"); Orcish Paratroopers (unh: dexterity: a physical act on the table: "flip it from a height"); Phyrexian Librarian (unh: dexterity: a physical act on the table: "balance"); S.N.O.T. (unh: Enter stuck to another card; cards stuck together); Standing Army (unh: dexterity: a physical act on the table: "standing"); Touch and Go (unh: dexterity: a physical act on the table: "touches"); Vile Bile (unh: dexterity: a physical act on the table: "touches"); Welcome to Australia (unk: flip libraries over; begin game on battlefield; reversed P/T); Hazmat Suit (Used) (ust: dexterity: a physical act on the table: "touches"); Sly Spy (ust: dexterity: a physical act on the table: "finger"); Very Cryptic Command (ust: Turn over target nontoken creature (physical flip))

#### S7-26 (91 cards)

Game Knights Live (ounk: speech, song or sound by a player: "say ""); High Noon At Thunder Junction (ounk: speech, song or sound by a player: "say ""); Pin Trading (ounk: a player's clothing or appearance: "wearing"); Preston's Stage (ounk: a player's clothing or appearance: "Hat"); Tibalt the Chaotic (cmb2: a bodily act by a player: "Dance"); Zyym, Mesmeric Lord (cmb2: Reveals cards one by one until you say stop); Bog Humbugs (hho: speech, song or sound by a player: "hum"); Cheer (hho: Celebrate an opponent: give gift, toast, or thank); Eggnogger's 'Stache (hho: Refill your mug with a drink; drink 'stache); The Secret Lair (ph20: speech, song or sound by a player: "Say the"); Bureaucracy (ugl: speech, song or sound by a player: "said"); Censorship (ugl: speech, song or sound by a player: "says the"); Clam Session (ugl: speech, song or sound by a player: "sing"); Hurloon Wrangler (ugl: Denimwalk: defending player wearing denim); I'm Rubber, You're Glue (ugl: speech, song or sound by a player: "speak"); Mesa Chicken (ugl: a bodily act by a player: "Stand up"); Ow (ugl: Player may say Ow); Prismatic Wardrobe (ugl: a player's clothing or appearance: "clothing"); Sorry (ugl: speech, song or sound by a player: "say ""); Urza's Contact Lenses (ugl: a bodily act by a player: "Clap"); Avatar of Me (ulst: a player's clothing or appearance: "shoe"); Frankie Peanuts (ulst: Ask a yes-or-no question; player answers truthfully); Infernal Spawn of Infernal Spawn of Evil (ulst: speech, song or sound by a player: "say ""); Infernius Spawnington III, Esq. (ulst: speech, song or sound by a player: "say ""); Bronze Calendar (und: speech, song or sound by a player: "speak"); Emcee (und: a bodily act by a player: "stand up"); Goblin Haberdasher (und: a player's clothing or appearance: "wearing"); Infernal Spawn of Evil (und: speech, song or sound by a player: "Say ""); Knight of the Hokey Pokey (und: Do the Hokey Pokey: put an arm or leg in); Magic Word (und: speech, song or sound by a player: "Whisper"); Rings a Bell (und: speech, song or sound by a player: "say the"); "Brims" Barone, Midway Mobster (unf: a player's clothing or appearance: "hat"); Devil K. Nevil (unf: a bodily act by a player: "jump"); Exit Through the Grift Shop (unf: speech, song or sound by a player: "Yell"); Goblin Girder Gang (unf: a player's clothing or appearance: "hat"); Haberthrasher (unf: a player's clothing or appearance: "hat"); Hat Trick (unf: a player's clothing or appearance: "hat"); Impounding Lot-Bot (unf: speech, song or sound by a player: "say ""); Log Flume (unf: a bodily act by a player: "jump"); Park Re-Entry (unf: a player's clothing or appearance: "hat"); Pie-Eating Contest (unf: Gobble: take a bite of food); Rat in the Hat (unf: a player's clothing or appearance: "hat"); Scavenger Hunt (unf: a player's clothing or appearance: "wearing"); Souvenir T-Shirt (unf: a player's clothing or appearance: "wearing"); Spelling Bee (unf: Spell a word on the top card); T.A.P.P.E.R. (unf: a player's clothing or appearance: "hat"); The Big Top (unf: Any color that appears on your top (clothing)); Ticking Mime Bomb (unf: speech, song or sound by a player: "speaking"); "Ach! Hans, Run!" (unh: You may say 'Ach! Hans, run!' and a creature name); Atinlay Igpay (unh: Pig Latin text; speak a non-pig-latin word); Bad Ass (unh: Growl as a cost); Creature Guy (unh: speech, song or sound by a player: "says ""); Deal Damage (unh: speech, song or sound by a player: "says ""); Farewell to Arms (unh: Hand attached to an arm behind its owner's back); Fat Ass (unh: As long as you're eating); Goblin Mime (unh: speech, song or sound by a player: "speak"); Granny's Payback (unh: Gain life equal to your age); Keeper of the Sacred Word (unh: speech, song or sound by a player: "says the"); Kill! Destroy! (unh: speech, song or sound by a player: "says ""); Ladies' Knight (unh: a player's clothing or appearance: "wearing"); Land Aid '04 (unh: If you sang a song the whole time); Laughing Hyena (unh: speech, song or sound by a player: "say ""); Loose Lips (unh: speech, song or sound by a player: "say the"); Man of Measure (unh: Shorter or taller than an opponent); Moniker Mage (unh: Say your middle name); My First Tome (unh: speech, song or sound by a player: "Say the"); Name Dropping (unh: speech, song or sound by a player: "says a"); Number Crunch (unh: speech, song or sound by a player: "says a"); Question Elemental? (unh: Saying something that isn't a question; pointing out the fact); Red-Hot Hottie (unh: speech, song or sound by a player: "scream"); Rod of Spanking (unh: speech, song or sound by a player: "says ""); Save Life (unh: speech, song or sound by a player: "says ""); Shoe Tree (unh: a player's clothing or appearance: "shoe"); Side to Side (unh: You and target opponent arm-wrestle); Spell Counter (unh: speech, song or sound by a player: "says ""); Stop That (unh: speech, song or sound by a player: "say ""); Toy Boat (unh: Say Toy Boat quickly without fumbling); Working Stiff (unh: Straighten your arms; bend an elbow); Drive to Work (unk: Share a story or fun fact about that card); Fifth Stage of Magic Design (unk: speech, song or sound by a player: "sounds like"); Kamigawa Charm (unk: speech, song or sound by a player: "Chant"); Retto, Family Racer (unk: speech, song or sound by a player: "say ""); The Actualizer (unk: speech, song or sound by a player: "aloud"); The Bringer of the Red Beard (unk: a player's clothing or appearance: "Beard"); The Keeper of the Yellow Hat (unk: a player's clothing or appearance: "Hat"); The Majestic Duo (unk: a bodily act by a player: "high-five"); Blurry Beeble (ust: blocked only if defending player was wearing glasses); Buzzing Whack-a-Doodle (ust: speech, song or sound by a player: "Buzz"); Everythingamajig (ust: speech, song or sound by a player: "Say the"); Gimme Five (ust: a bodily act by a player: "high-five"); It That Gets Left Hanging (ust: a bodily act by a player: "high-five")

#### S7-27 (29 cards)

Human—Time Lord Meta-Crisis (who: real-world time: "a second"); Some Disassembly Required (hho: If it's December); Ghazbán Ogress (ugl: won more Magic games that day than any other player); Modular Monstrosity (ulst: real-world time: "five seconds"); Goblin S.W.A.T. Team (und: real-world time: "five seconds"); Look at Me, I'm R&D (und: real-world time: "a second"); Spirit of the Season (und: Effects depend on the real-world season); Carnival Barker (unf: real-world time: "thirty seconds"); D00-DL, Caricaturist (unf: real-world time: "fifteen seconds"); Scavenger Hunt (unf: real-world time: "ten seconds"); Scavenger Hunt (unf: real-world time: "ten seconds"); Scavenger Hunt (unf: real-world time: "ten seconds"); Scavenger Hunt (unf: real-world time: "ten seconds"); Scavenger Hunt (unf: real-world time: "ten seconds"); Squirrel Stack (unf: real-world time: "five seconds"); Trivia Contest (unf: real-world time: "ten seconds"); Trivia Contest (unf: real-world time: "ten seconds"); Trivia Contest (unf: real-world time: "ten seconds"); Trivia Contest (unf: real-world time: "ten seconds"); Trivia Contest (unf: real-world time: "ten seconds"); Trivia Contest (unf: real-world time: "ten seconds"); Elvish House Party (unh: P/T equal to the current hour); Blue Screen of Death (unk: player spends more seconds with priority than curse counters); Delphia, Undecided (unk: Depends on who won the event on February 18th, 2023; printed expansions); Hosting Season (unk: While it's October 25th, 2024); May of the Machine (unk: If today's date is May 6th); Noyd, Keeper of the Void (unk: real-world time: "timer"); Phila, Unsealed (unk: Mirrans won the Unknown event on February 17th, 2023); The Knight of Weeks (unk: real-world time: "a day")

#### S7-28 (82 cards)

Rule 104.3a (ounk: people or facts outside the game: "agree"); The Art of Magic (ounk: people or facts outside the game: "player outside the game"); Metagamer (cmb2: Winning deck of latest Mythic Championship); Truth or Dare (cmb2: people or facts outside the game: "Dare"); Xyru Specter (cmb2: challenge, show two black cards; Summon type line); Last-Minute Chopping (hho: Ask opponent about present; card from outside the game); Seasonal Sequels (hho: Pitch the titles of holiday-themed sequels); Get a Life (ugl: each of that player's teammates); Miss Demeanor (ugl: people or facts outside the game: "compliment"); Once More with Feeling (ugl: DCI ruling about deck containing only one copy); Organ Harvest (ugl: Your team may sacrifice creatures); Sex Appeal (ugl: people or facts outside the game: "people"); Team Spirit (ugl: Creatures target player's team controls); Better Than One (ulst: people or facts outside the game: "person"); Flavor Judge (ulst: people or facts outside the game: "person"); Kindslaver (ulst: people or facts outside the game: "person"); Common Courtesy (und: Casting a spell without asking permission); Six-y Beast (und: secretly put counters, opponent guesses the number); Stet, Draconic Proofreader (und: people or facts outside the game: "player's name"); Art Appreciation (unf: people or facts outside the game: "person"); Autograph Book (unf: people or facts outside the game: "person"); Bag Check (unf: people or facts outside the game: "person"); Blue Ribbon (unf: people or facts outside the game: "person"); Blufferfish (unf: opponent tells statement about themselves, true or false guess); Gobsmacked (unf: people or facts outside the game: "person"); Guess Your Fate (unf: people or facts outside the game: "person"); Phone a Friend (unf: Call someone and ask them to choose one); Pietra, Crafter of Clowns (unf: people or facts outside the game: "person"); Rock Star (unf: people or facts outside the game: "person"); The Superlatorium (unf: people or facts outside the game: "person"); The Superlatorium (unf: people or facts outside the game: "person"); The Superlatorium (unf: people or facts outside the game: "person"); The Superlatorium (unf: people or facts outside the game: "person"); The Superlatorium (unf: people or facts outside the game: "person"); The Superlatorium (unf: people or facts outside the game: "person"); Eye to Eye (unh: people or facts outside the game: "contest"); Head to Head (unh: Play Seven Questions; guess the card's name); Mother of Goons (unh: people or facts outside the game: "insult"); Zzzyxas's Abyss (unh: people or facts outside the game: "first name"); A-Town (unk: If you're in a city that starts with an A); Across the Multiverse (unk: people or facts outside the game: "MOM"); At Least It's a Dry Heat (unk: Compared to damage dealt by sources on the east coast); Bad Knight (unk: Mirran/Phyrexian team, score additional point at end of game); Chandra's Dragonmech (unk: people or facts outside the game: "Team Speed Demons"); Draw Team Lines (unk: people or facts outside the game: "Team Cloudspire"); Fear of Going 0-2 Drop (unk: Exactly one loss in the event you're playing); Furnace Oriflamme (unk: Mirran team / Phyrexian team membership); Good Knight (unk: Phyrexian team restriction, Mirran team score); Guess Who it Is! (unk: five yes/no questions, opponent chooses a card name); Join the Winning Team (unk: Score one point for your team); Now THIS Is Aether Racing (unk: people or facts outside the game: "Team Cloudspire"); Point to the Scoreboard (unk: Score one point for your team); Take the High Ground (unk: Score one point for your team); Team Acceleration (unk: people or facts outside the game: "Team Cloudspire"); Team Mage (unk: people or facts outside the game: "Team Cloudspire"); Team Perseverance (unk: people or facts outside the game: "Team Cloudspire"); The Clever Magician (unk: people or facts outside the game: "propose"); The Collector (unk: people or facts outside the game: "person"); The Egotistical Velociraptor (unk: people or facts outside the game: "agree"); The Knight of Commentary (unk: people or facts outside the game: "people"); The Mystery Raceway (unk: people or facts outside the game: "Team Cloudspire"); The Policy Maker (unk: people or facts outside the game: "player outside the game"); The Scholar of Seas (unk: people or facts outside the game: "Judge"); The Wise Sable (unk: people or facts outside the game: "Judge"); Tricky Mage (unk: Mirran team / Phyrexian team membership); Unclaimed Battle Axe (unk: If you're on the Mirran/Phyrexian team); Unclaimed Bird (unk: If you're on the Mirran team / Phyrexian team); Unclaimed Blessing (unk: If you're on the Mirran or Phyrexian team); Unclaimed Cat (unk: Mirran team / Phyrexian team membership); Unclaimed Tanadon (unk: If you're on the Mirran or Phyrexian team); Underdog Racer (unk: costs less if your team is behind; scoreboard); Windy City Aven (unk: Ascend MagicCon: Chicago, if you attended); Windy City Elemental (unk: Ascend MagicCon Chicago: if you attended the event); Winter's Demonmech (unk: people or facts outside the game: "Team Cloudspire"); ______ (unk: people or facts outside the game: "first name"); Chivalrous Chevalier (ust: people or facts outside the game: "compliment"); Defective Detective (ust: people or facts outside the game: "person"); Sacrifice Play (ust: people or facts outside the game: "person"); Side Quest (ust: Target player in an Un-game you can see from your seat); Squirrel Dealer (ust: people or facts outside the game: "person"); Subcontract (ust: people or facts outside the game: "person"); Urza, Academy Headmaster (ust: Head to AskUrza.com and click)

#### S7-29 (41 cards)

Royal Booster (ounk: a physical object or something outside the game: "booster pack"); The Pro Tour (ounk: a physical object or something outside the game: "booster pack"); Unknown Event (ounk: a physical object or something outside the game: "booster pack"); Inspirational Antelope (cmb2: Write a keyword on the card before the game); Planequake (cmb2: a physical object or something outside the game: "booster"); Grimlock, Dinobot Leader // Grimlock, Ferocious King (h17: Convert a Transformers toy you own); Chaos Wrap (hho: Wrap a card in lots of sleeves); Mishra's Toy Workshop (hho: Use toys to represent the tokens); Stocking Tiger (hho: a physical object or something outside the game: "sealed"); Thopter Pie Network (hho: a physical object or something outside the game: "if you're eating"); Collectigull // Only the Best (ph19: a physical object or something outside the game: "Booster"); Myntasha, Honored One (ph19: a physical object or something outside the game: "sealed"); Ersta, Friend to All (ph21: a physical object or something outside the game: "Booster"); Heroes of Kamigawa (ph22: a physical object or something outside the game: "sealed"); Summon the Pack (ulst: a physical object or something outside the game: "sealed"); Booster Tutor (und: a physical object or something outside the game: "sealed"); Scissors Lizard (und: a physical object or something outside the game: "Paper"); Amped Up (unf: Cost reduced per electrical socket you can see); Mistakes Were Made (unf: Fire extinguishers you can see from your seat); Now You See Me . . . (unf: Number of mirrors on walls you can see); Opening Ceremony (unf: a physical object or something outside the game: "sealed"); Questionable Cuisine (unf: Food for each trash can you can see from your seat); Super-Duper Lost (unf: number of doors you can see from your seat); Collector Protector (unh: Give opponent a nonland card you own from outside the game); Face to Face (unh: a physical object or something outside the game: "Paper"); A Container of Booster Packs (unk: a physical object or something outside the game: "sealed"); Artist Alley (unk: a physical object or something outside the game: "signed"); Common Curve Filler (unk: Write a number in mana cost, power, toughness at deckbuilding); Critter, Behind the Camera (unk: a physical object or something outside the game: "Camera"); Evy, Fang Keeper (unk: a physical object or something outside the game: "draw on"); Fear of Unsleeved Decks (unk: a physical object or something outside the game: "sleeve"); Mark Ritual (unk: a physical object or something outside the game: "signed"); Mysterious Hero (unk: Put another creature card on top of this one in the sleeve); Syx, Robot Overlord (unk: a physical object or something outside the game: "write down"); The Beleaguered Boxer (unk: a physical object or something outside the game: "booster packs"); The Chaos Keeper (unk: a physical object or something outside the game: "sealed"); The Charitable Drafter (unk: a physical object or something outside the game: "booster pack"); The Mystery Booster (unk: a physical object or something outside the game: "Booster"); The Rhystic Storyteller (unk: a physical object or something outside the game: "sleeve"); Your Mana Rock (unk: During deckbuilding, write two colors on it); Old-Fashioned Vampire (ust: As long as it's dark outdoors)

#### S7-30 (26 cards)

Command the Chaff (cmb2: Look at opponent's sideboard, cast from it); Frontier Explorer (cmb2: play one basic Plains card from outside the game); Memory Bank (cmb2: Bank: exile until end of match, cast in another game); Ruff, Underdog Champ (cmb2: a card from outside the game: "this match"); Wizened Arbiter (cmb2: Reveal a white card you own from outside the game); Decorated Knight // Present Arms (hho: Original deck / another deck from outside the game); Mountain Mover (ph20: Mountain card from outside the game); Cardboard Carapace (ugl: other cards named Cardboard Carapace you have with you outside the game); Double Cross (ugl: a card from outside the game: "next game"); Double Deal (ugl: a card from outside the game: "next game"); Double Dip (ugl: a card from outside the game: "next game"); Double Play (ugl: a card from outside the game: "next game"); Double Take (ugl: a card from outside the game: "next game"); Gus (ugl: a card from outside the game: "game you have lost"); Jester's Sombrero (ugl: Look at sideboard, remove cards from the match); Enter the Dungeon (ulst: Players play a Magic subgame under the table); Spike, Tournament Grinder (ulst: Reveal a card you own from outside the game); The Countdown Is at One (ulst: Players play a Magic subgame); Look at Me, I'm the DCI (und: Ban a card for the rest of the match, any non-basic card); Tug of War (unf: Players play a subgame); Time Machine (unh: a card from outside the game: "next game"); Land Station (unk: Reveal a basic land card from outside the game); New Magic Game Plus (unk: restart the game, leaving lands and Equipment on battlefield); Shahrazad and Sindbad (unk: a card from outside the game: "this match"); Snapsail Rider (unk: a card from outside the game: "this match"); The Charitable Kids (unk: Gift a nonland card you own from outside the game)

#### S7-31 (16 cards)

Nightmare Moon // Princess Luna (ptg: what a card's illustration shows: "in their art"); Alesha, Who Makes History (punk: Rulebreaker deckbuilding: trans characters, any basic lands); Acornelia, Fashionable Filcher (ulst: what a card's illustration shows: "in its art"); Assembled Ensemble (unf: what a card's illustration shows: "in its art"); Don't Try This at Home (unf: Hot source: fire or explosions in its art); Ignacio of Myra's Marvels (unf: what a card's illustration shows: "in its art"); Mobile Clone (unf: what a card's illustration shows: "pictured"); Park Map (unf: Land that doesn't have the same art); Photo Op (unf: what a card's illustration shows: "art of"); Our Market Research Shows That Players Like Really Long Card Names So We Made this Card to Have the Absolute Longest Card Name Ever Elemental (unh: Art rampage counts creatures in blocker's art; card name); Minnea, Planar Tourist (unk: Spells from chosen plane judged by name, art, flavor text); Garbage Elemental (ust: Art menace: blocked by creatures with two visible figures); Knight of the Kitchen Sink (ust: Protection from open mouth in artwork); Selfie Preservation (ust: what a card's illustration shows: "in its art"); Sly Spy (ust: what a card's illustration shows: "in its art"); Sly Spy (ust: what a card's illustration shows: "in its art")

#### S7-24 (21 cards)

Nerf War (h17: fractional or infinite numbers: "½"); Infinity Elemental (ulst: This creature has INFINITE POWER); Octo Opus (unf: Fold token in half, 1/2 power and toughness); Omniclown Colossus // Pie-roclasm (unf: fractional or infinite numbers: "π"); Urza's Fun House (unf: fractional or infinite numbers: "∞"); Assquatch (unh: fractional or infinite numbers: "½"); Bosom Buddy (unh: fractional or infinite numbers: "½"); Cheap Ass (unh: fractional or infinite numbers: "½"); City of Ass (unh: Add one and one-half mana); Flaccify (unh: fractional or infinite numbers: "½"); Fraction Jackson (unh: fractional or infinite numbers: "½"); Letter Bomb (unh: fractional or infinite numbers: "½"); Little Girl (unh: Half-mana cost and fractional stats); Mons's Goblin Waiters (unh: Adds {HR}, half a red mana); Mox Lotus (unh: fractional or infinite numbers: "∞"); Necro-Impotence (unh: fractional or infinite numbers: "½"); Sauté (unh: fractional or infinite numbers: "½"); Supersize (unh: fractional or infinite numbers: "½"); Wet Willie of the Damned (unh: fractional or infinite numbers: "½"); Xerex Squire (unk: Hypotenuse square root rounded up); Just Desserts (ust: fractional or infinite numbers: "π")

#### S7-21 (6 cards)

Captain (Rank) (ounk: Rank card); Chief Engineer (Rank) (ounk: Rank card); Chief Medical Officer (Rank) (ounk: Rank card); First Officer (Rank) (ounk: Rank card); Head of Security (Rank) (ounk: Rank card); Navigator (Rank) (ounk: Rank card)

#### S7-23 (8 cards)

Interplanar Brushwagg (cmb2: cross-mode references (interplanar battlefield, setting a scheme in motion): "Interplanar"); Syr Cadian, Knight Owl (ulst: Activate only from sunrise to sunset (day/night variant)); Agoraphobic Phyrexian (unk: Unknown event plane effects don't apply); Command From the Shadows (unk: Conspiracy; commanders face down and secret); Everyone's an Impostor (unk: Conspiracy started in the command zone); The Archenemy's Charm (unk: cross-mode references (interplanar battlefield, setting a scheme in motion): "scheme and set it"); The Weekly Princess (unk: day/night variant: stops being day or night on leaving); Tinfoil Helm (unk: Conspiracy in their command zone)

#### S7-22 (72 cards)

Witty Demon (cmb2: Starting library at least 13 cards over the minimum); You're in Command (cmb2: Target creature becomes your commander); Sol, Advocate Eternal (ph18: Legendary partner promotes the other commander); The Legend of Arena (ph18: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Champions of Archery // Join the Group (ph19: Put legendary creature into command zone as commander); Byode, Inverse Sun (ph21: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Svega, the Unconventional (ph22: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Wizard from Beyond (ph22: Background: Create a Character, can be your commander); Ormacar, Relic Wraith (ph23: Precious: two commanders if artifact); Ashiok, Genderfear (punk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Chandra, Pride of Avishkar (punk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Huatli, Inventor's Inspiration (punk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); King Kynaios of Meletis (punk: Commander alongside Tiro); King Tiro of Meletis (punk: You may have Tiro as your commander alongside Kynaios); Nissa, Pride of Zendikar (punk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Ral, Smitten with Order (punk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Saheeli, Poet's Muse (punk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Tomik, Devoted to Chaos (punk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "be your commander"); The Grand Calcutron (ulst: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); Aggressive Detective (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commanders have been revealed"); Auntie Flint (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Mono Eminence"); Barce, Friend Finder (unk: Partner-like commanders; dying legend replaces a commander); Clear, the Mind (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Spell commander"); Demon Detective (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commanders have been revealed"); Educated Detective (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commanders have been revealed"); Enolc, Perfect Clone (unk: Copy of your other partner commander; cast as commander copy); Gather, the Townsfolk (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Spell commander"); Groaaaaag, Hungry Monster (unk: Commander suspend from the command zone); Growing Detective (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commanders have been revealed"); Illuminating Detective (unk: Opponents reveal all of their commanders); Lava, Axe (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Spell commander"); Lorthos, Tentacled Terror (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Mono Eminence"); Mr. Wiggles, Helpful Butterfly (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Mono Eminence"); Mzed, Mercenary Leader (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Mono Eminence"); Rafi, Retro Racer (unk: Mana burn and combat damage uses the stack); Rampant, Growth (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Spell commander"); Ransack, the Lab (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Spell commander"); Shedding Snake (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commander tax"); Spice Rack (unk: Maximum Commander size is one); Taught by Bruce Tarl (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Commander enchantment"); Taught by Narset (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Commander enchantment"); Taught by Serra (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Commander enchantment"); Taught by Surrak (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Commander enchantment"); Taught by Vito (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Commander enchantment"); Tax Bolt (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commander tax"); Tax Draw (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commander tax"); Tax Hounds (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commander tax"); Tax Keeper (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commander tax"); Tax Sweeper (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "commander tax"); The Bear Force Pilot Runner (unk: Ready to run: two commanders); The Bus Runner (unk: Ready to run: two commanders if both have it); The Caffeinated Runner (unk: Ready to run: two commanders); The Countering Runner (unk: Ready to run two commanders; psychic damage loss at 20); The Dilu Horse (unk: Commanders have horsemanship; partner); The Gaming Explainer (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); The Generational Historian (unk: Choose a year; deck limited to cards released that year); The Goblin Sparring Grounds (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); The Good Gamers (unk: Give tokens unique names; damage counts as commander damage); The Gunky Runner (unk: shuffle Gunk cards with no mana cost into libraries; Ready to run); The Highland Runner (unk: Commanders stop being commanders; ready to run); The Keeper of Kaldra (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "as your companions"); The Knight of Land Drops (unk: Partner with Knight: any legendary Knight as partner); The Magical City, New (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your Commander"); The Milling Runner (unk: Ready to run: two commanders); The Multifaceted Phyrexian (unk: Fixed commander ninjutsu with commander tax); The Paradise Bird (unk: commander: deck can include any color identity); The Tale of Jimothy (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); The Vegetable Car (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); The Waffle Restaurant (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "can be your commander"); The Zassacre Zirl (unk: destroy commander; card stops being a commander); Theopholos, Order Acolyte (unk: Commander-rule variants (spell / enchantment / non-creature commanders, companions): "Mono Eminence"); Your Favorite Character (unk: Name a storyline character, choose types/colors as game begins)

#### S7-02 (61 cards)

Alesha's Arena (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Bagel Valley (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Cat Café (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Clash Me Outside (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Cola Bottling Plant (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Crime Scene (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Demo Tables (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Elvish Impersonation Contest (Phenomenon) (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Explore the Local Scene (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Flamekin Village Square (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Fleem-for-All (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Forbidden Peach Orchard (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Fractured Realities (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Georgia Technical Institute (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Goldengrave (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Grachtengordel (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Gravitational Capture (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Ikori-All-You-Can-Eat (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Jace's Bloomburrow (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Jace's Capenna (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Jace's Thuuuuunder Junction (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Jace's Zendikar (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Jalira's Showroom (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); LobbyCon (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Lorwyn Arena (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Multiversal Field Trip (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Mysterious Planet (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); National Museum (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Neon Graveyard (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); New Coopenna (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Omega-Level Threat (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Overstuffed Bicycle Rack (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Phoenix Nest (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Pizza Parlor (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Samut's Training Grounds (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Sandbox Black Market (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Secret Lair (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Serra's Jace's Realm (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Showdown of the Supers (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Strixhaven Rivalry (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Terminus, End of the Line (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); That's Enough Slices (ounk: a phenomenon not yet in planar_cards.txt (playtest)); The Big Aquarium (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); The Merch Booth (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Through the Wormhole (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Ultimate Team-Up (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Ureni's Lair (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Waffle Hovel (ounk: a plane not yet in planar_cards.txt (playtest / Secret Lair)); You Encounter a Beholder! (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Your Turn at the Merch Booth (ounk: a phenomenon not yet in planar_cards.txt (playtest)); Deceptive Divination (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Fblthp: Completely, Utterly, Totally Lost (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Finally! Left-Handed Magic Cards (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Happy Yargle Day! (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Imaginary Friends (Plane) (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Li'l Giri Saves the Day (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Math is for Blockers (Plane) (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Mycosynthwave (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); We Hope You Like Squirrels (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); sAnS mERcY (pssc: a plane not yet in planar_cards.txt (playtest / Secret Lair)); Personal Decoy (cmb2: a plane not yet in planar_cards.txt (playtest / Secret Lair))

