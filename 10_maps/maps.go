package main

import (
	"fmt"
	"maps"
)

/*
  maps -> hash, object, dict
	- unordered collection of key-value pairs
	- keys are unique, values can be duplicated
	- zero value of a map is nil (not initialized)
*/

func main() {
	// creating map using make function and setting key-value pairs with string
	newMap := make(map[string]string)
	// setting an element
	newMap["name"] = "Shubham"
	newMap["designation"] = "Senior Software Engineer"

	// get an element
	// IMP: if key does not exists in the map then it returns zero value
	fmt.Printf("name: %s, designation: %s\n", newMap["name"], newMap["designation"])

	// creating map using make function and setting key-value pairs with key with string and value with int
	newMap1 := make(map[string]int)
	newMap1["age"] = 30
	newMap1["price"] = 50
	fmt.Println("Phone =====", newMap1["phone"])      // key "phone" does not exist in the map, so it returns zero value of int which is 0
	fmt.Println("length of newMap1===", len(newMap1)) // length of the map

	delete(newMap1, "price") // delete key "price" from the map
	clear(newMap1)           // clear the map by reinitializing it with make function

	newMap1["pincode"] = 452001
	fmt.Println("newMap====", newMap)
	fmt.Println("newMap1====", newMap1)

	// declaring and initializing map in single line
	myMap := map[string]int{"price": 40, "phones": 3}
	fmt.Println("myMap====", myMap)

	// if key "phones" exists in the map then it returns value and ok is true,
	// otherwise it returns zero value and ok is false
	v, ok := myMap["phones"]
	fmt.Println("Value of phones:", v)
	if ok {
		fmt.Println("all ok")
	} else {
		fmt.Println("not ok")
	}

	// maps with different key and value types
	mixedMap := map[int]string{1: "one", 2: "two", 3: "three"}
	fmt.Println("mixedMap====", mixedMap)

	// maps with struct as value
	type Person struct {
		name string
		age  int
	}
	personMap := map[string]Person{
		"person1": {"Alice", 25},
		"person2": {"Bob", 30},
	}
	fmt.Println("personMap====", personMap)

	// check map equality
	m1 := map[string]int{"price": 40, "phones": 3}
	m2 := map[string]int{"price": 40, "phones": 8}
	fmt.Println("Maps m1 and m2 are equal:", maps.Equal(m1, m2))

}
