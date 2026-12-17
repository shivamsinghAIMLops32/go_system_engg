package main

import "fmt"

func play() {
	// Suppose you have m := map[string]int{"alice": 0}. What will val and ok be for m["alice"] versus m["bob"]?
	m := map[string]int{"alice": 0}

	if val, ok := m["alice"]; ok { // if key exists we get true or else false
		fmt.Println(val, ok)
	} else {
		fmt.Println("key not found")
	}
	// Because Go passes everything by value, when m["a"] = 1 calls runtime.mapassign(m, "a", 1), the runtime only receives a copy of the 0x0 pointer 📍. Even if mapassign allocated a brand-new hmap struct at 0x500, it has no way to reach back into main() and change your m variable from 0x0 to 0x500 because m["a"] = 1 doesn't return and reassign m the way s = append(s, 1) does!
}
