package domain

// Line is one product and quantity on an order.
type Line struct {
	SKU SKU `json:"sku"`
	Qty int `json:"qty"`
}

// Order is a customer order priced by the pricing and tax packages.
type Order struct {
	ID        string `json:"id"`
	Customer  string `json:"customer"`
	Region    string `json:"region"`
	Wholesale bool   `json:"wholesale"`
	Lines     []Line `json:"lines"`
}

// Units is the total quantity across all lines.
func (o Order) Units() int {
	n := 0
	for _, l := range o.Lines {
		n += l.Qty
	}
	return n
}
