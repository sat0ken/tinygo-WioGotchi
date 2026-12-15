"""Write a random harness scenario (same input for the C++ and Go runs).

usage: fuzz.py SEED [STEPS] > scenario.txt"""
import random, sys
seed = int(sys.argv[1]); steps = int(sys.argv[2]) if len(sys.argv) > 2 else 300
r = random.Random(seed)
out = []
emit = out.append
start = r.randint(1735689600, 1830000000)  # 2025..2027
emit("rtc %d" % (0 if r.random() < 0.15 else start))
emit("compiled %d" % (start - r.randint(0, 3000000)))
emit("cost %d" % r.randint(2, 14))
emit("light %d" % r.randint(0, 4095))
emit("mic %d" % r.randint(0, 60))
emit("boot")
emit("run %d" % r.randint(100, 1500))
# Usually walk through the first-run screens: prologue, name, clock, bedtime.
if r.random() < 0.9:
    for _ in range(3):
        emit("press 6")
    name = "avocadoneko" if r.random() < 0.3 else None
    if name:
        cell = 0
        for ch in name:
            target = ord(ch) - ord("a")
            for _ in range((target - cell) % 26):
                emit("press 1")
            cell = target
            emit("press 6")
        for _ in range((26 - cell) % 26):
            emit("press 1")
    emit("press 2")  # keys -> tabs
    emit("press 0")  # group 4: きめる
    emit("press 6")
    for _ in range(r.randint(0, 3)):
        emit("press %d" % r.choice([0, 1, 2, 3]))
    emit("press 6")  # clock (when asked) or sleep promise
    emit("press 6")
    emit("press 6")
    emit("run %d" % r.randint(100, 3000))
for _ in range(steps):
    x = r.random()
    if x < 0.55:
        k = r.choices(range(8), weights=[6, 6, 6, 6, 1, 8, 12, 9])[0]
        emit("press %d" % k)
    elif x < 0.62:
        k = r.randint(0, 4)
        emit("key %d 1" % k); emit("run %d" % r.randint(500, 3000)); emit("key %d 0" % k)
    elif x < 0.75:
        emit("run %d" % r.randint(20, 4000))
    elif x < 0.83:
        emit("accel %d %d %d" % (r.randint(-3000, 3000), r.randint(-14000, 14000), r.randint(12000, 18000)))
    elif x < 0.86:
        emit("mic %d" % r.choice([5, 20, 150, 400, 900]))
    elif x < 0.88:
        emit("light %d" % r.randint(0, 4095))
    elif x < 0.92:
        emit("warp %d" % r.choice([60, 300, 600, 1800, 3600, 3 * 3600, 9 * 3600, 26 * 3600] if r.random() < 0.3 else [60, 300, 600, 1800]))
    elif x < 0.955:
        emit("serial S")
    elif x < 0.965:
        emit("serial %s" % r.choice("GM"))
    elif x < 0.975:
        emit("sd %d" % r.randint(0, 1))
    elif x < 0.98:
        emit("accelok %d" % r.randint(0, 1))
    elif x < 0.99:
        # Open a care item or a game from the home screen, then play it.
        for _ in range(3):
            emit("press 5")
        emit("press 7")
        moves = r.choice([[], [1], [1, 1], [3], [3, 1], [3, 1, 1]])
        for k in moves:
            emit("press %d" % k)
        emit("press 6")
        if moves == [3, 1]:
            if r.random() < 0.5:
                emit("press 1")
            emit("press 6")
        if moves == [3, 1, 1]:
            emit("mic %d" % r.choice([5, 30]))
            emit("run 3500")
        for _ in range(r.randint(10, 120)):
            emit("accel %d %d %d" % (r.randint(-1500, 1500), r.randint(-9000, 9000), r.randint(14000, 17000)))
            if r.random() < 0.2:
                emit("mic %d" % r.choice([5, 30, 300, 900]))
            emit("run %d" % r.randint(40, 300))
            if r.random() < 0.03:
                emit("press %d" % r.choice([5, 6, 7]))
    else:
        # Shake for a while: activity minutes and souvenirs.
        for i in range(r.randint(10, 60)):
            emit("accel %d %d %d" % (r.randint(-9000, 9000), r.randint(-9000, 9000), r.randint(6000, 26000)))
            emit("run %d" % r.randint(40, 400))
emit("serial S")
emit("run 200")
print("\n".join(out))
