#!/bin/bash
# tapaudit14: ta14k decks (all-audit tables) and ta14k + precon tables.
S=/tmp/claude-0/-home-user-cmd-and-ctrl/d3ebf3f9-2003-5e5d-829f-fa576f979fca/scratchpad
cd $S/audit
BIN=${BIN:-$S/boteval-probe}; TAG=${TAG:-base}; mkdir -p $S/$TAG/snaps; : > $S/$TAG/tables.txt
K=($(grep -o '"ta14k-[^"]*"' server/internal/botarena/zz_ta14_decks.go | sort -u | tr -d '"' | sort))
P=($(ls server/internal/botarena/precondeck_*.go | sed 's/.*precondeck_//;s/\.go//;s/_/-/g' | sort))
jobs=()
for t in $(seq 0 7); do
  d="${K[$t]},${K[$(((t+3)%16))]},${K[$(((t+7)%16))]},${K[$(((t+12)%16))]}"
  echo "a $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 3000 env TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/a$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games ${G:-10} --seed $((81000+100*t+${OFF:-0})) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/a$t.md 2>&1")
done
for t in $(seq 0 7); do
  d="${K[$((t+8))]},${P[$(((5*t+1)%24))]},${K[$(((t+5)%16))]},${P[$(((5*t+14)%24))]}"
  echo "m $t $d" >> $S/$TAG/tables.txt
  jobs+=("timeout 3000 env TAPAUDIT_SNAPS=$S/$TAG/snaps TAPAUDIT_OUT=$S/$TAG/m$t.jsonl $BIN arena --seats heuristic,heuristic,heuristic,heuristic --decks $d --games ${G:-10} --seed $((82000+100*t+${OFF:-0})) --rotate --lockstep --block-grace 0 --dump $S/cards.json > $S/$TAG/m$t.md 2>&1")
done
printf '%s\n' "${jobs[@]}" | xargs -P ${PAR:-4} -I{} bash -c '{}'
echo ALLDONE
