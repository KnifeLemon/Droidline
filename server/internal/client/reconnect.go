package client

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Reconnecting is a Client for programs that stay open. It redials before a call if the connection has ended: the
// server closes one that stays silent for 30 s after connecting, and it may have restarted.
type Reconnecting struct {
	addr, token string
	mu          sync.Mutex
	cl          *Client
}

func DialReconnecting(addr, token string) (*Reconnecting, error) {
	cl, err := Dial(addr, token)
	if err != nil {
		return nil, err
	}
	return &Reconnecting{addr: addr, token: token, cl: cl}, nil
}

// Call sends one request. A request already sent when the connection ends is not repeated, because it may have acted.
func (r *Reconnecting) Call(req map[string]any) (map[string]any, error) {
	r.mu.Lock()
	if r.cl.Closed() {
		cl, err := Dial(r.addr, r.token)
		if err != nil {
			r.mu.Unlock()
			return nil, err
		}
		r.cl.Close()
		r.cl = cl
	}
	cl := r.cl
	r.mu.Unlock()
	return cl.Call(req)
}

func (r *Reconnecting) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cl.Close()
}

const followRetry = time.Second

// Follow subscribes to events and passes them on. When the connection ends it dials and subscribes again, for as long
// as the program runs. Events sent in between are lost.
func Follow(addr, token string, events ...any) (<-chan map[string]any, error) {
	cl, err := subscribe(addr, token, events)
	if err != nil {
		return nil, err
	}
	out := make(chan map[string]any)
	go func() {
		for {
			for open := true; open; {
				select {
				case ev := <-cl.Events:
					out <- ev
				case <-cl.closed:
					open = false
				}
			}
			for len(cl.Events) > 0 {
				out <- <-cl.Events
			}
			cl.Close()
			for {
				time.Sleep(followRetry)
				if next, err := subscribe(addr, token, events); err == nil {
					cl = next
					break
				}
			}
		}
	}()
	return out, nil
}

func subscribe(addr, token string, events []any) (*Client, error) {
	cl, err := Dial(addr, token)
	if err != nil {
		return nil, err
	}
	res, err := cl.Call(map[string]any{"cmd": "subscribe", "events": events})
	if ok, _ := res["ok"].(bool); err == nil && !ok {
		err = errors.New(fmt.Sprint(res["msg"]))
	}
	if err != nil {
		cl.Close()
		return nil, err
	}
	return cl, nil
}
