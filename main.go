package main

import (
	"encoding/json"
	"fmt"
)

/* ==========================
STRUCTS

1. lowercase first letter means private
2. uppercase first letter means public

3.Methods:
	Pointer receiver - use pointers when you want to modify the original struct
 	Value receiver   - use value receiver when you want to work with a copy of the struct(ex: read-only operations)

4. Embedded structs - allows you to include one struct within another, promoting code reuse and organization.
5. If a name starts with Uppercase(variable or function), it is public and can be accessed from other packages.
6. If a name starts with lowercase, it is private to the package.


7. struct tags in Go:
   Struct tags are metadata added to struct fields in Go. They provide additional information about the field, often used for serialization, validation, or database mapping.

	type Employee struct {
		Name string `json:"name"`	No space between json: and "name"
		Age  int    `json:"age"`
	}

	emp := Employee{name: "Alice", age: 25}
	jsonData, _ := "json.Marshal(emp)
	fmt.Println(string(jsonData)) // Output: {"name":"Alice","age":25}

Struct tags control behavior for:
	✔ JSON marshalling/unmarshalling only works with exported fields. (Need to write in Capital letter)
	✔ Reflection in Go cannot access private fields
	✔ Struct tags only work on exported fields



==============================

*/ 

// Pointer receiver → modifies struct
func (e *Employee) updateName (newName string){
	e.Name = newName
	
}

// Value receiver → read-only
func  (a Address) printAddress (){
	fmt.Println(a)
}

type Address struct {
	street string
	city   string
}

type Employee struct {
	Name     string  `json:"name"` // Exported for JSON
	Age      int     `json:"age"`
	IsRemote bool    `json:"is_remote"`
	Address          // Embedded struct
	
}

func main() {

	address := Address{
		street: "123 Main St",
		city:   "Metropolis",
	}

	employee1 := Employee{
		Name:    "Alice",
		Age:     30,
		IsRemote: true,
		Address: address,
	}


	// Pointer receiver modifies original
	employee1.updateName("Bob")
	fmt.Println("Employee Name: ", employee1.Name)

	// fmt.Println("Address: ", employee1.Address)
	// Method promoted from embedded Address
	employee1.printAddress()

	/* Annonymous Struct
	   Usage: When you need a one-time use struct without defining a new type.
		ex: API success/failure messages
			Temporary responses
			Small error payloads
	*/

	job:= struct{
		title string
		salary int
	}{
		title: "Software engineer",
		salary: 100000,
	}

	fmt.Println("Job Title: ", job.title)

	// JSON Marshal Example
	jsonData, _ := json.Marshal(employee1)
	fmt.Println("JSON Output:", string(jsonData))

	// Demonstrate pointer access
	employeePtr := &employee1
	employeePtr.Age = 31
	fmt.Println("Updated Age:", employee1.Age)
} 