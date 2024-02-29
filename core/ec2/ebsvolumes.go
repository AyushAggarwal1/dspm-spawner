package ec2

import (
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
)

func DeleteEbsVolumes(region,accessKeyId,secretAccessKey,sessionToken,instanceId string)error{
	sess,err := session.NewSession(&aws.Config{
		Region:aws.String(region),
		Credentials:credentials.NewStaticCredentials(
			accessKeyId,
			secretAccessKey,
			sessionToken,
		),
	})
	if err != nil{
		return fmt.Errorf("error in creating session: %s",err)
	}
	svc := ec2.New(sess)
	describeVolumesInput := &ec2.DescribeVolumesInput{
		Filters: []*ec2.Filter{
			{
				Name: aws.String("attachment.instance-id"),
				Values: []*string{
					aws.String(instanceId),
				},
			},
		},
	}
	result,err := svc.DescribeVolumes(describeVolumesInput)
	if err != nil{
		return fmt.Errorf("error in describing volumes: %s",err)
	}
	
	for _,volume := range result.Volumes{
		volumeId := volume.VolumeId
		deleteInput := &ec2.DeleteVolumeInput{
			VolumeId:volumeId,
		}
		_,err := svc.DeleteVolume(deleteInput)
		if err != nil{
			return fmt.Errorf("error in deleting volume: %s",err)
		}
	}
	return nil
}