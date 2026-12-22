#!/bin/bash
BIN=${BIN:-${S:?set S to a scratch dir}/boteval-probe}; TAG=${TAG:-base}; t=$1; decks=$2; mkdir -p ${S:?set S to a scratch dir}/$TAG
TAPAUDIT_FORMAT=standard TAPAUDIT_OUT=${S:?set S to a scratch dir}/$TAG/t$t.jsonl $BIN arena --seats heuristic,heuristic --decks $decks --games 24 --seed $((41000+100*t)) --rotate --lockstep --block-grace 0 --dump ${S:?set S to a scratch dir}/cards.json > ${S:?set S to a scratch dir}/$TAG/t$t.md 2>&1
echo done $t
