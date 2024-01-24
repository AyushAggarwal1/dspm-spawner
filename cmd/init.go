package main

import (
	"github.com/spf13/cobra"
	"os"
)

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "dspmspawner",
	Short: "A CLI application for spawning EC2 instances and AMIs",
}



