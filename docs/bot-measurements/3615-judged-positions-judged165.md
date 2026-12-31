# Judged positions, judged165 (#3615, S75)

I played 24 all-heuristic **four-seat** Commander games on develop
`0d3a5a3fd` (roll-up 209). Every table ran `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. As in judged164 I
flattened the dump's 35 `reversible_card` printings to their front face,
dropped its 2,411 art-series rows and cut its 27 doubled `X // X` names to
one. I dealt the six tables from the 32 precon and wide decks with a seeded
shuffle (seed 165). No earlier round used seeds 1651xxxx–1656xxxx. All 24
games ended `last_standing`, with 0 stalls, 0 rejected moves and 0
fallbacks across 62,420 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| T1 | 16510000–003 | dsc-miracle-worker, selesnya-tokens, mkc-deadly-disguise, mkc-blame-game | mkc-blame-game 2, dsc-miracle-worker 1, selesnya-tokens 1 | 14–17 |
| T2 | 16520000–003 | lcc-blood-rites, blc-squirreled-away, m3c-creative-energy, blc-animated-army | lcc-blood-rites 2, m3c-creative-energy 1, blc-squirreled-away 1 | 12–21 |
| T3 | 16530000–003 | atraxa-superfriends, mkc-deep-clue-sea, dsc-jump-scare, otc-grand-larceny | atraxa-superfriends 3, dsc-jump-scare 1 | 12–18 |
| T4 | 16540000–003 | otc-most-wanted, dsc-endless-punishment, m3c-tricky-terrain, golgari-reanimator | dsc-endless-punishment 3, golgari-reanimator 1 | 10–15 |
| T5 | 16550000–003 | lcc-ahoy-mateys, group-hug, azorius-counters, dsc-death-toll | dsc-death-toll 2, group-hug 1, lcc-ahoy-mateys 1 | 15–21 |
| T6 | 16560000–003 | mkc-revenant-recon, m3c-graveyard-overdrive, mardu-vampires, lcc-explorers-of-the-deep | mardu-vampires 2, mkc-revenant-recon 1, lcc-explorers-of-the-deep 1 | 9–18 |

## Method: decisive turns

As in judged157–164, the decisive turns are each losing seat's last rounds
and the winner's last round, with a wider ring around them. I scanned:

1. a pass while a real move (a cast, an activation or a special action)
   was priced above +4, with no hold, wait, plan, keep or kill as the
   reason;
2. a pick more than 4 below the window's top price, with the same
   exemptions;
3. every block window of a seat in the round it died;
4. the last rounds of every seat death: each pass with a cast or an
   activation above +2 on offer;
5. new this round: every window over all 24 games where the bot took a
   move priced below −1 while something priced at least 1 higher was on
   offer (moves taken for a reason the price does not carry).

Scans 1 and 2 flagged 64 windows in the wide ring (54 in the narrow one),
and I read each with the deciding seat's next windows in the turn. Scan 3
found 128 windows. The blocks among them chumped to survive. Each of the
three "No blocks" had one small blocker on offer, and the seat lived
through that combat. Scan 4 found only the two planned sweeps below. Scan 5
found six windows, all Walking Ballista pings, and three of them are the
miss. `boteval redecide` replayed it, and the replay matched its log.

## The miss

| issue | position | outcome |
|---|---|---|
| **#10437** (new, tier 2): a ping kill at a seat the attack already kills, on an attack it overcounts | `judged-de8a268b-1762-s2`. Seed 16530000 (T3, game 1), round 11, seqs 1762, 1765 and 1768. dsc-jump-scare swung six creatures at atraxa-superfriends, on 21 and the last seat left. Atraxa (6/6, lifelink) blocked a 5/5 trampling Wurm token. The bot then took Walking Ballista's three counters off one by one at Atraxa's player: "ping kill: 3 from pings for heuristic0's last -3", then "-4" and "-5". By its own reckoning the swing already killed with 3 to spare. It didn't: the swing left the seat on 5, and the Ballista ended as a 0/0 | **fixed**, `judged165-1` |

That's **1 wrong window from 1 cause in 24 games (0.04 a game)**, the same
rate as judged164's. It didn't change who won: dsc-jump-scare won the game
in round 12 both ways.

**Looked at, not filed:**
- **Seed 16550002 (T5), round 13, seq 2763.** dsc-death-toll cast Bitter
  Triumph at Kynaios and Tiro (+2.77) in its beginning of combat, with the
  same card at Ramirez DePietro priced +7.83 and held. Killing Kynaios
  opened the attack it then made (6 damage and Champion of Dusk). That is
  #9038's opened-attack release, by design. Seed 16550000's Putrefy at
  Kynaios (seq 2612) is the same, and that attack went in for the kill.
- **Seed 16550002 (T5), round 7, seqs 1499–1504.** azorius-counters cast
  Austere Command, then Dawn's Truce with its gift in response: hexproof
  and indestructible for its own permanents, a one-sided sweep. That's
  good play.
- **Seed 16550000 (T5), round 9** (Supreme Verdict) and **seed 16510000
  (T1), round 13** (Austere Command): wipes kept for the second main phase
  while the creatures they remove attack first. Both were cast after
  combat as planned. In the second, the bot answered its own Austere
  Command with Anguished Unmaking at Lifecrafter's Bestiary, an artifact
  the sweep leaves, for 3 life. That's defensible.
- **Seed 16560003 (T6), round 8, seq 1655.** mkc-revenant-recon on 31
  swung everything at a 28-life mardu-vampires board ("dead to the
  crack-back anyway, the swing is the only out") and died to the Edgar
  Markov crack-back the next round, so the read held.
- The other flags were instant removal held for an opponent's turn and
  cast later (Path to Exile, Assassin's Trophy, Suspended Sentence, Pile
  On, Generous Gift), land drops before a bigger cast, payoffs before the
  land drop, two-turn plans, and Skullclamp equips that the cast still
  pays for.

## The fix

**#10437, `feat/bot-r12-judged165-1`**, under the existing
`Config.PingKills` (#6610) and `Config.LifelinkBlocks` (#6727). There's no
new Config field, because the pricing files (`config_*`) are held by
another lane this round (#9917).

`pingFinish` (`pinger.go`) pings a seat when its life, less what the bot's
unblocked attackers will deal it after blocks, is within the pings' reach.
It had two gaps:

1. **No check that the pings are needed.** When the attack alone covers
   the seat's life, the remainder is 0 or less, and "within reach" still
   held. A seat the swing already kills is now skipped, as
   `activation_kill.go` (eng15) already does for the same estimate.
2. **`unblockedAttackDamage` overcounted.** A blocked trampler counted its
   whole power. It now counts only its overflow past its declared
   blockers (`trampleAbsorb`, CR 702.19b), and the defender's declared
   lifelink blockers' combat damage comes off (CR 702.15b, dealt with the
   rest at once, CR 510.2), under `Config.LifelinkBlocks` as
   `lifelink_blocks.go` reads it. The Wurm's 5 went into Atraxa's 6
   toughness, and Atraxa gained 6. So the seat was going to 21 − 19 + 6 =
   8, out of reach of three pings. `activation_kill.go` reads the same
   estimate, so its kills err low the same way.

Under `boteval redecide` the window now goes "Pass priority", with the
counters kept.

## Measurements

**Same-seed replays** of the round's 24 games, with the same flags less the
decision log, on the branch: **23 of 24 end the same** (rounds, winner and
every seat's final life). The 24th is the cause game, seed 16530000.
dsc-jump-scare still wins in round 12, and the only change is the dead
atraxa-superfriends seat's final life (−3 on develop, −5 on the branch):
the counters kept went in later. The branch's games had 0 stalls, 0
rejected moves and 0 fallbacks. I didn't replay develop itself this round.
The logged games are develop's, so a develop replay is only a lockstep
check.

**`boteval strength --tables curated --seeds 4`** against pin
`7f9090ce8b6f`, with the suite including this branch's position:

| | `judged165-1` | develop `0d3a5a3fd` |
|---|---|---|
| games | **17 / 24 (70.8%, 50.8–85.1%, Elo +154)**, pairs 5 / 0 / 7, 0 stalls | 17 / 24, pairs 5 / 0 / 7 (judged164's run of the same command on this commit) |
| suite | **2909 / 3094, 0 new misses**, 185 known | 2908 / 3094: 1 new miss, `judged-de8a268b-1762-s2`, and the same 185 known |

My develop games run was killed for memory beside the full test run, so
the develop column's games are judged164's (the same commit, command and
pin). Its suite figure is my own run (`--no-games`) over the branch's
suite.

There's no head to head. The change has no switch of its own, because the
`config_*` files are held this round, and it moves one window in 24 games.

**Unit tests** (`ping_combat_kill_test.go`, fixed tables): a seat the
unblocked attack kills isn't pinged, and one more life is; a trampler held
by a 6/6 sends nothing, and over a 2/2 it sends 3; a lifelink blocker's
gain comes off, and without lifelink, or with `LifelinkBlocks` off, the
ping is taken as before. All three fail on develop.
