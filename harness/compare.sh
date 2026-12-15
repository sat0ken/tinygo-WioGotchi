#!/bin/sh
# Run scenarios through the original firmware (host build) and the Go port
# and diff the traces. usage: harness/compare.sh SCENARIO...
set -e
root=$(cd "$(dirname "$0")/.." && pwd)
out=$root/build/harness
mkdir -p "$out"
tags=""
[ -f "$root/gopher/doticons_generated.go" ] && tags="-tags=doticons"
(cd "$root" && go build $tags -o "$out/gosim" ./harness/gosim)
status=0
for scenario in "$@"; do
  name=$(basename "$scenario" .txt)
  "$out/original" "$scenario" "$out/$name.cpp.flash" > "$out/$name.cpp.trace"
  GOSIM_RADIO=1 "$out/gosim" "$scenario" "$out/$name.go.flash" > "$out/$name.go.trace"
  if cmp -s "$out/$name.cpp.trace" "$out/$name.go.trace" && cmp -s "$out/$name.cpp.flash" "$out/$name.go.flash"; then
    echo "same  $name ($(grep -c '^F' "$out/$name.go.trace") frames)"
  else
    echo "DIFF  $name"; diff "$out/$name.cpp.trace" "$out/$name.go.trace" | head -5; status=1
  fi
done
exit $status
