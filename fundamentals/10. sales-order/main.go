package main

import (
	"fmt"
	"strings"
)

var productPrices = map[string]float64{
	"T-shirt": 19.99,
	"Jeans":   49.99,
	"Shoes":   89.99,
}

func calculateTotal(itemCode string) (float64, bool) {
	basePrice, found := productPrices[itemCode]
	if !found {
		if strings.HasSuffix(itemCode, "_SALE"){
			originalItemCode := strings.TrimSuffix(itemCode, "_SALE")
			basePrice, found := productPrices[originalItemCode]
			if found {
				salePrice := basePrice * 0.9
				fmt.Printf(" - Item %s (Sale! Original: $%.2f, Sale Price: $%.2f)\n", originalItemCode, basePrice, salePrice)
				return salePrice, true
			}
		}
		fmt.Printf(" - Item %s (Product not found)\n", itemCode)
		return 0.0, false
	}
	return basePrice, true
}

func main() {

	fmt.Println("------------------- Simple Sale Order Processor ------------------------")

	orderItems := []string{		"T-shirt", "Jeans_SALE", "Shoes", "Tie"}

	var subTotal float64
	
	for _, itemCode := range orderItems{
		price, found := calculateTotal(itemCode)
		if found {
			subTotal += price
		}
	}

	fmt.Println("The total order value is ",subTotal)
	}