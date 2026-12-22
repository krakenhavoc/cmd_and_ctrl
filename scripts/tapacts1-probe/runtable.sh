#!/bin/bash
S=/tmp/claude-0/-home-user-cmd-and-ctrl/e1a5a7ee-454f-5292-987e-c7a29a00d513/scratchpad
BIN=${BIN:-$S/boteval-probe}; TAG=${TAG:-dev}
t=$1; decks=$2; mkdir -p $S/$TAG/snaps
TAPACTS_SNAPS=$S/$TAG/snaps TAPACTS_OUT=$S/$TAG/t$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $decks --games 19 --seed $((135000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/t$t.md 2>&1
echo done $t
