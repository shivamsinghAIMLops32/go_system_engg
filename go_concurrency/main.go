package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	arr := []int{1, 2, 3, 4, 5}
	for i := range len(arr) {
		wg.Go(func() {
			forkedFunc(arr, i)
		})
	}

	wg.Wait()
	fmt.Printf("arr is %+v\n", arr)

	fmt.Println("Main is done bro")
}

func forkedFunc(arr []int, index int) {
	fmt.Printf("the address of arr is %p\n", &arr[0])
	arr[index] *= 2
}
