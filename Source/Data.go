package main

import (
	"os"
	"bufio"
	"fmt"
)

/*
	Ansi colors
*/

const (
	BOLD string = "\033[1m"
	RED string = "\033[31m"
	GREEN string = "\033[32m"
	YELLOW string = "\033[33m"
	BLUE string = "\033[34m"
	MAGENTA string = "\033[35m"
	BLOCKRED string = "\033[41m"
	BLOCKYELLOW string = "\033[43m"
	RESET string = "\033[0m"
	WHITE string = "\033[37m"
)

var (
	PATHCOLOR = BLUE    //-|
	USERCOLOR = GREEN   // |
	INPUTCOLOR = WHITE  // }-- edit in quercus.json
	User string		    // |
	Hostname string	    //-|

	configPath = fmt.Sprintf("%v/.config/qsh/quercus.json",os.Getenv("HOME")) //json path
	comd string //for parser
	input = bufio.NewReader(os.Stdin) //reader
)

var colorMap = map[string]string {
	"RED": RED,			//--|
	"GREEN": GREEN,		//  |
	"YELLOW": YELLOW,	//  |
	"BLUE": BLUE,		//	}-- available colors in json
	"MAGENTA": MAGENTA,	//  |
	"WHITE": WHITE,		//  |
	"RESET": RESET,		//--|
}

type Config struct {
	User string `json:"user"`				//--|
	Hostname string `json:"hostname"`		//  |
	Pathcolor string `json:"path"`			//	}-- json refs
	Usercolor string `json:"userColor"`		//  |
	Inputcolor string `json:"inputColor"`	//--|
}

/*
	To helptxt
*/

type commands struct {
	Comm string
	Desc string
}

var helptxt = []commands {
    {"backdir", "change directory to the back one."},
    {"cat", "show the content of a file."},
    {"cd", "change the current directory."},
    {"clear", "clear the screen."},
    {"date", "show the actual date and time."},
    {"echo", "write something in the console in upper case."},
    {"exe", "run a binary file."},
    {"exit/^C", "bye bye!"},
    {"g++", "compile a C++ file into a binary file."},
    {"gcc", "compile a C file into a binary file."},
    {"help", "show this help."},
    {"hi", "a greeting with your name!."},
    {"ls", "list the files in the current directory."},
    {"mkdir", "create a new directory."},
    {"mod", "modify a file with the nano editor."},
    {"neovim", "Open a file with neovim."},
    {"pwd", "get the path of where you are"},
    {"reload", "reload and apply the currents settings."},
    {"rm", "remove a file/directory."},
    {"rnum", "bring you a random number."},
    {"runpy", "run a python file."},
    {"setuser", "set your username."},
    {"showinfo", "show the Quercus version."},
    {"time", "show the current time."},
    {"whoami", "show your username."},
}

/*
	Calculate Enviroment
*/

func init() {
	usr := os.Getenv("USER")
	if usr == "" {
		User = "NOUSER"				//<-- get user in enviroment
	} else {
		User = usr
	}

	if hostnm, err:= os.Hostname(); err != nil {
		Hostname = "Unknown"
	} else {					// <-- also with host
		Hostname = hostnm
	}

	loadConfig()					//load json
}
