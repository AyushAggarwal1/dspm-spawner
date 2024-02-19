package ec2

import (
	"dspmspawner/pkg/common"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
	log "github.com/sirupsen/logrus"
)

type AmiInfo struct{
	InstanceId string;
	AccessKeyId string;
	SecretAccessKey string;
	SessionToken string;
	RequestSecret string;
	InstanceScanInfoId string;
}

func CreateAmi(amiInfo *AmiInfo)error{
	region := "us-east-1"
	sess,err := session.NewSession(&aws.Config{
		Region:aws.String(region),
		Credentials:credentials.NewStaticCredentials(
			amiInfo.AccessKeyId,
			amiInfo.SecretAccessKey,
			amiInfo.SessionToken,
		),
	})
	if err != nil{
		return err
	}
	svc := ec2.New(sess)
	attributeName := "blockDeviceMapping"
	describeInstanceAttributeInput := &ec2.DescribeInstanceAttributeInput{
		InstanceId:aws.String(amiInfo.InstanceId),
		Attribute:aws.String(attributeName),
	}

	_,err = svc.DescribeInstanceAttribute(describeInstanceAttributeInput)
	if err != nil{
		return err
	}
	
	amiName := "dspm-"+common.GenerateRandString(16)
	createImageInput := &ec2.CreateImageInput{
		InstanceId:aws.String(amiInfo.InstanceId),
		Name:aws.String(amiName),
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

	var postInfo common.PostInfo

	postInfo.Headers = make(map[string]string)
	postInfo.Url = common.AMI_DATA_API
	postInfo.Headers["request-secret"] = amiInfo.RequestSecret
	postBody := make(map[string]string)
	postBody["instanceScanInfoId"] = amiInfo.InstanceScanInfoId
	postBody["amiId"] = *amiId

	log.Info("AMI is now available")
	var ec2Metadata EC2Metadata
	ec2Metadata.AccessKeyId = amiInfo.AccessKeyId
	ec2Metadata.SecretAccessKey = amiInfo.SecretAccessKey
	ec2Metadata.SessionToken = amiInfo.SessionToken
	ec2Metadata.AmiID = *amiId
	ec2Metadata.RequestSecret = amiInfo.RequestSecret
	ec2Metadata.InstanceScanInfoId = amiInfo.InstanceScanInfoId
	_,err = LaunchEc2Instance(&ec2Metadata)
	if err != nil{
		return err
	}
	// err = TerminateEC2Instance(newInstanceId,ec2Metadata.AccessKeyId,ec2Metadata.SecretAccessKey,ec2Metadata.SessionToken)
	// if err != nil{
	// 	return err
	// }
	return nil
}

