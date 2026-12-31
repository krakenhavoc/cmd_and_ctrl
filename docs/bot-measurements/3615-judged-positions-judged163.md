# Judged positions, judged163 (#3615, S75)

I played 24 all-heuristic **four-seat** Commander games on develop
`a07a771d4` (roll-up 204). The branch is rebased on `0a18aa698`
(roll-up 206). Every table ran `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. I flattened the
dump's 35 `reversible_card` printings to their front face, dropped its
2,411 art-series rows, and cut its 27 doubled `X // X` names to one. I dealt
the six tables from the 32 precon and wide decks with a seeded shuffle
(seed 163). No earlier round used seeds 1631xxxx–1636xxxx. All 24 games
ended `last_standing`, with 0 stalls, 0 rejected moves and 0 fallbacks
across 56,294 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| T1 | 16310000–003 | otc-quick-draw, mkc-revenant-recon, jund-landfall, blc-family-matters | otc-quick-draw 2, blc-family-matters 1, jund-landfall 1 | 10–15 |
| T2 | 16320000–003 | lcc-ahoy-mateys, mardu-vampires, m3c-eldrazi-incursion, otc-desert-bloom | mardu-vampires 3, otc-desert-bloom 1 | 9–16 |
| T3 | 16330000–003 | dsc-endless-punishment, dsc-death-toll, lcc-veloci-ramp-tor, group-hug | dsc-endless-punishment 2, dsc-death-toll 1, lcc-veloci-ramp-tor 1 | 8–16 |
| T4 | 16340000–003 | m3c-tricky-terrain, atraxa-superfriends, lcc-explorers-of-the-deep, dsc-miracle-worker | atraxa-superfriends 2, m3c-tricky-terrain 1, dsc-miracle-worker 1 | 13–20 |
| T5 | 16350000–003 | blc-animated-army, azorius-counters, otc-grand-larceny, m3c-graveyard-overdrive | blc-animated-army 2, m3c-graveyard-overdrive 1, azorius-counters 1 | 11–13 |
| T6 | 16360000–003 | blc-peace-offering, mkc-blame-game, mkc-deadly-disguise, golgari-reanimator | mkc-blame-game 2, golgari-reanimator 1, mkc-deadly-disguise 1 | 10–17 |

## Method: decisive turns

As in judged157–162, the decisive turns are each losing seat's last two
rounds and the winner's last round. I scanned them, and a wider ring (the
losers' last eight rounds and the winner's last four), with three scans:

1. a pass while a real move was priced above +4, with no hold, wait, plan,
   keep or kill as the reason;
2. a pick more than 4 below the window's top price, with the same
   exemptions;
3. every block window where the unblocked attackers' power was at least
   the defender's life and the pick was No blocks or Done blocking.

They flagged 44 windows in the wide ring (8 in the narrow one), plus 11
block windows, and I read every one in full: the board, the deciding
seat's hand and command zone, every seat's life, the top prices and the
turn's log. Beside them, I read all 72 seat deaths from their last
decisions, and, for each death with an instant in hand or mana up, every
window of the seat's last round where it passed with a cast or an
activation on offer. A fourth scan then took every cast of a held instant
made while an opponent's stack item targeted its pick, which is how the
cause below turned up four times. `boteval redecide` replayed each window
below, and each replay matched its log.

## The misses

| issue | position | outcome |
|---|---|---|
| **#10412** (new, tier 2): held removal released at whatever creature an opponent's counter trigger targets | `judged-d6693d69-908-s1`. Seed 16310000 (T1, game 1), round 5, seq 908. mkc-revenant-recon held Pile On (destroy) for Combat Calligrapher (+11.25). Bristly Bill's landfall trigger put a +1/+1 counter on Bill, and the bot cast Pile On at Bill (+6.64) in response. The same release went at Grim Flayer (+6.05) over Wakening Sun's Avatar (+11.32) under Obsessive Skinner's enter trigger (seed 16330002, seq 1232), and at Ripjaw Raptor (+4.50) over Persistent Constrictor (+6.28) under the Constrictor's -1/-1 counter (seed 16330001, seq 1369). In seed 16330001, seq 2030, group-hug on 3 life fired Beast Within at Nightmare Shepherd in the active seat's precombat main, under Skinner's counter, rather than at the attack. That tapped Fog's mana, and the seat died the next turn | **fixed**, `judged163-1` |

That's **4 wrong windows from 1 cause in 24 games (0.17 a game)**, all in
four-seat games. That's the same rate as judged162. None of the four
changed who won: in the replays, the three games that change keep their
winner or, in seed 16330001, the group-hug seat still loses.

**Looked at, not filed:**
- **Seed 16320003 (T2), round 14, seq 2393.** otc-desert-bloom, heads-up
  and attacking, cast Stroke of Midnight at one of the two Vampires
  gang-blocking a 7/5 Plant Warrior (+2.34), over Sangromancer, which
  wasn't blocking (+9.06). That saves the 7/5 and kills the other blocker.
  It's defensible, and the opponent's Deflecting Swat turned it anyway.
- **Seed 16350003 (T5), round 7.** otc-grand-larceny on 13 life passed
  with Pongify and Putrefy in hand under 19 attacking power. It had only
  two lands untapped, so Putrefy was out of reach, and one Pongify left 14
  coming. It was doomed.
- **Seed 16340000 (T4), round 17.** m3c-tricky-terrain spent beside a held
  Reality Shift at Steelbane Hydra. It kept the Shift's mana.
- **Seed 16360000 (T6), round 12.** mkc-blame-game passed on a flash
  Otherworldly Escort (+4.74) in an opponent's declare attackers, then
  held it for the end step. That's right.
- **Seed 16350002 (T5), round 10.** azorius-counters countered Helm of the
  Host with Force of Negation over Stroke of Midnight at Nighthawk
  Scavenger. That's a fair choice.
- The other flagged windows were land drops before a bigger cast later in
  the same turn, two-turn plans ("Chromatic Lantern now, then Feed the
  Swarm"), and Lord Windgrace's +2 looting a spare land before the land
  drop.
- The 11 block windows counted blocked attackers' power too. In 10 of them
  the seat lived through that combat. In the 11th (seed 16320002, T2,
  round 13, seq 2365) otc-desert-bloom on 14 had chumped all three
  attackers, and Elenda's 25 lifelink damage into its Dune Chanter set off
  Vito, Thorn of the Dusk Rose for 25. No block line lived, and it held no
  instant.
- Of the 72 deaths, the ones with an instant in hand or mana up were
  doomed whatever they held: storm kills through Grapeshot and Shark
  Typhoon, a 19-power animated-army swing, or counterspells against combat
  damage.

## The fix

**#10412, `feat/bot-r11-judged163-1`**, under the existing
`Config.HoldRemovalThroughStack` (#6691). No new Config field: the pricing
files (`config_*`) are bot390's this round (#9917).

`stack_counter_trigger.go` (new): `counterTriggerIsNoReason` leaves out of
the stack release an opponent's triggered ability whose printed clause
(`StackItemView.AbilityText`) is only a trigger condition and a +1/+1 or
-1/-1 counter on one target creature. Persistent Constrictor's "they lose 1
life and you put a -1/-1 counter on up to one target creature they control"
counts too. The clause is read word by word, with no regular expression,
because #7519's ratchet (`TestCardTextRegexesOnlyFall`) allows no new one
in the heuristic. A +1/+1 counter still releases damage removal, which it
can outgrow (#8065). A trigger that does more, such as hexproof, still
releases the removal, and so does an item with no printed clause.
`stackReleasesHeldRemoval` is #6691's `stackReleasesRemoval` with these
triggers and #6719's no-reason Equips left out. `holdsRemovalOpening`
(`hold_removal.go`) calls it in place of `stackReleasesRemoval`. I left
`stack_hold.go` alone, because the queued `look50-1` (#10393) changes that
function's skip. A declared purpose would be the lasting seam:
`LastingBenefit` and `LastingShrink` target entries on these rows, which
declare nothing today (Obsessive Skinner's rows have no `purpose` at all).

The same cause was behind #10059's window (look27, seed 2727403, round 8).
There, Obsessive Skinner's trigger at a summoning-sick Yedora released
Bedevil on 7 life. #10059 fixed that with `LethalSwingKeepsRemoval`. With
this change the window holds even with that switch off, so
`lethal_swing_hold_internal_test.go` now says so. Where its tests need the
old release, to test their own switch, they clear the trigger's printed
clause (`unreadTrigger`).

Under `boteval redecide` the four windows now hold. At seq 908 the
replay is "hold for an opponent's turn: Cast Pile On targeting Combat
Calligrapher (+11.25)". At seq 1232 it holds Withering Torment for the
Avatar (+11.32). At seq 1369 it holds Swords to Plowshares for Persistent
Constrictor (+6.28). At seq 2030 it holds Beast Within.

## Measurements

**Same-seed replays** of the round's 24 four-seat games, with the same
flags less the decision log. I ran them on two bases, because roll-up 206
(`0a18aa698`) landed while I measured. On develop `a07a771d4` the replays
match the logged games 24 of 24, so the log changes nothing. On develop
`0a18aa698` they match 23 of 24: roll-up 206 changes only the final life
totals of seed 16310001, with the same winner and rounds. On both bases
**21 of 24 end the same** on the branch (rounds, winner and every seat's
final life). The three that differ are the three games that hold the
windows:

| seed | develop | branch |
|---|---|---|
| 16310000 (T1, game 1, Pile On) | otc-quick-draw wins, round 10 | otc-quick-draw wins, round 9 |
| 16330002 (T3, game 3, Withering Torment) | dsc-endless-punishment wins, round 16 | dsc-endless-punishment, the seat holding the Torment, wins in round 12 |
| 16330001 (T3, game 2, Swords and Beast Within) | dsc-death-toll wins, round 11 | dsc-endless-punishment wins, round 12. group-hug loses in both |

The branch's games had 0 stalls, 0 rejected moves and 0 fallbacks on
both bases. `boteval redecide` on `0a18aa698` still makes all four
misplays, and the rebased branch holds all four.

**`boteval strength --tables curated --seeds 4`** against pin
`7f9090ce8b6f`, with the suite including this branch's position, on both
bases:

| | `judged163-1` | develop |
|---|---|---|
| games on `0a18aa698` (roll-up 206) | 17 / 24, 70.8% (50.8%–85.1%), Elo +154, pairs 5 / 0 / 7, 0 stalls | 17 / 24, 70.8% (50.8%–85.1%), Elo +154, pairs 5 / 0 / 7, 0 stalls |
| suite on `0a18aa698` | **2905 / 3090, 0 new misses** | 2904 / 3090, 1 new miss (`judged-d6693d69-908-s1`) |
| games on `a07a771d4` (roll-up 204) | 16 / 24, 66.7% (46.7%–82.0%), Elo +120, pairs 4 / 0 / 8, 0 stalls | the same |
| suite on `a07a771d4` | 2903 / 3088, 0 new misses | 2902 / 3088, 1 new miss (the same) |

The curated tables' games are the same on both builds, on each base.
There are 185 known misses in all four.

There is no head to head. The change has no switch of its own, because
the `config_*` pricing files are bot390's this round (#9917). It runs
under the existing `Config.HoldRemovalThroughStack`.

**Tests.** `stack_counter_trigger_test.go` has seven fixed tables, all
checked against the switch off first. Skinner's, Bristly Bill's and
Persistent Constrictor's clauses at the pick hold Mortify, and the
Constrictor's holds a Lightning Bolt too. These four fail on develop.
Skinner's +1/+1 counter releases the Bolt at a 3/3, and a counter with
hexproof, or a trigger with no printed clause, still releases the Mortify.
All seven pass with `-count=20`, as do #10059's four Bedevil tests.
