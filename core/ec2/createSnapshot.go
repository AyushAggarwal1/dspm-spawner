package ec2

import (
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
	"gopkg.in/ini.v1"
)

func CreateSnapshot(instanceID, user string, credspath string, awsregion string) error {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}

	cfg, err := ini.Load(credspath)
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error loading credentials file: %s", err))
		return err
	}

	region := awsregion
	accessKeyId := cfg.Section(user).Key("aws_access_key_id").String()
	secretAccessKey := cfg.Section(user).Key("aws_secret_access_key").String()
	sessionToken := cfg.Section(user).Key("aws_session_token").String()

	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			accessKeyId,
			secretAccessKey,
			sessionToken,
		),
	})
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error creating new session: %s", err))
		return err
	}
	svc := ec2.New(sess)
	listVolumesInput := &ec2.DescribeVolumesInput{
		Filters: []*ec2.Filter{
			{
				Name:   aws.String("attachment.instance-id"),
				Values: []*string{aws.String(instanceID)},
			},
		},
	}
	volumeList, err := svc.DescribeVolumes(listVolumesInput)
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error describing volumes: %s", err))
		return err
	}

	for _, volume := range volumeList.Volumes {
		createSnapshotInput := &ec2.CreateSnapshotInput{
			VolumeId:    volume.VolumeId,
			Description: aws.String("Volume for " + *volume.VolumeId),
		}
		result, err := svc.CreateSnapshot(createSnapshotInput)
		if err != nil {
			sentry.CaptureException(fmt.Errorf("error creating snapshot: %s", err))
			log.Error(err)
			continue
		}
		log.Info("Created a snapshot ", *result.SnapshotId)
		sentry.CaptureMessage("Created a snapshot")
	}
	return nil
}
