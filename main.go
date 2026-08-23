package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type builtin int

const (
	echo builtin = iota
	exit
	type_
	pwd
	cd
)

var builtins = map[string]struct{}{
	type_.String(): {},
	echo.String():  {},
	exit.String():  {},
	pwd.String():   {},
	cd.String():    {},
}

func (b builtin) String() string {
	switch b {
	case echo:
		return "echo"
	case exit:
		return "exit"
	case type_:
		return "type"
	case pwd:
		return "pwd"
	case cd:
		return "cd"
	default:
		return ""
	}
}

func main() {
	for {
		fmt.Print("$ ")
		input := readInput()
		if len(input) == 0 {
			continue
		}

		cmd := input[0]
		switch cmd {
		case exit.String():
			os.Exit(0)
		case echo.String():
			execEcho(input[1:])
		case type_.String():
			execType(input[1])
		case pwd.String():
			execPwd()
		case cd.String():
			execCd(cmd, input[1:])
		default:
			_, exist := isCommandExist(cmd)
			if !exist {
				fmt.Println(cmd + ": command not found")
				continue
			}

			runCommand(cmd, input[1:]...)
		}
	}
}

func execPwd() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error getting current directory:", err)
	}
	fmt.Println(dir)
}

func readInput() []string {
	command, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		os.Exit(1)
	}

	command = strings.TrimSpace(command)
	return strings.Fields(command)

	// command = command[:len(command)-1]
	// return strings.Split(command, " ")

}

func execEcho(args []string) {
	ans := strings.Join(args, " ")
	fmt.Println(ans)
}

func execType(arg string) {
	if _, ok := builtins[arg]; ok {
		fmt.Printf("%s is a shell builtin\n", arg)
	} else if path, exist := isCommandExist(arg); exist {
		fmt.Printf("%s is %s\n", arg, path)
	} else {
		fmt.Printf("%s: not found\n", arg)
	}
}

func isCommandExist(arg string) (string, bool) {
	path, err := exec.LookPath(arg)
	if err != nil {
		return "", false
	}
	return path, true
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func execCd(name string, args []string) {
	if len(args) == 0 {
		changeToHomeDir()
		return
	}

	if strings.TrimSpace(args[0]) == "~" {
		changeToHomeDir()
		return
	}

	if err := os.Chdir(args[0]); err != nil {
		fmt.Printf("%s: %s: No such file or directory\n", name, args[0])
	}
}

func changeToHomeDir() {
	userDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error cannot get user home dir:", err)
	}

	if err := os.Chdir(userDir); err != nil {
		fmt.Println("Error cannot change current directory to user directory:", err)
	}
}
