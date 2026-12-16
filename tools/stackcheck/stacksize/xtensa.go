package stacksize

import (
	"debug/elf"
	"fmt"
)

// Xtensa with the windowed ABI (ESP32). TinyGo's ELF for it keeps no
// relocations and its .debug_frame does not cover every function, but the
// code says all that is needed:
//
//   - every function that takes stack starts with "entry a1, N": N bytes,
//     which include the save areas the window overflow handlers spill into;
//   - a direct call is CALL0/4/8/12 with a PC-relative target;
//   - a call too far for that loads the address with L32R from a literal and
//     uses CALLX. Any literal that is a function's address is counted as a
//     call, as relocations taking a function's address are on ARM.
//
// Instruction formats: Xtensa ISA Reference Manual, chapter 7 (RRR, CALL,
// RI16, BRI12). Instructions are 3 bytes, or 2 bytes when op0 is 8 to 13
// (code density option).

// Assembly functions that move the stack pointer in other ways.
var xtensaKnownFrameSizes = map[string]uint64{
	// entry 32, then 15 nested "entry a1, 16" to spill the register windows
	// (src/internal/task/task_stack_esp32.S).
	"tinygo_swapTask": 32 + 15*16,
	// Runs on the stack that tinygo_swapTask built; calls without entry.
	"tinygo_startTask": 0,
}

func xtensaCallGraph(f *elf.File, symbols map[uint64]*CallNode, symbolList []*CallNode, symbolNames map[string][]*CallNode) error {
	type span struct {
		addr uint64
		data []byte
	}
	var sections []span
	for _, s := range f.Sections {
		if s.Flags&elf.SHF_ALLOC == 0 || s.Type != elf.SHT_PROGBITS {
			continue
		}
		data, err := s.Data()
		if err != nil {
			return err
		}
		sections = append(sections, span{s.Addr, data})
	}
	word := func(addr uint64) (uint32, bool) {
		for _, s := range sections {
			if addr >= s.addr && addr+4 <= s.addr+uint64(len(s.data)) {
				b := s.data[addr-s.addr:]
				return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24, true
			}
		}
		return 0, false
	}
	code := func(addr, size uint64) []byte {
		for _, s := range sections {
			if addr >= s.addr && addr+size <= s.addr+uint64(len(s.data)) {
				return s.data[addr-s.addr : addr-s.addr+size]
			}
		}
		return nil
	}

	for _, node := range symbolList {
		body := code(node.Address, node.Size)
		if body == nil {
			continue
		}
		if size, ok := xtensaKnownFrameSizes[node.Names[0]]; ok {
			node.FrameSize, node.FrameSizeType = size, Bounded
		}
		seen := map[*CallNode]bool{}
		add := func(target uint64) {
			child := symbols[target]
			if child == nil || child == node || seen[child] {
				return
			}
			seen[child] = true
			node.Children = append(node.Children, child)
		}
		for pc := uint64(0); pc < uint64(len(body)); {
			op0 := body[pc] & 0xf
			if op0 >= 8 && op0 <= 13 {
				pc += 2
				continue
			}
			if pc+3 > uint64(len(body)) {
				break
			}
			insn := uint32(body[pc]) | uint32(body[pc+1])<<8 | uint32(body[pc+2])<<16
			at := node.Address + pc
			switch op0 {
			case 6: // BRI12 / BRI8 group: ENTRY is n=3, m=0
				if pc == 0 && (insn>>4)&3 == 3 && (insn>>6)&3 == 0 && node.FrameSizeType != Bounded {
					node.FrameSize = uint64(insn>>12) * 8
					node.FrameSizeType = Bounded
				}
			case 5: // CALL0/4/8/12
				offset := int64(int32(insn<<8) >> 14) // bits 23..6, sign-extended
				add(uint64(int64(at&^3) + offset<<2 + 4))
			case 1: // L32R
				offset := int64(int32(0xfffc0000 | (insn>>8)<<2))
				literal := uint64(int64((at+3)&^3) + offset)
				if v, ok := word(literal); ok {
					add(uint64(v))
				}
			}
			pc += 3
		}
		if node.FrameSizeType != Bounded && len(node.Children) == 0 {
			// A leaf without entry (CALL0 helpers in compiler-rt, or small
			// assembly routines) does not move the stack pointer.
			node.FrameSize, node.FrameSizeType = 0, Bounded
		}
	}
	if debugPrint {
		for _, node := range symbolList {
			fmt.Printf("%s %d %v\n", node, node.FrameSize, node.Children)
		}
	}
	return nil
}
