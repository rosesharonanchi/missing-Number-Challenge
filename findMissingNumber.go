package main

import (
	"fmt"
)

func main() {

	searchArray := []int{1, 8, 6, 2, 3 , 5, 7 , 10} // input array with missing numbers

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
