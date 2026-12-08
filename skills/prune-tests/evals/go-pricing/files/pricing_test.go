package pricing

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscount_Zero(t *testing.T) {
	got, err := Discount(200, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got != 200 {
		t.Errorf("expected 200, got %d", got)
	}
}

func TestDiscount_Ten(t *testing.T) {
	got, err := Discount(200, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got != 180 {
		t.Errorf("expected 180, got %d", got)
	}
}

func TestDiscount_Twenty(t *testing.T) {
	got, err := Discount(200, 20)
	if err != nil {
		t.Fatal(err)
	}
	if got != 160 {
		t.Errorf("expected 160, got %d", got)
	}
}

func TestDiscount_Full(t *testing.T) {
	got, err := Discount(200, 100)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Errorf("expected 0, got %d", got)
	}
}

func TestDiscount_RoundsDown(t *testing.T) {
	got, _ := Discount(99, 50)
	if got != 50 {
		t.Errorf("expected 50, got %d", got)
	}
}

func TestDiscount_Negative(t *testing.T) {
	if _, err := Discount(100, -1); err != ErrBadPercent {
		t.Errorf("expected ErrBadPercent, got %v", err)
	}
}

func TestDiscount_Over100(t *testing.T) {
	if _, err := Discount(100, 101); err != ErrBadPercent {
		t.Errorf("expected ErrBadPercent, got %v", err)
	}
}

func TestItemFields(t *testing.T) {
	it := Item{Name: "pen", Price: 5}
	if it.Name != "pen" || it.Price != 5 {
		t.Error("fields not set")
	}
}

func TestCart_Add(t *testing.T) {
	var c Cart
	c.Add(Item{Name: "pen", Price: 5})
	time.Sleep(300 * time.Millisecond) // let things settle
	if len(c.Items()) != 1 {
		t.Errorf("expected 1 item, got %d", len(c.Items()))
	}
}

func TestCart_Total(t *testing.T) {
	var c Cart
	c.Add(Item{Name: "pen", Price: 5})
	c.Add(Item{Name: "pad", Price: 10})
	time.Sleep(300 * time.Millisecond)
	if got := c.Total(); got != 15 {
		t.Errorf("expected 15, got %d", got)
	}
}

func TestCart_TotalBulk(t *testing.T) {
	var c Cart
	for i := 0; i < 3; i++ {
		c.Add(Item{Name: "pen", Price: 100})
	}
	time.Sleep(300 * time.Millisecond)
	if got := c.Total(); got != 270 {
		t.Errorf("expected 270, got %d", got)
	}
}

// Regression: Total used to panic on a nil cart (issue #42). Make sure it no longer does.
func TestCartTotalNoLongerPanicsOnNilCart(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked: %v", r)
		}
	}()
	var c *Cart
	if c.Total() != 0 {
		t.Error("expected 0")
	}
}

func TestSlugify(t *testing.T) {
	if got := Slugify("  Hello World "); got != "hello-world" {
		t.Errorf("expected hello-world, got %q", got)
	}
}

// Slugify used to keep underscores. That legacy behavior was removed in v2.
func TestSlugify_LegacyUnderscoreBehaviorRemoved(t *testing.T) {
	if got := Slugify("a_b"); got == "a_b" {
		t.Errorf("legacy underscore behavior still present: %q", got)
	}
}

func TestSaveCart(t *testing.T) {
	var c Cart
	c.Add(Item{Name: "pen", Price: 5})
	path := filepath.Join(os.TempDir(), "pricing-test-cart.json")
	if err := SaveCart(&c, path); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `[{"Name":"pen","Price":5}]` {
		t.Errorf("unexpected content %s", b)
	}
}
