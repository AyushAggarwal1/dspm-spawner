package main

import (
	"dspmspawner/core/ec2"
	"fmt"

	"github.com/getsentry/sentry-go"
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
		awsregion, _ := cmd.Flags().GetString("aws_region")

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
			log.Fatal("aws_region cannot be empty")
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		instanceId, _ := cmd.Flags().GetString("instance_id")
		scanInfoId, _ := cmd.Flags().GetString("instance_scan_info_id")
		requestSecret, _ := cmd.Flags().GetString("request_secret")
		awsSecretAccessKey, _ := cmd.Flags().GetString("aws_secret_key")
		awsAccessKeyId, _ := cmd.Flags().GetString("access_key")
		sessionToken, _ := cmd.Flags().GetString("session_token")
		awsregion, _ := cmd.Flags().GetString("aws_region")

		err := sentry.Init(sentry.ClientOptions{
			Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
			TracesSampleRate: 1.0,
		})

		if err != nil {
			log.Fatalf("sentry.Init: %s", err)
		}

		var amiInfo ec2.AmiInfo
		amiInfo.AccessKeyId = awsAccessKeyId
		amiInfo.SecretAccessKey = awsSecretAccessKey
		amiInfo.SessionToken = sessionToken
		amiInfo.InstanceScanInfoId = scanInfoId
		amiInfo.RequestSecret = requestSecret
		amiInfo.InstanceId = instanceId
		amiInfo.AWSRegion = awsregion

		amiId, err := amiInfo.CreateAmi()

		if err != nil {
			message := fmt.Errorf("error in amiInfo.createAmi(): %s", err)
			sentry.CaptureException(message)
			x := amiInfo.DeleteAmi(*amiId)
			if x != nil{
				message := fmt.Errorf("error in amiInfo.DeleteAMI: %s",x)
				sentry.CaptureException(message)
				log.Fatal(message)
			}
			log.Fatal(message)
		}
		err = amiInfo.DeleteAmi(*amiId)
		if err != nil {
			message := fmt.Errorf("error in amiInfo.DeleteAMI: %s",err)
			sentry.CaptureException(message)
			log.Fatal(message)
		}
		sentry.CaptureMessage(fmt.Sprintf("successfully deleted the AMI: %s", *amiId))
	},
}
