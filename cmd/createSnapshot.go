package main

import (
	"dspmspawner/core/ec2"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var createSnapshot = &cobra.Command{
	Use:   "create-snapshot",
	Short: "Create snapshots of all the volumes attached to an EC2 instance",
	Run: func(cmd *cobra.Command, args []string) {
		instanceId, _ := cmd.Flags().GetString("instance-id")
		credsPath, _ := cmd.Flags().GetString("credspath")
		user, _ := cmd.Flags().GetString("user")
		awsregion, _ := cmd.Flags().GetString("aws_region")
		err := ec2.CreateSnapshot(instanceId, user, credsPath, awsregion)
		if err != nil {
			log.Error(err)
		}
	},
	PreRun: func(cmd *cobra.Command, args []string) {
		instanceId, _ := cmd.Flags().GetString("instance-id")
		credsPath, _ := cmd.Flags().GetString("credspath")
		user, _ := cmd.Flags().GetString("user")
		awsregion, _ := cmd.Flags().GetString("aws_region")
		if instanceId == "" {
			log.Fatal("Valid instance id is required")
		}
		if credsPath == "" {
			log.Fatal("Valid credspath is required")
		}
		if user == "" {
			log.Fatal("Valid user is required")
		}
		if awsregion == "" {
			log.Fatal("Valid aws_region is required")
		}
	},
}
