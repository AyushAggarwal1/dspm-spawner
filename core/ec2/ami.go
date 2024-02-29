package ec2

import (
	"dspmspawner/pkg/common"
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
)

type AmiInfo struct {
	InstanceId         string
	AccessKeyId        string
	SecretAccessKey    string
	SessionToken       string
	RequestSecret      string
	InstanceScanInfoId string
	AWSRegion          string
}


func (amiInfo* AmiInfo)CreateAmi() (*string,error) {

	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}

	region := amiInfo.AWSRegion
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			amiInfo.AccessKeyId,
			amiInfo.SecretAccessKey,
			amiInfo.SessionToken,
		),
	})
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error creating new session: %s", err))
		log.Fatal(err)
	}
	svc := ec2.New(sess)
	attributeName := "blockDeviceMapping"
	describeInstanceAttributeInput := &ec2.DescribeInstanceAttributeInput{
		InstanceId: aws.String(amiInfo.InstanceId),
		Attribute:  aws.String(attributeName),
	}

	_, err = svc.DescribeInstanceAttribute(describeInstanceAttributeInput)
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error describing instance attribute: %s", err))
		log.Fatal(err)
	}

	amiName := "dspm-" + common.GenerateRandString(16)
	createImageInput := &ec2.CreateImageInput{
		InstanceId:  aws.String(amiInfo.InstanceId),
		Name:        aws.String(amiName),
		Description: aws.String("Sample AMI for testing stuff"),
		NoReboot:    aws.Bool(true),
	}

	res, err := svc.CreateImage(createImageInput)
	if err != nil {
		log.Fatal(err)
	}
	amiId := res.ImageId
	log.Info("Waiting for AMI to be available...")
	sentry.CaptureMessage("Waiting for AMI to be available...")

	err = svc.WaitUntilImageAvailable(&ec2.DescribeImagesInput{
		ImageIds: []*string{amiId},
	})
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error waiting for AMI: %s", err))
		log.Fatal("Error waiting for AMI:", err)
		return nil,err
	}

	var postInfo common.PostInfo

	postInfo.Headers = make(map[string]string)
	postInfo.Url = common.AMI_DATA_API
	postInfo.Headers["request-secret"] = amiInfo.RequestSecret
	postBody := make(map[string]string)
	postBody["instanceScanInfoId"] = amiInfo.InstanceScanInfoId
	postBody["amiId"] = *amiId

	log.Info("AMI is now available")
	sentry.CaptureMessage("AMI is now available")

	var ec2Metadata EC2Metadata
	ec2Metadata.AccessKeyId = amiInfo.AccessKeyId
	ec2Metadata.SecretAccessKey = amiInfo.SecretAccessKey
	ec2Metadata.SessionToken = amiInfo.SessionToken
	ec2Metadata.AmiID = *amiId
	ec2Metadata.RequestSecret = amiInfo.RequestSecret
	ec2Metadata.InstanceScanInfoId = amiInfo.InstanceScanInfoId

	_, err = LaunchEc2Instance(&ec2Metadata)
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error launching new EC2 instance: %s", err))
		return nil,err
	}

	return amiId,nil
}

func (amiInfo* AmiInfo)DeleteAmi(imageId string)error{
	sess,err := session.NewSession(&aws.Config{
		Region:&amiInfo.AWSRegion,
		Credentials:credentials.NewStaticCredentials(
			amiInfo.AccessKeyId,
			amiInfo.SecretAccessKey,
			amiInfo.SessionToken,
		),
	})
	if err != nil{
		sentry.CaptureException(fmt.Errorf("error creating new session: %s", err))
		return err
	}
	svc := ec2.New(sess)
	_,err = svc.DeregisterImage(&ec2.DeregisterImageInput{
		ImageId:aws.String(imageId),
	})
	if err != nil{
		return err
	}
	return nil
}