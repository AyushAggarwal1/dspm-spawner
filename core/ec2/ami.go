package ec2

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
	log "github.com/sirupsen/logrus"
)

func CreateAmi(instanceId,accessKeyId,secretAccessKey,sessionToken string)error{
	region := "us-east-1"
	sess,err := session.NewSession(&aws.Config{
		Region:aws.String(region),
		Credentials:credentials.NewStaticCredentials(
			accessKeyId,
			secretAccessKey,
			sessionToken,
		),
	})
	if err != nil{
		return err
	}
	svc := ec2.New(sess)
	attributeName := "blockDeviceMapping"
	describeInstanceAttributeInput := &ec2.DescribeInstanceAttributeInput{
		InstanceId:aws.String(instanceId),
		Attribute:aws.String(attributeName),
	}

	_,err = svc.DescribeInstanceAttribute(describeInstanceAttributeInput)
	if err != nil{
		return err
	}
	createImageInput := &ec2.CreateImageInput{
		InstanceId:aws.String(instanceId),
		Name:aws.String("dspm-ami-new"),
		Description:aws.String("Sample AMI for testing stuff"),
		NoReboot:aws.Bool(true),
	}	
	
	res,err := svc.CreateImage(createImageInput)
	if err != nil{
		return err
	}
	amiId := res.ImageId
	log.Info("Waiting for AMI to be available...")

	err = svc.WaitUntilImageAvailable(&ec2.DescribeImagesInput{
		ImageIds: []*string{amiId},
	})
	if err != nil {
		log.Fatal("Error waiting for AMI:", err)
		
	}

	log.Info("AMI is now available")
	var ec2Metadata EC2Metadata
	ec2Metadata.AccessKeyId = accessKeyId
	ec2Metadata.SecretAccessKey = secretAccessKey
	ec2Metadata.SessionToken = sessionToken
	ec2Metadata.AmiID = *amiId
	err = LaunchEc2Instance(&ec2Metadata)
	if err != nil{
		log.Error(err)
	}
	return nil
}

