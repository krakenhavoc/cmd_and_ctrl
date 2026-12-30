# Judged positions, judged151 (#3615, S75)

40 all-heuristic **four-seat** Commander games on develop `615cb5c9d`
(roll-up 183). Every table ran `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. The dump's 35
`reversible_card` printings were flattened to their front face, its 2,411
art-series rows dropped and its 27 doubled `X // X` names cut. The tables
were dealt from the 32 precon and wide decks with a seeded shuffle (seed
151). No earlier round used seeds 1515xxxx. There were 0 stalls, 0 rejected
moves and 0 fallbacks across 93,481 decisions. Nothing was dropped from the
decision logs, and every game was decided.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| F1 | 15150100–103 | otc-grand-larceny 0, blc-animated-army 1, mkc-blame-game 3, lcc-ahoy-mateys 0 | 9–14 |
| F2 | 15150200–203 | dimir-ninjas 1, m3c-eldrazi-incursion 0, dsc-miracle-worker 3, blc-family-matters 0 | 13–17 |
| F3 | 15150300–303 | dsc-endless-punishment 0, mkc-deadly-disguise 1, lcc-explorers-of-the-deep 0, dsc-death-toll 3 | 8–11 |
| F4 | 15150400–403 | jund-landfall 1, azorius-counters 0, m3c-creative-energy 0, atraxa-superfriends 3 | 12–18 |
| F5 | 15150500–503 | mkc-revenant-recon 1, blc-peace-offering 2, m3c-tricky-terrain 0, m3c-graveyard-overdrive 1 | 10–15 |
| F6 | 15150600–603 | blc-squirreled-away 0, mkc-deep-clue-sea 0, selesnya-tokens 2, lcc-blood-rites 2 | 9–17 |
| F7 | 15150700–703 | lcc-veloci-ramp-tor 1, dsc-jump-scare 2, otc-quick-draw 1, otc-desert-bloom 0 | 11–16 |
| F8 | 15150800–803 | otc-most-wanted 1, group-hug 0, mardu-vampires 3, golgari-reanimator 0 | 8–16 |
| F9 | 15150900–903 | blc-peace-offering 1, blc-animated-army 0, m3c-tricky-terrain 1, mkc-revenant-recon 2 | 10–23 |
| F10 | 15151000–003 | atraxa-superfriends 2, selesnya-tokens 0, mardu-vampires 2, mkc-deadly-disguise 0 | 10–16 |

## The random sample: 80 decisions, 0 clear misses

A seeded sample (seed 151) drew 2 windows per game from rounds 4–12 where
the deciding seat had at least two distinct real moves (not passes or
mana). Each window was judged against the board, the deciding seat's hand
and command zone, and the priced candidates. In 48 the pick was the top
price. The other 32 were instants held for an opponent's turn, a turn
plan whose later member was the top price, a card cast from exile before
it expires, or picks under 2 apart.

| part | windows | clear misses | Wilson 95% |
|---|---|---|---|
| four-seat | 80 | 0 | 0–4.6% |

judged150's sample was 0 of 128 (0–2.9%), judged149's 0 of 68 (0–5.3%) and
judged147's 0 of 80 (0–4.6%). All the intervals overlap.

## The scans

1. The losing seats' last three rounds: every window where the pick sat
   more than 3 below the window's top price, and every pass with a real
   move priced above 2. That gave 1,354 windows in 117 groups (one seat,
   one top card, one game). Nearly all were instants held for an
   opponent's turn.
2. For each group whose top was priced above 5 (89 groups), whether the
   seat ever cast or activated that card before it died: 23 groups never
   did. Eight of those were land drops that a loot or landfall payoff went
   ahead of. Of the other 15, seven were read in full (the two filed
   below and five in "Looked at"). The other eight, priced 5.3 to 6.4,
   were read at the window level only: holds for an opponent's turn,
   main-phase waits and two-turn plans. None was a clear miss on its
   face.
3. Every losing seat's last turn of opponents' combats where it had a
   cast or activation on offer priced above 2 (14 seats). Each was read.

| issue | position | outcome |
|---|---|---|
| **#10268** (new, tier 3): a held instant passes through the last instant-speed window when an opponent's Teferi, Time Raveler is on the stack | Seed 15151002 (F10), round 9, seqs 1691–1694. heuristic1 (mkc-deadly-disguise, 35 life) held Path to Exile ("hold for an opponent's turn", +7.29 at Elenda's Hierophant, +6.40 at Edgar Markov) through two priority windows with Teferi on the stack. Teferi resolved, and Path was never on offer again. heuristic1 chump-blocked three Vampires next round and died with Path in hand | filed. `judged-55ee2ad8-1694-s1`, known miss |
| **#10269** (new, tier 2): the turn plan's next member loses its mana to an instant cast in response to the plan's own first spell | Seed 15150502 (F5), round 9, seq 1529. heuristic1 (m3c-graveyard-overdrive, 10 life) chose "Night's Whisper → Disa the Restless (+9.31)". With Night's Whisper on the stack it cast Suffer the Past for X=2 (+1.50). That spent the only untapped Swamp, so Disa (`{4}{B}{R}{G}`, exactly the 7 sources left) was never on offer again. The seat died without recasting it | filed. `judged-5bb523e0-1529-s1`, known miss |

That's 2 wrong windows from 2 causes in 40 games, **0.05 a game**. judged150
had 0.05, judged149 0.05 and judged147 0.03.

**Looked at, not filed:**
- **Seed 15151003 (F10), round 10, seq 2158.** At 47 life, selesnya-tokens cast
  Trostani from the command zone (+4.53) "before the flash hold". That
  left Secure the Wastes, held at X=9 (+8.20), at X=1. It is
  `FlashHoldRestKeepsMana` working as designed: half the hold (4.10) is
  under the cast. The seat died to Atraxa's flying commander damage,
  which the Warriors couldn't have blocked. Marginal.
- **Seed 15150503 (F5), round 8, seq 1535.** At 7 life, m3c-graveyard-overdrive
  took the plan Mortivore → Abrade (+27.29) over holding Kozilek's Return
  (+12.90 as a hold), which kills only the 1/1s of a board with two 3/3s.
  Not a miss.
- **Seed 15150803 (F8), rounds 6–8.** group-hug held Abrade for 116
  windows and died with it. In its last combat it was on 1 life, facing
  two flying 4-power attackers, and Abrade's 3 damage killed neither.
  Not a miss.
- **Seed 15150703 (F7), round 10.** At 1 life, the Pongify seat held
  Pongify through a five-creature attack. One removal couldn't stop it.
  Not a miss.
- **Seed 15150702 (F7), rounds 5–8.** Resculpt was held for 33 windows at
  +4 to +9.56 and never cast, because no window needed it at instant
  speed. Marginal.

## Positions and the ledger

Both windows are in the judged corpus with a known-miss file each
(`testdata/strength/known-misses/`). This round changes no code, so there
is no head to head and no strength-against-the-pin delta. `boteval
strength --no-games` on develop `615cb5c9d` with the two positions added:
**2870 / 3057**. Judged is 2443 / 2630, with 185 known misses and these 2
new ones. `TestStrengthSuite` passes with the two ledger files.

#10269 has a precedent seam: `planMemberStrandedBy` (`tax.go`) applied to a
move's cost, beside `takeSpendsHeld`. Its hook point is `decideGeneral`'s
take chain in `heuristic.go`, a pricing file bot360 holds this round. The
plan memory it reads isn't in a frozen position either (see the issue). #10268
needs a wire field for a stack item's opponent-facing sorcery-timing
statement, which the engine already declares (`game/cast_timing.go`).
