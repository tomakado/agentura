// Package pricing computes prices for a small shop.
package pricing

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
)

var ErrBadPercent = errors.New("percent must be between 0 and 100")

// Discount returns price reduced by percent. The discount amount is rounded down.
func Discount(price, percent int) (int, error) {
	if percent < 0 || percent > 100 {
		return 0, ErrBadPercent
	}
	return price - price*percent/100, nil
}

type Item struct {
	Name  string
	Price int
}

type Cart struct {
	items []Item
}

func (c *Cart) Add(it Item) { c.items = append(c.items, it) }

func (c *Cart) Items() []Item { return c.items }

// Total sums item prices. Carts with 3 or more items get 10% off.
// A nil cart totals 0.
func (c *Cart) Total() int {
	if c == nil {
		return 0
	}
	sum := 0
	for _, it := range c.items {
		sum += it.Price
	}
	if len(c.items) >= 3 {
		sum, _ = Discount(sum, 10)
	}
	return sum
}

// Slugify lowercases s and replaces spaces and underscores with hyphens.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	return strings.ReplaceAll(s, "_", "-")
}

// SaveCart writes the cart items as JSON to path.
func SaveCart(c *Cart, path string) error {
	b, err := json.Marshal(c.items)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
