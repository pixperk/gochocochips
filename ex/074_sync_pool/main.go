// sync.Pool recycles temporary objects to take pressure off the garbage
// collector. fmt uses one for its printers, net/http for buffers,
// etcd and Prometheus for encoding buffers.
//
//	var bufPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}
//	buf := bufPool.Get().(*bytes.Buffer)
//	buf.Reset()               // !!! the object may still hold old data
//	defer bufPool.Put(buf)
//
// Forgetting Reset is not just a bug, it is a SECURITY bug: one request's
// data (tokens, passwords) leaks into another request's response.
// Also: never keep using an object after you Put it back.
package main

import (
	"bytes"
	"fmt"
	"sync"
)

var bufPool = sync.Pool{
	New: func() any { «return new(bytes.Buffer)¦???» },
}

// encode renders a key-value pair the way a tiny wire protocol might.
func encode(key, value string) string {
	buf := bufPool.Get().(*bytes.Buffer)
	«buf.Reset()¦???»
	defer bufPool.Put(buf)

	buf.WriteString("$")
	buf.WriteString(key)
	buf.WriteString("=")
	buf.WriteString(value)
	return buf.String() // String copies, so it is safe after Put
}

func main() {
	fmt.Println(encode("token", "s3cr3t-abc"))
	fmt.Println(encode("user", "aswi"))
	fmt.Println(encode("k", "v"))

	var wg sync.WaitGroup
	out := make([]string, 50)
	for i := range out {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = encode(fmt.Sprint("k", i), "v")
		}()
	}
	wg.Wait()
	ok := true
	for i, s := range out {
		ok = ok && s == fmt.Sprintf("$k%d=v", i)
	}
	fmt.Println("all clean:", ok)
}
