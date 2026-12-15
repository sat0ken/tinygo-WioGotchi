#!/bin/sh
# Build the original firmware for the host, generate scenarios (random play
# and every save format), and compare the Go port with it.
# usage: harness/run-all.sh ORIGINAL_GOPHER_DIR [FUZZ_COUNT]
set -e
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
original=$(cd "$1" && pwd)
count=${2:-40}
out=$root/build/harness
make -C "$here/cpp" ORIGINAL="$original" BUILD="$out" "$out/original" "$out/makesave"
mkdir -p "$out/saves" "$out/scenarios"
"$out/makesave" "$out/saves"
python3 "$here/saves.py" "$out/saves" "$out/scenarios"
i=1
while [ "$i" -le "$count" ]; do python3 "$here/fuzz.py" "$i" 600 > "$out/scenarios/fuzz$i.txt"; i=$((i+1)); done
exec "$here/compare.sh" "$here"/scenarios/*.txt "$out"/scenarios/*.txt
