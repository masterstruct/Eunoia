package tt

import (
	"math/bits"
	"runtime/debug"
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

// TODO: ttpv, age
type Flags uint8

func NewFlags(flag TTFlag) Flags {
	return Flags(flag)
}

func (f Flags) bound() TTFlag {
	return TTFlag(f)
}

type Table struct {
	entries []Entry
	mask    uint64

	// for hashfull
	totalEntries uint64
	usedEntries  uint64
}

func NewTable(sizeMiB uint) *Table {
	if sizeMiB == 0 {
		sizeMiB = DefaultSizeMiB
	}
	size := sizeFromMiB(sizeMiB)

	return &Table{
		entries:      make([]Entry, size),
		mask:         size - 1,
		totalEntries: size,
	}
}

func (tt *Table) Resize(sizeMiB uint) {
	if sizeMiB == 0 {
		sizeMiB = DefaultSizeMiB
	}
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
	if tt == nil || tt.usedEntries == 0 {
		return
	}
	clear(tt.entries)
	tt.usedEntries = 0
}

func (tt *Table) Store(key uint64, move board.Move, score int16, depth int32, flag TTFlag) {
	entry := &tt.entries[tt.index(key)]

	if key == entry.key {
		if flag != Exact && depth+4 <= entry.Depth() {
			return
		}
		if move == board.NullMove {
			move = entry.move
		}
	}

	if entry.flags.bound() == None {
		tt.usedEntries++
	}

	*entry = Entry{
		key:   key,
		move:  move,
		score: score,
		depth: uint8(depth),
		flags: NewFlags(flag),
	}
}

func (tt *Table) Probe(key uint64) (Entry, bool) {
	entry := tt.entries[tt.index(key)]
	return entry, entry.key == key
}

func (tt *Table) index(key uint64) uint64 {
	return key & tt.mask
}

func (tt *Table) Hashfull() uint64 {
	return (tt.usedEntries * 1000) / tt.totalEntries
}

func sizeFromMiB(mb uint) uint64 {
	bytes := mb * 1024 * 1024
	entries := bytes / uint(unsafe.Sizeof(Entry{}))
	return nextPow2(entries)
}

func nextPow2(x uint) uint64 {
	if x <= 1 {
		return 1
	}
	return 1 << bits.Len(x-1)
}
