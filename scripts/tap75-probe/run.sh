#!/bin/bash
# run.sh NAME SEED GAMES DECKS [extra args...]
S=/tmp/claude-0/-home-user-cmd-and-ctrl/cc0dd003-0ee5-5354-b374-7291950b7354/scratchpad
n=$1; seed=$2; games=$3; decks=$4; shift 4
mkdir -p $S/r/$n/snaps
nseats=$(echo $decks | tr ',' '\n' | wc -l)
seats=$(yes heuristic | head -$nseats | paste -sd,)
TAPACTS_SNAPS=$S/r/$n/snaps TAPACTS_OUT=$S/r/$n/out.jsonl timeout 3000 $S/boteval-probe arena --seats $seats --decks $decks --games $games --seed $seed --rotate --lockstep --block-grace 0 --turn-budget 40 --no-tally --dump $S/cards.json "$@" > $S/r/$n/arena.md 2>&1
echo done $n $?
