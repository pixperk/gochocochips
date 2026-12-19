// Constants are computed at compile time. Inside a const block,
// iota counts up from 0 on every line, which makes enums painless:
//
//	const (
//	    A = iota // 0
//	    B        // 1  (the expression repeats automatically)
//	    C        // 2
//	)
//
// Effective Go shows a famous trick: byte sizes with iota and shifts.
// 1 << 10 is 1024, 1 << 20 is 1048576, and so on.
//
// etcd uses exactly this kind of constant for its default limits:
// the default max request size is 1.5 MiB and the backend quota is 2 GiB.
package main

import "fmt"

type ByteSize int64

const (
	_           = iota // skip 0 by assigning it to the blank identifier
	KB ByteSize = 1 << (10 * iota)
	MB
	«GB¦???»
)

// Log levels, Kubernetes style (klog uses numbered verbosity like this).
const (
	LevelError = «iota¦???»
	LevelWarn
	LevelInfo
	LevelDebug
)

func main() {
	maxRequest := MB + MB/2
	quota := 2 * GB
	fmt.Println("KB =", KB, "MB =", MB, "GB =", GB)
	fmt.Println("etcd max request bytes:", maxRequest)
	fmt.Println("etcd backend quota bytes:", quota)
	fmt.Println("levels:", LevelError, LevelWarn, LevelInfo, LevelDebug)
}
