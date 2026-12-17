package main

import (
	"fmt"
	"os"

	"github.com/SoaringLabs/movo/kubai"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: demo ICON")
		os.Exit(2)
	}
	p, err := kubai.New(os.Args[1])
	if err != nil {
		panic(err)
	}
	p.Hover(0, true)
	fmt.Println(p.Frame(150))
}
