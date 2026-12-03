package main

import (
	"math/rand"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func bye1(User string) {		//for ^C
	if User == "NOUSER" {
		fmt.Println("\nGoodbye!\n") //start with \n
		return
	}

	clrs := []string{RED,GREEN,YELLOW,BLUE,MAGENTA}
	cl := clrs[rand.Intn(len(clrs))] //random color
	fmt.Printf("\nGoodbye %s%s%s!\n",cl,User,RESET)
}

func bye2(User string) {		//for typed
	if User == "NOUSER" {
		fmt.Println("Goodbye!\n") //no \n in start
		return
	}

	clrs := []string{RED,GREEN,YELLOW,BLUE,MAGENTA}
	cl := clrs[rand.Intn(len(clrs))] //random color again
	fmt.Printf("Goodbye %s%s%s!\n",cl,User,RESET)
}

func main() {
	var cmd string

	signs := make(chan os.Signal,1) //channel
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
