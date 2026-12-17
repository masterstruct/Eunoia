package search

import (
	"github.com/masterstruct/Eunoia/internal/board"
	"github.com/masterstruct/Eunoia/internal/history"
	"github.com/masterstruct/Eunoia/internal/tt"
)

type SearchState struct {
	Quiet bool // avoid printing output

	TimeManager

	bestMove          board.Move
	bestScore         int32
	bestMoveStability uint8
	depth             uint16
	selDepth          uint16
	nmpMinPly         uint16
	rootMoveNodes     [64][64]uint64

	tt *tt.Table
	pv *PVTable

	Keys  Keys // history of position hashes for 3fold detection
	stack NodeStack

	history  *history.History
	corrHist *history.CorrHist
}

func (ss *SearchState) Init(ttSizeMiB uint) {
	ss.depth = 1
	ss.tt = tt.NewTable(ttSizeMiB)
	ss.pv = NewPVTable()
	ss.Keys = Keys{keys: make([]uint64, 0, MaxPly)}
	ss.stack.reset()
	ss.history = &history.History{}
	ss.corrHist = &history.CorrHist{}
}

func (ss *SearchState) PrepareForSearch() {
	ss.Quiet = false
	ss.bestMove = board.NullMove
	ss.bestScore = 0
	ss.bestMoveStability = 0
	ss.depth = 1
	clear(ss.rootMoveNodes[:])
	ss.resetTimeManager()
	ss.stack.reset()
}

func (ss *SearchState) ClearTables() {
	ss.ClearTT()
	*ss.pv = PVTable{}
	ss.history.Clear()
	ss.corrHist.Clear()
	ss.stack.reset()
	clear(ss.rootMoveNodes[:])
}

// clears ONLY the TT - intended for `setoption name Clear Hash`.
// To clear everything use ss.ClearTables()
func (ss *SearchState) ClearTT() {
	ss.tt.Clear()
}

func (ss *SearchState) ResizeTT(sizeMiB uint) {
	ss.tt.Resize(sizeMiB)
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
