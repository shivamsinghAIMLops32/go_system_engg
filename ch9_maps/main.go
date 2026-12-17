package main

import "fmt"

func main() {
	// mp is an 8-byte pointer under the hood pointing to the runtime map header.
	// Reading from a nil map is safe (returns zero value), while writing to it panics.
	var mp map[int]string

	// internally when we acess map go runtime uses internal function call
	// like runtime.mapaccess1 or runtime.mapaccess2 or runtime.mapassign
	// runtime.mapaccess1 is used for reading, runtime.mapassign is used for writing

	// ? in case of writing to a nil map or unintialized map we get panic
	// but in case of reading from a nil map or unintialized map we get zero value
	// so we can safely read from a nil map or unintialized map without panicking

	// ? but question is how to know if 0 is value stored in map or it returns cause map doesnt hold key
	// cause if map doesnt hold key then it returns 0
	// we can use the comma ok idiom to check if the key exists in the map
	// in this case we call runtime.access2 internally and for normal acces like p := mp[1] we call runtime.access1
	if mp, ok := mp[1]; ok {
		fmt.Println(mp)
	} else {
		fmt.Println("key not found")
	}

	// we cant take address of a map key p:= &mp[1] cause when map grows bucket will be filled then new bucket be created and values will
	// be tranferred from bucket to new bucket so that key would also go with value then what happens to the adrress of p
	if mp == nil {
		mp = make(map[int]string)
	}
	mp[1] = "initialized"

	mp2 := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
	}

	for k, v := range mp2 {
		fmt.Println(k, v)
	}
	fmt.Println(mp)

	// another way to define a empty map is
	c := map[int]string{}
	c[1] = "jason"
	fmt.Println(c[1])
}
