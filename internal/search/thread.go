package search

import (
	"sync/atomic"

	"github.com/masterstruct/Eunoia/internal/board"
	"github.com/masterstruct/Eunoia/internal/history"
	"github.com/masterstruct/Eunoia/internal/tt"
)

type Shared struct {
	tt    *tt.Table
	Stop  atomic.Bool
	nodes atomic.Uint64
}

func NewShared(sizeMiB uint) *Shared {
	return &Shared{
		tt: tt.NewTable(sizeMiB),
	}
}

type SearchState struct {
	main bool

	Quiet bool // avoid printing output

	TimeManager
	Shared *Shared

	bestMove          board.Move
	bestScore         int32
	bestMoveStability uint8
	depth             uint16
	selDepth          uint16
	nmpMinPly         uint16

	pv *PVTable

	Keys  Keys // history of position hashes for 3fold detection
	stack NodeStack

	history  *history.History
	corrHist *history.CorrHist
}

func NewSearchState(main bool, shared *Shared) *SearchState {
	ss := &SearchState{
		main:     main,
		Quiet:    !main,
		Shared:   shared,
		pv:       NewPVTable(),
		Keys:     Keys{keys: make([]uint64, 0, MaxPly)},
		stack:    NodeStack{},
		history:  &history.History{},
		corrHist: &history.CorrHist{},
	}
	ss.stack.reset()
	return ss
}

func (ss *SearchState) PrepareForSearch() {
	if ss.main {
		ss.Shared.Stop.Store(false)
		ss.Shared.nodes.Store(0)
	}
	ss.bestMove = board.NullMove
	ss.bestScore = 0
	ss.bestMoveStability = 0
	ss.depth = 1
	ss.resetTimeManager()
	ss.stack.reset()
}

func (ss *SearchState) ClearTables() {
	ss.TT().Clear()
	ss.ClearLocal()
	ss.Shared.nodes.Store(0)
}

func (ss *SearchState) ClearLocal() {
	*ss.pv = PVTable{}
	ss.history.Clear()
	ss.corrHist.Clear()
	ss.stack.reset()
}

func (ss *SearchState) TT() *tt.Table {
	return ss.Shared.tt
}

func (ss *SearchState) Stop() bool {
	return ss.Shared.Stop.Load()
}

func (ss *SearchState) Nodes() uint64 {
	return ss.Shared.nodes.Load() + ss.LocalNodes&2047
}

func (ss *SearchState) IncrementNodes() {
	ss.LocalNodes++
	if ss.LocalNodes&2047 == 0 {
		ss.Shared.nodes.Add(2048)
	}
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
