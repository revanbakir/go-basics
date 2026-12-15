package main

import "fmt"

type User struct {
	Name string
	Age int
}

func stackUser() User {
	u := User{Name: "Revan", Age: 23}
	return u
}


func heapUser() *User {
	u := User{Name: "Revan", Age: 23}
	return &u
}

func main() {
	a := stackUser()
	b := heapUser()
	fmt.Println(a.Name, b.Name)
}
