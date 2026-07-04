package main

import (
	"flag"
	"os"

	"go8008/internal/cpu"
)

var (
	flagDebug bool
)

func init() {
	flag.BoolVar(&flagDebug, "debug", false, "launch in debug mode, increses verbosity")
}

func main() {
	flag.Parse()

	program, err := os.ReadFile("program.bin")
	if err != nil {
		panic(err)
	}

	cpu.New(program).Run(flagDebug)
}
