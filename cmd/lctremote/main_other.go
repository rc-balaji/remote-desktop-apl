//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("LCT Remote Assist is a Windows desktop application. Build with GOOS=windows GOARCH=amd64.")
}
