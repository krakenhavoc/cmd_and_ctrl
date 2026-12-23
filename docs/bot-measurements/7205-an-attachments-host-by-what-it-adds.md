# An attachment's host by what it adds (#7205, S75)

`Config.PriceAttachHosts` (`attach_host.go`, [bot.md](../bot.md));
`heuristic-flatattachhosts` turns it off. Found by the aggro2 round's
audit of attack, pump, equip and Aura decisions on the aggro, voltron
and Equipment decks.

**The audit.** 72 all-heuristic four-seat games on develop `26468e061`
with decision logs, `--rotate --lockstep --block-grace 0`, turn budget
60, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, 2026-12-22 UTC. Six tables of 12 games, seeds
2100*t*0–2100*t*11:

| table | lineup (spec order) |
|---|---|
| 0 | boros-voltron, mono-red-aggro, esper-control, simic-ramp |
| 1 | mono-white-weenie, boros-voltron, golgari-reanimator, selesnya-tokens |
| 2 | mono-green-stompy, mono-red-aggro, boros-voltron, azorius-counters |
| 3 | boros-voltron, mono-white-weenie, mono-green-stompy, mardu-vampires |
| 4 | mono-red-aggro, gruul-counters, orzhov-aristocrats, boros-voltron |
| 5 | mono-white-weenie, mono-red-aggro, jund-landfall, dimir-ninjas |

- **Equip.** All 115 first equips with two or more hosts went to the
  first creature listed (TargetOrder's biggest body): the flat price tied
  every host. Greaves and Boots went on creatures that could already
  attack (210104 T7, 210302 T7, 210300 T4), Greaves on a Sangromancer
  that Boots had already given haste and hexproof (210307 T9), Loxodon
  Warhammer on a summoning-sick Lyra over a hasty Aurelia (210102 T16).
  Filed as #7205.
- **Auras.** Rancor on a sick Terastodon over Goreclaw (210310 T6),
  Battle Mastery on the sick Lyra (210102 T16): a buff Aura's price is a
  share of its host's worth, so the biggest body won. #7205.
- **Haste Equipment never moves** onto a creature cast this turn (16
  turns, #7207). A switch that moved it was tried and dropped: in 18
  replays it fired 6 times and only 2 of those creatures attacked,
  because the attack planner kept the rest home (details on #7207).
- **Attacks and pumps** held up: 5 of 134 equipped attackers died in
  combat, Purphoros's team pump went after blocks, and Akroma's Will was
  cast in a main phase only for a lethal line or with one mode (#7155's
  `PriceModeTeamPumps` prices that mode). Keep-home and attack-seat
  choices are aggro16's and aggro17's measured causes and were not
  refiled.

**The change.** The attachment's static rows are read as a grant
("Attached creature gets +3/+0.", "Attached creature has trample and
lifelink."). Each host the move may pick is priced by what the grant
adds there: this turn's attack (`pumpAttackGain`, so haste is worth a
sick creature's whole attack and nothing on one that can already
swing), the lasting body (a keyword the host has adds nothing; a second
hit of double strike counts at the host's power; added power counts
half on a host without evasion and a quarter more on the commander), and
a first shroud, hexproof, indestructible or protection at 0.15 of the
host's worth. The best host keeps the old price, so whether to equip or
cast is unchanged, and each other host is charged what it falls short
by. A grant that lowers toughness (Skullclamp) is left to #7146's
pricing.

**Replayed** with decision logs on the branch (18 games, seeds
210100–210105, 210300–210305 and 210400–210405): every game ended, and
7 of 39 first equips with a choice took a host other than the first one
listed: Greaves or Boots on the summoning-sick Malakir Bloodwitch,
Archangel of Thune, Bayou Groff, Selfless Spirit and Six, Bonesplitter
on a flying Emeria Angel, and Sword of Vengeance on a Germ that gains
first strike and trample where Aurelia already flies.

**Measured** (branch `feat/bot-r11-aggro2-1`, otherwise as above):

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatattachhosts`, the six tables | 212000–212007 | 96 | 49 / 96, 51.0% (41.2–60.8), Elo +7 | 1 / 0, 47 split |
| `boteval strength --seeds 8` against the pin | 213000–213007 | 48 | 31 / 48, 64.6% (50.4–76.6), Elo +104 | 8 / 1, 15 split |
| develop `26468e061` against the pin, same deals | 213000–213007 | 48 | 31 / 48, 64.6% | 8 / 1, 15 split |
| strength suite | | 1233 positions | 1089 (judged 724 / 868) on both, no new miss | |

47 of the 48 pin games have the same winner and turn as develop (one
ends a turn sooner). The games cannot tell the switch apart; it is kept
for the clear mistakes it removes. The unit tests are in
`attach_host_test.go`; `TestGreavesGoesOnTheCreatureThatNeedsItsHaste`
and `TestRancorGoesOnTheCreatureThatAttacksThisTurn` also check the old
pick with the switch off.

**With #7150's haste price.** Roll-up 33 brought `EquipHasteToFresh`
(`equip_haste.go`), which priced any equip of a haste Equipment onto a
summoning-sick creature by that creature's lone attack, a first equip
too. Stacked, the two prices disagreed on a first equip of Greaves:
the 1/1 Vampire's lone attack against the flat price less its shortfall
on Sangromancer, so Greaves went back on the Sangromancer that already had
haste and hexproof (`TestGreavesSkipsAHostThatAlreadyHasWhatItGives`
failed). With `PriceAttachHosts` on, `equipHasteValue` now leaves a first
equip (an Equipment on none of the bot's creatures) to this rule, which
already counts haste's attack on a sick host and nothing for a keyword
the host has; it still prices a move off a host, and with the switch off
it prices both as on develop. `TestTheBestHostKeepsTheFlatEquipPrice`
compares the two prices to within rounding, since off, Adeline's equip is
`equipHasteValue`'s 0.90 summed another way. Re-measured on develop
`4c0cc390d` plus the change, as above:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatattachhosts`, the six tables | 212000–212007 | 96 | 50 / 94 decided, 53.2% (43.2–63.0), Elo +22; 2 stalled | 3 / 0, 43 split, 2 with a draw |
| `boteval strength --seeds 8` against the pin | 213000–213007 | 48 | 31 / 48, 64.6% (50.4–76.6), Elo +104 | 7 / 0, 17 split |
| strength suite | | 1514 positions | 1297 (judged 932 / 1149), every miss a known one, as on develop; the pin 538 | |

**The judged windows (2026-12-23, develop `3fbdfe47d`).** Every number
above is from the first cut, on the develop it names; the final version
was measured with the rest of its batch (next section). That cut was
returned because
`judged-19ca84f3-546-s0` became a new miss: Swiftfoot Boots on a 1/1
Thelonite Hermit for one damage, over the commander Kaust. A shield on the
bot's own commander now counts at 0.20 of its worth. Two windows bound the
share: Kaust needs more than 0.165, and seed 210302's Greaves on Malakir
Bloodwitch over a hasty Edgar Markov need less than 0.25. Tests:
`attach_pick_test.go`.

| position | before | now |
|---|---|---|
| `judged-f00883cd-1647-s0` | Embercleave's trigger on a 2/1 Thalia | on Aurelia (`attach_pick.go`); left `known-misses.txt` |
| `judged-7293f785-2945-s1` | Greaves moved onto Kynaios and Tiro, already in Swiftfoot Boots | the move is idle and the bot passes, keeping Swords' mana; left `known-misses.txt` |
| `judged-14dde8be-1593-s0` | Sword of the Animist on a summoning-sick Ashcloud Phoenix | still missed on the frozen view |

The last one is lethal only with the Goblin that Ainok Strike Leader's
attack makes. The catalog now declares that trigger and
`Config.SelfAttackTokensInKill` counts it, but the frozen view predates the
declaration and was not edited. `TestSwordOfTheAnimistMakesTheKill` adds
the declaration to a copy of the window: the Sword goes on Serene Sleuth or
the Germ with both switches on, and on the Phoenix with either off.

## A haste Equipment's move pays for its mana (#7283)

#7283's two boards that were never captured were replayed from data28's
seeds with `boteval arena --lockstep`, and both came up again on develop
`3fbdfe47d`, at the windows data28's own commit reached:

- 3-seat 56110 A, turn 6 (`shield-move-b0377e37-563-s0`): the Greaves
  already stay. Ojutai is the azorius-counters commander, and #7207's
  planner rule refuses the move with or without
  `HasteMoveGuardsCommander`.
- curated 52210 A, turn 5 (`shield-move-82b70ecd-887-s2`): the Boots
  stayed in the game only because they had been equipped that turn. On
  turn 6 (`shield-move-82b70ecd-1115-s2`) the bot paid {1} and moved them
  from a 3/3 Grumgully, a copy that is not the commander, to a new 2/2
  Thopter. Two damage and the Thopter's hexproof less Grumgully's came to
  +0.15, and the {1} was not read.

`Config.HasteMovePaysMana` (`haste_equip_move.go`) takes
`AttackTaxPenalty` a mana off such a move, so this one is -0.15.
`haste_move_mana_test.go` holds the windows, the switch off and the same
board with a free equip, which still moves. Replayed with the switch,
52210 A keeps the Boots on Grumgully on both turns.
`judged-c442010a-1551-s2` still moves.

With the three positions the suite is 2052 of 2505 (develop 2050, the pin
753); the two that change are the Grumgully windows. No head to head was
played for this switch alone.

## The batch of #7086, #7205, #7283, #7320 and #7411, measured (S75)

2026-12-23 UTC, lockstep, rotation, turn budget 60, decks from the
`work/s82-cards` branch's `all-cards.json.gz` with its 35
`reversible_card` printings flattened.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| #7205: head to head against `heuristic-flatattachhosts` on its six tables, develop `30d304d08` with #7086, #7205 and #7283 | 7591000–7591007 | 96 | 49 / 96, 51.0% (41.2–60.8), Elo +7 | 1 / 0, 47 split |
| `boteval strength --seeds 8` against the pin, develop `8bc538613` | 7592000–7592007 | 48 | 35 / 48, 72.9% (59.0–83.4), Elo +172 | 12 / 1, 11 split |
| the same deals, that develop with the whole batch | 7592000–7592007 | 48 | 34 / 48, 70.8% (56.8–81.8), Elo +154 | 11 / 1, 12 split |

44 of the 48 pin games have the same winner on the same turn, three the
same winner on another turn, and one (table 1, seed 7592006) goes to the
pin instead. The suite goes from 2053 of 2502 to 2060 of 2507 (pin 751,
then 754). The games show neither a gain nor a loss; the changes are kept
for the wrong decisions they remove.
