package netsim

import "testing"

func setup() *Network {
	n := NewNetwork()
	for _, id := range []string{"n1", "n2", "n3"} {
		n.Register(id)
	}
	return n
}

func TestNetwork(t *testing.T) {
	t.Run("send and receive", func(t *testing.T) {
		n := setup()
		if !n.Send(Message{From: "n1", To: "n2", Payload: "vote?"}) {
			t.Fatal("Send between two healthy nodes returned false")
		}
		got := n.Inbox("n2")
		if len(got) != 1 || got[0].Payload != "vote?" || got[0].From != "n1" {
			t.Fatalf("Inbox(n2) = %+v, want one message from n1 with payload vote?", got)
		}
	})
	t.Run("order is preserved", func(t *testing.T) {
		n := setup()
		for _, p := range []string{"a", "b", "c"} {
			n.Send(Message{From: "n1", To: "n3", Payload: p})
		}
		got := n.Inbox("n3")
		if len(got) != 3 || got[0].Payload != "a" || got[1].Payload != "b" || got[2].Payload != "c" {
			t.Fatalf("messages out of order: %+v", got)
		}
	})
	t.Run("inbox drains", func(t *testing.T) {
		n := setup()
		n.Send(Message{From: "n1", To: "n2", Payload: "x"})
		n.Inbox("n2")
		if got := n.Inbox("n2"); len(got) != 0 {
			t.Fatalf("second Inbox call should be empty, got %+v", got)
		}
	})
	t.Run("unknown nodes", func(t *testing.T) {
		n := setup()
		if n.Send(Message{From: "n1", To: "ghost"}) {
			t.Error("Send to an unregistered node should return false")
		}
		if n.Send(Message{From: "ghost", To: "n1"}) {
			t.Error("Send from an unregistered node should return false")
		}
		if n.Inbox("ghost") != nil {
			t.Error("Inbox of an unknown node should be nil")
		}
	})
	t.Run("disconnect drops both directions", func(t *testing.T) {
		n := setup()
		n.Disconnect("n2")
		if n.Send(Message{From: "n1", To: "n2"}) {
			t.Error("Send to a disconnected node should return false")
		}
		if n.Send(Message{From: "n2", To: "n1"}) {
			t.Error("Send from a disconnected node should return false")
		}
		if !n.Send(Message{From: "n1", To: "n3"}) {
			t.Error("n1 -> n3 should still work")
		}
	})
	t.Run("reconnect", func(t *testing.T) {
		n := setup()
		n.Disconnect("n2")
		n.Reconnect("n2")
		if !n.Send(Message{From: "n1", To: "n2"}) {
			t.Error("Send should work again after Reconnect")
		}
	})
	t.Run("pending messages survive a disconnect", func(t *testing.T) {
		n := setup()
		n.Send(Message{From: "n1", To: "n2", Payload: "early"})
		n.Disconnect("n2")
		if got := n.Inbox("n2"); len(got) != 1 {
			t.Fatalf("message sent before the cut should still be in the inbox, got %+v", got)
		}
	})
	t.Run("re-register keeps inbox", func(t *testing.T) {
		n := setup()
		n.Send(Message{From: "n1", To: "n2", Payload: "keep"})
		n.Register("n2")
		if got := n.Inbox("n2"); len(got) != 1 {
			t.Fatalf("Register on an existing node wiped its inbox")
		}
	})
	t.Run("delivered counter", func(t *testing.T) {
		n := setup()
		n.Send(Message{From: "n1", To: "n2"})
		n.Send(Message{From: "n1", To: "ghost"})
		n.Disconnect("n3")
		n.Send(Message{From: "n1", To: "n3"})
		n.Send(Message{From: "n2", To: "n1"})
		if got := n.Delivered(); got != 2 {
			t.Fatalf("Delivered() = %d, want 2 (failed sends do not count)", got)
		}
	})
}
