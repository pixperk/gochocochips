// [raft] The write-ahead log on disk.
//
// Raft must persist its log before answering. etcd's WAL writes each
// record as: length, checksum, payload. On restart it reads records until
// the end, and two things can go wrong:
//
//   - a TORN WRITE: the machine lost power mid-record, the last record is
//     incomplete. That record was never acknowledged, so dropping it is safe.
//   - CORRUPTION: the checksum does not match. Stop and complain loudly.
//
// Record layout (little endian), 8 byte header:
//
//	[0:4] payload length uint32   [4:8] CRC-32 of payload   [8:] payload
//
// encoding/binary reads and writes fixed-size integers; hash/crc32 gives
// the checksum (etcd uses the Castagnoli polynomial, so do we).
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
)

var (
	ErrTorn    = errors.New("torn write at end of log")
	ErrCorrupt = errors.New("checksum mismatch")
	table      = crc32.MakeTable(crc32.Castagnoli)
)

func encode(payload []byte) []byte {
	rec := make([]byte, 8+len(payload))
	binary.LittleEndian.PutUint32(rec[0:4], uint32(len(payload)))
	binary.LittleEndian.PutUint32(rec[4:8], «crc32.Checksum(payload, table)¦???»)
	copy(rec[8:], payload)
	return rec
}

// decodeAll returns every complete, valid record, and why it stopped (nil at a clean end).
func decodeAll(buf []byte) ([]string, error) {
	var out []string
	for len(buf) > 0 {
		if len(buf) < 8 {
			return out, ErrTorn
		}
		n := binary.LittleEndian.Uint32(buf[0:4])
		sum := binary.LittleEndian.Uint32(buf[4:8])
		if uint64(len(buf)-8) < uint64(n) {
			return out, «ErrTorn¦???» // the payload was cut short
		}
		payload := buf[8 : 8+n]
		if crc32.Checksum(payload, table) != sum {
			return out, fmt.Errorf("record %d: %w", len(out)+1, ErrCorrupt)
		}
		out = append(out, string(payload))
		buf = buf[«8+n¦???»:]
	}
	return out, nil
}

func main() {
	var wal []byte
	for _, e := range []string{"term=1 set a 1", "term=1 set b 2", "term=2 del a"} {
		wal = append(wal, encode([]byte(e))...)
	}
	recs, err := decodeAll(wal)
	fmt.Println(recs, err)

	recs, err = decodeAll(wal[:len(wal)-5]) // power cut during the last write
	fmt.Println(recs, err)

	bad := append([]byte(nil), wal...)
	bad[8+3] ^= 0xff // flip a byte inside the first payload
	recs, err = decodeAll(bad)
	fmt.Println(recs, err, errors.Is(err, ErrCorrupt))
}
