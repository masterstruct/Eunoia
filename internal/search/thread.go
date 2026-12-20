package search

import (
	"sync/atomic"

	"github.com/masterstruct/Eunoia/internal/board"
	"github.com/masterstruct/Eunoia/internal/history"
	"github.com/masterstruct/Eunoia/internal/tt"
)

type Shared struct {
	// TODO: tt
	Stop  atomic.Bool
	nodes atomic.Uint64
}

type SearchState struct {
	Quiet bool // avoid printing output

	TimeManager
	Shared *Shared

	bestMove          board.Move
	bestScore         int32
	bestMoveStability uint8
	depth             uint16
	selDepth          uint16
	nmpMinPly         uint16

	tt *tt.Table
	pv *PVTable

	Keys  Keys // history of position hashes for 3fold detection
	stack NodeStack

	history  *history.History
	corrHist *history.CorrHist
}

func (ss *SearchState) Init(ttSizeMiB uint, shared *Shared) {
	ss.depth = 1
	ss.Shared = shared
	ss.tt = tt.NewTable(ttSizeMiB)
	ss.pv = NewPVTable()
	ss.Keys = Keys{keys: make([]uint64, 0, MaxPly)}
	ss.stack.reset()
	ss.history = &history.History{}
	ss.corrHist = &history.CorrHist{}
}

func (ss *SearchState) PrepareForSearch() {
	ss.Shared.Stop.Store(false)
	ss.bestMove = board.NullMove
	ss.bestScore = 0
	ss.bestMoveStability = 0
	ss.depth = 1
	ss.resetTimeManager()
	ss.stack.reset()
	ss.Shared.nodes.Store(0)
}

func (ss *SearchState) ClearTables() {
	ss.ClearTT()
	*ss.pv = PVTable{}
	ss.history.Clear()
	ss.corrHist.Clear()
	ss.stack.reset()
	ss.Shared.nodes.Store(0)
}

// clears ONLY the TT - intended for `setoption name Clear Hash`.
// To clear everything use ss.ClearTables()
func (ss *SearchState) ClearTT() {
	ss.tt.Clear()
}

func (ss *SearchState) ResizeTT(sizeMiB uint) {
	ss.tt.Resize(sizeMiB)
}

func (ss *SearchState) Stop() bool {
	return ss.Shared.Stop.Load()
}

func (ss *SearchState) Nodes() uint64 {
	return ss.Shared.nodes.Load()
}

func (ss *SearchState) IncrementNodes() {
	ss.LocalNodes++
	ss.Shared.nodes.Add(1)
}

func (ss *SearchState) prevCont(ply, back uint16) *history.ContEntry {
	if ply < back {
		return nil
	}
	return ss.stack[ply-back].cont
}

func (ss *SearchState) NewContIndices(ply uint16) history.ContIndices {
	var indices history.ContIndices
	for i := range indices {
		indices[i] = ss.prevCont(ply, history.ContPlyAt(i))
	}
	return indices
}
