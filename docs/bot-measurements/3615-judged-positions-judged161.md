# Judged positions, judged161 (#3615, S75)

24 all-heuristic **four-seat** Commander games on develop `37b07960b`
(roll-up 201). Every table ran `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. The dump's 35
`reversible_card` printings were flattened to their front face, its 2,411
art-series rows were dropped, and its doubled `X // X` names were cut to
one. The six tables were dealt from the 32 precon and wide decks with a
seeded shuffle (seed 161). No earlier round used seeds 1611xxxx–1616xxxx.
All 24 games ended, 23 `last_standing` and one `all_lost`, with 0 stalls,
0 rejected moves and 0 fallbacks across 57,761 decisions.

| table | seeds | decks | winners (by game) | rounds |
|---|---|---|---|---|
| F1 | 16110000–003 | dsc-jump-scare, atraxa-superfriends, mkc-deep-clue-sea, jund-landfall | atraxa-superfriends 4 | 10–19 |
| F2 | 16120000–003 | dsc-endless-punishment, golgari-reanimator, blc-squirreled-away, lcc-ahoy-mateys | golgari-reanimator 3, blc-squirreled-away 1 | 10–16 |
| F3 | 16130000–003 | mkc-revenant-recon, mkc-blame-game, lcc-blood-rites, dimir-ninjas | mkc-blame-game 2, mkc-revenant-recon 1, lcc-blood-rites 1 | 11–17 |
| F4 | 16140000–003 | blc-animated-army, otc-most-wanted, mkc-deadly-disguise, group-hug | otc-most-wanted 2, blc-animated-army 1, none 1 | 11–23 |
| F5 | 16150000–003 | blc-peace-offering, m3c-graveyard-overdrive, mardu-vampires, otc-grand-larceny | mardu-vampires 2, blc-peace-offering 2 | 11–13 |
| F6 | 16160000–003 | selesnya-tokens, m3c-creative-energy, azorius-counters, m3c-eldrazi-incursion | m3c-creative-energy 2, selesnya-tokens 1, azorius-counters 1 | 9–13 |

## Method: decisive turns

As in judged157–160, the decisive turns are each losing seat's last two
rounds and the winner's last round. That's 1,470 priced windows. I also
scanned a wider ring, the losers' last eight rounds and the winner's last
four (12,767 windows), with the same two scans:

1. a pass while a real move was priced above +4, with no hold, wait, plan
   or kill as the reason;
2. a pick more than 4 below the window's top price, with no plan, hold,
   wait or kill as the reason.

A third scan took every block window where the unblocked attackers' power
was at least the defender's life and the pick was No blocks. Together they
flagged 50 windows, and I read all of them in full, with the board, the
deciding seat's hand and command zone, every seat's life, the top prices
and the turn's log. A whole-game scan for a pick more than 8 below the top
added nothing new. Beside them, I read all 73 seat deaths from their last
lines. For the 36 that had a block window in their last round, I worked out
an upper bound on what blocks could save, and read the 7 where that bound
left the seat alive in full. `boteval redecide` replayed both windows below,
and each replay matched its log.

## The misses

| issue | position | outcome |
|---|---|---|
| **#10380** (new, tier 2): Terminate at an attacking Plant on 5 life, with a held Avenger of Zendikar, under a lethal attack the removal can't stop | `judged-700df1c1-2735-s3`. Seed 16120003 (F2, game 4), round 13, seq 2735. dsc-endless-punishment was on 5 life. It faced a 5/6 Plant, four 3/4 Plants and Six, 19 power with trample from Garruk's Uprising, and had three blockers that stop at most 8. It cast Terminate at the 5/6 (+5.92) while Terminate at Avenger of Zendikar (+151.94) was held. `attackerSaved` (`held_pick.go`) returns "answer it" under any lethal attack, so KeepBestPick (#6767) never moved the card. Without the Plant, 14 still came through, and the seat died that combat | **fixed** (`feat/bot-r11-judged161-1`) |
| **#10381** (new, tier 2): Terminate held "for an opponent's turn" in the Avenger's controller's main phase | The same game, seq 2669–2683. With the reanimated Avenger's enter trigger on the stack, the bot held Terminate (+83.24). golgari-reanimator's land drop then put a counter on each of its 20 Plants (+151.94). `holdsRemoval` (#6596, #6691) has no release for a landfall payoff whose controller still has a land drop | filed: it needs a landfall-growth release in `hold_removal.go` and a Config field in a `config_*.go` file, which bot388 holds this round |

That's **2 wrong windows from 2 causes in 24 games (0.08 a game)**, both in
four-seat games. That's in line with judged151–160. Neither changed who won:
seat 3 died in that combat whichever creature Terminate hit.

**Looked at, not filed:**
- **Seed 16140001 (F4), the draw.** group-hug cast Descent into Avernus in
  round 12, heads-up at 15 life against otc-most-wanted's 10.
  `PriceSymmetricDamage` (#6793) let it, since the opponent was due to die
  first. otc-most-wanted's drains and lifelink kept pace. A Fog bought one
  more turn, and the round-17 upkeep trigger took both seats from 2 to −6.
  With otc-most-wanted's 17/17s on the table, the draw was the best the
  group-hug seat had left.
- **Seed 16130001 (F3), round 11.** mkc-revenant-recon on 8 faced 10 power.
  Its one untapped blocker, Watcher of Hours, blocked Charismatic Conqueror
  (2), and 8 came through. The only bigger flying attacker, Vengeful
  Ancestor, was suspected (menace, from Nelly Borca), so one blocker could
  not block it. No block line lived.
- **Seed 16110003 (F1), round 10.** mkc-deep-clue-sea on 38 chumped an
  animated Arcane Signet with Ancient Stone Idol and died to 39. Every other
  attacker had flying, which the Idol can't block.
- **Seed 16130000 (F3), round 8.** lcc-blood-rites cast Swords to Plowshares
  at an attacking Faerie Mastermind (+5.08) over Shredder, Shadow Master
  (+9.74). The Mastermind was unblocked with Yuriko's commander ninjutsu
  mana up, so removing the attacker denied the ninjutsu.
- **Seed 16150002 (F5), round 9.** otc-grand-larceny cast Thieving Skydiver
  and kept Pongify for End-Raze Forerunners, whose pump only works on entry.
  It cast Pongify at the end step before its turn.
- The other flagged windows were held instants (Resculpt, Swords to
  Plowshares, Deadly Rollick, Arcane Denial, Path to Exile in group-hug's
  last turns), orderings where the bigger move came later in the same turn
  (land drops before Crowded Crypt, Shredder, Genesis Hydra and Pest
  Infestation; Lord Windgrace's loot; Vraska's 0 before Back in Town), a
  counterspell cast at its only window before a flash Wan Shi Tong, and
  ninjutsu holds.
- Of the 7 deaths I read in full, none had a block line that lived. The
  bounds came from fliers (seed 16110003), menace (16130001), a 5/5 flying
  Demon (16120000), a seat whose chumps left it on 5 before a second seat's
  attack (16130000), and a trampling Genesis Hydra beside a ninjutsu
  Silent-Blade Oni (16150003).

## The fix

**#10380, `feat/bot-r11-judged161-1`.** In `attackerSaved`
(`held_pick.go`, under the existing `Config.BestPickInCombat`), a lethal
attack keeps the removal on the attacker only while the bot's blocks could
keep it alive without that attacker. The new `state.lethalPastBlocks`
(`held_pick_doomed.go`) is a floor on the damage. Each untapped creature of
the bot's is credited with the most one block of it could stop, even if two
of them would take the same attacker. A menace attacker counts as blockable,
and trample counts only past the blocker's toughness. When even that floor
is lethal, the pick saves nothing this combat, and `bestPickOf` compares it
as any other: the card goes to its best held pick by `InCombatPickRatio`
and `HeldPickMargin`, as an attacker at a healthy bot already did. No new
Config field: the pricing files (`config_*`) are bot388's this round
(#9917).

In `judged-700df1c1-2735-s3` the branch casts Terminate at Avenger of
Zendikar ("at the card's best pick (+151.94)").

## Measurements

**The suite** (`boteval strength`, develop's 3082 positions with this
branch's one):

| | `judged161-1` | develop `37b07960b` |
|---|---|---|
| all | **2898 / 3083, 0 new misses** | 2897 / 3083, 1 new miss (`judged-700df1c1-2735-s3`) |
| judged | 2468 / 2653 | 2467 / 2653 |

There are 185 known misses in each, unchanged. The pin passes 955 / 3083
on both and misses the new position.

**Strength against the pin** (`boteval strength --tables curated --seeds
4`, 24 games, pin `7f9090ce8b6f`): develop `37b07960b` and `judged161-1`
play **the same 24 games, game by game** (same winner, winning deck and
turn in each). That's 15 / 24, 62.5% (42.7–78.8%), Elo +89 (−51 to +229),
pairs 3 / 0 / 9, 0 stalls.

**Same-seed replays of this round's 24 games** (the six tables above, the
same seeds and flags, without the decision log): **23 / 24 end the same**,
with the same rounds, winners and every seat's final life. The one that
differs is seed 16120003 itself. There the branch casts Terminate at
Avenger of Zendikar in round 13 (seq 2735), and golgari-reanimator still
wins in round 14: dsc-endless-punishment dies in the same combat, at −5
instead of −2, and blc-squirreled-away at −83 instead of −79.

No head to head was run: the change has no switch of its own. A
`heuristic-without:` comparison needs a Config field, and the `config_*`
files are bot388's this round (#9917). The change fires only under an
attack that is lethal through the bot's best blocks, and of the 48 games
above it changed one.

**Tests:** the full `go test ./...` passed on develop `37b07960b`
(roll-up 201): 101 packages ok, exit 0 (`go test -p 2 -timeout 170m ./...`,
local Go 1.27.5, since Docker isn't up). It ran beside the arena games
without a failure.
On the branch, `go test ./internal/aiseat/... ./internal/botarena/...
./cmd/boteval/... ./internal/docsguard/...` passed (exit 0). The two new tests
(`TestRemovalAtALethalAttackerItCantStopGoesAtTheBestPick`,
`TestRemovalAtALethalAttackerItStopsWithABlockIsKept`) are fixed tables,
not randomized, and pass with `-count=20`. The first fails on develop.
`go vet` is clean, and `golangci-lint run --new-from-rev origin/develop
./internal/aiseat/heuristic/` reports 0 issues.
