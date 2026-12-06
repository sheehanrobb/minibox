package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// Goal: a cmd like 	docker run image <cmd> <params>
// 			    go run main.go run  	 <cmd> <params>

func main() {
	// if len(os.Args) < 3 {
	// 	fmt.Printf("usage: minibox run <cmd> <params>")
	// 	os.Exit(1)
	// }
	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		panic("Bad command")
	}
}

func run() {
	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// Setup namespace
	cmd.SysProcAttr = &syscall.SysProcAttr{
		// Cloning is what creates the new process that we will run our commands in.
		// New Unix Time Share system, PID, and mount
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		// Mounts share with the host - We don't want that so we turn it off
		Unshareflags: syscall.CLONE_NEWNS,
	}
	cmd.Run()

}
func child() {
	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())

	syscall.Sethostname([]byte("container"))
	//Get username
	user := os.Getenv("SUDO_USER")
	if user == "" {
		panic("SUDO_USER not set: run with sudo")
	}
	//Change root from host root to new root
	syscall.Chroot(filepath.Join("/home", user, "cfs"))
	//Change to root directory or otherwise it will be undefined
	syscall.Chdir("/")
	//Mount proc dir from /home/sheehan/csf
	syscall.Mount("proc", "proc", "proc", 0, "")

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.Run()

	syscall.Unmount("/proc", 0)

}

// Must is a convention that "panics" instead of returning an error.
// Fail fast when a critical dependency is broken at start up, crashing immediately is safer and easier to debug
// then running in a broken state

func must(err error) {
	if err != nil {
		panic(err)
	}
}
