package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type Builtin func(args ...string)

type Shell struct {
	builtins map[string]Builtin
}

func NewShell() *Shell {
	shell := &Shell{}
	shell.builtins = map[string]Builtin{
		"echo": shell.execEcho,
		"exit": shell.execExit,
		"type": shell.execType,
		"pwd":  shell.execPwd,
		"cd":   shell.execCd,
	}

	return shell
}

func (s *Shell) Run() {
	var reader = bufio.NewReader(os.Stdin)
	for {
		fmt.Print("$ ")
		input := readInput(reader)
		if len(input) == 0 {
			continue
		}

		cmd := input[0]

		if builtin, ok := s.builtins[cmd]; ok {
			builtin(input[1:]...)
			continue
		}

		if _, ok := isCommandExist(cmd); !ok {
			fmt.Println(cmd + ": command not found")
			continue
		}

		if err := runCommand(cmd, input[1:]...); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func main() {
	shell := NewShell()
	shell.Run()
}

func (s *Shell) execPwd(args ...string) {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error getting current directory:", err)
		return
	}
	fmt.Println(dir)
}

func readInput(reader *bufio.Reader) []string {
	command, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		os.Exit(1)
	}

	command = strings.TrimSpace(command)
	return strings.Fields(command)
}

func (s *Shell) execEcho(args ...string) {
	ans := strings.Join(args, " ")
	fmt.Println(ans)
}

func (s *Shell) execType(args ...string) {
	if len(args) == 0 {
		return
	}

	arg := args[0]

	if _, ok := s.builtins[arg]; ok {
		fmt.Printf("%s is a shell builtin\n", arg)
		return
	}

	if path, exist := isCommandExist(arg); exist {
		fmt.Printf("%s is %s\n", arg, path)
		return
	}

	fmt.Printf("%s: not found\n", arg)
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

func (s *Shell) execCd(args ...string) {
	if len(args) == 0 || args[0] == "~" {
		changeToHomeDir()
		return
	}

	if err := os.Chdir(args[0]); err != nil {
		fmt.Printf("cd: %s: No such file or directory\n", args[0])
		return
	}
}

func changeToHomeDir() {
	userDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error cannot get user home dir:", err)
		return
	}

	if err := os.Chdir(userDir); err != nil {
		fmt.Println("Error cannot change current directory to user directory:", err)
		return
	}
}

func (s *Shell) execExit(args ...string) {
	if len(args) == 0 {
		os.Exit(0)
	}

	value, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	os.Exit(value)
}
