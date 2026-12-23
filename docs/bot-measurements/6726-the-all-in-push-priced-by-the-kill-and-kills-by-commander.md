# The all-in push: priced by the kill, and kills by commander damage or poison (#6726, #6728, S75)

From the same 220 endgame games as [the lifelink blockers](6727-lifelink-blockers-in-a-kill.md)
(develop `800e46342`, seeds 7000–7443 on tables A–E):

| window | before | now |
|---|---|---|
| `push-low-life-1f3129d4-1540-s2` (B 7120 R11) | pass: eleven 6/6s, a seat on 2 with two blockers, each attack priced −52 + 50 | all-in at the seat |
| `push-tax-be854185-2370-s3` (E 7429 R13) | pays the {4}{2}{2}{2} tax for a Rabbit and the 3/3 Avenger | Rootbound Crag (49/47 trample) first |
| `commander-kill-286a6d3f-1290-s3` (B 7131 R7) | Aurelia at another seat, "toward next turn's kill: commander damage 21" | Aurelia at the seat with 11 commander damage taken: 25 |

`push_value_test.go` pins each, and a poison kill: 7 counters and a 3/3
with infect.
