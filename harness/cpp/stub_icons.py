"""Write a DotIcons.generated.h with every DOT ILLUST icon empty.

Used when the licensed icon data is not available locally; the Go build
without the doticons tag draws the same (nothing) for those icons."""
import json, sys
items = json.load(open(sys.argv[1]))
items = items["icons"] + items.get("extras", [])
out = ["#pragma once", "#include <stdint.h>", "namespace gopher {",
       "struct DotIcon { const uint16_t* runs; unsigned count; };",
       "enum class Illustration : unsigned {" + ",".join(i["key"] for i in items) + "};",
       "static const uint16_t dotIconNone[]={0};", "static const DotIcon dotIcons[]={"]
out += ["  {dotIconNone,0}," for _ in items]
out += ["};", "}"]
open(sys.argv[2], "w").write("\n".join(out) + "\n")
