package main

import "fmt"

const GREET = "Hello, World!"

type IGreet interface {
	sayHello() string
}

type Greet struct {
	HelloWorld string
}

func (g Greet) sayHello() string {
	return g.HelloWorld
}

func main() {
	var greet1 IGreet
	var greet2 IGreet
	greet1 = Greet{HelloWorld: GREET}
	greet2 = Greet{HelloWorld: GREET}

	greets := []IGreet{greet1, greet2}

	for _, greet := range greets {
		fmt.Println(greet.sayHello())
	}

}
