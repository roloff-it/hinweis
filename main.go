package main

import "fmt"

type Foo struct {
	Field1 string
	Field2 int
}

func main() {
	fmt.Println("This is a simple Test from the 'Learn Go' Book.")
	f, err := MakeFoo()
	if err != nil {
		panic(err)
	}
	fmt.Println("Field1:", f.Field1, "\nField2:", f.Field2)
}

func MakeFoo() (Foo, error) {
	f := Foo{
		Field1: "val",
		Field2: 42,
	}
	return f, nil
}
