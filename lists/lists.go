package lists

import "fmt"

// Slices point to the original array in memory instead of copying to new memory
func lists() {
	prices := [4]float64{10.99, 9.99, 45.99, 20.0}

	prices[1] = 2.2

	fmt.Println(prices)

	fmt.Println(prices[1])

	// Takes a slice of an array from the element a the first location to the second location, excluding the second.
	// Grabs element 1 and 2
	featuredPrices := prices[1:3]

	fmt.Println(featuredPrices)

	// For dynamic arrays
	prices2 := []float64{10.99, 8.99}

	fmt.Println(prices2[1])

	// creates a new array with an additional values and overrides the original
	prices2 = append(prices2, 5.99)

	fmt.Println(prices2)

	discountPrices := []float64{101.99, 80.99, 20.59}

	prices2 = append(prices2, discountPrices...)

}
