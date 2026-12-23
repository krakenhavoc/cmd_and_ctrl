# Judged positions, judged33 (#3615, S75)

judged29's method on develop `e42b4ef5c` (roll-up 39). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged29's (ten of two curated
or wide decks and two precons from different sets, five of three and one,
five of one and three), drawn with Python's `random.Random(860000)`. Table
*t* (1–20) played 12 games at seeds 860000 + 100·*t* + *g*, *g* = 0–11
(`--rotate --lockstep --block-grace 0`, turn budget 60, escalated decision
logs, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped).
No earlier round used these seeds. 0 stalls, 0 draws.

The sample is judged29's: windows with two or more distinct non-mana moves
and no two moves sharing a label, ×4 for a seat that lost, ×3 for rounds
4–10, ×1.5 for three or more non-mana moves, at most one window per game
and kind, and a quota per table of 5 target, 3 activate, 2 cast, 2 block, 2
attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop (each table
sampled with `random.Random(860022 + t)`). London mulligan bottoms, trigger
orders and commander returns are left out. That is 330 windows, 293 from
seats that lost. Eleven blind passes judged the sheets (board, oracle text
in view, the seat's own pending choice, commander damage, the last 30 log
lines, the moves without mana taps), one to three tables each. Four second
reviews re-derived the 31 clear windows the bot got wrong, with its move
shown and the log of the rest of the turn: 25 kept, 2 arguable, 4 where the
judge was wrong (among them a Spore Frog that fogs while tapped, a double
block the judge read as a single one, and a discard that keeps the creature
the bot's own Marauding Raptor would not kill). For a kept miss the
accepted moves are the judge's and the reviewer's together. `suite run`
reproduced the in-game pick on all 159 windows it accepts (4 more accept
every move).

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged32 | judged31 misses | judged29 misses |
|---|---:|---|---:|---|---|---:|---:|
| cast | 40 (24, 0) | 39 (98%, 87–100) | 1 (2%) | 36 (90%) | — | 18% | 2% |
| activate | 60 (17, 8) | 55 (92%, 82–96) | 5 (8%) | 47 (78%) | 8 of 60 | 7% | 2% |
| target | 100 (41, 10) | 87 (87%, 79–92) | 13 (13%) | 79 (79%) | — | 8% | 10% |
| block | 40 (21, 1) | 37 (92%, 80–97) | 3 (8%) | 36 (90%) | — | 0% | 8% |
| attack | 40 (24, 0) | 40 (100%, 91–100) | 0 (0%) | 38 (95%) | — | 5% | 2% |
| pass / hold | 20 (4, 3) | 20 (100%, 84–100) | 0 (0%) | 15 (75%) | — | 5% | 5% |
| choice | 20 (6, 3) | 17 (85%, 64–95) | 3 (15%) | 16 (80%) | — | 0% | 0% |
| land | 10 (5, 0) | 10 (100%, 72–100) | 0 (0%) | 10 (100%) | — | 10% | 10% |
| **all** | **330 (142, 25)** | **305 (92%, 89–95)** | **25 (7.6%, 5–11)** | **277 (84%)** | 7.0% (5–10) | 7.0% (5–10) | 5.5% (3–8) |

The arguable count holds the 136 windows the blind passes called arguable
and the 6 clear ones the review set aside. "Pin agrees" counts a pin miss
only on a clear window the review kept. The overall rate, 7.6% (5–11), is
within noise of judged32's 7.0% (5–10) and judged31's 7.0% (5–10), above
judged30's 3.3% (2–6) with overlapping intervals, and inside judged29's
5.5% (3–8). Targets carry the most misses this round (13 of 100), nine of
them a land or card picked from a search, a tutor, a hideaway or a
graveyard. The pin misses 53
of the clear windows, so today's lead is 28 windows; 21 of the 25 misses
are shared with the pin.

Three miss classes are new: #7341 (removal held while an opponent's equip
gives its target shroud, fixed below), #7342 (Swiftfoot Boots moved back
and forth, fixed on `feat/bot-r11-judged33-2`) and #7343 (a land search
blind to the colour the hand needs, three windows). The other misses are
windows on #7141 (2), #6699 (2), #7331 (2), #6610, #6764, #6765, #6791,
#7148, #7150, #7242, #7260 and #7317, and five single windows on #3615:
proliferate that skips an opponent's Mystic Remora, Loran of the Third Path
left to die with its tap unused, Winter, Cynical Opportunist exiling the
whole graveyard instead of a four-type set, Charismatic Conqueror's tap
taken on the bot's own summoning-sick commander, and Sunbird's Invocation
cast after the two planeswalkers it would have copied.

| window | kind | seed, table, turn (deck) | cause (reviewer) | issue |
|---|---|---|---|---|
| `judged-8cd73ef5-1598-s3` | target | 860201, T2, turn 33 (mono-black-aristocrats) | Phyrexian Delver returned Accursed Marauder (3 life lost by the opponent via Konrad) over Gray Merchant, whose devotion-6 drain plus the Konrad trigger takes the last opponent from 9 to 2. | #6699 |
| `judged-55282656-804-s0` | target | 860203, T2, turn 19 (blc-animated-army) | Hideaway exiled a basic Mountain over Command Tower or an untapped Cinder Glade, both of which make either colour, because it prices every land alike. | #7260 |
| `judged-bd04429d-2070-s2` | activate | 860308, T3, turn 47 (blc-family-matters) | With exactly 14 mana for Karn, Jace and Sunbird's Invocation, it cast both planeswalkers before the Invocation and wasted two free reveal-and-cast triggers. | #3615 |
| `judged-f89d3a49-881-s1` | target | 860506, T5, turn 20 (atraxa-superfriends) | Three Visits fetched Canopy Vista, a third white source, over Overgrown Tomb, the second black source that Yawgmoth's {B}{B} in hand needs. | #7343 |
| `judged-bff0022b-2888-s1` | activate | 860507, T5, turn 54 (wubrg-dragons) | At the opponent's end step, with spare mana that untaps next turn, it let Lightning Greaves resolve onto Atraxa instead of killing the lone opposing creature with Go for the Throat before it gained shroud. | #7341 |
| `judged-6bf484b6-633-s1` | choice | 860508, T5, turn 17 (dsc-miracle-worker) | Surveil kept a Swamp on top that it draws this turn, with three lands already in hand, instead of binning it for a fresh card. | #7331 |
| `judged-299253d8-920-s0` | target | 860706, T7, turn 17 (atraxa-superfriends) | Proliferate skipped an opponent's Mystic Remora, where an extra age counter raises the cumulative upkeep on a card that taxes this superfriends deck's noncreature spells. | #3615 |
| `judged-304f69a8-1803-s2` | target | 860806, T8, turn 35 (orzhov-aristocrats) | Falkenrath Noble's drain went to the healthiest opponent at 30 instead of the one at 14, so it closed in on nobody. | #7148 |
| `judged-3b87c178-1365-s2` | block | 860807, T8, turn 30 (wubrg-dragons) | It took 6 from Sun Titan unblocked instead of blocking with Wurmcoil Engine, whose deathtouch kills the Titan (or forces the Selfless Spirit sacrifice), whose lifelink gains 6, and whose death leaves two Wurms. | #7141 |
| `judged-73611313-893-s3` | target | 860902, T9, turn 21 (wubrg-dragons) | Put its only land in hand onto the battlefield for Kynaios and Tiro's trigger instead of drawing a card, when Breeding Pool could still be next turn's land drop. | #6764 |
| `judged-cfe6fd3e-2720-s3` | activate | 860907, T9, turn 45 (azorius-counters) | Moved Swiftfoot Boots back and forth between Liberator and Archmage Emeritus five times, spending all its open mana (and Dovin's Veto's) for no gain. | #7342 |
| `judged-ef3707ec-1685-s2` | activate | 861211, T12, turn 33 (esper-control) | Let Loran of the Third Path die in combat without using its tap-to-draw ability, which also fires Consecrated Sphinx for two more cards. | #3615 |
| `judged-5cc7c03c-972-s3` | target | 861310, T13, turn 21 (dsc-jump-scare) | Fetched an Island with Rampant Growth over a Forest that would trigger Titania for a 5/3 Elemental, with an Island already in hand. | #7343 |
| `judged-9d38fcd0-1535-s1` | target | 861401, T14, turn 30 (wubrg-dragons) | Fetched Raffine's Tower for colors it already had plenty of over Sacred Foundry, the dual for its scarcest color (red) needed by The Ur-Dragon and Ziatora. | #7343 |
| `judged-ff7f3bc2-1933-s3` | block | 861402, T14, turn 35 (otc-quick-draw) | Took 27 damage from 40 (including 10 commander damage) without chumping with two 2/1s whose attacks couldn't get through the opponent's flying blockers anyway, leaving itself dead to the next swing. | #6791 |
| `judged-1ae1fb6d-1552-s3` | choice | 861409, T14, turn 30 (dsc-miracle-worker) | Surveiled Swords to Plowshares into the graveyard for one extra point of Polluted Cistern drain, throwing away its only answer to the opposing dragons. | #7331 |
| `judged-8f3ddf9f-1395-s2` | target | 861611, T16, turn 27 (dsc-death-toll) | Exiled its whole graveyard to Winter and returned Grim Flayer, losing delirium for Ursine Monstrosity and Grim Flayer, when a minimal four-type set returns Demonic Covenant. | #3615 |
| `judged-3d2d1a20-1544-s1` | choice | 861610, T16, turn 28 (dsc-death-toll) | Tapped its summoning-sick commander Winter to Charismatic Conqueror on its own turn, leaving no deathtouch blocker against Apex Altisaur and Regal Behemoth through both opponents' turns, to deny a 1/1 token. | #3615 |
| `judged-e42a20b2-1755-s3` | cast | 861708, T17, turn 42 (mono-blue-artifacts) | Played a ninth Island over Rogue's Passage with ample blue, giving up the unblockable activation for nothing. | #6765 |
| `judged-7833f2c6-658-s2` | target | 861802, T18, turn 16 (izzet-spellslinger) | The bot discarded Abrade, a live removal spell, to connive for a +1/+1 counter instead of the spare tapped Swiftwater Cliffs after its land drop was already made with Mountain still in hand. | #7242 |
| `judged-96b6bf79-2199-s0` | activate | 861801, T18, turn 42 (orzhov-aristocrats) | The bot passed its own end step with seven mana untapped and an opponent tapped out instead of turning the 0/1 Goat and Spawning Pit's counters into 2/2 Spawns and doubled Blood Artist drains. | #7150 |
| `judged-e5628af8-1402-s0` | target | 861904, T19, turn 29 (mono-red-aggro) | Tutored Krenko, Mob Boss over Siege-Gang Commander with six mana up, ignoring that Siege-Gang's four bodies fire Purphoros for 8 to each opponent. | #7317 |
| `judged-ea817602-1673-s2` | target | 862008, T20, turn 33 (mono-black-aristocrats) | Took Wurmcoil Engine (and never cast it) over Damnation, which with Syr Konrad deals 8 to each opponent and kills heuristic0 at 7 through shroud. | #6610 |
| `judged-3654fe08-2089-s0` | target | 862010, T20, turn 41 (mono-black-aristocrats) | Reanimated Plague Belcher for 3 life over Carrion Feeder, the sac outlet that with Dictate of Erebos and Syr Konrad strips the opponent's two blockers and makes the attack lethal. | #6699 |
| `judged-fbaba31b-1270-s1` | block | 862004, T20, turn 25 (mkc-deep-clue-sea) | Left Shredder unblocked though Selfless Squire trades with it, taking 6 plus the lose-half-your-life trigger and a Yuriko reveal. | #7141 |

**In the suite.** 65 more `judged` positions, tagged by kind with a third
tag `miss`, `pin-miss` or `agree`: the 25 misses, with the bot's move as a
reject (each has a `known-misses.txt` line naming its issue until a fix
removes it), the 32 clear windows only the pin misses, and one agreement
per kind. The whole suite is 1770 positions: on develop `9f9f2949a` (roll-up
40) plus the positions, today's heuristic passes 1490 and the pin 591.

## Removal before an equip gives its target shroud (#7341)

`Config.RemovalBeforeShroud` (`shroud_window.go`) lets an instant-speed move
aimed at an opponent's creature clear `PassThreshold` when an opponent's
equip on the stack is attaching shroud or hexproof to it (see
[bot.md](../bot.md#removal-before-an-equip-gives-its-target-shroud-7341-s75)).
Off, as the arena's `heuristic-noshroudwindow`, Go for the Throat at Atraxa
priced 0.40 under the 1.50 instant bar and the bot let Lightning Greaves
resolve onto it (`judged-bff0022b-2888-s1`). With it the window passes and
leaves `known-misses.txt`, and no other position changes: 1491 of 1770.
`TestRemovalGoesBeforeGreavesGivesShroud` pins the window with the switch
on and off; `TestOnlyTheEquipTargetIsAboutToBeShrouded` and
`TestAnEquipWithoutShroudKeepsTheInstantBar` pin what is read.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-noshroudwindow`, two tables with Lightning Greaves or Swiftfoot Boots and instant removal: wubrg-dragons, atraxa-superfriends, azorius-counters, dimir-ninjas; wubrg-dragons, atraxa-superfriends, esper-control, mono-black-aristocrats; both seatings, rotated | 863000–863015, 863100–863115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --tables precon` against the pin, with both judged33 switches | 864000–864003 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 split |
| the same deals without this switch (`--current heuristic-noshroudwindow`) | 864000–864003 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: an opponent's shroud equip with
removal in hand and the target on the stack is a rare window. The change is
kept because it removes a clearly wrong decision with no regression in the
suite or the games.

## A haste Equipment stays on the fresh creature it hastes (#7342)

`Config.EquipKeepsFreshHaste` (`equip_move.go`) reads a move of a haste
Equipment off a creature that entered this turn, before the attack, onto
one that did not as idle (see
[bot.md](../bot.md#a-haste-equipment-stays-on-the-fresh-creature-it-hastes-7342-s75)).
Off, as the arena's `heuristic-equipleavesfresh`, Swiftfoot Boots went
back and forth between Archmage Emeritus and Liberator five times
(`judged-cfe6fd3e-2720-s3`). With it the bot passes, the window leaves
`known-misses.txt`, and no other position changes: 1492 of 1770 with
judged33-1's switch. Neither `feat/bot-r11-equip2-2` (#7207) nor
`feat/bot-r11-judged30-2` (#7301) changes this pick.
`TestBootsStayOnTheCreatureTheyHaste` pins the window with the switch on
and off, and `TestHostNeedsHasteReadsTheBoard` the host and target it reads.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-equipleavesfresh`, two tables with haste Equipment: azorius-counters, wubrg-dragons, group-hug, blc-squirreled-away; azorius-counters, atraxa-superfriends, gruul-counters, boros-voltron; both seatings, rotated | 863200–863215, 863300–863315 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged33 switches | 864000–864003 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 split |
| the same deals without this switch (`--current heuristic-equipleavesfresh`) | 864000–864003 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise. It is kept because it removes a
loop that spends the bot's mana for nothing, with no regression in the
suite or the games.
