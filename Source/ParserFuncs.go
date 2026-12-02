package main

import (
	"fmt"
	"os/exec"
	"os"
	"strings"
	"math/rand"
	"time"
	"unicode/utf8"
	"runtime"
	"strconv"
)
/*

	PARSER & STRIP

*/
func valuate() string {
	comd = lineinput()
	parts := strings.Fields(comd)

	if len(parts) == 0 {
		fmt.Printf("%sVoidCommand%s: Type \"help\" to see available commands.\n",BLOCKYELLOW,RESET)
		return ""
	}

	name := strings.ToLower(parts[0])
	args := parts[1:]

	switch name {
		case "exit","quit":
			// nothing bruh
		case "backdir","..":											//B
			backdir()
		case "cat","showfile","showall","show":							//C
			cat(args)
		case "cd","chdir":
			cd(args)
		case "clear":
			clear()
		case "dt","date":												//D
			date()
		case "echo","words":											//E
			echo(args)
		case "exe","execute","runbin","./","runbinfile","bin":
			runbin(args)
		case "g++","clang++","compcpp","compilecpp":					//G
			compilecpp(args)
		case "gcc","clang","compc","compilec":
			compilec(args)
		case "help":													//H
			help()
		case "hi":
			if User != "NOUSER" {
				fmt.Printf("Hello from Quercus, %s!\n",User)
			} else {
				fmt.Printf("Hello from Quercus!\n")
			}
		case "ls","list":												//L
			list(args)
		case "mkdir","makedir":											//M
			mkdir(args)
		case "nano","edit","openfile","mod":							//N
			nano(args)
		case "nvim","neovim","vim":
			nvim(args)
		case "pwd","whereami":											//P
			pwd()
		case "reload":													//R
			reload()
		case "rm","remove","delete","dl":
			remove(args)
		case "rnum":
			rnum(args)
		case "runpy","python3","python":
			runpy(args)
		case "showinfo":
			showinfo()
		case "time","tm":												//T
			timecmd()
		case "whoami":													//W
			fmt.Println(User)
		default:
			cmd := exec.Command("sh","-c",comd) //System command
			cmd.Stdout = os.Stdout
			cmd.Stdin = os.Stdin
			cmd.Stderr = os.Stderr
			_ = cmd.Run()
	}
	return name
}
/*

	COMMANDS FUNCTIONS

*/
func backdir() {
	if err := os.Chdir(".."); err != nil {
		fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
	}
}

func cat(args []string) {
	if len(args) == 0 {
		fmt.Printf("%scat%s: missing path.\n",BLOCKYELLOW,RESET)
		return
	}

	if len(args) > 1 {
		fmt.Printf("%scat%s: too many arguments.\n",BLOCKYELLOW,RESET)
		return
	}

	cmd := exec.Command("cat",args[0])
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
	}
}

func cd(args []string) {
	if len(args) == 0 {
		fmt.Printf("%scd%s: not enought arguments.\n",BLOCKYELLOW,RESET)
		return
	} else if len(args) > 1 {
		fmt.Printf("%scd%s: too many arguments.\n",BLOCKYELLOW,RESET)
		return
	}

	if err := os.Chdir(args[0]); err != nil {
		fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
		return
	}
}

func clear() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Stderr = cmd.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s:  %q\n",BLOCKRED,RESET,err)
	}
}

func date() {
	fmt.Println(time.Now().Format("02-01-2006"))
}

func echo(args []string) {
	if len(args) == 0 {
		fmt.Printf("%secho%s: not enought arguments.\n",BLOCKYELLOW,RESET)
		return
	}

	towrite := strings.Join(args," ")
	fmt.Println(strings.ToUpper(towrite))
	fmt.Printf("Long: %d\n",utf8.RuneCountInString(towrite))
}

func runbin(args []string) {
	if len(args) == 0 {
		fmt.Printf("%srunbin%s: missing file.\n",BLOCKYELLOW,RESET)
		return
	}

	if len(args) > 1 {
		fmt.Printf("%srunbin%s: too many arguments.\n",BLOCKYELLOW,RESET)
		return
	}

	cmd := exec.Command("./"+args[0])
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
	}
}

func showinfo() {
	fmt.Printf("\n%s                   ⣀⣀⡀     %s%sOS%s: %v%s\n",GREEN,RESET,BLUE,RESET,runtime.GOOS,GREEN)
	fmt.Printf("               ⣀⡀⣠⣾⣿⣿⣷     %s%sHost%s: %s%s\n",RESET,BLUE,RESET,Hostname,GREEN)
	fmt.Printf("             ⢠⣿⣿⣿⣿⣿⣿⣿⣏⢀    %s%sGo version%s: %v%s\n",RESET,BLUE,RESET,runtime.Version(),GREEN)
	fmt.Printf("          ⢀⣤⠶⢾⣿⡿⠟⣩⣿⣿⣿⣿⠟    %s%sUser%s: %s%s\n",RESET,BLUE,RESET,User,GREEN)
	fmt.Printf("           ⠤⢤⠀⠀⠰⣿⣿⣿⣿⣋⠁     %s%sQuercus version%s: v0.2.0%s\n",RESET,BLUE,RESET,GREEN)
	fmt.Printf("            ⡼⢳⡀⠀⠉⠻⠿⠿⠋      %s%sArchitecture%s: %v%s\n",RESET,BLUE,RESET,runtime.GOARCH,GREEN)
	fmt.Printf("           ⠚⠀⠀⠑⠀⠒⠒⠒        %s%sAt%s: %v\n\n",RESET,BLUE,RESET,time.Now().Format("01-02-2006"))
}

func compilec(args []string) {
	if len(args) == 0 {
		fmt.Printf("%sgcc%s: missing file.\n",BLOCKYELLOW,RESET)
		return
	}

	cmd := exec.Command("gcc",args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
	}
}

func compilecpp(args []string) {
	if len(args) == 0 {
		fmt.Printf("%sg++%s: missing file.\n",BLOCKYELLOW,RESET)
		return
	}

	cmd := exec.Command("g++",args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
	}
}

func list(args []string) {
	if len(args) == 0 {
		cmd := exec.Command("ls","-v")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
			return
		}
	}

	if len(args) > 0 {
		cmd := exec.Command("ls","-v")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
			return
		}
	}
}

func mkdir(args []string) {
	if len(args) == 0 {
		fmt.Printf("%smkdir%s: missing name.\n", BLOCKYELLOW, RESET)
		return
	}

	if err := os.Mkdir(args[0], 0755); err != nil {
		fmt.Printf("%sError%s: %q\n", BLOCKRED, RESET, err)
	}
}

func nano(args []string) {
	if len(args) > 0 {
		cmd := exec.Command("nano",args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
			return
		}
	} else {
		cmd := exec.Command("nano")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
			return
		}
	}
}

func nvim(args []string) {
	if len(args) > 0 {
		cmd := exec.Command("nvim",args...)
		cmd.Stdout = os.Stdout
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
			return
		}
	} else {
		cmd := exec.Command("nvim")
		cmd.Stdout = os.Stdout
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
		}
	}
}

func pwd() {
	pth,_ := os.Getwd()
	fmt.Println(pth)
}

func reload() {
	loadConfig()
}

func remove(args []string) {
	if len(args) == 0 {
		fmt.Printf("%srm%s: missing name.\n", BLOCKYELLOW, RESET)
		return
	} else if len(args) > 1 {
		fmt.Printf("%srm%s: too many arguments.\n", BLOCKYELLOW, RESET)
		return
	}

	var confirm string

	for {
		fmt.Print("Are you sure? y|n: ")
		ask,_ := input.ReadString('\n')
		cut := strings.TrimSpace(ask)
		confirm = strings.ToLower(cut)

		if confirm == "y" || confirm == "n" {
			break
		}
		fmt.Printf("%sInvalid option%s, try again.\n",YELLOW,RESET)
	}
	switch confirm {
		case "y":
			if err := os.Remove(args[0]); err != nil {
				fmt.Printf("%sError%s: %q\n", BLOCKRED, RESET, err)
			}
		case "n":
			fmt.Print("Abort.\n")
			return
	}
}
func rnum(args []string) {
	min := 0
	max := 100
	switch len(args) {
		case 0:
			//default
		case 1:
			n,err := strconv.Atoi(args[0]) //to int

			if err != nil {
				fmt.Printf("%srnum%s: invalid numbers.\n",BLOCKYELLOW,RESET)
				return
			max = n
			}
		case 2:
			n1, e1 := strconv.Atoi(args[0])
			n2,e2 := strconv.Atoi(args[1])

			if e1 != nil || e2 != nil {
				fmt.Printf("%srnum%s: invalid numbers\n",BLOCKYELLOW,RESET)
				return
			}
			min = n1
			max = n2
		default:
			fmt.Printf("%srnum%s: too many arguments.\n",BLOCKYELLOW,RESET)
			return
	}

	if max <= min {
		fmt.Printf("%srnum%s: max must be longer than min.\n",BLOCKYELLOW,RESET)
		return
	}

	fmt.Printf("%sNumber%s: %d\n",YELLOW,RESET,min+rand.Intn(max-min))
}

func runpy(args []string) {
	if len(args) == 0 {
		if err := exec.Command("python").Run(); err != nil {
			fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
			return
		}
	} else {
		cmd := exec.Command("python3",args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		if err := cmd.Run(); err != nil {
			fmt.Printf("%sError%s: %q\n",BLOCKRED,RESET,err)
		}
	}
}

func timecmd() {
	hours := time.Now().Format("3 PM")
	minutes := time.Now().Format("4m")
	seconds := time.Now().Format("5s")
	fmt.Printf("%sHour%s: %s %sMin%s: %s %sSec%s: %s\n",BLUE,RESET,hours,GREEN,RESET,minutes,MAGENTA,RESET,seconds)
}
