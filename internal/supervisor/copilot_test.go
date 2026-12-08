package supervisor

import "testing"

func TestCopilotScreen(t *testing.T) {
	var c copilotScreen
	if p, _ := c.feed([]byte("\x1b[2J\x1b[1;1H│ Do you trust\x1b[0m the files   in this folder?│")); p == nil || p.match != "do you trust the files in this folder" {
		t.Fatalf("trust prompt not detected: %+v", p)
	}
	c = copilotScreen{}
	c.feed([]byte("Error: Request host.start failed with message: GitHub environment hosting is "))
	if p, _ := c.feed([]byte("disabled by remote-control policy")); p == nil {
		t.Fatal("policy error split across reads not detected")
	}
	c = copilotScreen{}
	if p, _ := c.feed([]byte("❯ \x1b[38;5;2m● MCP Servers reloaded\x1b[0m")); p != nil {
		t.Fatalf("false positive: %+v", p)
	}
}
