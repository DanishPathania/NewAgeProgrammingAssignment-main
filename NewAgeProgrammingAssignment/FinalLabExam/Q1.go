package main

import "fmt"
type Book struct {
	Title  string
	Price  float64
	Copies int
}


func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}


func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price * (1 - percent/100.0)
}

func main() {
	
	book1 := Book{Title: "Go Programming", Price: 500.0, Copies: 3}
	book2 := Book{Title: "Clean Code", Price: 450.0, Copies: 2}

	
	fmt.Printf("%s - Total Value: %.2f\n", book1.Title, book1.TotalValue())
	fmt.Printf("%s - Total Value: %.2f\n", book2.Title, book2.TotalValue())

	
	book1.ApplyDiscount(10.0)

	
	fmt.Printf("After 10%% discount -> %s New Price: %.2f, New Total Value: %.2f\n",
		book1.Title, book1.Price, book1.TotalValue())
}
