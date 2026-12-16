package main

import (
	motion "example.org/layered-motion-lab"
	"fmt"
	"os"
)

func main() {
	p, err := motion.New(os.Args[1])
	if err != nil {
		panic(err)
	}
	p.Hover(0, true)
	fmt.Println(p.Frame(150))
}
