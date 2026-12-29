# Judged positions, judged129 (#3615, S75)

24 all-heuristic four-seat Commander games (free for all) on develop
`5e18f9b42` (roll-up 149). Mid-game decision points (rounds 5–9) were
sampled at random and judged against the best play, then three targeted
scans were run over every game. judged128 played only team tables; this
round is back at free-for-all tables. Every table ran `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --no-tally`, `GOMAXPROCS=1`, with decks from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face). No earlier round used seeds 1291xxxx or 1292xxxx. There were 0
stalls.

T1's jund-landfall games hit `decisionlog.DefaultMaxBytesPerGame` (256 MiB)
by about round 3. I played T1 with a local build that turned the cap off.
That change isn't committed.

| table | seeds | decks (games won) |
|---|---|---|
| T1 (wide) | 12910100–107 | atraxa-superfriends 6, dimir-ninjas 1, group-hug 1, jund-landfall 0 |
| T2 (Bloomburrow precons) | 12910200–207 | blc-peace-offering 6, blc-animated-army 1, blc-squirreled-away 1, blc-family-matters 0 |
| T3 (curated) | 12910300–307 | orzhov-aristocrats 4, mono-blue-artifacts 3, izzet-spellslinger 1, gruul-counters 0 |

## The suite on develop

`boteval strength --no-games` on develop `5e18f9b42`: **2809 / 2999, 0 new
misses** (190 known), the same as judged128's last count on roll-up 148. With
this round's two positions added, develop is 2809 / 3001 with 2 new misses
(both new positions). Each branch passes its own: **2810 / 3000, 0 new
misses** on each.

## The random sample: 72 decisions, 0 clear misses

`sample.py` drew 3 windows per game from rounds 5–9 where the deciding seat had
at least two real moves (not passes or mana): its own main phase or combat,
or another seat's declare-attackers, declare-blockers or end step, or a
non-empty stack. Seeded 129, 24 per table. Each window was judged against
the board, the hand and the candidates the heuristic priced.

| table | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 24 | 0 | 1 (Lord Windgrace idle, seed 12910102 round 9: it is in #9994 below) |
| T2 | 24 | 0 | 0 |
| T3 | 24 | 0 | 0 |
| **all** | **72** | **0 (Wilson 0–5.1%)** | 1 |

The windows ran from land and spell sequencing, held instants and flash
creatures, Kodama of the East Tree picks, Kynaios and Tiro land offers and
declined Grothama fights to attacks on planeswalkers, chump blocks and
trigger orders. Two I opened further were right. At seed 12910201 the tapped
Wooded Ridgeline over a Forest is right because Pyreswipe Hawk and the Boots
equip used all five mana. At seed 12910200 round 9 the attack does take Jace,
the Mind Sculptor (at 2), with Emeria Angel.

## The scans

- **Discards and choices** (93 discard, sacrifice, search and mode picks in T2
  and T3; I opened the 4 largest discards). One clear miss, at seed 12910305,
  round 8, seq 1526: heuristic2 owed 8 discards from 15 cards and threw
  **Mana Drain**, keeping Counterspell and Negate. **#9983**, fixed on
  `feat/bot-r11-judged129-1`.
- **Planeswalkers left idle** (`pwscan.py`: each turn in rounds 5–9 where a
  plus ability was on offer and the walker went unused). It flagged 5 turns: 3 wrong, 2 false flags.
  - Seed 12910102, round 8, seq 1307 (Lord Windgrace, jund-landfall): the bot
    played its 13th land over the +2 that draws two for it. **#9991**, fixed
    on `feat/bot-r11-judged129-2`.
  - The same game, rounds 8 and 9: the +2 priced at 0 when it would discard
    Heroic Intervention, and Windgrace stayed idle. Seed 12910106, round 9,
    seqs 1866–1894: Ugin, Eye of the Storms's +2 waited behind a Liliana
    cast, and Beast Within killed Ugin in between. **#9994** (tier 3), filed,
    not fixed: the walker's price is likely in the pricing files bot306 holds.
  - The other two were false flags: the scan read only plus and minus
    rows as used. At seed 12910101 round 5, The Eternal Wanderer was cast
    from exile after combat and made its 0 Samurai. At seed 12910107 round
    5, Kaito was cast that turn and used its 0 after combat.
- **Main-phase passes with a priced play over +3** (2): both are held for
  the second main phase behind a lethal swing. That's right.

## Against judged128

judged128 published no random sample. All of its misses came from targeted
scans: 4 wrong windows from 2 causes in 28 team-table games, 0.14 a game.
This round's scans found 4 wrong windows from 3 causes in 24 free-for-all
games, 0.17 a game: the Mana Drain discard, the land over the loot, the idle
Windgrace and the Ugin sequencing. The 72-window random sample is new this
round, with 0 clear misses (upper 95% bound 5.1%). The heuristic's
everyday choices hold up. The misses left are in rarer rules: a twin rule
that read one purpose field too strictly, and a loot rule that read any
landfall payoff as a reason to stop.

## #9983: Mana Drain and its plain twins

`discard_twin.go` (#9669) raises a cheaper twin to the keep value of the
card it beats. The twins are compared on their whole `PurposeView`, so Mana
Drain's `counter_refunds_mana` made it no one's twin. It kept 2.00 against
Counterspell's and Negate's 3.10 (both cheaper twins of Force of Negation).
`Config.DiscardTwinCountsRefund` compares the purposes without the refund. It
asks the better twin to refund if the other does, and counts a refund the other
lacks as better at the same cost. A twin also keeps what the card it beats
keeps after its own twins, so Mana Drain (3.20) > Counterspell (3.10) > Force
of Negation (3.00). The cleanup now discards Third Path Iconoclast with the
lands and the rocks. Strength position `judged-3877209b-1526-s2`.

| measurement | develop | branch |
|---|---|---|
| `judged-3877209b-1526-s2` | Mana Drain discarded (miss) | Third Path Iconoclast discarded (pass) |
| strength suite | 2809 / 3000, 1 new miss (this position) | **2810 / 3000, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | the same 24 games |
| head to head, T3's decks (both have Mana Drain), seeds 12920000–023, both seatings | | 24 / 48, 50.0% (36.4–63.6%), all 24 pairs split |

## #9991: the loot before the drop beside a landfall payoff

`land_loot.go`'s `LandLootBeforeDrop` (#7652) stood down whenever
`landfallPayoff` was non-zero. Here it was 1.45, Earthbender Ascension's
counter for the earthbent Woodland Cemetery. The +2's two draws find a land
about 6 times in 10, and that land is still the drop.
`Config.LandLootRisksLandfall` loots first when the payoff × the chance of a
landless draw is below the extra card (`landLootCard`). A payoff worth more
(a five-card landfall, in the tests) keeps the land first. Courser of
Kruphix's 1 life no longer does. Strength position `judged-1bcbfcc8-1307-s2`.

| measurement | develop | branch |
|---|---|---|
| `judged-1bcbfcc8-1307-s2` | Play Swamp (miss) | Lord Windgrace's +2 (pass) |
| strength suite | 2809 / 3000, 1 new miss (this position) | **2810 / 3000, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | the same 24 games |
| head to head, T1's decks (the jund-landfall table), seeds 12920100–123, both seatings | | 26 / 47 decided, 55.3% (41.2–68.6%) |

Head to head: `heuristic` ×2 against `heuristic-without:LandLootRisksLandfall`
×2, `--rotate`, played twice with the teams swapped (`a,a,b,b`, then
`b,b,a,a`), lockstep, `--block-grace 0`, turn budget 40, `--oracle-text`, 0
stalls. Of the 23 deals decided in both seatings, the same policy won both in
6 (on 4, off 2) and 17 split. Seed 12920108 ended with no single survivor in
the swapped seating (the switch on won the other). It beats no noise, and it
removes a clearly wrong land drop with no regression in the games or the suite.

## Games

**192 games**: the 24 judged games, 48 head-to-head games for each fix, and
three 24-game strength runs against the pin (develop, then each branch). The
arena games ran with `--no-tally`, and the strength runs' tally files weren't
committed. No new seed range overlaps an earlier round.
