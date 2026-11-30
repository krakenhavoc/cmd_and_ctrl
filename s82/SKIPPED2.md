# S82 second pass: the skipped old-set cards (umbrella #5458)

Planned 2026-11-30 against origin/develop at `24e167e5a` (roll-up 58, #6449). Machine-readable twin: [skipped2.json](skipped2.json), same shape as [skipped.json](skipped.json) plus one non-seam entry, `still-missing-from-pass-1`. The worker brief is [SEAM_BRIEF.md](SEAM_BRIEF.md); a group name is looked up in either file. The first pass is [SKIPPED.md](SKIPPED.md).

## How the list was made

- Scope: the rows of `plan/s82-batches.json` (work/s82-batches) for issues #5638 (DRK), #5639 (LEG), #5640 (ATQ), #5641 (ARN) and #5642 (LEA). A planned card is skipped when its `oracle_id` appears in no file under `server/internal/cards/effects` on origin/develop (non-test files checked too). None of the 23 ids is on any `feat/s82-seam-*` branch.
- Reasons come from the `## Skipped` section of each batch branch's commit message (`feat/s82-old-bNNN`); b890 (Shahrazad) never ran. The printed text was read from `all-cards.json.gz` on work/s82-cards.
- Every claimed missing seam was grepped on origin/develop, including what the first pass added. Two claims are stale: Chains of Mephistopheles (the draw-replacement-bodies seam gave `DrawDone.DrawModified` and `Park`) and Backdraft (`TurnTally.SpellColors` + `TurnTally.NoncombatDamage` already hold each cast spell and what it dealt). Several others shrank to a small extension of a pass-1 seam (False Dawn's mana replacement, Soul Echo's counter spending, ADR 0229's ownership exchange, Rebound's retarget).
- CR numbers were grepped from the pinned text (`cr.txt` on work/s82-cards, effective 2026-09-25). No Gatherer rulings were read.
- Pass-1 cards were re-checked the same way: 45 of the 144 are still absent from develop (list at the end).

## Summary

- **23 skipped cards** across the five sets: #5638 The Dark 4, #5639 Legends 11, #5640 Antiquities 1, #5641 Arabian Nights 2, #5642 Limited Edition Alpha 5.
- **2 buildable now** with no engine change: Chains of Mephistopheles, Backdraft.
- **19 seam groups** cover the other 21 cards; 16 can start now, 3 wait on an owner decision (4 cards). Tiers: 13 × tier:2, 6 × tier:3. Sizes: 1 × L, 7 × M, 11 × S.
- **45 pass-1 cards still missing** from develop: 27 built on unmerged branches, 12 with no branch, 3 left out by the owner, 3 not cards.

| Issue | Set | Skipped | Buildable now |
|---|---|---|---|
| #5638 | The Dark (DRK) | 4 | 0 |
| #5639 | Legends (LEG) | 11 | 2 |
| #5640 | Antiquities (ATQ) | 1 | 0 |
| #5641 | Arabian Nights (ARN) | 2 | 0 |
| #5642 | Limited Edition Alpha (LEA) | 5 | 0 |

## Buildable now

One worker, `feat/s82-seam-buildable-now-2`, same brief, no seam step.

| Card | Set | Issue | Why it was skipped / what it uses now |
|---|---|---|---|
| Chains of Mephistopheles | LEG | #5639 | b883 said the draw-instead frame can't carry the replaced effect into a fresh draw (CR 614.5). Stale: the pass-1 draw-replacement-bodies seam landed DrawDone.DrawModified (game/draw_modified.go), which performs the draw as the modified event with this replacement barred and every other one free, and DrawDone.Park lets the body ask the discard first (dredge.go, s82_old_b600_helpers.go). 'Except the first one they draw in each of their draw steps' is Notion Thief's shared first-draw tally (S82GapB24OpponentDrawsExceptTheFirst, made for every player). Empty hand: mill a card instead. |
| Backdraft | LEG | #5639 | b868 said the engine keeps only cast counts, not which sorcery spells were cast or what each dealt. Stale: TurnTally.SpellColors records each cast spell with its caster and instance ID (casts only, no copies), and TurnTally.NoncombatDamage records every noncombat damage with its Source and the spell's SpellTypes (CR 608.2h). Join them for each player's cast sorceries and per-spell damage; choose the player with QueueChoosePlayerForEffect and the spell with QueueOptionPickForEffect. A player whose sorceries dealt no damage yields 0 either way. A test must show the damage record's Source is the cast spell's ID. |

## Seam groups in build order

Small tier:2 seams first, then tier:3, then the owner-decision groups. One worker per group on `feat/s82-seam-<group>` (SEAM_BRIEF.md). Groups are independent unless "Depends on" names one; `defined-x-from-board` only needs to rebase after `feat/s82-seam-defined-cost-values` (same pricer and enumerator).

| # | Group | Seam | Tier | Size | Cards | Depends on | Owner decision |
|---|---|---|---|---|---|---|---|
| 1 | `defined-x-from-board` | an activated ability's {X} defined from the board: N mana per counter of a kind on the source, and a multiple of the targeted spell's mana value | tier:2 | S | Voodoo Doll, Reflecting Mirror | defined-cost-values | no |
| 2 | `land-mana-type-replacement` | until end of turn, a player's lands tapped for mana produce one fixed type of mana instead of any other type, colourless included | tier:2 | S | Deep Water | — | no |
| 3 | `destroy-replacement-remove-damage` | a one-shot 'the next time target land would be destroyed this turn, remove all damage marked on it instead' | tier:2 | S | Pyramids | — | no |
| 4 | `all-but-n-next-damage-shield` | 'prevent all but 1 of that damage' on a next-time shield against an unblocked creature of your choice | tier:2 | S | Forcefield | — | no |
| 5 | `counter-spending-prevention-static` | a prevention static on a permanent that prevents each 1 damage to it by removing one of its own counters | tier:2 | M | Rock Hydra | — | no |
| 6 | `attack-without-tapping` | 'attacking doesn't cause creatures you control to tap this combat' without granting vigilance, with a condition on the source | tier:2 | S | Johan | — | no |
| 7 | `counter-cap-and-turn-start-untapped` | 'can't have more than N <kind> counters' (SBA) and 'if this started the turn untapped' | tier:2 | S | Rasputin Dreamweaver | — | no |
| 8 | `game-long-damage-record` | a per-object 'players and planeswalkers this has dealt damage to this game' record | tier:2 | S | The Fallen | — | no |
| 9 | `target-clause-only-subtype` | 'can't be the target of spells or abilities that can target only Walls': a declared subtype restriction on a target clause | tier:2 | S | Wall of Shadows | — | no |
| 10 | `block-record-controller` | who controlled an attacker the last time it became blocked by a given Wall, and one graveyard pick per creature that died | tier:2 | M | Glyph of Reincarnation | — | no |
| 11 | `revealed-unplayable-hand-card` | one card in a hand revealed to all and unplayable by its owner until that player's next turn | tier:2 | M | Firestorm Phoenix | — | no |
| 12 | `ownership-exchange-hand-card` | ADR 0229's exchange of ownership between a card in a hand and a card anywhere | tier:2 | S | Tempest Efreet | — | no |
| 13 | `ante-target-card` | 'target card in the ante', a target clause no game here can satisfy, so the cast is refused | tier:2 | S | Darkpact | — | no |
| 14 | `entry-exile-x-from-graveyard` | as this enters, exile exactly X creature cards from your graveyard or go to the graveyard instead; one counter-kind choice per card exiled | tier:3 | M | Frankenstein's Monster | — | no |
| 15 | `entry-replacement-then-sacrifice` | an entry replacement on another player's land whose modified event is 'enters, then that player sacrifices a land', with no stack | tier:3 | M | Land Equilibrium | — | no |
| 16 | `pay-any-time-prevention` | 'until end of turn, you may pay {1} any time you could cast an instant; if you do, prevent the next 1 damage to that permanent or player' | tier:3 | M | Guardian Angel | — | no |
| 17 | `static-outlives-source` | 'If this enchantment leaves the battlefield, this effect continues until end of turn' | tier:3 | M | Titania's Song | — | **yes** |
| 18 | `dexterity` | dexterity cards: where a flipped card lands | tier:3 | S | Falling Star, Chaos Orb | — | **yes** |
| 19 | `subgames` | Magic subgames (CR 729) | tier:3 | L | Shahrazad | — | **yes** |

### 1. `defined-x-from-board`

**Seam:** an activated ability's {X} defined from the board: N mana per counter of a kind on the source, and a multiple of the targeted spell's mana value. **Tier:** tier:2. **Size:** S. **Depends on:** defined-cost-values.

**Design sketch.** Develop prices 'Pay {1} for each <kind> counter' (AbilityCost.ManaPerCounter, Skeleton Scavengers) and 'X is the mana value of the exiled card' (ManaValueOfExiledWith, #6240) in the one pricer; Voodoo Doll's {X}{X} with X = pin counters is ManaPerCounter at 2 per counter. Reflecting Mirror's X = twice the targeted spell's mana value is priced after targets are chosen (CR 601.2f via 602.2b), read off the target as the cost is determined. Its targeting is Ricochet Trap's HasASingleTarget plus a spell-targets-you predicate (OldB158SpellTargetsYou); the retarget is Rebound's ChangeTargets{NewTargetPlayer}. Rebase after feat/s82-seam-defined-cost-values, which edits the same pricer, enumerator and view.

**Engine files to touch:**
- server/internal/game/activated.go (AbilityCost: a multiplier beside ManaPerCounter; a ManaFromTargetSpellManaValue component with a multiplier)
- server/internal/game/cost_modifier.go (AbilityManaCostAtXForEffect already receives the targets: price both there)
- server/internal/legal/abilities.go (enumerate after the target is chosen)
- server/internal/protocol/view.go (cost text)
- server/internal/cards/effects/activated.go + s82_old_b748_helpers.go (builders)

**CR:** 107.3c, 107.3i, 601.2f, 602.2b, 115.7a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Voodoo Doll | LEG | #5639 | b873: '{X}{X}, {T}: ... X is the number of pin counters on this artifact.' Develop's ManaPerCounter charges {1} per counter, not {2}; a free X would let it be underpaid. |
| Reflecting Mirror | DRK | #5638 | b858: 'X is twice the mana value of that spell.' The retarget-to-players half landed (Rebound, RetargetOffer.NewTargetPlayer); no cost component reads the targeted spell's mana value. |

### 2. `land-mana-type-replacement`

**Seam:** until end of turn, a player's lands tapped for mana produce one fixed type of mana instead of any other type, colourless included. **Tier:** tier:2. **Size:** S.

**Design sketch.** False Dawn's ModManaYouAddIsColor (pass 1) is player-scoped but covers every spell and ability and leaves colourless alone; Hall of Gemstone's ModLandManaIsColor is lands-only but not per-player and also leaves colourless alone (CR 106.1b: colourless is a type, not a colour). Deep Water says 'type', so {C} becomes {U} too. Add one kind: lands the player controls tapped for mana (CR 106.12), every mana of the production becomes {U}, amount kept, until end of turn.

**Engine files to touch:**
- server/internal/game/mana_color_replacement.go (a new ModKind beside ModManaYouAddIsColor: Player, Colors[0], lands only, rewrites colourless too)
- server/internal/game/scoped_effects.go + scoped_replacements.go (register the kind as a replacement reader)
- auto-tap pricing (priceProducedSlotsLocked) so a Wastes under Deep Water books {U}
- server/internal/cards/effects (builder)

**CR:** 106.1b, 106.12, 106.12b, 614.1a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Deep Water | DRK | #5638 | b858: '{U}: Until end of turn, if you tap a land you control for mana, it produces {U} instead of any other type.' No per-player land-mana replacement rewrites colourless. |

### 3. `destroy-replacement-remove-damage`

**Seam:** a one-shot 'the next time target land would be destroyed this turn, remove all damage marked on it instead'. **Tier:** tier:2. **Size:** S.

**Design sketch.** Regeneration (CR 701.19a, 614.8) also taps and removes from combat, and 'can't be regenerated' stops it; this replacement does neither: it only removes marked damage (CR 120.6) and the permanent stays. A pinned record (CR 400.7) for this turn, spent on first use, read in the destroy replacement pass after regeneration's checks. The first mode (destroy target Aura attached to a land) exists.

**Engine files to touch:**
- server/internal/game (a ScopedEffect mod beside regeneration.go: pinned permanent, this turn, spent when it replaces one destruction)
- server/internal/cards/effects (builder)

**CR:** 614.1a, 614.8, 701.19a, 701.8a, 120.6.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Pyramids | ARN | #5641 | b893: mode 2 'The next time target land would be destroyed this turn, remove all damage marked on it instead.' No non-regeneration one-shot destroy replacement. |

### 4. `all-but-n-next-damage-shield`

**Seam:** 'prevent all but 1 of that damage' on a next-time shield against an unblocked creature of your choice. **Tier:** tier:2. **Size:** S.

**Design sketch.** ModPreventNextFromSource already pins a chosen source and has Half (Dark Sphere); add AllBut N: prevents damage minus N, and a shield that would prevent nothing (damage <= N) is not spent, as Half's zero case already isn't (CR 609.7b). The choice is made as the ability resolves among unblocked creatures (CR 509.1h, shield_source_filter.go's unblocked reader); the shield is spent by that creature's next combat damage to you this turn (CR 615.8).

**Engine files to touch:**
- server/internal/game/prevent_next_from_source.go (an AllBut amount beside Half; combat damage to you only)
- server/internal/cards/effects (builder; choose an unblocked attacking creature as it resolves via UnblockedAttackerForEffect)

**CR:** 615.8, 615.9, 609.7b, 509.1h.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Forcefield | LEA | #5642 | b900: 'prevent all but 1 of that damage.' The next-damage shield prevents all or half, not all but N. |

### 5. `counter-spending-prevention-static`

**Seam:** a prevention static on a permanent that prevents each 1 damage to it by removing one of its own counters. **Tier:** tier:2. **Size:** M.

**Design sketch.** Soul Echo (pass 1) spends counters per point but as a replacement on damage to a player; Cover of Winter's BudgetCounters is a prevention static whose budget is not spent from counters. Rock Hydra needs both: prevention (so unpreventable damage, CR 615.12, is dealt in full) on damage to itself, each 1 damage removing a +1/+1 counter while one is left, the rest dealt; simultaneous sources share the counters through the divide_shield prompt. Its {R} next-1 shield and upkeep counter ability exist.

**Engine files to touch:**
- server/internal/game/budgeted_shields.go (shape 3, ModDamageRemovesCounters, protects a player and is a replacement; add the permanent-protecting PREVENTION twin, spent by the apply loop like shape 2 so TestPreventionStaticsOnlyPrevent holds)
- server/internal/game/divide_shield.go (several sources at once: the creature's controller divides, CR 615.7)
- server/internal/cards/effects (a static builder)

**CR:** 615.1a, 615.7, 615.10, 615.12, 122.1a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Rock Hydra | LEA | #5642 | b905: 'For each 1 damage that would be dealt to this creature, if it has a +1/+1 counter on it, remove a +1/+1 counter from it and prevent that 1 damage.' A prevention Replace may not touch counters, and a Then runs at the end of the instance. |

### 6. `attack-without-tapping`

**Seam:** 'attacking doesn't cause creatures you control to tap this combat' without granting vigilance, with a condition on the source. **Tier:** tier:2. **Size:** S.

**Design sketch.** The tap on attacking is decided in five places that read only the vigilance keyword (CR 702.20b). Granting vigilance would be stronger than printed (other effects read the keyword). Add one predicate those sites call: vigilance OR a live 'doesn't tap to attack' effect for the controller this combat whose source is untapped (CR 508.1f). The optional 'Johan can't attack until end of combat' grant at the beginning of combat exists.

**Engine files to touch:**
- server/internal/game/declaration_control.go, mutations.go, attack_not_alone.go (the five HasKeyword(c, "vigilance") tap decisions: add an attacks-without-tapping read)
- a turn-scoped (this combat) record keyed to the source, plus "if Johan is untapped" read as attackers are declared
- server/internal/cards/effects (builder)

**CR:** 508.1f, 702.20b.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Johan | LEG | #5639 | b878: 'attacking doesn't cause creatures you control to tap this combat if Johan is untapped.' The engine knows vigilance only as a keyword. |

### 7. `counter-cap-and-turn-start-untapped`

**Seam:** 'can't have more than N <kind> counters' (SBA) and 'if this started the turn untapped'. **Tier:** tier:2. **Size:** S.

**Design sketch.** Neither CR 704.5r nor a counter cap exists on develop (grep 704.5r: none). Add Characteristic.MaxCounters {kind: N} read by the SBA loop. Power Surge's turn-start stamp counts a player's untapped lands before the untap step; stamp each permanent's untapped state at the same moment for 'started the turn untapped'. The dream-counter mana and prevention abilities use existing remove-counter costs.

**Engine files to touch:**
- server/internal/game state-based actions (CR 704.5r: a printed MaxCounters on the characteristic)
- server/internal/game/untapped_lands_as_turn_began.go (Power Surge) sibling: a per-permanent untapped-as-turn-began stamp (Card field, snapshot additive)
- server/internal/cards/effects (builders)

**CR:** 704.5r, 122.4, 605.1a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Rasputin Dreamweaver | LEG | #5639 | b874: 'if Rasputin started the turn untapped' and 'Rasputin can't have more than seven dream counters on it.' No turn-start record per permanent, no counter cap. |

### 8. `game-long-damage-record`

**Seam:** a per-object 'players and planeswalkers this has dealt damage to this game' record. **Tier:** tier:2. **Size:** S.

**Design sketch.** Damage records are per turn only. Keep on the dealing permanent the players and planeswalker ObjectRefs (with epoch) it has dealt damage to; a new object starts empty (CR 400.7). The Fallen's upkeep trigger deals 1 to each opponent in it and each planeswalker in it still on the battlefield as the same object.

**Engine files to touch:**
- server/internal/game (Card field appended where TurnTally.DamagedPlayers / DamagedObjects are written: damage_to_player_by.go, damage_dealt_total.go; reset on zone change)
- snapshot shape (additive field, re-record the shape)
- server/internal/cards/effects (reader)

**CR:** 400.7, 120.3.

| Card | Set | Issue | Reason |
|---|---|---|---|
| The Fallen | DRK | #5638 | b857: 'each opponent and planeswalker it has dealt damage to this game.' The engine keeps damage records per turn only. |

### 9. `target-clause-only-subtype`

**Seam:** 'can't be the target of spells or abilities that can target only Walls': a declared subtype restriction on a target clause. **Tier:** tier:2. **Size:** S.

**Design sketch.** source_targeting_bar.go says a clause predicate is a closure, so nothing can tell whether a spell can target only Walls. Make it data: a target clause declares OnlySubtype 'Wall' (set by every catalog clause that reads 'target Wall'; a grep finds them), and Wall of Shadows' bar refuses a clause that declares it. An undeclared clause is not 'only Walls'. Data on the spec, no closure. Its 'prevent all damage from creatures it's blocking' exists.

**Engine files to touch:**
- server/internal/game target spec (a data field naming the only subtype a clause may target)
- server/internal/game/source_targeting_bar.go (a SourceTargetingBar quality that reads it)
- server/internal/cards/effects 'target Wall' constructors on develop (Glyph of Delusion, Word of Blasting, Blaster Mage, Fifty Feet of Rope, Goblin Masons and the other Glyphs): set the field

**CR:** 115.1, 702.16b.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Wall of Shadows | LEG | #5639 | b875: 'can't be the target of spells that can target only Walls or of abilities that can target only Walls.' The target clause is a closure the bar can't read. |

### 10. `block-record-controller`

**Seam:** who controlled an attacker the last time it became blocked by a given Wall, and one graveyard pick per creature that died. **Tier:** tier:2. **Size:** M.

**Design sketch.** 'Cast this spell only after combat' (Jabari's Influence) and 'can't be regenerated' exist. TurnTally.CombatBlocks records blocker and attacker but not the attacker's controller; stamp it (CR 509.1a) so a creature whose control changed after the block still points to the right graveyard. Then for each creature destroyed this way that died, the caster picks a creature card from that player's graveyard.

**Engine files to touch:**
- server/internal/game/combat_reassign.go (CombatBlockRecord: add the attacker's controller as the block is made; additive)
- server/internal/cards/effects (sequential choose-cards prompts, one per creature that died, from that player's graveyard; onto the battlefield under the card's owner's control)

**CR:** 509.1a, 509.1h, 701.8a, 608.2h, 400.7.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Glyph of Reincarnation | LEG | #5639 | b876: 'the graveyard of the player who controlled that creature the last time it became blocked by that Wall.' CombatBlocks holds no controller. |

### 11. `revealed-unplayable-hand-card`

**Seam:** one card in a hand revealed to all and unplayable by its owner until that player's next turn. **Tier:** tier:2. **Size:** M.

**Design sketch.** The die-to-hand replacement exists. Hand reveals are whole-hand statics (hand_revealed.go, ADR 0199). Add a per-card record: it ends when the card leaves the hand (CR 400.7) or the player's next turn begins, and while it lasts the card is shown to everyone (CR 701.20a) and its owner can't play it.

**Engine files to touch:**
- server/internal/game (a ScopedEffect pinned to the card in the hand by id and zone epoch: revealed, and a cast/play refusal; duration until that player's next turn)
- server/internal/protocol/view.go (that hand card public to every viewer)
- client hand rendering of an opponent's revealed card

**CR:** 614.1a, 701.20a, 402.3, 400.7, 611.2a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Firestorm Phoenix | LEG | #5639 | b875: 'that player plays with that card revealed in their hand and can't play it.' No per-card reveal-in-hand or can't-play-this-card with a duration. |

### 12. `ownership-exchange-hand-card`

**Seam:** ADR 0229's exchange of ownership between a card in a hand and a card anywhere. **Tier:** tier:2. **Size:** S.

**Design sketch.** Timmerian Fiends' exchange requires the artifact on the battlefield and sends both cards to graveyards. Tempest Efreet: target opponent may pay 10 life (CR 119.4); if not, a card at random from their hand is revealed, the two cards swap owners (CR 701.12a: only if both are still in the game), the revealed card goes to your hand and Tempest Efreet from anywhere into that player's graveyard (CR 400.3). The ante line is inert (owner decision #5724).

**Engine files to touch:**
- server/internal/game/ownership_exchange.go (generalise ExchangeOwnershipAndPutIntoGraveyardsForEffect: per-card destination, hand or graveyard)
- docs/decisions/0229-exchanging-ownership-of-two-cards.md (amend)
- server/internal/cards/effects (card)

**CR:** 701.12a, 407.3, 108.3, 400.3, 119.4, 701.20a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Tempest Efreet | LEG | #5639 | b880: 'Exchange ownership of the revealed card and Tempest Efreet.' ADR 0229 (pass 1) covers a battlefield artifact and graveyards only. |

### 13. `ante-target-card`

**Seam:** 'target card in the ante', a target clause no game here can satisfy, so the cast is refused. **Tier:** tier:2. **Size:** S.

**Design sketch.** docs/adding-cards.md, 'Ante cards': build Darkpact only if a target constructor can say 'a card in the ante' honestly, so the engine refuses the cast (CR 601.2c). Add that constructor: a declared ante-zone target whose candidate set is always empty because ante is always declined (owner decision #5724). Then Darkpact is Full: it can never be cast here.

**Engine files to touch:**
- server/internal/game target spec (an ante-zone card target with no candidates: C2 has no ante zone)
- server/internal/legal (the enumerator offers no cast)
- server/internal/cards/effects (constructor; card)

**CR:** 407.1, 407.4, 601.2c, 115.1.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Darkpact | LEA | #5642 | b898: 'You own target card in the ante.' Nothing is ever in the ante and no target constructor says so. |

### 14. `entry-exile-x-from-graveyard`

**Seam:** as this enters, exile exactly X creature cards from your graveyard or go to the graveyard instead; one counter-kind choice per card exiled. **Tier:** tier:3. **Size:** M.

**Design sketch.** Develop's entry choices are reveal, discard, sacrifice, choose and exile-to-graveyard; none exiles from your graveyard, and Then must settle inline, so a choice per exiled card needs the entry to wait on a chain of prompts. P/T counters of any shape exist (pt_counters.go).

**Engine files to touch:**
- server/internal/game/entry_card_choice.go (ADR 0170: an exile-from-your-graveyard EntryCardAction, Min = Max = X from the cast; fewer candidates applies Replace, Lotus Vale's graveyard-instead)
- a chained per-card prompt (+2/+0, +1/+1 or +0/+2) that settles while the entry is paused (Then may not pause today)
- server/internal/protocol + client picker
- docs/decisions/0170 amendment

**CR:** 614.1c, 614.12, 122.1a, 701.13a, 107.3c.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Frankenstein's Monster | DRK | #5638 | b861: 'exile X creature cards from your graveyard. If you can't, put this creature into its owner's graveyard ... enters with a +2/+0, +1/+1, or +0/+2 counter.' No graveyard-exile entry action, no per-card counter prompt. |

### 15. `entry-replacement-then-sacrifice`

**Seam:** an entry replacement on another player's land whose modified event is 'enters, then that player sacrifices a land', with no stack. **Tier:** tier:3. **Size:** M.

**Design sketch.** A trigger would be weaker than printed (it can be responded to). The replacement's modified event (CR 614.6) is the entry followed at once by the sacrifice of a land of that player's choice. Condition: that player controls at least as many lands as Land Equilibrium's controller as the land would enter.

**Engine files to touch:**
- server/internal/game replacement pipeline (an entry replacement watching any land entering under an opponent, condition read as the event would happen)
- a post-entry continuation on the entry event: the sacrifice prompt for that player, which can pause, runs before anything else (no trigger, no priority)
- docs/decisions/0170 amendment

**CR:** 614.1a, 614.6, 614.12, 701.21a.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Land Equilibrium | LEG | #5639 | b879: 'that player instead puts that land onto the battlefield then sacrifices a land of their choice.' The replacement seam can't run a follow-up action after an entry. |

### 16. `pay-any-time-prevention`

**Seam:** 'until end of turn, you may pay {1} any time you could cast an instant; if you do, prevent the next 1 damage to that permanent or player'. **Tier:** tier:3. **Size:** M.

**Design sketch.** The first sentence is the existing X shield (CR 615.7). The repeatable pay-{1} is not an activated ability of any object; develop's closest shapes are the special actions that end or ignore an effect (CR 116.2c, 116.2d). Model it as a special action available while the grant lasts and the target is the same object (CR 400.7). The worker reads the card's Gatherer rulings before choosing the kind; if they call it something else, follow them.

**Engine files to touch:**
- server/internal/game (a turn-scoped grant to the spell's controller, recorded with the target: ObjectRef with epoch or player)
- a special-action kind beside pay_to_cancel.go / licid.go (no stack; priority afterwards, CR 116.3) that pays {1} and adds a 1-point next-damage shield
- server/internal/legal (enumerate it), protocol + client action button
- bot: never or a plain rule

**CR:** 615.7, 116.1, 116.3, 117.1a, 400.7.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Guardian Angel | LEA | #5642 | b898: 'you may pay {1} any time you could cast an instant. If you do, prevent the next 1 damage.' No repeatable pay-any-time action from a resolved spell. |

### 17. `static-outlives-source` — owner decision

**Seam:** 'If this enchantment leaves the battlefield, this effect continues until end of turn'. **Tier:** tier:3. **Size:** M.

**Design sketch.** A static applies only while its source is on the battlefield (CR 611.3b). On a leave event, copy its effect into a ScopedEffect until end of turn. CR 611.2c locks the affected set only for effects from resolving spells and abilities; this one comes from a static, so which artifacts it covers after the source leaves is the open point.

**Engine files to touch:**
- server/internal/game (on leaving, register an until-end-of-turn ScopedEffect carrying the static's mods: lose all abilities, artifact creature, base P/T = mana value)
- server/internal/game/scoped_effects.go (live or pinned match per the decision)
- docs/engine-seams.md (#6229 names it as not covered)

**CR:** 611.3a, 611.3b, 611.2c, 613.1d, 613.1f, 613.4b.

**Decision needed:** After Titania's Song leaves, does its effect (a) keep applying until end of turn to every noncreature artifact as it comes and goes, as the static did (CR 611.3a), or (b) apply only to the artifacts it affected as it left? Paste the Gatherer ruling; with none, recommend (a), since the text says the same effect continues.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Titania's Song | ATQ | #5640 | b888: 'If this enchantment leaves the battlefield, this effect continues until end of turn.' No static outlives its source; the affected set after it leaves is unsettled. |

### 18. `dexterity` — owner decision

**Seam:** dexterity cards: where a flipped card lands. **Tier:** tier:3. **Size:** S.

**Design sketch.** The CR has no digital equivalent of a card touching or landing on permanents. Any version is an invented ruling and not Full; a cube only takes Full cards and both are banned in Commander (ADR 0226).

**Engine files to touch:**
- docs/adding-cards.md (record the decision next to the ante decision)
- docs/decisions/0226-subgames-and-dexterity-cards.md (accept)

**CR:** none applies (see the sketch).

**Decision needed:** #6103 question 1: (a) leave Chaos Orb and Falling Star out for good (ADR 0226's recommendation), (b) a player-chosen stand-in, or (c) a seeded random stand-in; (b) and (c) can only ship Partial.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Falling Star | LEG | #5639 | b864: dexterity card; owner question 1 on #6103 is unanswered. |
| Chaos Orb | LEA | #5642 | b894: dexterity card; owner question 1 on #6103 is unanswered. |

### 19. `subgames` — owner decision

**Seam:** Magic subgames (CR 729). **Tier:** tier:3. **Size:** L.

**Design sketch.** ADR 0226 (Proposed) is the design: clone and keep the main game suspended mid-resolution, build and adopt the subgame, then on its end collect each player's traditional cards, adopt the main game back, shuffle them into the libraries, apply 'each player who doesn't win loses half their life, rounded up', finish the resolution and put the CR 729.4a triggers on the stack. Nesting (CR 729.6) must work. Cross-cutting engine, protocol, client, stats and bot work: an epic in its own sprint, not one worker. b890 never ran.

**Engine files to touch:**
- server/internal/game (suspend the main game as a nested optional snapshot field, additive in v9; build the subgame in place with ADR 0201's NewGame + RestoreFrom; return cards, apply the result)
- a data continuation for the rest of Shahrazad's resolution keyed by catalog ref (like ADR 0201's RestartTail)
- card identity mapping across the two games (CR 400.7)
- undo/restore, match records and pods, scoped eliminations, CR 727.6 restarts inside a subgame
- server/internal/protocol + client (suspended-main-game view)
- aiseat (play a subgame knowing the stakes)

**CR:** 729.1a, 729.2, 729.5, 729.6.

**Decision needed:** #6103 question 2: (a) leave Shahrazad out for good (ADR 0226's recommendation), (b) build the subgame seam as its own scheduled tier:3 epic on ADR 0226, or (c) park it in the backlog with ADR 0226 as its design.

| Card | Set | Issue | Reason |
|---|---|---|---|
| Shahrazad | ARN | #5641 | b890 never ran (no feat/s82-old-b890); its batch waits on #6103. No subgame exists on develop. |

## Owner decisions

- **`static-outlives-source`** (Titania's Song): After Titania's Song leaves, does its effect (a) keep applying until end of turn to every noncreature artifact as it comes and goes, as the static did (CR 611.3a), or (b) apply only to the artifacts it affected as it left? Paste the Gatherer ruling; with none, recommend (a), since the text says the same effect continues.
- **`dexterity`** (Falling Star, Chaos Orb): #6103 question 1: (a) leave Chaos Orb and Falling Star out for good (ADR 0226's recommendation), (b) a player-chosen stand-in, or (c) a seeded random stand-in; (b) and (c) can only ship Partial.
- **`subgames`** (Shahrazad): #6103 question 2: (a) leave Shahrazad out for good (ADR 0226's recommendation), (b) build the subgame seam as its own scheduled tier:3 epic on ADR 0226, or (c) park it in the backlog with ADR 0226 as its design.

Already decided, not asked again: conspiracy draft text (ADR 0222 draft, blank outside), conspiracy pregame cards, Discord's name pool, ante cards with ante always declined (so Tempest Efreet and Darkpact are plain seams here), multi-player slot choices per the official rulings, and the My Little Pony cards left out.

## Still missing from pass 1

Pass-1 cards (skipped.json) whose `oracle_id` is still absent from origin/develop. "Built, unmerged": the branch has the card Full with `## Skipped: None` and only needs its roll-up. "No branch": nobody pushed it; the pass-1 group in skipped.json still describes the work.

### Built, unmerged (27)

| Card | Set | Issue | Pass-1 group | Branch that should build it | Note |
|---|---|---|---|---|---|
| Bargaining Table | MMQ | #5619 | `defined-cost-values` | `feat/s82-seam-defined-cost-values` | Built Full on feat/s82-seam-defined-cost-values ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Chromatic Armor | ICE | #5636 | `defined-cost-values` | `feat/s82-seam-defined-cost-values` | Built Full on feat/s82-seam-defined-cost-values ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Spoils of War | ICE | #5636 | `defined-cost-values` | `feat/s82-seam-defined-cost-values` | Built Full on feat/s82-seam-defined-cost-values ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Merseine | FEM | #5637 | `defined-cost-values` | `feat/s82-seam-defined-cost-values` | Built Full on feat/s82-seam-defined-cost-values ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Magus of the Unseen | ICE | #5636 | `lose-control-of-stolen` | `feat/s82-seam-lose-control-of-stolen` | Built Full on feat/s82-seam-lose-control-of-stolen ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Infernal Denizen | ICE | #5636 | `opponent-takes-control-choice` | `feat/s82-seam-opponent-takes-control-choice` | Built Full on feat/s82-seam-opponent-takes-control-choice ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Night Soil | C13 | #5560 | `exile-cost-any-graveyard` | `feat/s82-seam-exile-cost-any-graveyard` | Built Full on feat/s82-seam-exile-cost-any-graveyard ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Fossil Find | SHM | #5591 | `graveyard-order-prompt` | `feat/s82-seam-graveyard-order-prompt` | Built Full on feat/s82-seam-graveyard-order-prompt ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Phyrexian Portal | ALL | #5634 | `hidden-pile-split` | `feat/s82-seam-hidden-pile-split` | Built Full on feat/s82-seam-hidden-pile-split ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Snowfall | ICE | #5636 | `restricted-trigger-mana` | `feat/s82-seam-restricted-trigger-mana` | Built Full on feat/s82-seam-restricted-trigger-mana ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Doubling Chant | M12 | #5573 | `name-multiset-search` | `feat/s82-seam-name-multiset-search` | Built Full on feat/s82-seam-name-multiset-search ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Clarion Ultimatum | ALA | #5588 | `name-multiset-search` | `feat/s82-seam-name-multiset-search` | Built Full on feat/s82-seam-name-multiset-search ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Shape of the Wiitigo | CSP | #5597 | `since-last-upkeep-history` | `feat/s82-seam-since-last-upkeep-history` | Built Full on feat/s82-seam-since-last-upkeep-history ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Giant Oyster | HML | #5635 | `while-source-tapped-hold` | `feat/s82-seam-while-source-tapped-hold` | Built Full on feat/s82-seam-while-source-tapped-hold ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Rainbow Dash | SLD | #5462 | `player-coolness-tally` | `feat/s82-seam-player-coolness-tally` | Built Full on feat/s82-seam-player-coolness-tally ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Grenzo's Rebuttal | CNS | #5557 | `multi-player-slot-choices` | `feat/s82-seam-multi-player-slot-choices` | Built Full on feat/s82-seam-multi-player-slot-choices ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Catch // Release | DGM | #5564 | `multi-player-slot-choices` | `feat/s82-seam-multi-player-slot-choices` | Built Full on feat/s82-seam-multi-player-slot-choices ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Noxious Vapors | PLS | #5615 | `multi-player-slot-choices` | `feat/s82-seam-multi-player-slot-choices` | Built Full on feat/s82-seam-multi-player-slot-choices ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Raiding Party | FEM | #5637 | `multi-player-slot-choices` | `feat/s82-seam-multi-player-slot-choices` | Built Full on feat/s82-seam-multi-player-slot-choices ('## Skipped: None', 2026-11-30) but not yet rolled up into develop. |
| Archdemon of Paliano | CN2 | #5540 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-flow` | Built Full on feat/s82-seam-conspiracy-draft-flow (made on core + note-on-pick, both on develop); not yet rolled up. feat/s82-seam-conspiracy-draft-colors carries it too, by merge. |
| Leovold's Operative | CN2 | #5540 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-flow` | Built Full on feat/s82-seam-conspiracy-draft-flow (made on core + note-on-pick, both on develop); not yet rolled up. feat/s82-seam-conspiracy-draft-colors carries it too, by merge. |
| Regicide | CN2 | #5540 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-colors` | Built Full on feat/s82-seam-conspiracy-draft-colors (merges flow); roll up after flow. |
| Agent of Acquisitions | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-flow` | Built Full on feat/s82-seam-conspiracy-draft-flow (made on core + note-on-pick, both on develop); not yet rolled up. feat/s82-seam-conspiracy-draft-colors carries it too, by merge. |
| Lore Seeker | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-flow` | Built Full on feat/s82-seam-conspiracy-draft-flow (made on core + note-on-pick, both on develop); not yet rolled up. feat/s82-seam-conspiracy-draft-colors carries it too, by merge. |
| Canal Dredger | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-flow` | Built Full on feat/s82-seam-conspiracy-draft-flow (made on core + note-on-pick, both on develop); not yet rolled up. feat/s82-seam-conspiracy-draft-colors carries it too, by merge. |
| Paliano, the High City | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-colors` | Built Full on feat/s82-seam-conspiracy-draft-colors (merges flow); roll up after flow. |
| Cogwork Librarian | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-flow` | Built Full on feat/s82-seam-conspiracy-draft-flow (made on core + note-on-pick, both on develop); not yet rolled up. feat/s82-seam-conspiracy-draft-colors carries it too, by merge. |

### No branch (12)

| Card | Set | Issue | Pass-1 group | Branch that should build it | Note |
|---|---|---|---|---|---|
| Jester's Scepter | CSP | #5597 | `face-down-exile-looker` | `feat/s82-seam-face-down-exile-looker` | feat/s82-seam-face-down-exile-looker was never pushed; the pass-1 group is still open and its plan in skipped.json stands. |
| Omen Machine | NPH | #5575 | `mandatory-resolution-cast` | `feat/s82-seam-mandatory-resolution-cast` | feat/s82-seam-mandatory-resolution-cast was never pushed; the pass-1 group is still open and its plan in skipped.json stands. |
| Wild Evocation | M11 | #5579 | `mandatory-resolution-cast` | `feat/s82-seam-mandatory-resolution-cast` | feat/s82-seam-mandatory-resolution-cast was never pushed; the pass-1 group is still open and its plan in skipped.json stands. |
| Illusionary Informant | CN2 | #5540 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-looks` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-looks (made on develop after flow and colors land). |
| Arcane Savant | CN2 | #5540 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-pool-exile` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-pool-exile (made on develop after flow and colors land). |
| Spire Phantasm | CN2 | #5540 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-looks` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-looks (made on develop after flow and colors land). |
| Caller of the Untamed | CN2 | #5540 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-pool-exile` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-pool-exile (made on develop after flow and colors land). |
| Volatile Chimera | CN2 | #5540 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-pool-exile` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-pool-exile (made on develop after flow and colors land). |
| Deal Broker | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-trade` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-trade (made on develop after flow and colors land). |
| Aether Searcher | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-cast` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-cast (made on develop after flow and colors land). |
| Cogwork Spy | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-looks` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-looks (made on develop after flow and colors land). |
| Whispergear Sneak | CNS | #5557 | `conspiracy-draft-text` | `feat/s82-seam-conspiracy-draft-looks` | No branch built it. core's message says the other cards are on 'shape branches', but only note-on-pick, flow and colors exist. Proposed shape branch feat/s82-seam-conspiracy-draft-looks (made on develop after flow and colors land). |

### Left out (owner) (3)

| Card | Set | Issue | Pass-1 group | Branch that should build it | Note |
|---|---|---|---|---|---|
| Fluttershy | SLD | #5462 | `physical-card-properties` | — | Owner decision: the My Little Pony cards are left out. Drop the id from the S82 plan. |
| Pinkie Pie | SLD | #5462 | `physical-card-properties` | — | Owner decision: the My Little Pony cards are left out. Drop the id from the S82 plan. |
| Applejack | SLD | #5462 | `physical-card-properties` | — | Owner decision: the My Little Pony cards are left out. Drop the id from the S82 plan. |

### Not a card (3)

| Card | Set | Issue | Pass-1 group | Branch that should build it | Note |
|---|---|---|---|---|---|
| Mechtitan // Mechtitan | SLD | #5462 | `not-a-card` | — | Not a card (pass 1). Drop the id from the S82 plan. |
| Red Mana | SLD | #5462 | `not-a-card` | — | Not a card (pass 1). Drop the id from the S82 plan. |
| Storm Counter | SLD | #5462 | `not-a-card` | — | Not a card (pass 1). Drop the id from the S82 plan. |

Roll-up order for the unmerged branches: any order, except `conspiracy-draft-flow` before `conspiracy-draft-colors` (colors merges flow). Branches: `feat/s82-seam-conspiracy-draft-colors` (2), `feat/s82-seam-conspiracy-draft-flow` (6), `feat/s82-seam-defined-cost-values` (4), `feat/s82-seam-exile-cost-any-graveyard` (1), `feat/s82-seam-graveyard-order-prompt` (1), `feat/s82-seam-hidden-pile-split` (1), `feat/s82-seam-lose-control-of-stolen` (1), `feat/s82-seam-multi-player-slot-choices` (4), `feat/s82-seam-name-multiset-search` (2), `feat/s82-seam-opponent-takes-control-choice` (1), `feat/s82-seam-player-coolness-tally` (1), `feat/s82-seam-restricted-trigger-mana` (1), `feat/s82-seam-since-last-upkeep-history` (1), `feat/s82-seam-while-source-tapped-hold` (1).
