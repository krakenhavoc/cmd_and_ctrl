#!/bin/bash
S=/tmp/claude-0/-home-user-cmd-and-ctrl/839fc9be-61d4-597d-855a-07809b8a1604/scratchpad
BIN=${BIN:-$S/boteval-probe}; TAG=${TAG:-dev}
t=$1; decks=$2; mkdir -p $S/$TAG
mkdir -p $S/$TAG/snaps; TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/t$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $decks --games 19 --seed $((38000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/t$t.md 2>&1
echo done $t
