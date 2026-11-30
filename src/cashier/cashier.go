package cashier

type Cashier struct {
	productToPrice [201]int
	n              int
	discount       int
	i              int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	out := Cashier{
		n:        n,
		discount: 100 - discount,
	}
	for i, product := range products {
		out.productToPrice[product] = prices[i]
	}
	return out
}

func (this *Cashier) GetBill(product []int, amount []int) float64 {
	var out int
	for i, p := range product {
		out += this.productToPrice[p] * amount[i]
	}
	this.i++
	if this.i == this.n {
		this.i = 0
	}
	if this.i == 0 {
		return float64(out*this.discount) / float64(100)
	}
	return float64(out)
}
