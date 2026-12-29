# Judged positions, judged140 (#3615, S75)

20 all-heuristic **heads-up** Commander games (40 life) on develop `02bf55c8a`
(roll-up 166). judged131, judged135 and judged137 were the last heads-up
rounds. Every table ran `--seats heuristic,heuristic --rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --no-tally`, `GOMAXPROCS=1`, with decks from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face). No earlier round used seeds 1401xxxx, and no pairing repeats
judged131's, judged135's or judged137's. There were 0 stalls, 0 rejected moves
and 0 fallbacks, nothing was dropped from the decision logs, and every game
was decided.

| table | seeds | decks (games won) | turns |
|---|---|---|---|
| H1 | 14010100–103 | dsc-jump-scare 3, otc-quick-draw 1 | 7–13 |
| H2 | 14010200–203 | lcc-explorers-of-the-deep 3, m3c-eldrazi-incursion 1 | 7–10 |
| H3 | 14010300–303 | otc-desert-bloom 2, lcc-veloci-ramp-tor 2 | 8–15 |
| H4 | 14010400–403 | dsc-endless-punishment 4, mkc-revenant-recon 0 | 8–14 |
| H5 | 14010500–503 | golgari-reanimator 2, mardu-vampires 2 | 7–10 |

## The suite on develop

`boteval strength --no-games` on develop `02bf55c8a`: **2831 / 3019** with this
round's two positions in, 1 new miss (`judged-41b81ca6-462-s1`; 187 known).
The branch is **2832 / 3019, 0 new misses**.
Rebased onto develop `7e699a831` (roll-up 167): develop 2835 / 3023 with 1
new miss (the same position), the branch **2836 / 3023, 0 new misses**.

## The random sample: 80 decisions, 1 clear miss

A seeded sample (seed 140) drew 4 windows per game from rounds 4–12 where the
deciding seat had at least two distinct real moves (not passes or mana). Each
window was judged against the board, the deciding seat's hand and the priced
candidates.

| table | windows | clear misses | marginal |
|---|---|---|---|
| H1 | 16 | 0 | 0 |
| H2 | 16 | 0 | 0 |
| H3 | 16 | 0 | 0 |
| H4 | 16 | 1 (14010402 seq 462: Cemetery Reaper exiles Lazav's copy target, #10145) | 0 |
| H5 | 16 | 0 | 0 |
| **all** | **80** | **1 (Wilson 0.2–6.7%)** | 0 |

judged131's heads-up sample was 2 of 80 (0.7–8.7%), judged135's 1 of 80
(0.2–6.7%) and judged137's 0 of 80 (0–4.6%). All four intervals overlap.

## The scans

Targeted scans over every game: the losing seat's last three rounds (every
window where the pick sat more than 3 below the window's top price, passes
with a priced move above 2, blocks), removal held across a turn, and the
held flash creatures.

| issue | position | outcome |
|---|---|---|
| **#10145** (new) a take exiles the graveyard card a waiting move worth more targets | seed 14010402, round 9, seq 462: Lazav's copy of Ethereal Investigator (+8.65) waited as the sink taken last, and Cemetery Reaper exiled the same card (+6.25), the only creature card in the graveyard. The seat lost in round 14 | **fixed**, `Config.TakeKeepsHeldGraveyardTarget` and `Config.RefuseSameCopy` (`feat/bot-r11-judged140-1`) |
| #6770 (open) a hold loses its mana to the turn | seed 14010401, round 11, seqs 579–592: Lazav's copy of Tangletrove Kelp for X=7 (+14.70) waited for a later window, then Alandra, Sky Dreamer (+3.30) and Unshakable Tail (+3.75) spent the mana it needed. The seat (12 life against 42) lost in round 13 | evidence added |

That's 2 wrong windows from 2 causes in 20 games, **0.10 a game**, against
judged131's 0.30, judged135's 0.10 and judged137's 0.15 (all heads-up, 20
games each).

**Looked at, not filed:**
- **Seed 14010100, rounds 5–8.** Crackling Spellslinger, a 5-mana flash 3/3, was held for an opponent's turn for four rounds (+2.17) and cast in the end step of round 8. In rounds 6 and 7 the mana went to Resculpt and Diluvian Primordial, which were worth more. Not a miss.
- **Seed 14010100, round 10, seq 493.** Reality Shift, held at Arixmethes (+15.39), was cast at the attacking Fear of Sleep Paralysis (+8.05) in an all-in swing for the kill, and the seat lived at 1. The hold's combat release. Not a miss.
- **Seed 14010303, rounds 7–9.** Path to Exile and Swords to Plowshares were held through the opponent's main phases and cast at Yuma and Moraug once they attacked. Not a miss.
- **Seed 14010503, round 8.** Damnation waited for the second main phase so the Vampires could swing first (heuristic1 from 10 to 4), then wiped. Not a miss.
- **Seed 14010503, round 10, seq 585.** Kodama's Reach and Lumra, Bellow of the Woods (a +19.98 plan) over Cauldron of Essence returning Massacre Wurm (+11.84) against a board of Vampire tokens. The seat won. Marginal.

## Measurements

| measurement | develop `02bf55c8a` | `judged140-1` |
|---|---|---|
| strength suite | 2831 / 3019 (1 new miss: the branch's position) | **2832 / 3019, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | **the same 24 games** (winners, seatings and turns) |
| head to head: `heuristic` vs `heuristic-without:TakeKeepsHeldGraveyardTarget+RefuseSameCopy`, `mkc-revenant-recon` against dsc-endless-punishment, golgari-reanimator, mkc-deadly-disguise and lcc-blood-rites (seeds 14020000–015, 100–115, 200–215, 300–315), every deal in both seatings, `--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text` | | **64 / 128, 50.0% (41.5–58.5%)**: on 0, off 0, 64 split; 63 of 64 deals the same length in both seatings, 0 stalls |
| replay of seed 14010402 | mkc-revenant-recon loses in round 14 | Lazav copies Ethereal Investigator; mkc-revenant-recon **wins** in round 13 |

A first version (the first switch alone) was measured and not kept as it
was. Its head to head was 64 / 128 (50.0%, 41.5–58.5%), every deal split. In
its replay of seed 14010402, Lazav, with the Reaper's take dropped, became a
copy of Copy Catchers four times in one main phase at {2} each (round 8, seqs
376–385): it was a copy of Copy Catchers already. The Reaper's exile of that
card had hidden it. The seat lost in round 10 instead of 14. The second
switch, `RefuseSameCopy`, refuses the repeat copy.

**Games: 327 in all.** That's the 20 judged games, 2 × 128 head-to-head games
(the kept switches and the first version), 3 replays of seed 14010402, and
2 × 24 strength games against the pin. All runs used `--no-tally`.
