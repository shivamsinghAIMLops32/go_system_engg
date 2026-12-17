package main

import "fmt"

func main() {
	// lets make a channel of type
	// donech := make(chan struct{})
	// for {
	// select{
	// case <- donech:
	//    return
	// case v,ok := <- mych:
	//   if !ok{
	//   return
	//   }
	//   fmt.Println(v)
	// }
	// }
	mych := make(chan string)

	go forkFunc(mych)
	for c := range mych {
		fmt.Println(c)
	}
	fmt.Println("its done bro")
}

func forkFunc(c chan<- string) {
	defer close(c)
	movies := []string{"intestellar", "heat", "satrinder singh", "all of us ar alive"}
	for _, movie := range movies {
		c <- movie
	}
}
