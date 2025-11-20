package main

import (
	"fmt"
)

func main() {

	searchArray := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49,50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100}

	n := len(searchArray)
	for i := 0; i < n-1; i++ { // bubble sort algorithm to sort the array
		for j := 0; j < n-i-1; j++ {
			if searchArray[j] > searchArray[j+1] {
				temp := searchArray[j]
				searchArray[j] = searchArray[j+1]
				searchArray[j+1] = temp
			}
		}
	}
	
	// create a map
	exists := make(map[int]bool)
	// Put every number from the array into the map
	for _, num := range searchArray {
		exists[num] = true

	}
	//Now we implement the actual range check.
	smallestNum := searchArray[0]
	biggestNum := searchArray[n-1]
	var missingNumbers = []int{}

	//
	for i := smallestNum; i <= biggestNum; i++ {
		_, found := exists[i]

		if !found {
			missingNumbers = append(missingNumbers, i)
		}
	}
	if len(missingNumbers) > 0 {
		fmt.Printf("\nThe following numbers were missing in the sequence: %v\n", missingNumbers)
	} else {
		fmt.Println("\n No numbers are missing in the sequence")
	}

}
