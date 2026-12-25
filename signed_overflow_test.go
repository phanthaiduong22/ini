package ini

import "testing"

func TestSignedOverflow(t *testing.T) {
	for _, raw := range []string{"9223372036854775808", "-9223372036854775809"} {
		c := New()
		if err := c.Set("size", raw); err != nil {
			t.Fatal(err)
		}
		if c.Int64("size") != 0 || c.Error() == nil || c.Int("size") != 0 {
			t.Errorf("expected zero and a conversion error for %s", raw)
		}
	}
}
