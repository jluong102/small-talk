package main

import (
	"flag"
)

// cmdline args
var (
	gPort int
)

func setArgs() {
	flag.IntVar(&gPort, "port", 8888, "Port")

	flag.Parse()
}

func main() {
	setArgs()
}
