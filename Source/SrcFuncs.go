package main

import (
	"fmt"
	"os"
	"strings"
	"encoding/json"
	"path/filepath"
)

func help() {
	fmt.Println("The available commands are: \n")
	for _, final := range helptxt {
    	fmt.Printf(" %s%s%s  --  %s\n", GREEN, final.Comm, RESET, final.Desc)
	}
}

func PromptStyle() string {
	var prompt string

	currentPath, err := os.Getwd()		//--|
	if err != nil {						//  |
		currentPath = "Unknown"			//	}- get dir
	} else {							//	|
		currentPath = cut(currentPath)	//--|
	}

	if User == "NOUSER" {
		prompt = fmt.Sprintf("%s%s%s %s%s%s %sλ%s ",USERCOLOR,Hostname,RESET,PATHCOLOR,currentPath,RESET,INPUTCOLOR,RESET)									//-|
	} else {																																				// }-- prompt with/without user
		prompt = fmt.Sprintf("%s%s%s@%s%s%s %s%s%s %sλ%s ",USERCOLOR,User,RESET,USERCOLOR,Hostname,RESET,PATHCOLOR,currentPath,RESET,INPUTCOLOR,RESET)		//-|
	}

	return prompt
}

func configPath() string {
	exe,err := os.Executable()

	if err != nil {
		return "quercus.json"
	}

	return filepath.Join(filepath.Dir(exe),"quercus.json")
}

func loadConfig() {
	data,err := os.ReadFile(configPath())

	if err != nil {
		return
	}

	var cfg Config

	if err := json.Unmarshal(data,&cfg); err != nil {
		fmt.Printf("%sWarn%s: json corrupted: %v\n",BLOCKYELLOW,RESET,err)
		return
	}

	if cfg.User != "" {User = cfg.User}
	if cfg.Hostname != "" {hostname = cfg.Hostname}
	if c, ok := colormap[cfg.Pathcolor]; ok {
		PATHCOLOR = c
	}

	if c,ok := colormap[cfg.Usercolor];ok{
		USERCOLOR = c
	}

	if c,ok := colormap[cfg.Inputcolor];ok{
		INPUTCOLOR = c
	}
}

func cut(p string) string {
	home,err := os.UserHomeDir()

	if err == nil {
		if p == home {
			return "~"
		}

		if strings.HasPrefix(p, home+"/") {
		p = "~" + p[len(home):]
        }
    }

	parts := strings.Split(p, "/")

	if len(parts) > 5 {
		return parts[0] + "/" + parts[1] + "/…/" +
		parts[len(parts)-2] + "/" + parts[len(parts)-1]
    }

	return p
}

func lineinput() string {
	prompt := PromptStyle()
	fmt.Print(prompt)
	linecmd, err := input.ReadString('\n')

	if err != nil {
		fmt.Printf("%sError%s: An error has ocurred, exiting . . .\n",RED,RESET)
		return "exit"
	}

	return strings.TrimSpace(linecmd)
}
