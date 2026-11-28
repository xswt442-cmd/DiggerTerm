package daemon

import (
	"encoding/json"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/xswt442-cmd/DiggerTerm/internal/session"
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

type blockingWriteConn struct {
	net.Conn
	writeBlocked chan struct{}
	writeOnce    sync.Once
	closed       chan struct{}
	closeOnce    sync.Once
}

func newBlockingWriteConn(inner net.Conn) *blockingWriteConn {
	return &blockingWriteConn{
		Conn:         inner,
		writeBlocked: make(chan struct{}),
		closed:       make(chan struct{}),
	}
}

func (c *blockingWriteConn) Write(_ []byte) (int, error) {
	c.writeOnce.Do(func() { close(c.writeBlocked) })
	<-c.closed
	return 0, net.ErrClosed
}

func (c *blockingWriteConn) Close() error {
	c.closeOnce.Do(func() { close(c.closed) })
	return c.Conn.Close()
}

type blockingWriteListener struct {
	conns     chan net.Conn
	closed    chan struct{}
	closeOnce sync.Once
}

func newBlockingWriteListener() *blockingWriteListener {
	return &blockingWriteListener{
		conns:  make(chan net.Conn, 1),
		closed: make(chan struct{}),
	}
}

func (l *blockingWriteListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.conns:
		return conn, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *blockingWriteListener) Close() error {
	l.closeOnce.Do(func() { close(l.closed) })
	return nil
}

func (l *blockingWriteListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0}
}

func TestStopShutsDownWhenPeerOutputQueueIsFull(t *testing.T) {
	listener := newBlockingWriteListener()
	s := NewServer(listener)
	t.Cleanup(s.shutdown)

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.Serve()
	}()

	clientSide, serverSide := net.Pipe()
	t.Cleanup(func() { _ = clientSide.Close() })
	blockedConn := newBlockingWriteConn(serverSide)
	listener.conns <- blockedConn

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

	// Send one message and wait until the writer goroutine is deterministically
	// blocked inside conn.Write before filling p.out to capacity.
	p.out <- message{Event: "test:block", Payload: json.RawMessage(`1`)}
	select {
	case <-blockedConn.writeBlocked:
	case <-time.After(time.Second):
		t.Fatal("writer goroutine did not block on conn.Write")
	}

	for i := 0; i < cap(p.out); i++ {
		select {
		case p.out <- message{Event: "test:pad", Payload: json.RawMessage(`1`)}:
		default:
			t.Fatalf("p.out filled prematurely at %d/%d", i, cap(p.out))
		}
	}

	if _, err := clientSide.Write([]byte("{\"id\":1,\"method\":\"stop\"}\n")); err != nil {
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

func TestCreateSkipsWhenPeerDisconnectsWhileWaitingForLifecycle(t *testing.T) {
	profiles := session.Profiles()
	if len(profiles) == 0 {
		t.Skip("no local session profiles available")
	}
	profileID := profiles[0].ID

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

	s.lifecycle.Lock()
	unlocked := false
	defer func() {
		if !unlocked {
			s.lifecycle.Unlock()
		}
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

	reqBody, err := json.Marshal(request{ID: 1, Method: "create", Profile: profileID, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(append(reqBody, '\n')); err != nil {
		t.Fatal(err)
	}

	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) && len(p.pending) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if len(p.pending) == 0 {
		t.Fatal("async create request did not start waiting on lifecycle lock")
	}

	_ = conn.Close()
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) && !peerClosed(p) {
		time.Sleep(5 * time.Millisecond)
	}
	if !peerClosed(p) {
		t.Fatal("peer did not close after client disconnect")
	}

	s.lifecycle.Unlock()
	unlocked = true

	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(p.pending) > 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if len(p.pending) != 0 {
		t.Fatal("async create goroutine did not finish after lifecycle unlock")
	}
	if got := s.manager.List(); len(got) != 0 {
		t.Fatalf("expected 0 sessions created for disconnected peer, got %d", len(got))
	}

	s.shutdown()
	select {
	case err := <-serveErr:
		if err != nil {
			t.Fatalf("Serve() returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve() did not exit after shutdown")
	}
}
