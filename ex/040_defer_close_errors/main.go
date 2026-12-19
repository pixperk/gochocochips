// defer f.Close() silently drops Close's error. For READS that is fine.
// For WRITES it is a data loss bug: many filesystems only report a failed
// write when the file is closed (or synced). etcd's WAL calls Sync and
// checks every error, because a lost write means a lost Raft log entry.
//
// The idiom uses a named result so the deferred func can report the
// Close error, without hiding an earlier, more important error:
//
//	func save() (err error) {
//	    f, err := create()
//	    if err != nil { return err }
//	    defer func() {
//	        if cerr := f.Close(); cerr != nil && err == nil {
//	            err = cerr
//	        }
//	    }()
//	    ...
//	}
package main

import (
	"errors"
	"fmt"
)

// fakeFile pretends to be a file whose Close can fail.
type fakeFile struct {
	failWrite, failClose bool
	written              []string
}

func (f *fakeFile) Write(s string) error {
	if f.failWrite {
		return errors.New("write: no space left on device")
	}
	f.written = append(f.written, s)
	return nil
}

func (f *fakeFile) Close() error {
	if f.failClose {
		return errors.New("close: input/output error")
	}
	return nil
}

func saveEntry(f *fakeFile, entry string) «(err error)¦error» {
	defer func() {
		if cerr := f.Close(); cerr != nil && «err == nil¦???» {
			err = fmt.Errorf("save entry: %w", cerr)
		}
	}()
	if err := f.Write(entry); err != nil {
		return fmt.Errorf("save entry: %w", err)
	}
	return nil
}

func main() {
	fmt.Println(saveEntry(&fakeFile{}, "term=3 set a 1"))
	fmt.Println(saveEntry(&fakeFile{failClose: true}, "term=3 set a 1"))
	fmt.Println(saveEntry(&fakeFile{failWrite: true}, "term=3 set a 1"))
	fmt.Println(saveEntry(&fakeFile{failWrite: true, failClose: true}, "term=3 set a 1"))
}
