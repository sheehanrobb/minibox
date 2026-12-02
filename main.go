package main

import ( "fmt"
"os"
"os/exec"
"syscall"
)

// Goal: a cmd like 	docker run image <cmd> <params>
// 			    go run main.go run  	 <cmd> <params>

func main() {
	if len(os.Args) < 3 {
		fmt.Printf("usage: minibox run <cmd> <params>")
		os.Exit(1)
	}
	switch os.Args[1]{
	case "run":
		run()
	default:
		panic("Bad command")
	}
}

func run() {
	fmt.Printf("Running %v\n", os.Args[2:])
	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS,
	}
	must(cmd.Run())
}

// Must is a convention that "panics" instead of returning an error.
// Fail fast when a critical dependency is broken at start up, crashing immediately is safer and easier to debug
// then running in a broken state

func must(err error) {
	if err != nil {
		panic(err)
	}
}
