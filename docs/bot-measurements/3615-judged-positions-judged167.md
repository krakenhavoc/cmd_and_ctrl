# Judged positions, judged167 (#3615, S75)

I played 24 all-heuristic **four-seat** Commander games on develop
`bf29be910` (roll-up 216). Every table ran `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. As in judged164–166
I flattened the dump's 35 `reversible_card` printings to their front face,
dropped its 2,411 art-series rows and cut its 27 doubled `X // X` names to
one. I dealt the six tables from the 32 precon and wide decks with a seeded
shuffle (seed 167). No earlier round used seeds 1671xxxx–1676xxxx. All 24
games ended `last_standing`, with 0 stalls, 0 rejected moves and 0
fallbacks across 57,948 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| T1 | 16710000–003 | dsc-death-toll, dimir-ninjas, dsc-miracle-worker, mkc-deep-clue-sea | dsc-death-toll 2, mkc-deep-clue-sea 1, dsc-miracle-worker 1 | 9–15 |
| T2 | 16720000–003 | lcc-explorers-of-the-deep, mkc-deadly-disguise, group-hug, dsc-jump-scare | lcc-explorers-of-the-deep 2, group-hug 1, dsc-jump-scare 1 | 10–15 |
| T3 | 16730000–003 | otc-most-wanted, mkc-blame-game, m3c-tricky-terrain, lcc-ahoy-mateys | mkc-blame-game 2, otc-most-wanted 1, lcc-ahoy-mateys 1 | 9–15 |
| T4 | 16740000–003 | lcc-blood-rites, m3c-eldrazi-incursion, m3c-graveyard-overdrive, blc-squirreled-away | m3c-eldrazi-incursion 2, lcc-blood-rites 1, m3c-graveyard-overdrive 1 | 9–16 |
| T5 | 16750000–003 | blc-family-matters, lcc-veloci-ramp-tor, otc-quick-draw, mardu-vampires | lcc-veloci-ramp-tor 2, blc-family-matters 1, mardu-vampires 1 | 11–17 |
| T6 | 16760000–003 | blc-animated-army, dsc-endless-punishment, atraxa-superfriends, azorius-counters | atraxa-superfriends 2, dsc-endless-punishment 1, azorius-counters 1 | 11–22 |

## Method

I ran judged166's scans over the decisive rounds: each dying seat's last
two rounds (the narrow ring) or last eight (the wide ring), and the
winner's last ones.

1. A pass over a real move priced above +4, with no hold, wait, plan, keep
   or kill in the reason: **0**.
2. A pick more than 4 below the window's top price, with the same
   exemptions: **62** (20 in the narrow ring, 25 more in the wide ring, 17
   elsewhere).
3. Every block window of a seat in the round it died: **105**.
4. A pass over a cast or activation above +2 in a dying seat's last two
   rounds, holds included, read one by one: **33**.
5. A move taken below −1 while something at least 1 higher was on offer:
   **42**. All were Walking Ballista ping kills or Yahenni drain wins, and
   every ping kill killed its seat that round.

That's 242 windows, and I read each one with the deciding seat's next
windows in the turn. `boteval redecide` replayed the windows below, and
each replay matched its log.

## The miss

| issue | position | outcome |
|---|---|---|
| **#10457** (new, tier 2): held removal spent at a tapped Dragonlord Ojutai worth well under its best pick | `judged-a888cda5-979-s2`. Seed 16760000 (T6, game 1), round 6, seq 979. atraxa-superfriends held Assassin's Trophy, best at heuristic0's Evercoat Ursine (+8.98), a 6/5 trampler whose hideaway plays a card for free when it connects. Its line cast the Trophy at azorius-counters' tapped Ojutai (+2.00). Ojutai is a commander, so it goes back to the command zone, and the Trophy hands its owner a basic land. #10007's release (`hold_untap_hexproof.go`) lets the cast go because Ojutai's hexproof comes back at its untap. `atBestPick` then keeps the cast there whatever the card's held picks are worth | **fixed**, `judged167-1` |

That's **1 wrong window from 1 cause in 24 games (0.04 a game)**. judged166
found 0, and judged164 and judged165 found 1 each. It didn't change who
won: atraxa-superfriends won the game either way.

**The agree rate against judged166:** I agreed with 241 of the 242 windows
I read (99.6%). judged166 agreed with all of the 223 windows its scans
flagged (100%).

**Looked at, not filed:**
- **Seed 16760001 (T6, game 2), round 8, seq 1310.** atraxa-superfriends
  cast Deadly Rollick at azorius-counters' tapped Ojutai (+3.52) in its
  beginning of combat, with Kaervek the Merciless (+8.71) its best held
  pick. That's the same release as the miss above, but at 2.47 times.
  judged27's reviewed `judged-7ee8ed43-1859-s0` accepts Path to Exile at a
  tapped Ojutai (+2.40) over High Fae Trickster (+5.92), also 2.47 times.
  To stay consistent with that label, I count this window as defensible,
  and the fix's bound is three times.
- **Seed 16760000 (T6), round 20, seqs 3002–3005.** dsc-endless-punishment
  pinged planeswalkers four times with Theater of Horrors in its upkeep,
  while an exiled Infernal Grasp stayed castable. The seat was at 0 cards
  in library, heads-up, and lost to the draw. Nothing it did that turn
  mattered.
- **Seed 16720000 (T2), round 5, seq 837.** dsc-jump-scare declined to
  block with a manifested Arixmethes (a 2/2 that turns up as a 12/12) and
  took 22 from three tramplers. The face-up cost was {2}{G}{U}, and all its
  lands were tapped. A 2/2 chump saves 2 from a trampler and loses the
  Kraken, so no block is right. It had tapped out turning Hydra Omnivore
  face up (+9.70) while holding Beast Within for Alexios. That's #6770's
  hold losing its mana, already filed.
- **Seed 16710000 (T1), round 10, seq 2071.** dimir-ninjas held Reality
  Shift through an opponent's upkeep and draw, then spent the mana on
  Counterspell at Athreos, Shroud-Veiled (+11.05). That's the better answer
  on the stack.
- **Death-round blocks** (105): each block was a chump to survive, or a
  "Done blocking" with nothing left to declare. Of the 11 "No blocks" or
  "nothing worth doing" windows, the seat either survived that combat, or
  the only block on offer couldn't stop the damage: Vihaan, Goldwaker had
  menace with one blocker in seed 16730001, round 9.
- **Scan 2's other flags:** instant removal held for an opponent's turn
  while the bot developed. Also land drops before X spells and before
  removal, Skullclamp equips before the cast they pay for, two-turn plans,
  Thassa's unblockable grant kept for the attack, Damnation's mana kept
  over Path to Exile in the bot's own combat, and Counterspell at a Kalonian
  Hydra.

## The fix

`hexproof_pick_ratio.go` (`HexproofWindowRatio = 3.0`) runs under the
existing `Config.LethalPickOverHexproof` (#10160), because the `config_*`
files are held this round (#9917). `atBestPick` (`held_pick.go`) now skips
the #10007 exception when the card's best held pick is worth more than
three times the now-or-never pick. The cast then moves to the best pick, as
it does for any other release. `lookahead_best_pick.go` has the same
exception, but the look-ahead is held this round, so the matching one-line
change is posted on #10457 and not made here.

Under the bound, judged141's Wan Shi Tong, Librarian (+21.68 against
Ojutai's +6.39, 3.39 times) also takes the card on 9 life, where #10160's
kill check alone doesn't fire. I updated that case of
`TestHexproofPickLethalPositionNeedsTheKill10160` to expect this. The case
with a flying blocker still stays at Ojutai.

## Measurements

**Same-seed replays** of the round's 24 games on the branch (the same
command, without the decision log): **23 / 24 end the same** as develop's
logged games (rounds, winner, every seat's final life and the cause). The
24th is the cause game, seed 16760000. It has the same winner
(atraxa-superfriends), but in round 15 instead of 21. There were 0 stalls,
0 rejected moves and 0 fallbacks.

**The suite** (`TestStrengthSuite`): **2914 / 3098 on the branch, 0 new
misses**. Develop gets 2913 / 3097 on the same corpus without the new
position.

**Strength against the pin** (`boteval strength --tables curated --seeds
4`, 24 games, pin `7f9090ce8b6f`): develop `bf29be910` and `judged167-1`
play **the same 24 games with the same winners**. That's 17 / 24, 70.8%
(50.8–85.1%), Elo +154 (+6 to +302), pairs 5 / 0 / 7, 0 stalls.

**No head to head.** The change has no switch of its own, because the
`config_*` files are held this round (#9917). It runs under
`Config.LethalPickOverHexproof`, and with that switch off the position is
missed again (`TestHexproofPickRatioPosition10457`).

**Tests:** **full go test ./... passed on develop bf29be910**: 101
packages ok, exit 0 (`go test -p 2 -timeout 170m ./...`, local Go 1.27.5,
since Docker isn't up). On the branch, `aiseat/...`, `botarena/...`,
`cmd/boteval/...` and `docsguard` passed. The new tests use fixed positions
and aren't randomized. They pass with `-count=20`, and so does the updated
#10160 test. `go vet` is clean, and `golangci-lint run
--new-from-rev=origin/develop` on `aiseat/heuristic` and `aiseat/suite`
reports 0 issues.
