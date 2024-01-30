package main

import (
	"dspmspawner/core/ec2"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"gopkg.in/ini.v1"
)

var createAmi = &cobra.Command{
	Use:"create-ami",
	PreRun:func(cmd* cobra.Command,args[]string){
		instanceId,_ := cmd.Flags().GetString("instance-id")
		user,_ := cmd.Flags().GetString("user")
		credspath,_ := cmd.Flags().GetString("credspath")
		if instanceId == ""{
			log.Fatal("instance-id cannot be empty")
		}else if user == ""{
			log.Fatal("user cannot be empty")
		}else if credspath == ""{
			log.Fatal("credspath cannot be empty")
		}
	},
	Run:func(cmd*cobra.Command,args[]string){
		instanceId,_ := cmd.Flags().GetString("instance-id")
		user,_ := cmd.Flags().GetString("user")
		credspath,_ := cmd.Flags().GetString("credspath")
		cfg,err := ini.Load(credspath)
		if err != nil{
			log.Fatal(err)
		}
		accessKeyId := cfg.Section(user).Key("aws_access_key_id").String()
		secretAccessKey := cfg.Section(user).Key("aws_secret_access_key").String()
		sessionToken := cfg.Section(user).Key("aws_session_token").String()
		err = ec2.CreateAmi(instanceId,accessKeyId,secretAccessKey,sessionToken)
		if err != nil{
			log.Error(err)
		}
	},
}