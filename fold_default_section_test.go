package ini

import "testing"

func TestFoldDefaultSection(t *testing.T) {
	c := NewWithOptions(IgnoreCase, func(o *Options) { o.DefSection = "Main" })
	if err := c.Set("Name", "blue"); err != nil {
		t.Fatal(err)
	}
	if c.Get("name") != "blue" || c.StringMap("")["name"] != "blue" {
		t.Fatal("missing default section value")
	}
	if !c.Delete("NAME") || c.HasSection("main") && c.Get("main.name") != "" {
		t.Fatal("default key was not deleted")
	}
}
