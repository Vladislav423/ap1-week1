package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Hello, Advanced Programming 1!")
	fmt.Printf("Go version: %s\n", runtime.Version())
	fmt.Printf("Running on %s/%s\n", runtime.GOOS, runtime.GOARCH)
}
