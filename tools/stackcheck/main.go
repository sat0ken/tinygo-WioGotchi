// Command stackcheck finds the deepest stack use of the firmware's main
// goroutine before it goes onto the board, and fails when it does not fit in
// the stack given with -stack-size, or when it cannot be bounded.
//
//	go run ./tools/stackcheck -elf build/wiogotchi.elf -ll build/wiogotchi.ll -limit 16384
//
// Frame sizes and calls come from the ELF file (DWARF call frame information
// and relocations, as TinyGo's -print-stacks reads them). Calls through a
// function value cannot be seen there, so they are found in the LLVM IR
// (-o file.ll) and must be listed in indirect.txt with the functions they can
// reach. The ELF call graph also counts every function whose address is
// taken as called, and an interface call as reaching every method of that
// name; "never" in indirect.txt removes such a call that cannot happen.
// A call path that loops (recursion) cannot be bounded either: list how many
// times a function can be on one path ("recursive"), or the functions that end
// the program (panics) as "fatal" so that paths into them are not followed.
//
// TinyGo gives the main goroutine 2 KB on Cortex-M when it cannot size the
// stack itself, which is what froze the board on its first loop.
package main

import (
	"bufio"
	"debug/elf"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"wiogotchi/tools/stackcheck/stacksize"
)

func main() {
	elfPath := flag.String("elf", "", "firmware ELF file")
	llPath := flag.String("ll", "", "LLVM IR of the same build (tinygo build -o x.ll)")
	config := flag.String("config", "tools/stackcheck/indirect.txt", "indirect call targets and fatal functions")
	limit := flag.String("limit", "16KB", "stack size of the main goroutine (as given to -stack-size)")
	root := flag.String("root", "runtime.run$1", "entry function of the main goroutine")
	verbose := flag.Bool("v", false, "print the deepest call path")
	flag.Parse()
	if *elfPath == "" || *llPath == "" {
		flag.Usage()
		os.Exit(2)
	}
	max, err := parseSize(*limit)
	check(err)
	cfg, err := readConfig(*config)
	check(err)
	indirect, err := indirectCallers(*llPath)
	check(err)

	f, err := elf.Open(*elfPath)
	check(err)
	defer f.Close()
	raw, err := stacksize.CallGraph(f, nil)
	check(err)
	graph := map[string][]*stacksize.CallNode{}
	for name, nodes := range raw {
		graph[plain(name)] = append(graph[plain(name)], nodes...)
	}

	a := analysis{graph: graph, cfg: cfg, indirect: indirect}
	startTask, err := a.node("tinygo_startTask")
	check(err)
	entry, err := a.node(*root)
	check(err)
	roots := []*stacksize.CallNode{startTask, entry}
	var irq *stacksize.CallNode
	if f.Machine == elf.EM_XTENSA {
		// On the ESP32 an interrupt runs on the stack it interrupts.
		irq, err = a.node("handleInterrupt")
		check(err)
		roots = append(roots, irq)
	}
	check(a.build(roots))
	check(a.components())
	base, _ := a.deepest(startTask)
	used, path := a.deepest(entry)
	if base > used {
		used = base
	}
	// tinygo_swapTask pushes the callee-saved registers on every switch.
	if swap, ok := graph["tinygo_swapTask"]; ok && len(swap) == 1 {
		used += swap[0].FrameSize
	}
	if irq != nil {
		// The exception frame of esp32-interrupts.S, the deepest handler,
		// and the mask ROM's flash routines (internal/m5stack/flash.go),
		// which are not in the ELF; they run with interrupts off, so only
		// the larger of the two counts.
		const exceptionFrame, romFlash = 96, 512
		handler, _ := a.deepest(irq)
		extra := larger(exceptionFrame+handler, romFlash)
		fmt.Printf("stackcheck: %d bytes for an interrupt or the ROM flash routines on top\n", extra)
		used += extra
	}
	if *verbose || used > max {
		fmt.Println("deepest path (bytes so far, bytes in this step):")
		depth := uint64(0)
		for _, step := range path {
			depth += step.size
			fmt.Printf("  %6d %5d  %s\n", depth, step.size, step.name)
		}
	}
	if used > max {
		fmt.Fprintf(os.Stderr, "stackcheck: the main goroutine needs up to %d bytes of stack but gets %d (-stack-size). Raise STACK in the Makefile.\n", used, max)
		os.Exit(1)
	}
	fmt.Printf("stackcheck: main goroutine uses at most %d of %d bytes of stack (%d free)\n", used, max, max-used)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "stackcheck:", err)
		os.Exit(1)
	}
}

func parseSize(s string) (uint64, error) {
	mult := uint64(1)
	switch {
	case strings.HasSuffix(s, "KB"):
		mult, s = 1024, strings.TrimSuffix(s, "KB")
	case strings.HasSuffix(s, "MB"):
		mult, s = 1024*1024, strings.TrimSuffix(s, "MB")
	}
	n, err := strconv.ParseUint(s, 10, 64)
	return n * mult, err
}

type config struct {
	targets   map[string][]string        // function with an indirect call -> what it can call
	fatal     map[string]bool            // functions that end the program
	never     map[string]map[string]bool // caller -> callees it cannot reach
	recursive map[string]int             // function -> times it can be on one call path
}

// depth is how many times name can be on one call path; 0 if not listed.
// A listed name ending in * covers every function that starts with it.
func (c config) listedDepth(name string) int {
	if d := c.recursive[name]; d > 0 {
		return d
	}
	for pattern, d := range c.recursive {
		if strings.HasSuffix(pattern, "*") && strings.HasPrefix(name, strings.TrimSuffix(pattern, "*")) {
			return d
		}
	}
	return 0
}

func (c config) depth(name string) int {
	if d := c.listedDepth(name); d > 0 {
		return d
	}
	return 1
}

// readConfig reads lines of the form
//
//	indirect <caller> -> <target> [<target>...]
//	fatal <function>
//	never <caller> -> <callee>
//	recursive <function> <times>
//
// Names are as in the ELF symbol table. Blank lines and # comments are skipped.
func readConfig(path string) (config, error) {
	cfg := config{targets: map[string][]string{}, fatal: map[string]bool{}, never: map[string]map[string]bool{}, recursive: map[string]int{}}
	file, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(sc.Text())
		if text == "" || text[0] == '#' {
			continue
		}
		fields := strings.Fields(text)
		switch {
		case fields[0] == "fatal" && len(fields) == 2:
			cfg.fatal[fields[1]] = true
		case fields[0] == "recursive" && len(fields) == 3:
			d, err := strconv.Atoi(fields[2])
			if err != nil || d < 1 {
				return cfg, fmt.Errorf("%s:%d: bad depth %q", path, line, fields[2])
			}
			cfg.recursive[fields[1]] = d
		case fields[0] == "never" && len(fields) == 4 && fields[2] == "->":
			if cfg.never[fields[1]] == nil {
				cfg.never[fields[1]] = map[string]bool{}
			}
			cfg.never[fields[1]][fields[3]] = true
		case fields[0] == "indirect" && len(fields) >= 4 && fields[2] == "->":
			cfg.targets[fields[1]] = append(cfg.targets[fields[1]], fields[3:]...)
		default:
			return cfg, fmt.Errorf("%s:%d: cannot read %q", path, line, text)
		}
	}
	return cfg, sc.Err()
}

var (
	defineRe = regexp.MustCompile(`^define .*?@("(?:[^"\\]|\\.)*"|[-\w.$]+)\(`)
	// A call whose callee is a value (%x) instead of a function (@f).
	indirectRe = regexp.MustCompile(`\b(?:call|invoke)\b[^@%]*?(?:\{[^}]*\}|[\w*]+)?\s*%[-\w.$]+\(`)
)

// indirectCallers lists the functions that call a function value, from the
// LLVM IR of the build.
func indirectCallers(path string) (map[string]bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	callers := map[string]bool{}
	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	current := ""
	for sc.Scan() {
		line := sc.Text()
		if m := defineRe.FindStringSubmatch(line); m != nil {
			current = strings.Trim(m[1], `"`)
			continue
		}
		if line == "}" {
			current = ""
			continue
		}
		if current != "" && !strings.Contains(line, " asm ") && indirectRe.MatchString(line) {
			callers[plain(current)] = true
		}
	}
	return callers, sc.Err()
}

type analysis struct {
	graph    map[string][]*stacksize.CallNode
	cfg      config
	indirect map[string]bool

	edges  map[*stacksize.CallNode][]*stacksize.CallNode
	parent map[*stacksize.CallNode]*stacksize.CallNode // how build first reached it
	order  []*stacksize.CallNode

	comp     map[*stacksize.CallNode]int // strongly connected component of each function
	members  [][]*stacksize.CallNode
	compSize []uint64 // stack bytes one component can take, recursion included
	best     map[int]uint64
	next     map[int]int
}

func (a *analysis) node(name string) (*stacksize.CallNode, error) {
	nodes := a.graph[name]
	if len(nodes) != 1 {
		return nil, fmt.Errorf("expected one function named %s, found %d", name, len(nodes))
	}
	return nodes[0], nil
}

// trail is the call path by which build first reached n.
func (a *analysis) trail(n *stacksize.CallNode) string {
	var names []string
	for ; n != nil; n = a.parent[n] {
		names = append([]string{plain(n.Names[0])}, names...)
	}
	return strings.Join(names, "\n      ")
}

// build collects every function reachable from the roots, with its calls.
func (a *analysis) build(roots []*stacksize.CallNode) error {
	a.edges = map[*stacksize.CallNode][]*stacksize.CallNode{}
	a.parent = map[*stacksize.CallNode]*stacksize.CallNode{}
	queue := append([]*stacksize.CallNode(nil), roots...)
	seen := map[*stacksize.CallNode]bool{}
	for _, r := range roots {
		seen[r] = true
	}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		a.order = append(a.order, n)
		name := plain(n.Names[0])
		if n.FrameSizeType != stacksize.Bounded {
			return fmt.Errorf("no frame size for %s, reached via\n      %s", name, a.trail(n))
		}
		children := append([]*stacksize.CallNode(nil), n.Children...)
		if a.isIndirect(n) {
			targets, ok := a.targetsOf(n)
			if !ok {
				return fmt.Errorf("%s calls a function value; list what it can call in indirect.txt. Reached via\n      %s", name, a.trail(n))
			}
			for _, t := range targets {
				nodes := a.graph[t]
				if len(nodes) > 1 {
					return fmt.Errorf("indirect.txt: expected one function named %s, found %d", t, len(nodes))
				}
				children = append(children, nodes...) // none: not linked in, cannot be called
			}
		}
		for _, c := range unique(children) {
			if a.isFatal(c) || a.cfg.never[name][plain(c.Names[0])] {
				continue
			}
			a.edges[n] = append(a.edges[n], c)
			if !seen[c] {
				seen[c] = true
				a.parent[c] = n
				queue = append(queue, c)
			}
		}
	}
	return nil
}

// components finds the call cycles (Tarjan's algorithm) and checks that each
// is allowed by indirect.txt. A cycle's stack use is bounded by its allowed
// depth times all the frames in it.
func (a *analysis) components() error {
	a.comp = map[*stacksize.CallNode]int{}
	index := map[*stacksize.CallNode]int{}
	low := map[*stacksize.CallNode]int{}
	onStack := map[*stacksize.CallNode]bool{}
	var stack []*stacksize.CallNode
	counter := 0
	var visit func(n *stacksize.CallNode)
	visit = func(n *stacksize.CallNode) {
		index[n], low[n] = counter, counter
		counter++
		stack = append(stack, n)
		onStack[n] = true
		for _, c := range a.edges[n] {
			if _, ok := index[c]; !ok {
				visit(c)
				low[n] = min(low[n], low[c])
			} else if onStack[c] {
				low[n] = min(low[n], index[c])
			}
		}
		if low[n] == index[n] {
			id := len(a.members)
			var group []*stacksize.CallNode
			for {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[top] = false
				a.comp[top] = id
				group = append(group, top)
				if top == n {
					break
				}
			}
			a.members = append(a.members, group)
		}
	}
	for _, n := range a.order {
		if _, ok := index[n]; !ok {
			visit(n)
		}
	}
	a.compSize = make([]uint64, len(a.members))
	for id, group := range a.members {
		cyclic := len(group) > 1
		for _, c := range a.edges[group[0]] {
			cyclic = cyclic || c == group[0]
		}
		var frames uint64
		for _, n := range group {
			frames += n.FrameSize
		}
		if !cyclic {
			a.compSize[id] = frames
			continue
		}
		times := 0
		var unlisted []string
		for _, n := range group {
			d := a.cfg.listedDepth(plain(n.Names[0]))
			if d == 0 {
				unlisted = append(unlisted, plain(n.Names[0]))
			}
			times = max(times, d)
		}
		if len(unlisted) > 0 {
			sort.Strings(unlisted)
			return fmt.Errorf("recursion: these functions can call each other without a known limit; list how deep in indirect.txt (recursive), or the function that ends the program (fatal):\n      %s\nreached via\n      %s",
				strings.Join(unlisted, "\n      "), a.trail(group[0]))
		}
		a.compSize[id] = uint64(times) * frames
	}
	return nil
}

type step struct {
	name string
	size uint64
}

// deepest returns the most stack the calls from n can take, and the path.
func (a *analysis) deepest(n *stacksize.CallNode) (uint64, []step) {
	if a.best == nil {
		a.best, a.next = map[int]uint64{}, map[int]int{}
	}
	var solve func(id int) uint64
	solve = func(id int) uint64 {
		if v, ok := a.best[id]; ok {
			return v
		}
		var deepest uint64
		next := -1
		for _, m := range a.members[id] {
			for _, c := range a.edges[m] {
				if cid := a.comp[c]; cid != id {
					if v := solve(cid); v > deepest || next < 0 {
						deepest, next = v, cid
					}
				}
			}
		}
		a.best[id], a.next[id] = a.compSize[id]+deepest, next
		return a.best[id]
	}
	total := solve(a.comp[n])
	var path []step
	for id := a.comp[n]; id >= 0; id = a.next[id] {
		name := plain(a.members[id][0].Names[0])
		if len(a.members[id]) > 1 {
			name = fmt.Sprintf("[%d functions that call each other, e.g. %s]", len(a.members[id]), name)
		}
		path = append(path, step{name, a.compSize[id]})
	}
	return total, path
}

// plain drops the ".llvm.<hash>" suffix that LTO adds to local symbols, so
// names stay the same from build to build.
func plain(name string) string {
	if i := strings.Index(name, ".llvm."); i >= 0 {
		return name[:i]
	}
	return name
}

func (a *analysis) isIndirect(n *stacksize.CallNode) bool {
	for _, name := range n.Names {
		if a.indirect[plain(name)] {
			return true
		}
	}
	return false
}

func (a *analysis) targetsOf(n *stacksize.CallNode) ([]string, bool) {
	for _, name := range n.Names {
		if t, ok := a.cfg.targets[plain(name)]; ok {
			return t, true
		}
	}
	return nil, false
}

func (a *analysis) isFatal(n *stacksize.CallNode) bool {
	for _, name := range n.Names {
		if a.cfg.fatal[plain(name)] {
			return true
		}
	}
	return false
}

func unique(nodes []*stacksize.CallNode) []*stacksize.CallNode {
	seen := map[*stacksize.CallNode]bool{}
	out := nodes[:0:0]
	for _, n := range nodes {
		if n != nil && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Address < out[j].Address })
	return out
}

func larger(a, b uint64) uint64 {
	if a > b {
		return a
	}
	return b
}
