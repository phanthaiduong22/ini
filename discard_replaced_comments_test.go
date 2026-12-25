package ini

import (
	"bytes"
	"strings"
	"testing"
)

func TestDiscardReplacedComments(t *testing.T) {
	c := New()
	if err := c.LoadStrings("[app]\nport = 80 # old-port-note\n"); err != nil {
		t.Fatal(err)
	}
	if err := c.NewSection("app", map[string]string{"name": "new"}); err != nil {
		t.Fatal(err)
	}
	if err := c.Set("app.port", "443"); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if _, err := c.WriteTo(&out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "old-port-note") {
		t.Fatalf("removed comment reappeared: %s", out.String())
	}
}
