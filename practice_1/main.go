package main

import "fmt"

func main() {
	arr := []int32{-4, 3, -9, 0, 4, 1}

	freqMap := make(map[string]int32)

	for i := 0; i < len(arr); i++ {
		if arr[i] > 0 {
			val, ok := freqMap["positive"]
			if ok {
				freqMap["positive"] = val + 1
			} else {
				freqMap["positive"] = 1
			}
		} else if arr[i] < 0 {
			val, ok := freqMap["negetive"]
			if ok {
				freqMap["negetive"] = val + 1
			} else {
				freqMap["negetive"] = 1
			}
		} else {
			val, ok := freqMap["zero"]
			if ok {
				freqMap["zero"] = val + 1
			} else {
				freqMap["zero"] = 1
			}
		}
	}

	posRatio := float64(freqMap["positive"]) / float64(len(arr))
	fmt.Printf("%f\n", posRatio)

	negRatio := float64(freqMap["negetive"]) / float64(len(arr))
	fmt.Printf("%f\n", negRatio)

	zerRatio := float64(freqMap["zero"]) / float64(len(arr))
	fmt.Printf("%f\n", zerRatio)
}
