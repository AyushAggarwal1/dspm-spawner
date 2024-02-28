package main

import (
	"dspmspawner/core/ec2"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	ini "gopkg.in/ini.v1"
)

var launchInstance = &cobra.Command{
	Use:   "launchinstance",
	Short: "Launch a new EC2 instance",
	PreRun: func(cmd *cobra.Command, args []string) {
		user, _ := cmd.Flags().GetString("user")
		credspath, _ := cmd.Flags().GetString("credspath")
		amiid, _ := cmd.Flags().GetString("ami-id")
		awsregion, _ := cmd.Flags().GetString("aws_region")

		if user == "" {
			log.Fatal("user cannot be empty")
		} else if credspath == "" {
			log.Fatal("Path to AWS credentials cannot be empty")
		} else if amiid == "" {
			log.Fatal("ami-id cannot be empty")
		} else if awsregion == "" {
			log.Fatal("AWS region cannot be empty")
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		var ec2Metadata ec2.EC2Metadata
		user, _ := cmd.Flags().GetString("user")
		credspath, _ := cmd.Flags().GetString("credspath")
		amiid, _ := cmd.Flags().GetString("ami-id")
		awsregion, _ := cmd.Flags().GetString("aws_region")

		cfg, err := ini.Load(credspath)
		if err != nil {
			log.Fatal(err)
		}
		accessKeyId := cfg.Section(user).Key("aws_access_key_id").String()
		secretAccessKey := cfg.Section(user).Key("aws_secret_access_key").String()
		sessionToken := cfg.Section(user).Key("aws_session_token").String()
		ec2Metadata.AccessKeyId = accessKeyId
		ec2Metadata.SecretAccessKey = secretAccessKey
		ec2Metadata.SessionToken = sessionToken
		ec2Metadata.AmiID = amiid
		ec2Metadata.InstanceScanInfoId = ""
		ec2Metadata.RequestSecret = ""
		ec2Metadata.AWSRegion = awsregion

		_, err = ec2.LaunchEc2Instance(&ec2Metadata)
		if err != nil {
			log.Error(err)
		}
	},
}
