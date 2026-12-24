# A creature kept home that protects nothing (#7640, S75)

`Config.BorrowedCreaturesAttack`, `Config.DoomedKeepsNothing` and
`Config.ReserveReadsGoad` (`home_worth.go`, [bot.md](../bot.md)). The six
#7640 positions, each traced to what made the bot choose as it did:

| position | cause | now |
|---|---|---|
| `judged-08fb7250-1353-s1` | each attacker charged 30.64 to 46.56 for leaving, against a 75/75 trampler that kills through all of them | passes, `DoomedKeepsNothing` |
| `judged-2705cc5a-2066-s1` | each charged 15.36 at 1 life, with four attackers due at two blockers | passes, `DoomedKeepsNothing` |
| `judged-7cf76a49-2062-s3` | the race was complete with one attacker, and left the stolen Florian home | passes, `BorrowedCreaturesAttack` |
| `judged-ba69ea0d-1587-s3` | charged 2.72 and 3.72 for leaving. The death coming is Krenko's Goblins into Purphoros's triggers, not an attack, and three opponents are left | still a miss: nothing reads a kill by token triggers |
| `judged-ac9f6b48-1319-s0` | not about holding back: goad is already read and nothing is charged. The bot makes a sure kill on the seat at 8 life | still a miss: the label passes up a kill, and is arguable |
| `judged-20dcac85-1830-s2` | the race was complete with Rumbleweed, and the rest stay home as its plan says | still a miss: it needs the value of Yuma's attack trigger inside the race |

`ReserveReadsGoad` fixes none of the six. It covers the issue's goad case in
the flat reserve; the priced crack-back has read goad since #7170.

Suite: 2175 of 2637 (develop `cdb6d8717`: 2172), judged 1793 of 2255, combat 86
of 86, no new miss. The first cut of `DoomedKeepsNothing` also attacked in
`judged-a32fe59a-1324-s3`: 6 damage into 23 life, from 3 life against fifteen
small tokens. That is why the switch asks that two swings could kill the
opponent. The bound is a judgement drawn from those three boards.

Head to head, the three switches on against the three off, each deal played in
both seatings:

| tables | seeds | games | wins |
|---|---|---|---|
| lcc and mkc | 1000 to 1002 | 12 | 6 |
| lcc and mkc | 1100 to 1102 | 12 | 5 |
| lcc and mkc | 1200 to 1202 | 12 | 6 |
| curated, three tables | 1000 to 1001 | 12 | 6 |
| curated, three tables | 1100 to 1101 | 12 | 6 |

29 of 60, 48.3% (95% interval 36.2% to 60.7%). 29 of the 30 pairs split.
This shows no gain and no large loss; the switches seldom change a game, and
60 games can't settle a small effect.

The pair that didn't split (lcc, seed 1102) was lost in both seatings. With all
three switches off in every seat it splits, and with only
`BorrowedCreaturesAttack` differing it is lost the same way, so that switch
accounts for it. In the game that changed hands, a borrowed Clavileño, First of
the Blessed joined an attack that was already set to kill its seat. Leaving a
borrowed creature out of such an attack was tried and dropped: it made
`judged-7cf76a49-2062-s3` a miss again, which wants him in that attack.

The same table prompted one more condition on `DoomedKeepsNothing`: the
opponent's kill must stand without the weakest quarter of its attackers. In the
other seating the bot had attacked at 11 life because all nine opposing
attackers together got 12 through. The condition didn't change who won, so
these games don't show that it helps. It was chosen after seeing seeds 1100 to
1102; seeds 1200 to 1202 were first played with it in place.

The games used a card dump holding only the built-in decks' cards. Not
measured: each switch over the full set of seeds, games against the pin, and
the wide tables.

## The four positions left

| position | cause | now |
|---|---|---|
| `judged-ba69ea0d-1587-s3` | nothing read that Krenko's next Goblins kill through Purphoros, or that attacking Krenko's controller makes Goblins block and die | passes, `Config.SwingAtLethalBurn` (`attack_enter_burn.go`) |
| `judged-20dcac85-1830-s2` | Yuma alone prices at -5.02 into a double block by two 5/5s. Her trigger's row does not say it fires on attack | still a miss, and close to even if it did |
| `judged-ac9f6b48-1319-s0` | the attackers already declared and Tectonic Giant's trigger deal exactly the seat's 8 life | still a miss: keeping that seat alive for the goaded army also takes the Giant's other mode |
| `judged-6b9a5f26-1310-s1` | the defender has a free block, so the attack bounces off (#6795) | still a miss, arguable |

A first try at `judged-ac9f6b48-1319-s0` counted the declared attackers'
triggers as part of a kill already made. The bot then sent the same attackers
at the same seat as margin, so it was dropped.

`boteval strength` against `heuristic-without:SwingAtLethalBurn`, seeds
1000-1035, lockstep, on two tables that both seat `mono-red-aggro` (Krenko and
Purphoros): 72 / 72 of 144. In all 72 deals the same chair won on the same turn
in both seatings, so there is no sign that the rule ever fired. This shows
neither a gain nor a loss: the rule is kept for the position and its unit tests.
