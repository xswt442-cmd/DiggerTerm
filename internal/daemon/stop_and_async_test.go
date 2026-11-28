package daemon

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func TestStopShutsDownWhenClientDisconnectsEarly(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(listener)
	t.Cleanup(s.shutdown)

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.Serve()
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("{\"id\":1,\"method\":\"stop\"}\n")); err != nil {
		_ = conn.Close()
		t.Fatal(err)
	}
	_ = conn.Close()

	select {
	case err := <-serveErr:
		if err != nil {
			t.Fatalf("Serve() returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve() did not shut down within 2s after early disconnect on stop")
	}
}

func TestStopShutsDownWhenPeerOutputQueueIsFull(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(listener)
	t.Cleanup(s.shutdown)

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.Serve()
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	var p *peer
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		for candidate := range s.peers {
			p = candidate
			break
		}
		s.mu.Unlock()
		if p != nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if p == nil {
		t.Fatal("peer was not registered")
	}

	// Fill the TCP send buffer with large payloads so the writer goroutine blocks
	// and p.out stays saturated at capacity (128).
	bigPayload := json.RawMessage(`"` + strings.Repeat("x", 64*1024) + `"`)
	saturated := false
	fillDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(fillDeadline) {
		select {
		case p.out <- message{Event: "test:pad", Payload: bigPayload}:
		default:
			saturated = true
		}
		if saturated {
			break
		}
	}
	if !saturated {
		t.Fatal("failed to saturate peer output queue")
	}

	if _, err := conn.Write([]byte("{\"id\":1,\"method\":\"stop\"}\n")); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-serveErr:
		if err != nil {
			t.Fatalf("Serve() returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve() did not shut down within 2s when peer output queue was full")
	}
}

func TestCreateDoesNotBlockOtherRequestsOnSamePeer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(listener)
	t.Cleanup(s.shutdown)

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.Serve()
	}()

	client := dialTestClient(t, listener.Addr().String())
	t.Cleanup(func() { _ = client.Close() })

	s.lifecycle.Lock()
	unlocked := false
	defer func() {
		if !unlocked {
			s.lifecycle.Unlock()
		}
	}()

	createErr := make(chan error, 1)
	go func() {
		_, err := client.Create("nonexistent", 80, 24)
		createErr <- err
	}()

	time.Sleep(25 * time.Millisecond)

	listDone := make(chan error, 1)
	go func() {
		_, err := client.List()
		listDone <- err
	}()
	select {
	case err := <-listDone:
		if err != nil {
			t.Fatalf("List() failed while create was blocked: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("List() blocked on the same peer while create was blocked")
	}

	capsDone := make(chan error, 1)
	go func() {
		_, err := client.Capabilities()
		capsDone <- err
	}()
	select {
	case err := <-capsDone:
		if err != nil {
			t.Fatalf("Capabilities() failed while create was blocked: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Capabilities() blocked on the same peer while create was blocked")
	}

	s.lifecycle.Unlock()
	unlocked = true

	select {
	case err := <-createErr:
		if err == nil {
			t.Fatal("expected error from Create(\"nonexistent\"), got nil")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Create() did not return after lifecycle unlock")
	}

	if err := client.Stop(); err != nil {
		t.Fatalf("Stop() failed: %v", err)
	}
	select {
	case err := <-serveErr:
		if err != nil {
			t.Fatalf("Serve() returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve() did not shut down after Stop()")
	}
}
