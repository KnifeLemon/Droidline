package client

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
	"time"
)

// fakeServer runs serve on each connection, numbered from 0, and returns its address.
func fakeServer(t *testing.T, serve func(n int, c net.Conn)) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for n := 0; ; n++ {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				serve(n, c)
			}()
		}
	}()
	return ln.Addr().String()
}

func writeLine(c net.Conn, m map[string]any) {
	b, _ := json.Marshal(m)
	c.Write(append(b, '\n'))
}

func answerAll(c net.Conn) {
	for in := bufio.NewScanner(c); in.Scan(); {
		var req map[string]any
		json.Unmarshal(in.Bytes(), &req)
		writeLine(c, map[string]any{"id": req["id"], "ok": true, "value": []any{}})
	}
}

func dialReconnecting(t *testing.T, addr string) *Reconnecting {
	t.Helper()
	r, err := DialReconnecting(addr, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestCallRedialsAClosedConnection(t *testing.T) {
	r := dialReconnecting(t, fakeServer(t, func(n int, c net.Conn) {
		if n > 0 {
			answerAll(c)
		}
	}))
	for end := time.Now().Add(5 * time.Second); !r.cl.Closed(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the connection did not close")
		}
	}
	for range 2 {
		if res, err := r.Call(map[string]any{"cmd": "devices"}); err != nil || res["ok"] != true {
			t.Fatalf("call failed: %v %v", res, err)
		}
	}
}

func TestSentRequestIsNotRepeated(t *testing.T) {
	lines := make(chan string, 4)
	r := dialReconnecting(t, fakeServer(t, func(n int, c net.Conn) {
		if n == 0 {
			line, _ := bufio.NewReader(c).ReadString('\n')
			lines <- line
			return
		}
		answerAll(c)
	}))
	first := r.cl
	if res, err := r.Call(map[string]any{"cmd": "tap"}); err == nil {
		t.Fatalf("want an error for the lost request, got %v", res)
	}
	if len(lines) != 1 || r.cl != first {
		t.Fatal("the request was sent again")
	}
	if _, err := r.Call(map[string]any{"cmd": "devices"}); err != nil {
		t.Fatalf("the next call failed: %v", err)
	}
}

func TestFollowSubscribesAgain(t *testing.T) {
	events, err := Follow(fakeServer(t, func(n int, c net.Conn) {
		in := bufio.NewScanner(c)
		in.Scan()
		var req map[string]any
		json.Unmarshal(in.Bytes(), &req)
		if req["cmd"] != "subscribe" {
			t.Errorf("connection %d began with %v", n, req)
		}
		writeLine(c, map[string]any{"id": req["id"], "ok": true})
		writeLine(c, map[string]any{"event": "action", "n": n})
	}), "", "action")
	if err != nil {
		t.Fatal(err)
	}
	for want := range 2 {
		select {
		case ev := <-events:
			if ev["n"] != float64(want) {
				t.Fatalf("got %v, want event %d", ev, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("event %d did not arrive", want)
		}
	}
}
