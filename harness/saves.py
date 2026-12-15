"""Write scenarios that boot from the saves made by makesave (flash and SD).

usage: saves.py SAVEDIR OUTDIR"""
import os, random, sys
saves, out = sys.argv[1], sys.argv[2]
os.makedirs(out, exist_ok=True)
names = sorted(n[:-6] for n in os.listdir(saves) if n.endswith(".flash"))
browse = ["press 7", "press 6", "press 5", "press 7", "press 1", "press 1", "press 1",
          "press 6", "press 1", "press 5", "press 1", "press 6", "press 3", "press 5", "press 1",
          "press 6", "press 3", "press 3", "press 3", "press 3", "press 3", "press 3", "press 3", "press 3",
          "press 6", "press 6", "press 7", "press 6", "press 1", "press 5", "press 5", "press 5", "press 5"]
for name in names:
    for medium in ("flash", "sd"):
        for clock in (1728000000 + 9 * 3600, 1728000000 + 3 * 86400, 0):
            r = random.Random(name + medium + str(clock))
            lines = ["cost 6"]
            if medium == "flash":
                lines.append("flash %s/%s.flash" % (saves, name))
            else:
                lines.append("sdslot %s/%s.slot %d" % (saves, name, r.randint(0, 7)))
            lines += ["rtc %d" % clock, "compiled 1727000000", "boot", "run 500", "serial S", "run 300"]
            if clock == 0:
                lines += ["press 6", "run 500"]
            lines += browse
            lines += ["serial S", "run 300", "warp 3600", "run 2000", "serial S", "run 300"]
            open("%s/%s-%s-%d.txt" % (out, name, medium, clock), "w").write("\n".join(lines) + "\n")
