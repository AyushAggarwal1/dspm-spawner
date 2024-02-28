package main

import (
	"dspmspawner/core/ec2"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var createAmi = &cobra.Command{
	Use: "create_ami",
	PreRun: func(cmd *cobra.Command, args []string) {
		instanceId, _ := cmd.Flags().GetString("instance_id")
		scanInfoId, _ := cmd.Flags().GetString("instance_scan_info_id")
		requestSecret, _ := cmd.Flags().GetString("request_secret")
		awsSecretAccessKey, _ := cmd.Flags().GetString("aws_secret_key")
		awsAccessKeyId, _ := cmd.Flags().GetString("access_key")
		sessionToken, _ := cmd.Flags().GetString("session_token")
		awsregion, _ := cmd.Flags().GetString("aws-region")

		if instanceId == "" {
			log.Fatal("instance_id cannot be empty")
		} else if requestSecret == "" {
			log.Fatal("request_secret cannot be empty")
		} else if scanInfoId == "" {
			log.Fatal("instance_scan_info_id cannot be empty")
		} else if awsAccessKeyId == "" {
			log.Fatal("access_key cannot be empty")
		} else if awsSecretAccessKey == "" {
			log.Fatal("aws_secret_key cannot be empty")
		} else if sessionToken == "" {
			log.Fatal("session_token cannot be empty")
		} else if awsregion == "" {
			log.Fatal("aws-region cannot be empty")
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		instanceId, _ := cmd.Flags().GetString("instance_id")
		scanInfoId, _ := cmd.Flags().GetString("instance_scan_info_id")
		requestSecret, _ := cmd.Flags().GetString("request_secret")
		awsSecretAccessKey, _ := cmd.Flags().GetString("aws_secret_key")
		awsAccessKeyId, _ := cmd.Flags().GetString("access_key")
		sessionToken, _ := cmd.Flags().GetString("session_token")
		awsregion, _ := cmd.Flags().GetString("aws-region")

		var amiInfo ec2.AmiInfo
		amiInfo.AccessKeyId = awsAccessKeyId
		amiInfo.SecretAccessKey = awsSecretAccessKey
		amiInfo.SessionToken = sessionToken
		amiInfo.InstanceScanInfoId = scanInfoId
		amiInfo.RequestSecret = requestSecret
		amiInfo.InstanceId = instanceId
		amiInfo.AWSRegion = awsregion

		err := ec2.CreateAmi(&amiInfo)

		if err != nil {
			log.Error(err)
		}
	},
}
