# Where a clamp goes, and what it kills (#7619, S75)

`ClampHostByGain`, `ClampFodderReturns`, `ClampKeepsUseful` and
`SacrificeReadsClamps` (`clamp_host.go`, [bot.md](../bot.md)), measured on the
strength suite against develop `922a94544`. No games were played for this
file.

| position | before | after |
|---|---|---|
| `judged-507a68ad-927-s2` | pass; Bloodghast's equip −1.40 | the same: the frozen view lacks the new declaration |
| `judged-ac3bec77-613-s1` | Trostani +0.90, Human +0.70 | Human +0.70, Trostani +0.65 |
| `judged-387f4bf0-1478-s3` | Satya, tied with Sram at +0.90 | Sram |
| `judged-7a8f723e-1465-s2` | Gonti, tied with the Oni at +0.90 | the Oni |
| `judged-bebcd802-2528-s2` | Aminatou +0.90 | pass, Infernal Grasp's mana kept |
| `judged-e722502e-419-s3` | gives up Skullclamp, +1.10; the Halfling −0.75 | the Halfling, +1.65 |
| `judged-7b5279b7-1257-s0` | pass; Cloud of Faeries −0.40 | the same |
| `judged-8a0076f9-1085-s3` | pass; Cloud of Faeries and Thrummingbird −0.40 | the same |
| `judged-e21b873b-1020-s3` | Zimone +0.90; Ainok Survivalist −0.40, Den Protector −0.90 | a face-down 2/2 +0.90; the two kills the same |

The suite goes from 2161 to 2166 of 2635, with no new miss.

**Bloodghast.** Its return is now declared (`returns_source` on the triggered
row), and a live view carries it. The frozen view has only the row's label,
and card text is not read with new patterns (#7519), so the suite still
misses the position.

**The other three.** Each kill is two cards (2.40) less a two-mana card's cap
(2.20) and 0.60 for its triggered row (Den Protector pays 0.50 more for a
static one). Cloud of Faeries' untap fires only as it enters, and Ainok
Survivalist's and Den Protector's triggers only as they are turned face up,
so all three rows are spent, but the row on the wire has only its label.
Marking such a row, as `dies` marks a death trigger, is a change to the
engine's rows and the protocol, and the frozen views would still lack it.
With the row free the kill would be +0.20, under `PassThreshold` (0.25).
Thrummingbird, also accepted in `judged-8a0076f9-1085-s3`, proliferates every
time it connects, so its row is a real loss.

## Follow-up: survivors and spent triggers

**Survivors.** Two audits of live games on develop without this change listed
equips onto creatures the clamp doesn't kill, each at +0.90. Rebuilt as unit
boards (`TestClampLeavesASurvivorItAddsNothingTo`,
`TestAClueBeatsAClampOnASurvivor`), with one land open and an empty hand:

| host | with the first round | now |
|---|---|---|
| summoning-sick 3/3 | +0.35 | below passing |
| 5/5 with no good attack | +0.35 | below passing |
| moved from a 5/3 attacker to an 8/8 one | +0.90 | below passing |
| 5/5 with an open attack | +0.90 | +0.34 |
| a commander that attacks for one more, beside a Clue | +0.90 | under the Clue |
| summoning-sick 2/2, left with one toughness | +0.35 | +0.35 |

**Spent triggers.** A row now says when it is `spent`. Dropping the row alone
would leave the kill at +0.20, still under `PassThreshold`, because the
two-mana cap also paid for the trigger; the body is capped as a token's is, and
the kill is +0.70. The frozen views lack the field, so the suite's count is
unchanged. The head to head is in
[the follow-up's own page](7615-giving-up-draw-payoffs-and-clamps-head-to-head.md).
