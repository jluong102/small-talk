package main

import (
	"flag"
)

// cmdline args
var (
	gPort int
)

func setArgs() {
	port := flag.IntVar(&gPort, "port", 8888, "Port")
}

func main() {
	setArgs()
}
