// switch in Go is friendlier than in C:
//   * cases do NOT fall through, no break needed
//   * a case can list several values: case 'a', 'e', 'i':
//   * a switch with no expression is a clean if/else chain:
//
//	switch {
//	case x < 0:
//	    ...
//	case x == 0:
//	    ...
//	default:
//	    ...
//	}
//
// We are writing the part of chocodb's HTTP client that decides
// what to do with a response code. Retrying a 400 is pointless,
// retrying a 503 is the polite thing to do.
package main

import "fmt"

func action(code int) string {
	switch «{¦??? {»
	case code >= 200 && code < 300:
		return "ok"
	case code == 429, «code == 503¦???»:
		return "retry later"
	case code >= 500:
		return "retry now"
	«default:¦???»
		return "give up"
	}
}

func method(verb string) string {
	switch verb {
	case "GET", "HEAD":
		return "safe"
	case "PUT", "DELETE":
		return "idempotent"
	}
	return "neither"
}

func main() {
	for _, c := range []int{200, 204, 429, 500, 503, 404} {
		fmt.Println(c, action(c))
	}
	fmt.Println(method("GET"), method("PUT"), method("POST"))
}
