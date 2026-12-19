«package netsim

// Message travels from one node to another.
type Message struct {
	From    string
	To      string
	Payload string
}

// Network is an in-memory, single-threaded network with cuttable links.
type Network struct {
	inbox     map[string][]Message
	down      map[string]bool
	delivered int
}

// NewNetwork returns an empty network.
func NewNetwork() *Network {
	return &Network{inbox: map[string][]Message{}, down: map[string]bool{}}
}

// Register adds a node. Re-registering keeps its inbox.
func (n *Network) Register(id string) {
	if _, ok := n.inbox[id]; !ok {
		n.inbox[id] = nil
	}
}

func (n *Network) known(id string) bool {
	_, ok := n.inbox[id]
	return ok
}

// Send delivers m unless an endpoint is unknown or disconnected.
func (n *Network) Send(m Message) bool {
	if !n.known(m.From) || !n.known(m.To) || n.down[m.From] || n.down[m.To] {
		return false
	}
	n.inbox[m.To] = append(n.inbox[m.To], m)
	n.delivered++
	return true
}

// Inbox drains and returns the pending messages for id.
func (n *Network) Inbox(id string) []Message {
	msgs, ok := n.inbox[id]
	if !ok {
		return nil
	}
	n.inbox[id] = nil
	return msgs
}

// Disconnect cuts id off from everyone.
func (n *Network) Disconnect(id string) { n.down[id] = true }

// Reconnect restores id's links.
func (n *Network) Reconnect(id string) { delete(n.down, id) }

// Delivered counts successful sends.
func (n *Network) Delivered() int { return n.delivered }
¦package netsim

// Read README.md, then build the simulated network here.
»
