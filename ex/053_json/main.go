// encoding/json maps JSON to structs through FIELD TAGS:
//
//	type Pod struct {
//	    Name   string            `json:"name"`
//	    Labels map[string]string `json:"labels,omitempty"`   // skip when empty
//	    secret string                                         // unexported: never encoded
//	}
//
// Only EXPORTED (capitalised) fields are encoded. Forgetting that is the
// number one "why is my JSON empty?" question.
//
// Two production habits:
//   * reject unknown fields from clients (typos in config files!) with
//     Decoder.DisallowUnknownFields, the way kubectl --validate=strict does
//   * json.RawMessage defers decoding of a part you do not understand yet,
//     like Kubernetes' runtime.RawExtension
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Container struct {
	Name  string `json:"name"`
	Image string `json:"image"`
	«Ports []int  `json:"ports,omitempty"`¦ports []int  `json:"ports,omitempty"`»
}

type Object struct {
	Kind string          `json:"kind"`
	Spec json.RawMessage `json:"spec"` // decoded later, once we know Kind
}

func main() {
	c := Container{Name: "chocodb", Image: "chocodb:v1", Ports: []int{2379, 2380}}
	b, err := json.Marshal(c)
	fmt.Println(string(b), err)

	sidecar, _ := json.Marshal(Container{Name: "envoy", Image: "envoy:1.30"})
	fmt.Println(string(sidecar))

	// Strict decoding catches the typo "imgae".
	dec := json.NewDecoder(strings.NewReader(`{"name":"db","imgae":"postgres:16"}`))
	dec.«DisallowUnknownFields()¦???»
	var bad Container
	fmt.Println("strict:", dec.Decode(&bad))

	// Two-phase decoding with RawMessage.
	raw := `{"kind":"Container","spec":{"name":"web","image":"nginx:1.27","ports":[80]}}`
	var obj Object
	if err := json.Unmarshal([]byte(raw), «&obj¦obj»); err != nil {
		panic(err)
	}
	if obj.Kind == "Container" {
		var spec Container
		json.Unmarshal(obj.Spec, &spec)
		fmt.Printf("%s -> %+v\n", obj.Kind, spec)
	}

	pretty, _ := json.MarshalIndent(map[string]any{"replicas": 3, "ready": true}, "", "  ")
	fmt.Println(string(pretty))
}
