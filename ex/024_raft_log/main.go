// [raft] Step 3: the log.
//
// The heart of Raft is a log: a slice of entries, each tagged with the
// TERM in which the leader created it. Raft numbers entries from 1.
// A common trick (used in MIT 6.5840 labs and many real implementations)
// is to keep a dummy entry at index 0 with term 0. Then:
//
//	log[i] is entry number i      no off-by-one gymnastics
//	lastIndex = len(log) - 1      even when "empty"
//	termAt(0) = 0                 handy for the first AppendEntries
//
// Candidates compare logs to decide who is more up to date
// (Raft paper section 5.4.1): the log whose LAST entry has the higher
// term wins; if the last terms are equal, the LONGER log wins.
package main

import "fmt"

type LogEntry struct {
	Term    int
	Command string
}

type Log struct {
	entries []LogEntry
}

func NewLog() *Log {
	return &Log{entries: []LogEntry{«{Term: 0}¦???»}} // dummy entry at index 0
}

func (l *Log) Append(term int, cmd string) int {
	l.entries = append(l.entries, LogEntry{Term: term, Command: cmd})
	return l.LastIndex()
}

func (l *Log) LastIndex() int { return «len(l.entries) - 1¦???» }
func (l *Log) LastTerm() int  { return l.entries[l.LastIndex()].Term }
func (l *Log) TermAt(i int) int {
	if i < 0 || i > l.LastIndex() {
		return -1
	}
	return l.entries[i].Term
}

// UpToDate reports whether a candidate's log (lastTerm, lastIndex)
// is at least as up to date as ours.
func (l *Log) UpToDate(lastTerm, lastIndex int) bool {
	if lastTerm != l.LastTerm() {
		return «lastTerm > l.LastTerm()¦???»
	}
	return lastIndex >= l.LastIndex()
}

func main() {
	l := NewLog()
	fmt.Println("empty:", l.LastIndex(), l.LastTerm())
	l.Append(1, "set x=1")
	l.Append(1, "set y=2")
	idx := l.Append(2, "del x")
	fmt.Println("appended at", idx, "last term", l.LastTerm(), "term at 2:", l.TermAt(2), "term at 9:", l.TermAt(9))

	fmt.Println(l.UpToDate(3, 1)) // higher last term wins even though shorter
	fmt.Println(l.UpToDate(2, 2)) // same term, shorter: no
	fmt.Println(l.UpToDate(2, 3)) // same term, same length: yes
	fmt.Println(l.UpToDate(1, 9)) // lower term: no, length does not matter
}
