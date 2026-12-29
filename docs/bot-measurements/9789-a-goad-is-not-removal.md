# A goad or a suspicion on the stack is not removal (#9789, S75)

2026-12-28 UTC, develop `b0e0ebc8f`. Switch: `Config.GoadItemsNoThreat`
(`heuristic/goad_ends.go`; off = `heuristic-without:GoadItemsNoThreat`). On in
`DefaultConfig`, off in `BaselineConfig`.

`dyingAnyway` (`sacrifice.go`) reads any opposing stack item that targets a
permanent as removal, at `RemovalConfidence` (0.80). Nelly Borca's attack trigger,
"suspect target creature, then goad all suspected creatures", declared no purpose, so
a creature it suspected was priced as 80% gone.

Nelly's row now declares its pick: a new `TargetPurpose.Goads` (engine, protocol and
`effects.GoadsTarget`). It is set when the clause's whole effect on its pick is a goad
or a suspicion (CR 701.15, 701.60). With the switch, `opposingThreat` leaves out an
opposing triggered or activated item when its source row declares `Goads` for every
target it names. `opposingThreat` also gates the save read (`answers.go`) and the
first-sight doom read, so they no longer read the trigger as a threat either. A first
version read the label with a regular expression instead. `docsguard`'s card-text
ratchet refuses that, so the fact is declared on the card. Other goad-only rows
(Vengeful Ancestor, Laurine, the Diversion) can declare it the same way. This change
declares only Nelly's.

## The issue's window

judged121, `otc-quick-draw, otc-grand-larceny, mkc-blame-game, golgari-reanimator`,
seed 12110200, round 8 (turn 29). Nelly attacks s3, and her trigger targets s3's
tapped Sheoldred, Whispering One. The window is
`heuristic/testdata/9789-sheoldred-under-nelly.json.gz`.

The recorded row declares nothing, so the test adds the declaration the catalog now
makes, as the Taskmaster test (#9417) does.

| row declared | switch | s3's answer |
|---|---|---|
| no (develop) | on or off | Cast Deadly Dispute, sacrificing Sheoldred (+0.02, "dying anyway") |
| yes | off | Cast Deadly Dispute, sacrificing Sheoldred |
| yes | on | Pass priority |

## Games

Head to head: `heuristic` ×2 against `heuristic-without:GoadItemsNoThreat` ×2 on the
same table, seeds 12120200–12120215, `--lockstep --block-grace 0 --oracle-text`,
turn budget 40. Every deal was played in both seatings (on in chairs 0 and 2, then in
chairs 1 and 3).

| | result |
|---|---|
| switch on | 15 / 32, 46.9% (Wilson 30.9–63.6%) |
| deals won by the same policy in both seatings | on 0, off 1, split 15 |
| deals played identically in both seatings | 15 of 16 |
| stalls | 0 |

The one deal that differs, 12120212, doesn't reach the switch. Replayed with decision
logs, its first different decision (round 9) is Diluvian Primordial's graveyard pick.
Its prompt names the opponent's seat, `heuristic-without:GoadItemsNoThreat3`, and the
older `goadsPick` reads any pick text that contains "goad" as a goad. The same window
scores the same with the switch on and off. So the table measures no regression and
no gain: Nelly's trigger rarely lands on a creature whose owner holds a sacrifice
outlet.

A first, label-reading version of this change played 32 games on the same deals
(16 / 32, 50.0%, Wilson 33.6–66.4%), and its strength run matched develop's too.

## Strength

`boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`: develop
and the branch play the same 24 games, 14 / 24, 58.3% (38.8–75.5%), Elo +58. Pairs:
3 won both seatings by current, 1 by the pin, 8 split. The suite is 2794 / 2983 on
both, with 0 new misses.

## Games tally

The 24 judged games (three tables of 8, seeds 12110100–107, 12110200–207 and
12110300–307, `--rotate --lockstep`) are in the games tally on this branch. So are both
head to heads (64 games), the replays (3), and the strength runs of develop and of
both versions.
