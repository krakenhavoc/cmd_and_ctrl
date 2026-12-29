# Judged positions, judged137 (#3615, S75)

20 all-heuristic **heads-up** Commander games (40 life) on develop `86fd214c9`
(roll-up 162). judged131 and judged135 were the last heads-up rounds. Every
table ran `--seats heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log --decision-log-mode
all --no-tally`, `GOMAXPROCS=1`, with decks from the `work/s82-cards` dump (its
35 `reversible_card` printings flattened to their front face). No earlier round
used seeds 1371xxxx–1373xxxx, and no pairing repeats judged131's or judged135's.
There were 0 stalls, 0 rejected moves and 0 fallbacks, and every game was
decided.

| table | seeds | decks (games won) | turns |
|---|---|---|---|
| H1 | 13710100–103 | blc-family-matters 2, lcc-ahoy-mateys 2 | 8–11 |
| H2 | 13710200–203 | dsc-miracle-worker 4, mkc-blame-game 0 | 8–17 |
| H3 | 13710300–303 | otc-most-wanted 4, mkc-deep-clue-sea 0 | 10–14 |
| H4 | 13710400–403 | atraxa-superfriends 2, lcc-blood-rites 2 | 7–12 |
| H5 | 13710500–503 | dsc-death-toll 3, otc-grand-larceny 1 | 8–13 |

## The suite on develop

`boteval strength` on develop `86fd214c9`: **2825 / 3013** with this round's
two positions in, 1 new miss each way (each position misses on develop and
passes on its branch; 187 known). With `judged137-1` the suite is 2826 / 3013
with 0 new misses, and so it is with `judged137-2`.

## The random sample: 80 decisions, 0 clear misses

A seeded sample (seed 137) drew 4 windows per game from turns 4–12 where the
deciding seat had at least two distinct real moves (not passes or mana). Each
window was judged against the board, the deciding seat's hand and the priced
candidates.

| table | windows | clear misses | marginal |
|---|---|---|---|
| H1 | 16 | 0 | 0 |
| H2 | 16 | 0 | 1 (13710200 seq 370: Pongify at an attacking Geode Rager, +1.27, passed at 15 life with two untapped blockers) |
| H3 | 16 | 0 | 1 (13710302 seq 533: Panoptic Projektor tapped in the opponent's end step for nothing, over a +1.20 Clue) |
| H4 | 16 | 0 | 0 |
| H5 | 16 | 0 | 0 |
| **all** | **80** | **0 (Wilson 0–4.6%)** | 2 |

judged131's heads-up sample was 2 of 80 (0.7–8.7%) and judged135's 1 of 80
(0.2–6.7%). All three intervals overlap.

## The scans

Targeted scans over every game: the losing seat's last three turns (every
window where the pick sat more than 3 below the window's top price, passes
with a priced move above zero, blocks), removal held across a turn, and
commander damage near 21.

| issue | position | outcome |
|---|---|---|
| **#10111** (new) a held removal card cast at its other face | seed 13710400, turn 4, seq 133: Swift End held at Atraxa (+4.20), then Murderous Rider cast as a creature (+3.25). Atraxa took Lightning Greaves next turn and the seat died on turn 7 | **fixed**, `Config.HeldRemovalKeepsOtherCasts` (`feat/bot-r11-judged137-1`) |
| **#10121** (new) an Aura's exile of its host taken last as a mana sink | seed 13710202, turn 11, seq 533: at 12 life, Tocasia's Dig Site's surveil (+0.50) over Redemption Arc's exile of Demon of Fate's Design (+11.96). The Demon and four more swung for 16, **the game lost** (10 without the Demon) | **fixed**, `Config.HostExileNotSink` (`feat/bot-r11-judged137-2`) |
| #6770 (open) a hold loses its mana to the turn | seed 13710500, turn 6, seq 279: Curtains' Call held at Titania and Skola Grovedancer (+17.61), then Gonti from the command zone (+8.82) tapped the seat out; Curtains' Call went a full turn later, and the seat lost on turn 8 | evidence added |

That's 3 wrong windows from 3 causes in 20 games, **0.15 a game**, against
judged131's 0.30 and judged135's 0.10 (both heads-up, 20 games each).

**Looked at, not filed:**
- **Seed 13710400, turn 5, seq 200.** Champion of Dusk (+6.72) over the held Infernal Grasp at Atraxa (+3.60) tapped the seat out before Lightning Greaves landed. The take is worth more than the held card, so this is the pricing (Atraxa at 4 commander damage priced 3.60), left for the lane that holds the pricing files.
- **Seed 13710402, turn 10.** At 16 commander damage from Atraxa, both Vampire Demons attacked Nissa rather than staying home as flying blockers, and Atraxa hit for 20. Olivia's Wrath killed Atraxa the next turn, and Ugin's −X ended the game. Marginal.
- **Seed 13710301, turn 10.** Fateful Absence was held at Hellkite Tyrant through the opponent's main phase and cast once the attack was declared, then three chump blocks. The board was lost either way. Not a miss.
- **Seed 13710502, turn 13.** Withering Torment was held at Mari at 9 life against a much larger board. No single removal changed the swing. Not a miss.

## Measurements

| measurement | develop `86fd214c9` | `judged137-1` | `judged137-2` |
|---|---|---|---|
| strength suite | 2825 / 3013 (1 new miss: the branch's position) | **2826 / 3013, 0 new misses** | **2826 / 3013, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120 | the same 24 games (winners, seatings and turns) | the same 24 games |
| head to head, each switch on vs off, `--lockstep --block-grace 0 --turn-budget 40 --oracle-text`, every deal in both seatings | | `heuristic` vs `heuristic-without:HeldRemovalKeepsOtherCasts`, `lcc-blood-rites` against atraxa-superfriends, otc-grand-larceny, dsc-death-toll and mkc-deadly-disguise (seeds 13720000–015, 100–115, 200–215, 300–315): **65 / 128, 50.8% (42.2–59.3)**; on 1, off 0, 63 split | `heuristic` vs `heuristic-without:HostExileNotSink`, `mkc-blame-game` against dsc-miracle-worker, atraxa-superfriends, otc-most-wanted and lcc-ahoy-mateys (seeds 13730000–015, 100–115, 200–215, 300–315): **64 / 128, 50.0% (41.5–58.5)**; on 0, off 0, 64 split |
| replay | | seed 13710400: the Rider is held; Swift End goes on the opponent's turn, the Rider later from exile (the seat still loses on turn 7) | seed 13710202: Laser Screwdriver, then the Arc's exile of the Demon; the seat lives through turn 11 and loses on turn 12 |

A first version of `judged137-1` matched any cast of the held card, the same
face at another target included. It stopped Withering Torment at an attacking
Vampire Demon under a held pick worth more, which is the hold's own combat
release (seed 13720105). Its head to head was 62 / 128: on 2, off 4, 58 split. The kept version matches only another face.

**Games: 485 in all.** That's the 20 judged games, 2 × 128 head-to-head games
for the kept switches, 128 for the first version of `judged137-1`, 3 diagnosis
replays, 6 replays of the judged deals (switch on and off, and the first
version's), and 3 × 24 strength games against the pin. All runs used `--no-tally`.
