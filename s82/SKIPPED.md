# S82: the cards the batch workers skipped (umbrella #5458)

Planned 2026-11-30 from `plan/s82-batches.json` on `work/s82-batches` against origin/develop. Machine-readable twin: [skipped.json](skipped.json). The worker brief for one group is [SEAM_BRIEF.md](SEAM_BRIEF.md).

## How the list was made

- A planned card is skipped when its `oracle_id` appears in no file under `server/internal/cards/effects` on origin/develop (non-test files checked separately: no id is only in a test or a declared-skip list).
- Every row of the plan was considered except issues #5638–#5642 (still being built) and rows whose issue is closed (#5948 GAP with 132 unbuilt ids, #5607 8ED with 2, and the eleven Standard-set and RPR issues). Rows without `oracle_ids` all belong to closed issues.
- The reason for each card comes from the `## Skipped` section of its batch branch's commit message (`feat/s82-old-bNNN`), checked against the printed text in `all-cards.json.gz`.
- Every claimed missing seam was grepped on origin/develop. Nine of those claims (ten cards) were stale: the piece exists on develop now (#6221 X floor, #6240 defined X, b816 "tap enchanted land", #4684 blight cost, Oath of Druids' ChosenByTriggerActor, Inquisitor Eisenhorn's first-draw reveal, Rushing River's kicker targets), and #6231 added God-Eternal Kefnet's copy pieces. A scan of all 1,129 `feat/s82-*` branches found the other skipped ids written only on b006 and b584. Those cards are `buildable-now`.
- All `CR` numbers below were grepped from the pinned text (`cr.txt` on this branch, effective 2026-09-25). This session could not reach Scryfall, so no Gatherer rulings were read.

## Summary

- **144 skipped cards** across **42 open set issues**.
- **34 buildable now** with no engine change (17 of them are already written on two unmerged batch branches).
- **3 are not cards** (a token and two placeholder printings): drop them from the plan.
- **49 seam groups** cover the other 107 cards; 43 can start now, 6 wait on an owner decision (41 cards).
- Tiers of the seam groups: 31 × tier:2, 18 × tier:3. Sizes: 2 × L, 27 × M, 20 × S.

Cards per set issue:

| Issue | Set | Skipped | Buildable now |
|---|---|---|---|
| #5462 | Secret Lair Drop (SLD) | 19 | 10 |
| #5501 | Modern Horizons 2 (MH2) | 2 | 0 |
| #5502 | Strixhaven: School of Mages (STX) | 1 | 0 |
| #5504 | Commander 2021 (C21) | 2 | 0 |
| #5514 | Theros Beyond Death (THB) | 1 | 0 |
| #5517 | Commander 2019 (C19) | 4 | 1 |
| #5520 | War of the Spark (WAR) | 9 | 8 |
| #5540 | Conspiracy: Take the Crown (CN2) | 17 | 0 |
| #5547 | Battle for Zendikar (BFZ) | 1 | 0 |
| #5557 | Conspiracy (CNS) | 16 | 0 |
| #5560 | Commander 2013 (C13) | 1 | 0 |
| #5564 | Dragon's Maze (DGM) | 1 | 0 |
| #5565 | Gatecrash (GTC) | 1 | 1 |
| #5570 | Avacyn Restored (AVR) | 2 | 0 |
| #5573 | Magic 2012 (M12) | 1 | 0 |
| #5574 | Commander 2011 (CMD) | 1 | 0 |
| #5575 | New Phyrexia (NPH) | 1 | 0 |
| #5579 | Magic 2011 (M11) | 1 | 0 |
| #5588 | Shards of Alara (ALA) | 1 | 0 |
| #5590 | Eventide (EVE) | 1 | 1 |
| #5591 | Shadowmoor (SHM) | 4 | 0 |
| #5597 | Coldsnap (CSP) | 3 | 0 |
| #5601 | Saviors of Kamigawa (SOK) | 7 | 7 |
| #5602 | Betrayers of Kamigawa (BOK) | 1 | 0 |
| #5606 | Mirrodin (MRD) | 1 | 1 |
| #5611 | Judgment (JUD) | 3 | 0 |
| #5614 | Apocalypse (APC) | 1 | 0 |
| #5615 | Planeshift (PLS) | 2 | 0 |
| #5616 | Invasion (INV) | 1 | 1 |
| #5617 | Prophecy (PCY) | 1 | 0 |
| #5619 | Mercadian Masques (MMQ) | 3 | 0 |
| #5624 | Urza's Saga (USG) | 1 | 0 |
| #5626 | Exodus (EXO) | 2 | 0 |
| #5627 | Stronghold (STH) | 1 | 0 |
| #5628 | Tempest (TMP) | 2 | 0 |
| #5630 | Portal (POR) | 1 | 0 |
| #5631 | Visions (VIS) | 4 | 1 |
| #5633 | Mirage (MIR) | 2 | 0 |
| #5634 | Alliances (ALL) | 4 | 1 |
| #5635 | Homelands (HML) | 3 | 0 |
| #5636 | Ice Age (ICE) | 11 | 1 |
| #5637 | Fallen Empires (FEM) | 3 | 1 |

## Buildable now

One worker can take all of these on one branch (`feat/s82-seam-buildable-now`, same brief, no seam step), or the planner can cut them into ordinary OLD batches. The b006 and b584 files exist already: cherry-pick them, re-run the checks on today's develop, and fix drift.

| Card | Set | Issue | Why it was skipped / what it uses now |
|---|---|---|---|
| Koth of the Hammer | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Huatli, Radiant Champion | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Kaya, Ghost Assassin | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Nahiri, Storm of Stone | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Chandra, Flame's Catalyst | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Estrid, the Masked // Estrid, the Masked | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Tezzeret, Agent of Bolas | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Ashiok, Dream Render | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Jaya Ballard | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Ajani, Mentor of Heroes | SLD | #5462 | Built Full on feat/s82-old-b006 ("Cards built (all Full, no caveats)") but that branch was never rolled up into develop. |
| Soul Foundry | C19 | #5517 | Skipped for "X is the mana value of the exiled card"; #6240 landed it (effects.XIsTheManaValueOfTheExiledCard, defined_x_cost.go names Soul Foundry). |
| Heartwarming Redemption | WAR | #5520 | Batch 168 never ran (no feat/s82-old-b168 branch); every piece exists on develop. |
| Ignite the Beacon | WAR | #5520 | Batch 168 never ran (no feat/s82-old-b168 branch); every piece exists on develop. |
| Topple the Statue | WAR | #5520 | Batch 168 never ran (no feat/s82-old-b168 branch); every piece exists on develop. |
| God-Eternal Kefnet | WAR | #5520 | Batch 168 never ran (no feat/s82-old-b168 branch); every piece exists on develop. CopyAndCast CostLess/InHand were added for it (#6231); the first-draw reveal is Inquisitor Eisenhorn's shape; God-Eternal Oketra has the third-from-top return. |
| Jace's Ruse | WAR | #5520 | Batch 168 never ran (no feat/s82-old-b168 branch); every piece exists on develop. Search library and/or graveyard by name. |
| Nissa's Triumph | WAR | #5520 | Batch 168 never ran (no feat/s82-old-b168 branch); every piece exists on develop. Gideon's Triumph is the planeswalker-type precedent. |
| Soul Diviner | WAR | #5520 | Batch 168 never ran (no feat/s82-old-b168 branch); every piece exists on develop. CounterRemovalCost with From (Fain, the Broker) is "remove a counter from a permanent you control". |
| Jace's Triumph | WAR | #5520 | Batch 168 never ran (no feat/s82-old-b168 branch); every piece exists on develop. |
| Mind Grind | GTC | #5565 | Skipped for "X can't be 0" on a spell; #6221 landed Spec.XFloor (game/x_floor.go, Ertai's Meddling). |
| Hatchet Bully | EVE | #5590 | Skipped for "Put a -1/-1 counter on a creature you control" as a cost; that is exactly blight 1 (CR 701.68a), BlightN(1) in an activation cost (#4684), and develop has no blight event a printed counter could wrongly fire. |
| Jiwari, the Earth Aflame | SOK | #5601 | Built Full on feat/s82-old-b584 ("Skipped: None") but that branch was never rolled up into develop. |
| Shinen of Flight's Wings | SOK | #5601 | Built Full on feat/s82-old-b584 ("Skipped: None") but that branch was never rolled up into develop. |
| Shinen of Fear's Chill | SOK | #5601 | Built Full on feat/s82-old-b584 ("Skipped: None") but that branch was never rolled up into develop. |
| Ghost-Lit Stalker | SOK | #5601 | Built Full on feat/s82-old-b584 ("Skipped: None") but that branch was never rolled up into develop. |
| Ghost-Lit Nourisher | SOK | #5601 | Built Full on feat/s82-old-b584 ("Skipped: None") but that branch was never rolled up into develop. |
| Ghost-Lit Warder | SOK | #5601 | Built Full on feat/s82-old-b584 ("Skipped: None") but that branch was never rolled up into develop. |
| Shinen of Stars' Light | SOK | #5601 | Built Full on feat/s82-old-b584 ("Skipped: None") but that branch was never rolled up into develop. |
| Quicksilver Fountain | MRD | #5606 | Skipped for "target ... of their choice" chosen by the upkeep player; TargetSpec ChosenByTriggerActor (Oath of Druids / Oath of Mages) now does that, and ADR 0109 §2 counter-held land types exist. |
| Probe | INV | #5616 | Skipped for a target that exists only if kicked; Rushing River declares extra Targets on its kicker (effects.Kicker*.Targets), and CR 601.2c allows it. |
| Rowen | VIS | #5631 | Skipped for a reveal-as-drawn static; Inquisitor Eisenhorn ships the same first-draw reveal as one step (Full), Rowen is its mandatory form. |
| Wandering Mage | ALL | #5634 | Same cost as Hatchet Bully: BlightN(1) (#4684); its other two abilities are ordinary prevention shields. |
| Earthlore | ICE | #5636 | Skipped for "Tap enchanted land" as a cost; TargetSpec.IsTheSourcesHost landed with b816 (game/targets.go). |
| Tourach's Gate | FEM | #5637 | Skipped waiting on b816's "Tap enchanted <permanent>" cost; IsTheSourcesHost is now on develop. |

## Seam groups in suggested build order

Groups are independent unless a dependency is named. Order: small tier:2 seams that unlock cards with the least protocol work first, then tier:3, then the owner-decision groups once decided. Each group is one worker on `feat/s82-seam-<group>` (SEAM_BRIEF.md).

| # | Group | Seam | Tier | Size | Cards | Depends on | Owner decision |
|---|---|---|---|---|---|---|---|
| 1 | `mana-q-cost` | {Q} (untap this) in a mana ability's cost | tier:2 | S | 1 | — | no |
| 2 | `defined-cost-values` | defined (computed) costs: an {X} or a mana cost the text defines from the board | tier:2 | M | 4 | — | no |
| 3 | `discard-cost-forms` | more discard forms in a spell's additional or optional cost (at random, your whole hand, a creature card on a kicker) and reading the discarded card | tier:2 | M | 4 | — | no |
| 4 | `multiple-multikickers` | two independent repeatable optional costs on one spell | tier:2 | S | 1 | — | no |
| 5 | `cast-time-type-choice` | "As an additional cost to cast this spell, choose a creature type" | tier:2 | S | 1 | — | no |
| 6 | `total-power-tap-cost` | a non-Crew, non-Saddle "tap any number of creatures with total power N" activation cost | tier:2 | S | 1 | — | no |
| 7 | `nonmana-morph-cost` | a morph cost that is not mana, and "as this Aura is turned face up, you may attach it" | tier:2 | M | 1 | — | no |
| 8 | `ignore-effect-costs` | more costs and targets for the CR 116.2d "ignore this effect until end of turn" special action | tier:2 | M | 2 | — | no |
| 9 | `pay-unless-sacrificed-object` | the pay-unless answer records which permanent was sacrificed | tier:2 | S | 1 | — | no |
| 10 | `shared-type-target-pair` | a pair of targets that must share a permanent type | tier:2 | S | 1 | — | no |
| 11 | `retarget-to-players` | a change-the-target effect that only accepts a player as the new target | tier:2 | S | 1 | — | no |
| 12 | `per-player-shroud-waiver` | "can be the target of spells and abilities controlled by target player as though it didn't have shroud" | tier:2 | S | 1 | — | no |
| 13 | `trample-over-planeswalkers` | trample over planeswalkers | tier:2 | M | 1 | — | no |
| 14 | `forced-attack-on-you` | "During target player's next turn, creatures that player controls attack you if able" | tier:2 | S | 1 | — | no |
| 15 | `defending-player-referent` | an activated ability that reads "defending player" (multiplayer) | tier:2 | S | 1 | — | no |
| 16 | `lose-control-of-stolen` | a delayed trigger "when you lose control of <that object>" created by a control-change effect | tier:2 | S | 1 | — | no |
| 17 | `opponent-takes-control-choice` | "an opponent may gain control of a creature you control of their choice" after "sacrifice two Swamps. If you can't" | tier:2 | M | 1 | — | no |
| 18 | `exile-cost-any-graveyard` | an activation cost that exiles cards from a single graveyard of any player | tier:2 | S | 1 | — | no |
| 19 | `face-down-exile-looker` | cards exiled face down that the player who exiled them may look at, regardless of who later controls the source | tier:2 | S | 1 | — | no |
| 20 | `mandatory-resolution-cast` | "casts it without paying its mana cost if able" (a resolution-time cast the player cannot decline) | tier:2 | M | 2 | — | no |
| 21 | `entry-choice-from-exile` | an as-enters choice of cards in exile ("put two cards your opponents own from exile into their owners' graveyards") | tier:2 | M | 1 | — | no |
| 22 | `subset-picks` | a pick restricted to the cards just drawn, and a random exile from looked-at cards | tier:2 | S | 2 | — | no |
| 23 | `graveyard-order-prompt` | the player orders their graveyard as they choose | tier:2 | S | 1 | — | no |
| 24 | `hidden-pile-split` | a pile split where both piles stay face down | tier:2 | S | 1 | — | no |
| 25 | `restricted-trigger-mana` | a mana trigger that may add mana carrying a spend restriction | tier:2 | S | 1 | — | no |
| 26 | `name-multiset-search` | a library search whose picks are limited by a multiset of names (one per chosen permanent / creature you control) | tier:2 | M | 2 | — | no |
| 27 | `repeat-loop-prompts` | repeatable sacrifice-or-pay chains ("You may repeat this process any number of times", "for each 1 life you lost") | tier:2 | M | 2 | — | no |
| 28 | `restriction-bit-space` | a new restriction for "Players can't pay life or sacrifice creatures to cast spells or activate abilities" | tier:2 | S | 1 | — | no |
| 29 | `since-last-upkeep-history` | a per-creature "attacked or blocked since your last upkeep" record | tier:2 | S | 1 | — | no |
| 30 | `while-source-tapped-hold` | a hold "for as long as this remains tapped" that also places counters each draw step and cleans them up when the source untaps or leaves | tier:2 | M | 1 | — | no |
| 31 | `player-coolness-tally` | a per-player "coolness" percentage | tier:2 | S | 1 | — | no |
| 32 | `mana-for-another-player` | a mana ability whose mana goes to a chosen player | tier:3 | M | 2 | — | no |
| 33 | `x-sized-cost-components` | cost components whose size is X (sacrifice X, exile X cards, exile a card with mana value X) | tier:3 | M | 3 | — | no |
| 34 | `optional-variable-extra-cost` | a static that gives your creature spells an optional "pay any amount of mana" additional cost, carried to entry counters | tier:3 | M | 1 | — | no |
| 35 | `variable-target-counts` | a target count defined by text other than the announced X (twice X, counters removed, a count fixed by an earlier target) | tier:3 | M | 3 | — | no |
| 36 | `linked-exile-copy-vehicle` | imprint "as this enters, exile a creature card from a graveyard" and "becomes a copy of the exiled card until end of turn, except it's a Vehicle artifact" | tier:3 | M | 1 | — | no |
| 37 | `exiled-card-grants` | triggered abilities granted to a card in exile with a counter clock, and a cast permission that costs less | tier:3 | M | 1 | — | no |
| 38 | `exile-with-counter-keywords` | a die-replacement that exiles with a counter, and a static that reads keywords off exiled cards with that counter | tier:3 | M | 1 | — | no |
| 39 | `play-permission-shapes` | ADR 0066 play permissions: this-turn over counter-marked exiled cards, while-on-top-of-library, and a once-each-turn budget | tier:3 | M | 3 | — | no |
| 40 | `draw-replacement-bodies` | draw replacements whose body draws, reveals, or takes from a linked pile | tier:3 | M | 3 | — | no |
| 41 | `budgeted-damage-shields` | prevention and replacement shields with an amount budget: any source, aggregated across recipients, redirect the prevented amount, per-point counter spending | tier:3 | L | 4 | — | no |
| 42 | `mana-color-replacement` | until end of turn, mana you would add as coloured is added as white, and white is spendable as any colour | tier:3 | M | 1 | — | no |
| 43 | `rhystic-mana-ability` | a mana ability with an "unless any player pays {1}" offer | tier:3 | M | 1 | — | no |
| 44 | `multi-player-slot-choices` | each player chooses one permanent (or card) per category, from their own or another player's board, then the choices resolve together | tier:3 | M | 4 | — | **yes** |
| 45 | `conspiracy-draft-text` | Conspiracy draft-time text: actions taken and values noted during a draft, carried into the game | tier:3 | L | 27 | — | **yes** |
| 46 | `conspiracy-pregame-rules` | conspiracies that change deck construction or the opening hand | tier:3 | M | 5 | — | **yes** |
| 47 | `random-card-name` | choose a random nonland Magic card name and cast a copy of a spell with that name | tier:3 | M | 1 | — | **yes** |
| 48 | `physical-card-properties` | text that reads a card's artwork or physical object (a smile in the art, a tail, a toy with wings or a horn, staring down a creature) | tier:3 | M | 3 | — | **yes** |
| 49 | `ante-exchange-ownership` | ante text plus exchanging ownership of two permanents | tier:3 | M | 1 | — | **yes** |

### 1. `mana-q-cost`

**Seam:** {Q} (untap this) in a mana ability's cost. **Tier:** tier:2. **Size:** S.

**Design sketch.** The non-mana {Q} cost already exists in game/activated.go; give ManaAbilityCost the same component. The auto-tapper must not plan a {Q} mana ability (it would have to be tapped first). Additive field; snapshot unaffected.

**Engine files to touch:**
- server/internal/game/activated.go (ManaAbilityCost / ManaAbilityShape: add an Untap component next to Tap)
- game mana-ability activation + auto-tapper (never auto-pay {Q})
- server/internal/protocol/view.go (cost text)
- server/internal/cards/effects (a ManaUntapCost() builder)

**CR:** 107.6, 605.1a, 605.3b.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Pili-Pala | SHM | #5591 | "{2}, {Q}: Add one mana of any color": ManaAbilityCost has no {Q} component. |

### 2. `defined-cost-values`

**Seam:** defined (computed) costs: an {X} or a mana cost the text defines from the board. **Tier:** tier:2. **Size:** M.

**Design sketch.** #6240 priced "X is the mana value of the exiled card" without asking for X. Generalise it: Chromatic Armor (X = sleight counters on this), Bargaining Table (X = cards in the hand of an opponent the activator names as they activate), Merseine (pay the enchanted creature's mana cost, read at announce), Spoils of War (X must equal the artifact/creature count in ONE opponent's graveyard as you cast it: the allowed X values are the per-opponent counts). Data only, additive.

**Engine files to touch:**
- server/internal/game/activated.go + server/internal/cards/effects/defined_x_cost.go (extend AbilityCost.ManaValueOfExiledWith into a small enum of defined-X sources: counters on the source, cards in a chosen opponent's hand, the host's mana cost)
- server/internal/game/x_ceiling.go / x_floor.go (an exact-X set for a spell: Spoils of War)
- server/internal/protocol/view.go (x_max/x_min or a fixed price)
- client X picker (fixed or listed values)

**CR:** 107.3c, 107.3a, 601.2f.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Bargaining Table | MMQ | #5619 | "{X}, {T}: Draw a card. X is the number of cards in an opponent's hand": X defined by the board. |
| Chromatic Armor | ICE | #5636 | "{X}: ... X is the number of sleight counters on this Aura": X defined by counters, not announced. |
| Spoils of War | ICE | #5636 | "X is the number of artifact and/or creature cards in an opponent's graveyard as you cast this spell": exact X, no seam for an allowed-values set. |
| Merseine | FEM | #5637 | "Pay enchanted creature's mana cost: Remove a net counter": a cost read off the host. |

### 3. `discard-cost-forms`

**Seam:** more discard forms in a spell's additional or optional cost (at random, your whole hand, a creature card on a kicker) and reading the discarded card. **Tier:** tier:2. **Size:** M.

**Design sketch.** Abilities already have DiscardAtRandom and DiscardYourHand() (#1600); give spells the same. Sonic Burst (discard at random, mandatory), Flowstone Flood (buyback: pay 3 life and discard at random), Kaervek's Spite (sacrifice all permanents, #2097, plus discard your hand), Dralnu's Pet (kicker {2}{B} + discard a creature card; X = its mana value as the creature enters).

**Engine files to touch:**
- server/internal/game/additional_cost.go (DiscardAtRandom, DiscardHand on AdditionalCost; lift the Register refusal of DiscardCreature on an optional cost)
- cast validate/pay path (random discard is paid last, CR 601.2h)
- protocol view + client cast-cost modal (no picker for random or whole hand)
- server/internal/cards/effects (builders; ctx read of the discarded card's LKI for Dralnu's Pet)

**CR:** 601.2b, 601.2h, 701.9b, 702.27a, 702.33a, 118.3.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Dralnu's Pet | PLS | #5615 | "Kicker—{2}{B}, Discard a creature card ... X is the discarded card's mana value": Register refuses DiscardCreature on an optional cost. |
| Sonic Burst | EXO | #5626 | "As an additional cost ... discard a card at random": spells have no random-discard cost. |
| Flowstone Flood | EXO | #5626 | "Buyback—Pay 3 life, Discard a card at random": same. |
| Kaervek's Spite | VIS | #5631 | "sacrifice all permanents you control and discard your hand": SacrificeAll exists (#2097), "discard your hand" exists only on abilities (#1600). |

### 4. `multiple-multikickers`

**Seam:** two independent repeatable optional costs on one spell. **Tier:** tier:2. **Size:** S.

**Design sketch.** Primitive Justice: {1}{R} and/or {1}{G} any number of times; each payment adds a target artifact, and each {1}{G} also gains 1 life. CountedByKicks must read a per-key count.

**Engine files to touch:**
- server/internal/cards/effects/registry.go (allow several Repeat optional costs with distinct keys)
- server/internal/game/additional_cost.go + cast path (per-key repeat counts)
- protocol view + client (one counter per cost)

**CR:** 702.33c, 702.33d, 601.2c.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Primitive Justice | ALL | #5634 | "you may pay {1}{R} and/or {1}{G} any number of times": Register refuses two optional costs on the multikicker key. |

### 5. `cast-time-type-choice`

**Seam:** "As an additional cost to cast this spell, choose a creature type". **Tier:** tier:2. **Size:** S.

**Design sketch.** Caller of the Hunt. The choice is made while casting, so it is a cast param, not the as-enters prompt; the resolved permanent reads it for its characteristic-defining P/T.

**Engine files to touch:**
- server/internal/game/additional_cost.go (ChooseCreatureType)
- cast_spell params + protocol view + client cast modal (type picker)
- the permanent keeps the chosen type (same store the as-enters type choice uses)

**CR:** 601.2b, 205.3m.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Caller of the Hunt | MMQ | #5619 | "As an additional cost to cast this spell, choose a creature type": no cast-time type choice. |

### 6. `total-power-tap-cost`

**Seam:** a non-Crew, non-Saddle "tap any number of creatures with total power N" activation cost. **Tier:** tier:2. **Size:** S.

**Design sketch.** Mossbridge Troll. Same walk as crew/saddle, but no saddle event and no saddled state.

**Engine files to touch:**
- server/internal/game/activated.go (generalise AbilityCost.Saddle into TapTotalPower with a flag that records saddlers only for Saddle)
- protocol view + client cost modal label

**CR:** 702.122a, 118.3.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Mossbridge Troll | SHM | #5591 | "Tap any number of untapped creatures ... with total power 10 or greater": only Saddle sums power, and it emits saddle events. |

### 7. `nonmana-morph-cost`

**Seam:** a morph cost that is not mana, and "as this Aura is turned face up, you may attach it". **Tier:** tier:2. **Size:** M.

**Design sketch.** Gift of Doom: Morph—Sacrifice another creature. Reuse the AbilityCost sacrifice picker for the face-up special action.

**Engine files to touch:**
- server/internal/game/face_down.go (FaceUpCost: a cost struct, not a mana string; sacrifice-another-creature first)
- turn-face-up special action params + protocol view + client
- an as-turned-face-up attach replacement

**CR:** 702.37a, 702.37e, 708.8.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Gift of Doom | C19 | #5517 | "Morph—Sacrifice another creature" and "As this Aura is turned face up, you may attach it": FaceUpCost is a mana string. |

### 8. `ignore-effect-costs`

**Seam:** more costs and targets for the CR 116.2d "ignore this effect until end of turn" special action. **Tier:** tier:2. **Size:** M.

**Design sketch.** Lost in Thought (exile three cards from your graveyard) and Volrath's Curse (sacrifice a permanent). CR 116.2d settles the b764 question: it is a special action taken any time the player has priority, not an activated ability.

**Engine files to touch:**
- server/internal/game/ignore_effect.go (cost: exile N cards from your graveyard; cost: sacrifice a permanent; an Aura's restriction on the enchanted creature as the ignorable effect, Applies = that creature's controller)
- protocol ignorable_effects.go + client special-action row

**CR:** 116.2d.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Lost in Thought | JUD | #5611 | "Its controller may exile three cards from their graveyard ... to ignore this effect": the ignore action takes only sacrifice or mana and only switches off cast/land gates. |
| Volrath's Curse | TMP | #5628 | "may sacrifice a permanent ... to ignore this effect until end of turn": CR 116.2d makes it a special action; the ignorable effect is an Aura's creature restriction. |

### 9. `pay-unless-sacrificed-object`

**Seam:** the pay-unless answer records which permanent was sacrificed. **Tier:** tier:2. **Size:** S.

**Design sketch.** Gargantuan Gorilla: "If you sacrifice a snow Forest this way, this creature gains trample". Additive field on a snapshot-visible struct: re-record the shape.

**Engine files to touch:**
- server/internal/game/pay_unless_keyed.go (PayUnlessAnswer.Sacrificed []ObjectRef, LKI)
- effects ctx read

**CR:** 118.12, 608.2h.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Gargantuan Gorilla | ALL | #5634 | "If you sacrifice a snow Forest this way": PayUnlessAnswer does not say which permanent was sacrificed. |

### 10. `shared-type-target-pair`

**Seam:** a pair of targets that must share a permanent type. **Tier:** tier:2. **Size:** S.

**Design sketch.** Role Reversal. Exchange of control already exists (701.12b); only the pairwise legality is new.

**Engine files to touch:**
- server/internal/game/targets.go (a pairwise set rule, checked at announce, on the resolution re-check and by the enumerator)
- client picker filters the second pick

**CR:** 601.2c, 701.12a, 701.12b.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Role Reversal | WAR | #5520 | "two target permanents that share a permanent type": no pairwise target rule. |

### 11. `retarget-to-players`

**Seam:** a change-the-target effect that only accepts a player as the new target. **Tier:** tier:2. **Size:** S.

**Design sketch.** Rebound.

**Engine files to touch:**
- server/internal/game/retarget.go (RetargetOffer.OnlyPlayers + "spell that targets only a player" target predicate)
- snapshot: additive field

**CR:** 115.7.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Rebound | STH | #5627 | "The new target must be a player": the retarget offer cannot be limited to players. |

### 12. `per-player-shroud-waiver`

**Seam:** "can be the target of spells and abilities controlled by target player as though it didn't have shroud". **Tier:** tier:2. **Size:** S.

**Design sketch.** Autumn Willow.

**Engine files to touch:**
- server/internal/game/hexproof_bypass.go (extend the per-player waiver to shroud, scoped to the named player, until end of turn)

**CR:** 702.18a, 115.4.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Autumn Willow | HML | #5635 | "as though it didn't have shroud" for one player: only hexproof has a waiver. |

### 13. `trample-over-planeswalkers`

**Seam:** trample over planeswalkers. **Tier:** tier:2. **Size:** M.

**Design sketch.** Thrasta, Tempest's Roar. The rest of the card (cost less per other spell this turn, hexproof while it entered this turn) is on develop.

**Engine files to touch:**
- server/internal/game/keywords.go (keyword)
- game combat damage assignment (mutations.go and the assignment prompt: excess past the planeswalker to its controller)

**CR:** 702.19c, 702.19e.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Thrasta, Tempest's Roar | MH2 | #5501 | "Trample over planeswalkers": no such keyword or damage-assignment variant. |

### 14. `forced-attack-on-you`

**Seam:** "During target player's next turn, creatures that player controls attack you if able". **Tier:** tier:2. **Size:** S.

**Design sketch.** Taunt.

**Engine files to touch:**
- server/internal/game/attack_requirements.go (a requirement scoped to a player's creatures, including later ones, naming the required defender, for that player's next turn)

**CR:** 508.1d, 802.2.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Taunt | POR | #5630 | "During target player's next turn, creatures that player controls attack you if able": no player-scoped attack requirement naming a defender. |

### 15. `defending-player-referent`

**Seam:** an activated ability that reads "defending player" (multiplayer). **Tier:** tier:2. **Size:** S.

**Design sketch.** Kjeldoran Guard: "only if defending player controls no snow lands". CR 802.2a settles it: the controller of the ability chooses one defending player, so the ability may be activated when at least one defending player controls no snow lands. The delayed "when that creature leaves the battlefield this turn, sacrifice this" exists.

**Engine files to touch:**
- server/internal/game activation condition reading the current combat's defending players
- server/internal/cards/effects condition builder

**CR:** 802.2a, 506.2.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Kjeldoran Guard | ICE | #5636 | "only if defending player controls no snow lands": the b835 worker asked who that is in multiplayer; CR 802.2a answers it (the controller chooses one). |

### 16. `lose-control-of-stolen`

**Seam:** a delayed trigger "when you lose control of <that object>" created by a control-change effect. **Tier:** tier:2. **Size:** S.

**Design sketch.** Magus of the Unseen.

**Engine files to touch:**
- server/internal/cards/effects/triggers_common.go (generalise WhenYouLoseControlOfThis to a delayed trigger naming an object)
- game delayed triggers

**CR:** 603.7, 603.7a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Magus of the Unseen | ICE | #5636 | "When you lose control of the artifact, tap it": only WhenYouLoseControlOfThis (the source) exists. |

### 17. `opponent-takes-control-choice`

**Seam:** "an opponent may gain control of a creature you control of their choice" after "sacrifice two Swamps. If you can't". **Tier:** tier:2. **Size:** M.

**Design sketch.** Infernal Denizen. "If you can't" = you control fewer than two Swamps (CR 118.12: you can't sacrifice two). The opponent is chosen by the controller (ChoosePlayer, #929), then that opponent picks the creature. Uses existing prompts; needs the "can't" branch and the three-step chain.

**Engine files to touch:**
- server/internal/cards/effects (ChoosePlayer among opponents, then that opponent's pick of your creature, then a control effect lasting while the source is on the battlefield)

**CR:** 118.12, 101.4, 611.2b.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Infernal Denizen | ICE | #5636 | "sacrifice two Swamps. If you can't, ... an opponent may gain control of a creature you control of their choice": a three-prompt chain not built. |

### 18. `exile-cost-any-graveyard`

**Seam:** an activation cost that exiles cards from a single graveyard of any player. **Tier:** tier:2. **Size:** S.

**Design sketch.** Night Soil.

**Engine files to touch:**
- server/internal/game ExileCost (From: any graveyard, SameGraveyard)
- protocol view + client exile picker

**CR:** 601.2h, 118.3.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Night Soil | C13 | #5560 | "Exile two creature cards from a single graveyard": ExileCost reads only the activator's graveyard. |

### 19. `face-down-exile-looker`

**Seam:** cards exiled face down that the player who exiled them may look at, regardless of who later controls the source. **Tier:** tier:2. **Size:** S.

**Design sketch.** Jester's Scepter.

**Engine files to touch:**
- server/internal/game face-down exile (record the looker on each card at exile; FaceDownHidden reads it)
- protocol redaction

**CR:** 406.3, 607.2a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Jester's Scepter | CSP | #5597 | "You may look at those cards for as long as they remain exiled": the look follows the source's controller, not the player who exiled them. |

### 20. `mandatory-resolution-cast`

**Seam:** "casts it without paying its mana cost if able" (a resolution-time cast the player cannot decline). **Tier:** tier:2. **Size:** M.

**Design sketch.** Omen Machine (also "Players can't draw cards"; check that half exists) and Wild Evocation.

**Engine files to touch:**
- server/internal/game resolution_cast prompt (a Must flag: no decline while a legal cast exists)
- protocol + client prompt wording (no decline button)

**CR:** 608.2g, 118.8c, 601.3.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Omen Machine | NPH | #5575 | "the player casts it without paying its mana cost if able": the resolution_cast prompt can always be declined. |
| Wild Evocation | M11 | #5579 | Same mandatory cast; the random reveal and land half are on develop. |

### 21. `entry-choice-from-exile`

**Seam:** an as-enters choice of cards in exile ("put two cards your opponents own from exile into their owners' graveyards"). **Tier:** tier:2. **Size:** M.

**Design sketch.** Ulamog's Despoiler. Touches entry_card_choice.go like `linked-exile-copy-vehicle`; the two are independent, but the second to land rebases on the first.

**Engine files to touch:**
- server/internal/game/entry_card_choice.go (ADR 0170: an exile-zone action)
- protocol + client picker

**CR:** 614.12, 406.1.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Ulamog's Despoiler | BFZ | #5547 | "As this creature enters, you may put two cards your opponents own from exile into their owners' graveyards": EntryCardChoice has hand and battlefield actions only. |

### 22. `subset-picks`

**Seam:** a pick restricted to the cards just drawn, and a random exile from looked-at cards. **Tier:** tier:2. **Size:** S.

**Design sketch.** Krovikan Sorcerer, Orcish Librarian.

**Engine files to touch:**
- server/internal/game DiscardPrompt (restrict to named card ids)
- random subset from a looked-at set, then the top-of-library order prompt

**CR:** 121.2, 701.9a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Krovikan Sorcerer | ICE | #5636 | "Draw two cards, then discard one of them": DiscardPrompt cannot be limited to the drawn cards. |
| Orcish Librarian | ICE | #5636 | "Look at the top eight ... Exile four of them at random, then put the rest on top in any order": no random exile among looked-at cards. |

### 23. `graveyard-order-prompt`

**Seam:** the player orders their graveyard as they choose. **Tier:** tier:2. **Size:** S.

**Design sketch.** Fossil Find.

**Engine files to touch:**
- server/internal/game/graveyard_order.go (ReorderGraveyardForEffect exists; add a PendingChoice kind that asks for the order)
- protocol + client order picker (reuse the library-order picker)

**CR:** 400.5, 404.1.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Fossil Find | SHM | #5591 | "then reorder your graveyard as you choose": no prompt to choose a graveyard order. |

### 24. `hidden-pile-split`

**Seam:** a pile split where both piles stay face down. **Tier:** tier:2. **Size:** S.

**Design sketch.** Phyrexian Portal.

**Engine files to touch:**
- server/internal/game/pile_split_keyed.go (a both-hidden mode)
- redaction + client

**CR:** 700.3, 701.24a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Phyrexian Portal | ALL | #5634 | "separates them into two face-down piles": PileSplit always shows a pile. |

### 25. `restricted-trigger-mana`

**Seam:** a mana trigger that may add mana carrying a spend restriction. **Tier:** tier:2. **Size:** S.

**Design sketch.** Snowfall ("Spend this mana only to pay cumulative upkeep costs").

**Engine files to touch:**
- server/internal/game/mana_restriction.go + ManaTrigger (stamp Restrictions on the added mana; a may-prompt in a triggered mana ability; the auto-tapper must not count restricted mana for a cast)

**CR:** 605.1a, 106.4.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Snowfall | ICE | #5636 | "may add an additional {U} ... Spend this mana only to pay cumulative upkeep costs": ManaTrigger cannot stamp a restriction. |

### 26. `name-multiset-search`

**Seam:** a library search whose picks are limited by a multiset of names (one per chosen permanent / creature you control). **Tier:** tier:2. **Size:** M.

**Design sketch.** Doubling Chant, Clarion Ultimatum (choose five permanents you control; enter tapped).

**Engine files to touch:**
- server/internal/game search rules (SearchRule carrying a name multiset; one simultaneous entry)

**CR:** 701.23a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Doubling Chant | M12 | #5573 | "search ... for a creature card with the same name as that creature" per creature: SearchRule cannot carry a name multiset. |
| Clarion Ultimatum | ALA | #5588 | Five chosen permanents' names as a multiset, all put onto the battlefield tapped at once: same. |

### 27. `repeat-loop-prompts`

**Seam:** repeatable sacrifice-or-pay chains ("You may repeat this process any number of times", "for each 1 life you lost"). **Tier:** tier:2. **Size:** M.

**Design sketch.** Forbidden Ritual, Oath of Lim-Dûl.

**Engine files to touch:**
- server/internal/cards/effects keyed continuations (a loop that asks the controller again, then the opponent's three-way answer)

**CR:** 118.12, 609.3.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Forbidden Ritual | VIS | #5631 | "You may repeat this process any number of times": no keyed repeat loop of sacrifice and punisher prompts. |
| Oath of Lim-Dûl | ICE | #5636 | "for each 1 life you lost, sacrifice a permanent ... unless you discard a card": a repeated per-point prompt. |

### 28. `restriction-bit-space`

**Seam:** a new restriction for "Players can't pay life or sacrifice creatures to cast spells or activate abilities". **Tier:** tier:2. **Size:** S.

**Design sketch.** Angel of Jubilation. Retyping ExtraRestrictions would be a snapshot bump (#522); add a new field instead.

**Engine files to touch:**
- server/internal/game/restrictions.go (ExtraRestriction is a full uint8: add an additive field or a third set, never retype it)
- cast and activation gates (#6167's shape, narrowed to creatures)

**CR:** 601.2h, 118.3.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Angel of Jubilation | AVR | #5570 | "Players can't pay life or sacrifice creatures to cast spells or activate abilities": ExtraRestriction uint8 is full. |

### 29. `since-last-upkeep-history`

**Seam:** a per-creature "attacked or blocked since your last upkeep" record. **Tier:** tier:2. **Size:** S.

**Design sketch.** Shape of the Wiitigo.

**Engine files to touch:**
- server/internal/game (per-creature record stamped on attack/block, reset at the reading player's upkeep; spans other players' turns)

**CR:** 603.4, 400.7.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Shape of the Wiitigo | CSP | #5597 | "if it attacked or blocked since your last upkeep": attacks and blocks are kept for the current turn only. |

### 30. `while-source-tapped-hold`

**Seam:** a hold "for as long as this remains tapped" that also places counters each draw step and cleans them up when the source untaps or leaves. **Tier:** tier:2. **Size:** M.

**Design sketch.** Giant Oyster ("You may choose not to untap" exists).

**Engine files to touch:**
- server/internal/game (ADR 0109 §3 remains-tapped duration exists; add the recurring counter and the leave/untap cleanup trigger)

**CR:** 611.2b, 603.7.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Giant Oyster | HML | #5635 | "For as long as this creature remains tapped ... put a -1/-1 counter ... remove all -1/-1 counters" when it leaves or untaps. |

### 31. `player-coolness-tally`

**Seam:** a per-player "coolness" percentage. **Tier:** tier:2. **Size:** S.

**Design sketch.** Rainbow Dash. Model coolness as a per-player tally (it is not a counter, so nothing that moves counters may touch it); +20 per attacking creature with flying and/or haste, the mana ability checks >= 100.

**Engine files to touch:**
- server/internal/game player counters (a coolness value per player, reset by the card)
- protocol + client display on the player panel

**CR:** 122.1.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Rainbow Dash | SLD | #5462 | "you get 20% cooler" / "If you're at least 100% cool": no per-player coolness value or display. |

### 32. `mana-for-another-player`

**Seam:** a mana ability whose mana goes to a chosen player. **Tier:** tier:3. **Size:** M.

**Design sketch.** A mana ability still resolves at once with no stack (CR 605.3b), so the player is chosen as part of activation, carried on the activation params, and the mana is added to that player's pool. The auto-tapper only uses it when the recipient is the activator. Untapping in other players' untap steps (Victory Chimes) is Spec.UntapStep (#74).

**Engine files to touch:**
- server/internal/game/activated.go + mana pool code (ManaAbilityShape.Recipient: controller | chosen player)
- actions / protocol ActivateManaAbility params (a recipient player id, validated at activation)
- client mana-ability activation (player picker)
- aiseat legal enumerator

**CR:** 605.1a, 605.3b, 106.4.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Victory Chimes | C21 | #5504 | "{T}: A player of your choice adds {C}": a mana ability can only add to its controller. |
| Valleymaker | SHM | #5591 | "{T}, Sacrifice a Forest: Choose a player. That player adds {G}{G}{G}": same. |

### 33. `x-sized-cost-components`

**Seam:** cost components whose size is X (sacrifice X, exile X cards, exile a card with mana value X). **Tier:** tier:3. **Size:** M.

**Design sketch.** Flashback costs that print X (Firecat Blitz: sacrifice X Mountains; Flash of Insight: exile X blue cards, never itself) and an activation cost "exile an artifact card with mana value X from your graveyard" (Osgir). X is announced (CR 107.3a), then the picker demands exactly X objects / an object of mana value X.

**Engine files to touch:**
- server/internal/game/additional_cost.go (alternative-cost SacrificeX / ExileX components; Register currently refuses a variable sacrifice in an alternative cost)
- server/internal/game/exile_cost.go (ExileCost.ManaValueIsX)
- protocol view + client cast/activation cost modal (pickers sized by the announced X)
- aiseat legal enumerator

**CR:** 107.3a, 601.2b, 601.2h, 702.34a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Osgir, the Reconstructor | C21 | #5504 | "{X}, {T}, Exile an artifact card with mana value X from your graveyard": ExileCost has no X-aware match. |
| Firecat Blitz | JUD | #5611 | "Flashback—{R}{R}, Sacrifice X Mountains": Register refuses a variable sacrifice in an alternative cost. |
| Flash of Insight | JUD | #5611 | "Flashback—{1}{U}, Exile X blue cards from your graveyard": variable exile in an alternative cost. |

### 34. `optional-variable-extra-cost`

**Seam:** a static that gives your creature spells an optional "pay any amount of mana" additional cost, carried to entry counters. **Tier:** tier:3. **Size:** M.

**Design sketch.** Chorus of the Conclave. The additional cost is granted while Chorus is on the battlefield; the amount is announced (CR 601.2b) and becomes that many +1/+1 counters as the creature enters.

**Engine files to touch:**
- server/internal/game/additional_cost.go + Spec.GrantedAlternativeCosts sibling (GrantedAdditionalCosts)
- cast path (amount announce, paid with the spell)
- entry counters from the paid amount
- protocol view + client cast modal (amount input)

**CR:** 118.8, 601.2b, 601.2f, 614.12.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Chorus of the Conclave | CMD | #5574 | "As an additional cost to cast creature spells, you may pay any amount of mana": no granted variable additional cost. |

### 35. `variable-target-counts`

**Seam:** a target count defined by text other than the announced X (twice X, counters removed, a count fixed by an earlier target). **Tier:** tier:3. **Size:** M.

**Design sketch.** Erebos's Intervention (up to twice X), Waxmane Baku (tap X targets, X = ki counters removed as a cost), Reap (up to X, X = black permanents the targeted opponent controls as you cast).

**Engine files to touch:**
- server/internal/game/targets.go (TargetSpec.CountFromX with a factor; CountFromCountersRemoved; MaxFrom evaluated after an earlier clause is chosen)
- cast/activation announce order (CR 601.2c: the number of targets is fixed before they are chosen)
- protocol view + client target picker (ceiling recomputed per clause)

**CR:** 601.2c, 107.3a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Erebos's Intervention | THB | #5514 | "Exile up to twice X target cards": CountFromX has no factor. |
| Waxmane Baku | BOK | #5602 | "Remove X ki counters: Tap X target creatures": no target count from counters removed. |
| Reap | TMP | #5628 | "up to X target cards ..., where X is the number of black permanents target opponent controls": a ceiling bound to an earlier target. |

### 36. `linked-exile-copy-vehicle`

**Seam:** imprint "as this enters, exile a creature card from a graveyard" and "becomes a copy of the exiled card until end of turn, except it's a Vehicle artifact". **Tier:** tier:3. **Size:** M.

**Design sketch.** Dermotaxi. Shares entry_card_choice.go with `entry-choice-from-exile`. Crew-like cost "Tap two untapped creatures you control" exists (TapCreatures).

**Engine files to touch:**
- server/internal/game/entry_card_choice.go (a pick-from-any-graveyard-and-exile-linked action)
- copy effect with exceptions (Adding a copy effect, docs/adding-cards.md)
- protocol + client entry-choice picker

**CR:** 614.12, 607.2a, 707.9, 406.6.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Dermotaxi | MH2 | #5501 | "As this Vehicle enters, exile a creature card from a graveyard" + "becomes a copy of the exiled card": no pick-and-link exile as-enters. |

### 37. `exiled-card-grants`

**Seam:** triggered abilities granted to a card in exile with a counter clock, and a cast permission that costs less. **Tier:** tier:3. **Size:** M.

**Design sketch.** Uvilda, Dean of Perfection // Nassari, Dean of Expression (Nassari's face is buildable; the MDFC ships whole).

**Engine files to touch:**
- server/internal/game (abilities granted to an exiled card that function in exile, like suspend's)
- cast permission with a cost reduction

**CR:** 702.62a, 113.6, 601.2f.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Uvilda, Dean of Perfection // Nassari, Dean of Expression | STX | #5502 | Uvilda grants upkeep and last-counter triggers to a card in exile with a {4}-less cast; no such grant. |

### 38. `exile-with-counter-keywords`

**Seam:** a die-replacement that exiles with a counter, and a static that reads keywords off exiled cards with that counter. **Tier:** tier:3. **Size:** M.

**Design sketch.** Rayami, First of the Fallen.

**Engine files to touch:**
- server/internal/game/effect_api.go / mutations.go (the exile-with-counter replacement exists for Dauthi Voidwalker: widen it to "nontoken creature would die")
- layer 6 static reading exiled cards' keywords (protection qualities included)

**CR:** 614.1a, 613.1.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Rayami, First of the Fallen | C19 | #5517 | "exile that card with a blood counter on it instead" + keywords read off those exiled cards: no static reads exiled cards' keywords. |

### 39. `play-permission-shapes`

**Seam:** ADR 0066 play permissions: this-turn over counter-marked exiled cards, while-on-top-of-library, and a once-each-turn budget. **Tier:** tier:3. **Size:** M.

**Design sketch.** Lara Croft, Tomb Raider; Temporal Aperture (free play, X = 0); Hedonist's Trove (one spell each turn from among the exiled cards). Amend ADR 0066.

**Engine files to touch:**
- server/internal/game play permissions (ADR 0066): a turn-scoped permission keyed on a counter kind (lands included); a library-top permission that ends when the card leaves the top, with a timed public reveal; a per-turn cast budget on a standing linked-exile permission
- protocol view of castable_here

**CR:** 601.3, 611.2b, 406.6.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Lara Croft, Tomb Raider | SLD | #5462 | "You may play a card from exile with a discovery counter on it this turn": no turn-limited permission keyed on a counter. |
| Hedonist's Trove | C19 | #5517 | "You can't cast more than one spell this way each turn": no per-turn budget on a standing permission. |
| Temporal Aperture | USG | #5624 | "for as long as that card remains on top of your library ... you may play that card without paying its mana cost": no library-top permission that ends when the card moves. |

### 40. `draw-replacement-bodies`

**Seam:** draw replacements whose body draws, reveals, or takes from a linked pile. **Tier:** tier:3. **Size:** M.

**Design sketch.** Breathstealer's Crypt, Enduring Renewal (also "Play with your hand revealed", ADR 0199), Mangara's Tome.

**Engine files to touch:**
- server/internal/game draw pipeline (replacement bodies that perform a real draw without re-applying themselves, CR 614.5; reveal-and-pay-or-discard prompt; "next time you would draw this turn" one-shot; ordered hidden linked exile pile)

**CR:** 121.6, 614.5, 614.11, 701.24a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Breathstealer's Crypt | VIS | #5631 | "instead they draw a card and reveal it ... discards it unless they pay 3 life": a draw-instead body and a pay-or-discard prompt in the draw pipeline. |
| Mangara's Tome | MIR | #5633 | "The next time you would draw a card this turn, instead put the top card of the exiled pile into its owner's hand": ordered hidden pile + one-shot draw replacement. |
| Enduring Renewal | ICE | #5636 | "If you would draw a card, reveal the top card instead. ... Otherwise, draw a card": a replacement that may become a normal draw (CR 614.5). |

### 41. `budgeted-damage-shields`

**Seam:** prevention and replacement shields with an amount budget: any source, aggregated across recipients, redirect the prevented amount, per-point counter spending. **Tier:** tier:3. **Size:** L.

**Design sketch.** Barbed Wire (prevent the next 1 damage this deals), Divine Deflection (prevent the next X to you and/or your permanents, then deal that much to any target), Cover of Winter (prevent X of a creature's combat damage to you and/or your creatures), Soul Echo (an opponent chooses at your upkeep; each 1 damage removes an echo counter instead).

**Engine files to touch:**
- server/internal/game/prevent_next_from_source.go and the prevention shield code (Amount on a next-damage-from-source shield; any-source shield over "you and/or permanents you control"; a per-creature X across its recipients)
- a damage replacement spending counters per point
- effects follow-ups reading the amount prevented

**CR:** 615.1a, 615.5, 615.6, 615.7, 614.1a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Divine Deflection | AVR | #5570 | "Prevent the next X damage ... to you and/or permanents you control ... deals that much damage to any target": no any-source charged shield. |
| Cover of Winter | CSP | #5597 | "prevent X of that damage" per creature across you and your creatures: the engine prevents per damage event. |
| Barbed Wire | MMQ | #5619 | "Prevent the next 1 damage that would be dealt by this artifact this turn": the from-source shield prevents a whole damage event. |
| Soul Echo | MIR | #5633 | "for each 1 damage that would be dealt to you ..., you remove an echo counter instead": no counter-spending damage replacement. |

### 42. `mana-color-replacement`

**Seam:** until end of turn, mana you would add as coloured is added as white, and white is spendable as any colour. **Tier:** tier:3. **Size:** M.

**Design sketch.** False Dawn.

**Engine files to touch:**
- server/internal/game mana production (a player-scoped replacement over every mana-adding spell and ability, not only lands)
- turn-scoped "spend as though any colour" grant (exists as a permanent static only)

**CR:** 614.1a, 106.4.

| Card | Set | Issue | Reason |
|---|---|---|---|
| False Dawn | APC | #5614 | "spells and abilities you control that would add colored mana instead add that much white mana": only lands have a mana-colour replacement. |

### 43. `rhystic-mana-ability`

**Seam:** a mana ability with an "unless any player pays {1}" offer. **Tier:** tier:3. **Size:** M.

**Design sketch.** Rhystic Cave. ADR 0150 keeps it out of scope; per the owner's rule (a printed card beats an ADR limit) amend ADR 0150 and build it: the mana is added only after every other player has declined, so it can be activated only while the player holds priority (OnlyAsAnInstant, #1600) and never mid-payment.

**Engine files to touch:**
- server/internal/game/any_player_pays.go (ADR 0150) + mana-ability activation (hold the activation while the offer is answered; the auto-tapper never uses it)
- docs/decisions/0150 amendment

**CR:** 605.1a, 605.3b, 118.12, 101.4.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Rhystic Cave | PCY | #5617 | "Add one mana of that color unless any player pays {1}": ADR 0150 keeps a mana ability with an any-player offer out of scope. |

### 44. `multi-player-slot-choices` — owner decision

**Seam:** each player chooses one permanent (or card) per category, from their own or another player's board, then the choices resolve together. **Tier:** tier:3. **Size:** M.

**Design sketch.** Catch // Release, Grenzo's Rebuttal, Noxious Vapors, Raiding Party.

**Engine files to touch:**
- server/internal/game ChoosePermanents (a per-leg chooser and a per-leg pool; a slot rule for objects with several types or colours)
- protocol + client (multi-slot picker)

**CR:** 101.4, 700.2.

**Decision needed:** Decide whether one permanent (or card) may fill more than one slot (an artifact creature as both "an artifact" and "a creature"; a multicoloured card as several colours) — options: (a) one object per slot, distinct; (b) one object may fill several slots and is chosen once; the owner should paste the Gatherer ruling for Release, Grenzo's Rebuttal and Noxious Vapors (this session could not reach Scryfall).

| Card | Set | Issue | Reason |
|---|---|---|---|
| Grenzo's Rebuttal | CNS | #5557 | "each player chooses an artifact, a creature, and a land from among the permanents controlled by the player to their left": a chooser per leg over another player's board. |
| Catch // Release | DGM | #5564 | Release: "Each player sacrifices an artifact, a creature, an enchantment, a land, and a planeswalker": per-category picks and the multi-type ruling. |
| Noxious Vapors | PLS | #5615 | "chooses one card of each color from it": a per-colour hand pick with the multicolour ruling. |
| Raiding Party | FEM | #5637 | "Each player may tap any number of untapped white creatures ... chooses up to two Plains" for each, joined across players. |

### 45. `conspiracy-draft-text` — owner decision

**Seam:** Conspiracy draft-time text: actions taken and values noted during a draft, carried into the game. **Tier:** tier:3. **Size:** L.

**Design sketch.** Each card has rules text that only works during a Conspiracy draft (CR 905). C2 already has a draft (internal/draft, ADR 0222), so the text can be real there; outside a draft (a constructed Commander game) the notes are empty.

**Engine files to touch:**
- server/internal/draft (ADR 0222: C2 already runs drafts) — draft-time reveals, face-up/face-down state, noted values, extra picks, random picks
- a per-player draft-notes record handed to the game with the drafted deck
- server/internal/game conspiracy deal path (ADR 0227) reading the notes
- protocol + client draft screen

**CR:** 905.1, 315.1.

**Decision needed:** #6102: (a) implement the draft-time text in C2's own draft and carry the notes into that draft's games (the cards are Full in a draft and blank-valued elsewhere, like ante, #5724); (b) build them with the draft-time text inert everywhere (Garbage Fire deals 0, Paliano Vanguard pumps nothing); or (c) leave these 27 out. Recommend (a), split into several workers (one per draft action shape) once decided.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Illusionary Informant | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Arcane Savant | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Archdemon of Paliano | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Paliano Vanguard | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Pyretic Hunter | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Animus of Predation | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Garbage Fire | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Leovold's Operative | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Noble Banneret | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Custodi Peacekeeper | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Spire Phantasm | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Caller of the Untamed | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Regicide | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Smuggler Captain | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Volatile Chimera | CN2 | #5540 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Deal Broker | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Agent of Acquisitions | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Lore Seeker | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Lurking Automaton | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Aether Searcher | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Cogwork Spy | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Canal Dredger | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Cogwork Tracker | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Paliano, the High City | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Whispergear Sneak | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Cogwork Librarian | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |
| Cogwork Grinder | CNS | #5557 | Draft-time text ("Draft this card face up", "Reveal this card as you draft it", values noted during the draft): left out pending #6102. |

### 46. `conspiracy-pregame-rules` — owner decision

**Seam:** conspiracies that change deck construction or the opening hand. **Tier:** tier:3. **Size:** M.

**Design sketch.** Worldknit, Backup Plan, Advantageous Proclamation, Sovereign's Realm, Emissary's Ploy (a pre-deal number choice; buildable on ADR 0227 alone once the rest is decided).

**Engine files to touch:**
- server/internal/game conspiracy deal path (ADR 0227): starting hand size, a second opening hand, playing basic lands from outside the game, deck-size and card-pool checks
- lobby deck validation
- protocol + client mulligan screen

**CR:** 315.1, 103.5, 100.2a, 108.3.

**Decision needed:** A Commander deck is exactly 100 cards and a constructed game has no card pool (a C2 draft has one, ADR 0222), so decide: (a) build them for the C2 table (deck-size change and "card pool" read against the submitted deck; Sovereign's Realm's outside-the-game basics from the sideboard rules of ADR 0191), or (b) leave the construction-only ones (Advantageous Proclamation, Worldknit) out and build Backup Plan, Sovereign's Realm and Emissary's Ploy.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Emissary's Ploy | CN2 | #5540 | "Before drawing your opening hand, choose 1, 2, or 3": a pre-deal number prompt (ADR 0227 waits only on hidden agenda names). |
| Sovereign's Realm | CN2 | #5540 | No basic lands in the starting deck, starting hand five, play basics from outside the game. |
| Worldknit | CNS | #5557 | "As long as every card in your card pool started the game in your library or in the command zone": no card pool at a Commander table. |
| Backup Plan | CNS | #5557 | "Draw an additional hand of seven cards as the game begins": a second opening hand. |
| Advantageous Proclamation | CNS | #5557 | "Your minimum deck size is reduced by five": deck validation. |

### 47. `random-card-name` — owner decision

**Seam:** choose a random nonland Magic card name and cast a copy of a spell with that name. **Tier:** tier:3. **Size:** M.

**Design sketch.** Discord, Lord of Disharmony.

**Engine files to touch:**
- server/internal/game/conjure.go (ADR 0099 conjure: build a card from a name)
- a name pool source

**CR:** 707.10, 601.3.

**Decision needed:** Where the name pool comes from: (a) every nonland card the C2 catalog implements (castable copies, recommended), (b) every Scryfall nonland card (copies of unimplemented cards would be blank), or (c) leave the card out.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Discord, Lord of Disharmony | SLD | #5462 | "choose a random nonland Magic card name ... you may cast a copy of a spell with that name": no name pool. |

### 48. `physical-card-properties` — owner decision

**Seam:** text that reads a card's artwork or physical object (a smile in the art, a tail, a toy with wings or a horn, staring down a creature). **Tier:** tier:3. **Size:** M.

**Design sketch.** Pinkie Pie, Fluttershy, Applejack (Secret Lair Ponies). The engine has no data for artwork or owned toys.

**Engine files to touch:**
- a curated per-card data table (art features) if built
- client gesture for "stare down"

**Decision needed:** (a) Leave these three out permanently as not modellable; (b) curate a hand-made table of which catalog cards have a smile/tail/wings/horn in their art and model "toys you own" as a sideboard list, with "stare down" as a until-end-of-turn can't attack or block. Recommend (a).

| Card | Set | Issue | Reason |
|---|---|---|---|
| Fluttershy | SLD | #5462 | "each creature with a tail" and "Stare down": art and a physical gesture. |
| Pinkie Pie | SLD | #5462 | "a spell with a smile in its art": the engine has no art data; "your party is always full" alone is buildable. |
| Applejack | SLD | #5462 | "put a toy you own onto the battlefield ... If the toy has wings ... a horn": physical toys. |

### 49. `ante-exchange-ownership` — owner decision

**Seam:** ante text plus exchanging ownership of two permanents. **Tier:** tier:3. **Size:** M.

**Design sketch.** Timmerian Fiends. With ante inert (#5724) the owner of the artifact can never ante, so the exchange always happens.

**Engine files to touch:**
- server/internal/game (an exchange-of-ownership effect: owner changes permanently, cards go to the new owners' graveyards)

**CR:** 407.1, 108.3, 701.12a.

**Decision needed:** (a) Build it with "may ante" always declined, so the exchange always happens and the card is a {B}{B}{B} permanent artifact steal; (b) leave it out because ante is off. Recommend (a) to match #5724.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Timmerian Fiends | HML | #5635 | "may ante the top card ... If that player doesn't, exchange ownership": ante is inert (#5724) and no exchange-of-ownership effect exists. |

## Owner decisions

- **`multi-player-slot-choices`** (4 cards: Grenzo's Rebuttal, Catch // Release, Noxious Vapors, Raiding Party). Decide whether one permanent (or card) may fill more than one slot (an artifact creature as both "an artifact" and "a creature"; a multicoloured card as several colours) — options: (a) one object per slot, distinct; (b) one object may fill several slots and is chosen once; the owner should paste the Gatherer ruling for Release, Grenzo's Rebuttal and Noxious Vapors (this session could not reach Scryfall).
- **`conspiracy-draft-text`** (27 cards: Illusionary Informant, Arcane Savant, Archdemon of Paliano, Paliano Vanguard, Pyretic Hunter, Animus of Predation, …). #6102: (a) implement the draft-time text in C2's own draft and carry the notes into that draft's games (the cards are Full in a draft and blank-valued elsewhere, like ante, #5724); (b) build them with the draft-time text inert everywhere (Garbage Fire deals 0, Paliano Vanguard pumps nothing); or (c) leave these 27 out. Recommend (a), split into several workers (one per draft action shape) once decided.
- **`conspiracy-pregame-rules`** (5 cards: Emissary's Ploy, Sovereign's Realm, Worldknit, Backup Plan, Advantageous Proclamation). A Commander deck is exactly 100 cards and a constructed game has no card pool (a C2 draft has one, ADR 0222), so decide: (a) build them for the C2 table (deck-size change and "card pool" read against the submitted deck; Sovereign's Realm's outside-the-game basics from the sideboard rules of ADR 0191), or (b) leave the construction-only ones (Advantageous Proclamation, Worldknit) out and build Backup Plan, Sovereign's Realm and Emissary's Ploy.
- **`random-card-name`** (1 card: Discord, Lord of Disharmony). Where the name pool comes from: (a) every nonland card the C2 catalog implements (castable copies, recommended), (b) every Scryfall nonland card (copies of unimplemented cards would be blank), or (c) leave the card out.
- **`physical-card-properties`** (3 cards: Fluttershy, Pinkie Pie, Applejack). (a) Leave these three out permanently as not modellable; (b) curate a hand-made table of which catalog cards have a smile/tail/wings/horn in their art and model "toys you own" as a sideboard list, with "stare down" as a until-end-of-turn can't attack or block. Recommend (a).
- **`ante-exchange-ownership`** (1 card: Timmerian Fiends). (a) Build it with "may ante" always declined, so the exchange always happens and the card is a {B}{B}{B} permanent artifact steal; (b) leave it out because ante is off. Recommend (a) to match #5724.
- **`not-a-card`** (3 cards: Mechtitan // Mechtitan, Red Mana, Storm Counter). Drop these three ids from the S82 plan (recommended), or have the coverage count skip token and placeholder ids so they never show as missing.

Not owner decisions, though a batch worker asked for one: Kjeldoran Guard (CR 802.2a: the ability's controller chooses the defending player), Volrath's Curse and Lost in Thought (CR 116.2d: a special action), Rhystic Cave (the owner's standing rule: amend ADR 0150 and build), Quicksilver Fountain (Oath of Druids' ChosenByTriggerActor).
