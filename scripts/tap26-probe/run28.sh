#!/bin/bash
# tap26: ta28k decks (all-audit tables) and ta28k + precon tables.
S=${S:?}; cd /home/user/audit26
BIN=${BIN:-$S/boteval-probe}; TAG=${TAG:-base}; mkdir -p $S/$TAG/snaps; : > $S/$TAG/tables.txt
K=($(grep -o '"ta28k-[^"]*"' server/internal/botarena/zz_ta28_decks.go | sort -u | tr -d '"' | sort))
P=($(ls server/internal/botarena/precondeck_*.go | sed 's/.*precondeck_//;s/\.go//;s/_/-/g' | sort))
jobs=()
for t in $(seq 0 7); do
  d="${K[$t]},${K[$(((t+3)%16))]},${K[$(((t+7)%16))]},${K[$(((t+12)%16))]}"
  echo "a $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 3000 env TAPACTS_SNAPS=$S/$TAG/snaps TAPACTS_OUT=$S/$TAG/a$t.jsonl ALT26_OUT=$S/$TAG/alt-a$t.jsonl GOMAXPROCS=1 $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games ${G:-10} --seed $((${SA:-7870000}+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/a$t.md 2>&1")
done
for t in $(seq 0 7); do
  d="${K[$((t+8))]},${P[$(((5*t+1)%24))]},${K[$(((t+5)%16))]},${P[$(((5*t+14)%24))]}"
  echo "m $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 3000 env TAPACTS_SNAPS=$S/$TAG/snaps TAPACTS_OUT=$S/$TAG/m$t.jsonl ALT26_OUT=$S/$TAG/alt-m$t.jsonl GOMAXPROCS=1 $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games ${G:-10} --seed $((${SB:-7871000}+100*t)) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/m$t.md 2>&1")
done
printf '%s\n' "${jobs[@]}" | xargs -P ${PAR:-4} -I{} bash -c '{}'
echo ALLDONE
