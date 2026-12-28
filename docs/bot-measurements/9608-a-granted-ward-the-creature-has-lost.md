# #9608: a granted ward the creature has lost

**Switch:** `Config.WardReadsLostGrant` (`ward_targets.go`). It is on in
`DefaultConfig` and off in `BaselineConfig`. Turn it off with
`heuristic-without:WardReadsLostGrant`.

**What changed.** `WardReadsAttached` (#7829) reads the ward an Equipment or
Aura grants from the attachment's own row. The row stays there when the creature
loses all abilities after it was equipped, and the creature then has no ward (CR
613.7): Turn to Frog on a creature wearing Lavaspur Boots. The bot still wanted
the ward's cost in hand and passed the creature up as a target. The view now
marks such an attachment `host_lost_grants`, and the bot skips its ward. An
attachment put on after the loss is not marked, and its ward still counts.

**What it doesn't cover.** The bot reads granted ward from attachments only, so
a ward given by "other creatures you control have ward {2}" (Star Whale) is
still not read at all, lost or not.

**Strength suite:** 2787 of 2975 with the switch on and with it off. The recorded
views are older than the field, so the suite can only show that nothing else
moved.

**Games:** none played. The fault was found by reading the code, and no recorded
game shows it.
