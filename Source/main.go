package main

import (
	"os"
	"os/signal"
	"syscall"
)

/*

	Main bucle

*/

func main() {
	var cmd string

	signs := make(chan os.Signal, 1) //channel
	signal.Notify(signs, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-signs
		bye1(User)	//if ^C,SIGTERM and Interrupt
		os.Exit(0)
	}()

	for {
		cmd = valuate()

		if cmd == "exit" || cmd == "quit" { //if type: "quit"||"exit"
			bye2(User)
			break
		}
	}
}
