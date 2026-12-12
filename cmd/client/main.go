package main

import (
	"flag"
	"os"
	"os/user"

	"github.com/jluong102/small-talk/internal/exitcodes"
	"github.com/jluong102/small-talk/internal/validation"
)

const (
	OUT_PROMPT = ">>>| "
	IN_PROMPT  = "<<<"
)

var (
	gDebug  bool
	gPort   int
	gServer string
	gUser   string
	gRoom   string
	gSecret string
)

func setArgs() {
	flag.BoolVar(&gDebug, "debug", false, "Enable Debug Mode")
	flag.IntVar(&gPort, "port", 8888, "Server Port")
	flag.StringVar(&gServer, "server", "localhost", "Server Address/Name")
	flag.StringVar(&gUser, "user", getUsername(), "Display Name")
	flag.StringVar(&gRoom, "room", "default", "Chat Room")
	flag.StringVar(&gSecret, "secret", "", "Encryption Key")

	flag.Parse()
}

// User computer username if not provided
func getUsername() string {
	info, err := user.Current()

	if err != nil {
		return "not_found"
	}

	return info.Username
}

// Make sure we are using valid information
func validate() {
	if !validation.ValidateUser(gUser) {
		os.Exit(exitcodes.BAD_USER_NAME)
	}
}

func main() {
	setArgs()
	validate()

	// Attempt to connect to server
	connect()
}
