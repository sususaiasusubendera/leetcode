type Cashier struct {
    n int
    discount int
    products map[int]int // product id -> price
    count int
}


func Constructor(n int, discount int, products []int, prices []int) Cashier {
    m := map[int]int{}
    for i := 0; i < len(products); i++ {
        m[products[i]] = prices[i]
    }
    return Cashier{n, discount, m, 0}
}


func (this *Cashier) GetBill(product []int, amount []int) float64 {
    n := len(product)
    this.count++
    var bill float64
    for i := 0; i < n; i++ {
        bill += float64(this.products[product[i]] * amount[i])
    }
    if this.count % this.n == 0 {
        bill = float64(bill) * (float64(100 - this.discount) / 100)
    }
    return bill
}

/**
 * Your Cashier object will be instantiated and called as such:
 * obj := Constructor(n, discount, products, prices);
 * param_1 := obj.GetBill(product,amount);
 */

// array, design, hash map
// time:
// - Constructor: O(m)
// - GetBill: O(k)
// space: O(m)