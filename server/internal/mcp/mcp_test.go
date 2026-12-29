package mcp

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/KnifeLemon/Droidline/server/internal/client"
	"github.com/KnifeLemon/Droidline/spec"
)

func names(t *testing.T, o Options) map[string]bool {
	t.Helper()
	sp := spec.MustLoad()
	allow, err := allowed(sp, o)
	if err != nil {
		t.Fatal(err)
	}
	s := &session{sp: sp, allow: allow}
	out := map[string]bool{}
	for _, tool := range s.tools() {
		out[tool.(map[string]any)["name"].(string)] = true
	}
	return out
}

func TestDefaultListsEveryToolButOptIn(t *testing.T) {
	got := names(t, Options{})
	want := 0
	for _, c := range spec.MustLoad().Commands {
		if c.InMCP() && !c.MCPOptIn {
			want++
		}
	}
	if len(got) != want {
		t.Fatalf("listed %d tools, want %d", len(got), want)
	}
}

func TestToolsAllowlist(t *testing.T) {
	got := names(t, Options{Tools: []string{"dump", " touch", "chrome.go"}})
	if len(got) != 3 || !got["dump"] || !got["touch"] || !got["chrome_go"] {
		t.Fatalf("got %v", got)
	}
}

func TestToolsUnknownName(t *testing.T) {
	if _, err := allowed(spec.MustLoad(), Options{Tools: []string{"dump", "tuoch"}}); err == nil {
		t.Fatal("want an error for a misspelled tool")
	}
}

func TestReadOnlyDropsActions(t *testing.T) {
	got := names(t, Options{ReadOnly: true})
	for _, n := range []string{"dump", "screenshot", "exists", "get_text", "notifications", "devices"} {
		if !got[n] {
			t.Errorf("%s missing from --read-only", n)
		}
	}
	for _, n := range []string{"touch", "tap", "input", "tap_image", "ocr_tap", "launch", "intent", "batch", "clear_data", "notification_reply", "notify_filter", "wake", "clipboard"} {
		if got[n] {
			t.Errorf("%s listed under --read-only", n)
		}
	}
}

func TestReadOnlyAndToolsIntersect(t *testing.T) {
	got := names(t, Options{Tools: []string{"dump", "touch"}, ReadOnly: true})
	if len(got) != 1 || !got["dump"] {
		t.Fatalf("got %v", got)
	}
}

func TestCallOutsideTheSetIsRefused(t *testing.T) {
	sp := spec.MustLoad()
	allow, _ := allowed(sp, Options{Tools: []string{"dump"}})
	s := &session{sp: sp, allow: allow}
	res := s.callTool("touch", map[string]any{"by": "text", "value": "Send"})
	if res["isError"] != true {
		t.Fatalf("touch was not refused: %v", res)
	}
}

func TestAnnotationsMarkTapsAsActions(t *testing.T) {
	sp := spec.MustLoad()
	allow, _ := allowed(sp, Options{})
	s := &session{sp: sp, allow: allow}
	for _, tool := range s.tools() {
		m := tool.(map[string]any)
		ro := m["annotations"].(map[string]any)["readOnlyHint"].(bool)
		switch m["name"] {
		case "tap_image", "ocr_tap", "touch":
			if ro {
				t.Errorf("%s is marked read-only", m["name"])
			}
		case "dump", "ocr":
			if !ro {
				t.Errorf("%s is not marked read-only", m["name"])
			}
		}
	}
}

func TestOptInToolNeedsTools(t *testing.T) {
	defaults := names(t, Options{})
	optIn := 0
	for _, c := range spec.MustLoad().Commands {
		if c.MCPOptIn {
			optIn++
			if defaults[toolName(c.Name)] {
				t.Errorf("%s is listed without --tools", c.Name)
			}
		}
	}
	if optIn < 10 {
		t.Fatalf("only %d opt-in tools in the spec", optIn)
	}
	if got := names(t, Options{ReadOnly: true}); got["sms"] {
		t.Fatal("sms listed under --read-only alone")
	}
	if got := names(t, Options{Tools: []string{"sms", "dump"}, ReadOnly: true}); !got["sms"] || !got["dump"] {
		t.Fatalf("got %v", got)
	}
	sp := spec.MustLoad()
	allow, _ := allowed(sp, Options{})
	s := &session{sp: sp, allow: allow}
	if res := s.callTool("sms", map[string]any{}); res["isError"] != true {
		t.Fatalf("sms was not refused: %v", res)
	}
}

func TestBatchStepsMustBeAllowed(t *testing.T) {
	sp := spec.MustLoad()
	allow, _ := allowed(sp, Options{Tools: []string{"batch", "touch"}})
	s := &session{sp: sp, allow: allow}
	for _, steps := range [][]any{
		{[]any{"touch", "text", "OK"}, []any{"clear_data", "com.android.chrome"}},
		{map[string]any{"cmd": "sms"}},
		{[]any{"touchByText", "OK"}, []any{"sleep", 100.0}, map[string]any{"cmd": "tap", "x": 1.0, "y": 2.0}},
	} {
		if res := s.callTool("batch", map[string]any{"steps": steps}); res["isError"] != true {
			t.Fatalf("batch %v was not refused: %v", steps, res)
		}
	}
	allow, _ = allowed(sp, Options{})
	s = &session{sp: sp, allow: allow}
	if res := s.callTool("batch", map[string]any{"steps": []any{[]any{"sms"}}}); res["isError"] != true {
		t.Fatalf("default set let sms run inside batch: %v", res)
	}
}

// dialFake returns a session connected to a server that runs serve on each connection, numbered from 0.
func dialFake(t *testing.T, serve func(n int, c net.Conn)) *session {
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
	cl, err := client.Dial(ln.Addr().String(), "")
	if err != nil {
		t.Fatal(err)
	}
	sp := spec.MustLoad()
	allow, _ := allowed(sp, Options{})
	s := &session{cl: cl, addr: ln.Addr().String(), sp: sp, allow: allow}
	t.Cleanup(func() { s.cl.Close() })
	return s
}

func answerAll(c net.Conn) {
	for in := bufio.NewScanner(c); in.Scan(); {
		var req map[string]any
		json.Unmarshal(in.Bytes(), &req)
		b, _ := json.Marshal(map[string]any{"id": req["id"], "ok": true, "value": []any{}})
		c.Write(append(b, '\n'))
	}
}

func waitClosed(t *testing.T, cl *client.Client) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !cl.Closed(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the connection did not close")
		}
	}
}

func TestCallRedialsAClosedConnection(t *testing.T) {
	s := dialFake(t, func(n int, c net.Conn) {
		if n > 0 {
			answerAll(c)
		}
	})
	waitClosed(t, s.cl)
	for range 2 {
		if res := s.callTool("devices", map[string]any{}); res["isError"] == true {
			t.Fatalf("call failed: %v", res)
		}
	}
}

func TestSentRequestIsNotRepeated(t *testing.T) {
	lines := make(chan string, 4)
	s := dialFake(t, func(n int, c net.Conn) {
		if n == 0 {
			line, _ := bufio.NewReader(c).ReadString('\n')
			lines <- line
			return
		}
		answerAll(c)
	})
	first := s.cl
	if res := s.callTool("tap", map[string]any{"x": 1.0, "y": 1.0}); res["isError"] != true {
		t.Fatalf("want an error for the lost request, got %v", res)
	}
	if len(lines) != 1 || s.cl != first {
		t.Fatal("the request was sent again")
	}
	if res := s.callTool("devices", map[string]any{}); res["isError"] == true {
		t.Fatalf("the next call failed: %v", res)
	}
}
