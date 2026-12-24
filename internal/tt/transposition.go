package tt

import (
	"math/bits"
	"runtime/debug"
	"sync/atomic"
	"unsafe"

	"github.com/masterstruct/Eunoia/internal/board"
)

const DefaultSizeMiB uint = 64

type TTFlag uint8

const (
	None TTFlag = iota
	Exact
	Lower
	Upper
)

func (f TTFlag) BoundsMatch(score, lower, upper int32) bool {
	switch f {
	case Exact:
		return true
	case Lower:
		return score >= upper
	case Upper:
		return score <= lower
	default:
		return false
	}
}

func TTFlagFromScore(score, alpha, beta int32) TTFlag {
	if score <= alpha {
		return Upper
	} else if score >= beta {
		return Lower
	}
	return Exact
}

type Entry struct {
	key   uint64
	move  board.Move
	score int16
	depth uint8
	flags Flags
}

func (e *Entry) Flag() TTFlag {
	return e.flags.bound()
}

func (e *Entry) Move() board.Move {
	return e.move
}

func (e *Entry) Score() int16 {
	return e.score
}

func (e *Entry) Depth() int32 {
	return int32(e.depth)
}

// [8b flags][8b depth][16b reserved][16b score][16b move]
func (e *Entry) packData() uint64 {
	return uint64(e.move) |
		uint64(uint16(e.score))<<16 |
		/* reserved */
		uint64(e.depth)<<48 |
		uint64(e.flags)<<56
}

func unpackData(key, data uint64) Entry {
	return Entry{
		key:   key,
		move:  board.Move(data),
		score: int16(data >> 16),
		depth: uint8(data >> 48),
		flags: Flags(data >> 56),
	}
}

// TODO: ttpv
type Flags uint8

func NewFlags(flag TTFlag, age uint8) Flags {
	return Flags(age<<3 | uint8(flag))
}

func (f Flags) age() uint8 {
	return uint8(f >> 3)
}

func (f Flags) bound() TTFlag {
	return TTFlag(f & 3)
}

type slot struct {
	data  atomic.Uint64 // packed Entry
	check atomic.Uint64 // key ^ data
}

type Table struct {
	entries []slot

	// for hashfull
	totalEntries uint64
	age          uint8
}

func NewTable(sizeMiB uint) *Table {
	size := sizeFromMiB(sizeMiB)

	return &Table{
		entries:      make([]slot, size),
		totalEntries: size,
		age:          0,
	}
}

func (tt *Table) Resize(sizeMiB uint) {
	size := sizeFromMiB(sizeMiB)

	if size == tt.totalEntries {
		// TT is already correct size - clear
		// it instead of allocating a new one
		tt.Clear()
		return
	}

	*tt = *NewTable(sizeMiB)

	// garbage collect the old TT.entries slice
	debug.FreeOSMemory()
}

func (tt *Table) Clear() {
	if tt == nil {
		return
	}
	clear(tt.entries)
	tt.age = 0
}

func (tt *Table) Store(key uint64, move board.Move, score int16, depth int32, flag TTFlag) {
	slot := &tt.entries[tt.index(key)]
	data := slot.data.Load()
	entry := unpackData(slot.check.Load()^data, data)

	age := tt.age

	if key == entry.key {
		if flag != Exact &&
			depth+4 <= entry.Depth() &&
			entry.flags.age() == age {
			return
		}
		if move == board.NullMove {
			move = entry.move
		}
	}

	newEntry := Entry{
		key:   key,
		move:  move,
		score: score,
		depth: uint8(depth),
		flags: NewFlags(flag, age),
	}
	newData := newEntry.packData()
	slot.data.Store(newData)
	slot.check.Store(key ^ newData)
}

func (tt *Table) Probe(key uint64) (Entry, bool) {
	slot := &tt.entries[tt.index(key)]
	data := slot.data.Load()
	entry := unpackData(slot.check.Load()^data, data)
	return entry, entry.key == key
}

func (tt *Table) index(key uint64) uint64 {
	hi, _ := bits.Mul64(key, tt.totalEntries)
	return hi
}

func (tt *Table) Birthday() {
	tt.age = (tt.age + 1) & 31
}

func (tt *Table) Hashfull() uint64 {
	var count uint64
	for i := range 1000 {
		slot := &tt.entries[i]
		data := slot.data.Load()
		if Flags(data>>56).bound() != None {
			count++
		}
	}
	return count
}

func sizeFromMiB(mb uint) uint64 {
	if mb == 0 {
		mb = DefaultSizeMiB
	}
	bytes := mb * 1024 * 1024
	entries := bytes / uint(unsafe.Sizeof(slot{}))
	return uint64(entries)
}
