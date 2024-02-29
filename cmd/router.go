package main

import (
	"dspmspawner/core/api"

	"github.com/spf13/cobra"
)

var startRouter = &cobra.Command{
	Use:"start_router",
	Short:"Run dspm_spawner as a service",
	Run:func(cmd* cobra.Command,args[]string){
		api.StartRouter()
	},
	PreRun:func(cmd* cobra.Command,args[]string){

	},
}