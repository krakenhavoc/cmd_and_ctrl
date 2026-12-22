#!/bin/bash
# Probe only (tapaudit11). Usage: S=<scratch> TAG=<tag> run.sh
BIN=${BIN:-$S/boteval-probe}; TAG=${TAG:-base}; mkdir -p $S/$TAG/snaps
ids=$(grep -o '"ta11k-[^"]*"' server/internal/botarena/zz_ta11_decks.go | sort -u | tr -d '"' | sort)
K=($ids)
C=($(grep -o '"ta11c-[^"]*"' server/internal/botarena/zz_ta11_decks.go | sort -u | tr -d '"' | sort))
jobs=()
for t in $(seq 0 11); do
  d="${K[$t]},${K[$(((t+5)%12))]},${K[$(((t+7)%12))]},${K[$(((t+10)%12))]}"
  echo "k $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 2400 env TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/k$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games 19 --seed $((45000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/k$t.md 2>&1")
done
for t in $(seq 0 19); do
  d="${C[$t]},${C[$(((t+7)%20))]}"
  echo "c $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 2400 env TAPAUDIT_FORMAT=standard TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/c$t.jsonl $BIN arena --seats heuristic,heuristic --decks $d --games 24 --seed $((46000+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/c$t.md 2>&1")
done
printf '%s\n' "${jobs[@]}" | xargs -P ${P:-3} -I{} bash -c '{}'
echo ALLDONE
