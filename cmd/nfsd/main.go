package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: nfsd demo")
		os.Exit(2)
	}
	fmt.Println("ok")
}
