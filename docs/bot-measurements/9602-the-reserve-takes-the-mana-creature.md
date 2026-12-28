# A mana keep reserve takes the mana creature, and the lands pay (#9602, tap89)

Branch `feat/bot-r11-tap89-1`, on develop `9ba6824bd`.
Switch: `Config.ReserveTakesCreature` (`keep_mana_creature.go`).

## Where it came from

The tap89 routine audited the auto-tapper for players and the bot: mana from
creatures (summoning sickness, haste) and mana creatures against lands. A
probe (not committed) logged every auto-tapped cast and activation whose plan
tapped a creature. For each one it recorded the plan with that creature
excluded, the plan with the move's `locked_sources` dropped, and, at the end
step, how many of the locked sources were still untapped. Four-seat lockstep
all-heuristic games, `--turn-budget 40`, `work/s82-cards` dump with its 35
`reversible_card` printings flattened:

| table | decks | seeds |
|---|---|---|
| A | mono-green-stompy, simic-ramp, gruul-counters, selesnya-tokens | 89000000–007, 89300000–011 |
| B | jund-landfall, golgari-reanimator, atraxa-superfriends, group-hug | 89100000–007, 89400000– |
| C | otc-desert-bloom, dsc-jump-scare, m3c-tricky-terrain, lcc-explorers-of-the-deep | 89200000–007, 89500000–011 |

What the engine's auto-tapper did:

- **Summoning sickness: no defect.** No plan ever tapped a summoning-sick
  creature for a `{T}` row. The only sick creature in any plan was an Eldrazi
  Spawn that was sacrificed, which asks no `{T}`. #540's gate
  (`manaTapBlockedBySicknessLocked`) is shared by the planner and the
  executor. A creature that changed control this turn is stamped sick
  (`layers.go`), and haste or an "as though it had haste" static exempts it,
  as printed.
- **Creatures against lands: no defect.** Of 92 plans in the first 24 games
  that tapped a creature, only one could have used a land instead under the
  same locks. That one was Fanatic of Rhonas in an opponent's combat damage
  step, where its `{G}{G}{G}{G}` made the plan a source shorter. #6690's Keep
  rank (a plain source, then a utility source, then a mana creature) holds in
  both comparators.
- **The bot's locks: the defect.** In the bot's own main phase,
  `KeepManaSources` reserves sources for every sorcery-speed card in hand
  (`keepNextPrice`), above a mana creature's own price (`keepManaCreature`).
  Each reserve takes the least flexible sources first, which are the lands. A
  creature that makes more colours than any land (Birds of Paradise, Kami of
  Whispered Hopes, Incubation Druid) was then the source left over, and the
  cast tapped it. A creature tapped in its controller's turn can't attack and
  can't block until that player untaps. When the reserved card wasn't cast,
  its lands stayed untapped through the end step:

| game | cast | creature tapped | without the locks | locked lands unused at the end step |
|---|---|---|---|---|
| 89300000 table, round 6 | The Great Henge {2}{G}{G} | Kami of Whispered Hopes, 5/5, alone | Forest, Forest, Game Trail, Taiga | 5 of 5 |
| 89400000 table, round 11 | Chromatic Lantern {3} | Birds of Paradise, 4/5 (+ Signet, Orchard) | Forest, Forest, Swamp | 9 of 10 |
| 89400000 table, round 10 | Night's Whisper {1}{B} | Birds, and City of Brass for 1 damage | Swamp, Forest | 2 of 2 |
| 89300000 table, round 11 | Divination {2}{U} | Birds, and Mana Confluence for 1 life | Island, Sol Ring | 1 of 17 |
| 89200000 table, round 12 | Swords to Plowshares {W} | Incubation Druid, 6/8, alone | Plains | 8 of 8 |

## The change

With `ReserveTakesCreature`, `sparePick` first tries a pick that takes the
untapped mana creatures before any other source (`creaturePick`, via
`payWithOrder`). The pick is kept only if it takes a creature and the sources
left still pay the cast. Otherwise the reserve picks as before. The
creature then taps only if the reserved card is cast. If both cards are
cast, the same sources tap as before. If the reserved card isn't cast, the
creature is still untapped to attack or block.

The turn plan's reserve (`planKeepPrices`, #8821) builds its own keep, so it
reads the switch too. Without that, the plan's re-offered payment still
tapped the Kami. A mana creature with a restricted row (Delighted Halfling)
has no keep price of its own and isn't a creature here, as before.

Tests: `keep_mana_creature_test.go` has the Henge position (Birds paid for it
with the switch off, the lands with it on) and a guard where the cast needs
every land. `keep_mana_creature_internal_test.go` covers the same position
through a turn plan. It fails without the `plan_keep.go` line.

## Measurements

**The probe, switch on against off**: the same 24 deals, tables A–C, seeds
89300000–007, 89400000–007 and 89500000–007, all four chairs one policy.
Here "lock-forced" means a cast in the bot's own turn where the locks made
the plan tap a creature and the plan without them tapped none.

| | off (`heuristic-without:ReserveTakesCreature`) | on |
|---|---:|---:|
| plans that tapped a creature | 178 | 163 |
| lock-forced creature taps | 35 | 12 |
| … with a locked land still untapped at the end step | 6 | 1 |
| … with every locked land untapped | 4 | 1 |

The one left keeps a held Path to Exile and Dictate of Kruphix's colours for
the opponents' turns, and the Elvish Mystic it taps makes neither colour.
Table C's 8 games ended on the same turns both ways. Table A's differed in
3 of 8, and table B's in 2 of 8.

**Head to head** (`boteval strength --current heuristic --baseline
heuristic-without:ReserveTakesCreature`, the three tables, `--seeds 8`, seed
96020000, 48 games): 23 / 48, 47.9% (34.5–61.7%), Elo −14 (−112 to +83). No
difference is detectable. Pairs: baseline won both seatings in 1, 23 split.
Mean turns of a win: 12.4 on, 12.8 off.

**Against the pin** (`boteval strength --seeds 4`, curated, pin `7f9090ce8b6f`,
seeds 1000–1003, 24 games, built without the probe):

| | wins | share | 95% CI | Elo | same policy won both seatings |
|---|---:|---:|---|---:|---|
| develop `9ba6824bd` | 14 / 24 | 58.3% | 38.8–75.5% | +58 | 4 (current 3, pinned 1), 8 split |
| this branch | 15 / 24 | 62.5% | 42.7–78.8% | +89 | 5 (current 4, pinned 1), 7 split |

23 of the 24 games are identical. Game 18 (table 2, seed 1000, swapped) went
to the current heuristic on turn 14, where develop lost it on turn 13. The
strength suite is 2776 / 2965 on both, with the same misses and 0 new ones.

The games can't show the blocks and attacks the kept creature makes later.
Most of the kept creatures are 0/1 Birds and 1/1 Elves, and a 5/5 Kami or a
6/8 Druid is rare at these tables. The change is kept because it removes a
clearly wrong payment (a creature and a point of life spent beside lands that
went unused) with no measurable loss.

About 300 games were played for this write-up, all with `--no-tally`.
