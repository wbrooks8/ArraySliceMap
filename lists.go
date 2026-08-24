package main

import "fmt"

// Slices point to the original array in memory instead of copying to new memory
func main() {
	websites := map[string]string{
		"Google":              "google.com",
		"Amazon Web Services": "https://aws.com",
	}

	numbers := []int{1, 2, 3, 4, 5}

	fmt.Println(websites)
	fmt.Println(websites["Google"])

	websites["LinkedIn"] = "https://linkedin.com"

	delete(websites, "Amazon Web Services")

	// To create an empty slice that we would like to allocate memory too for later
	sampleSlice := make([]string, 2, 5)
	_ = sampleSlice

	// func for using a for loop to on arrays, slices, or maps
	for index, value := range numbers {
		fmt.Print(index, " & ")
		fmt.Println(value)
	}

}
