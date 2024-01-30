package ec2

import (
	log "github.com/sirupsen/logrus"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
	"gopkg.in/ini.v1"
)

func CreateSnapshot(instanceID, user string,credspath string)error {
	cfg,err := ini.Load(credspath)
	if err != nil{
		return err
	}

	region := "us-east-1"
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
	if err != nil{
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
	volumeList,err := svc.DescribeVolumes(listVolumesInput)
	if err != nil{
		return err
	}

	for _,volume := range volumeList.Volumes{
		createSnapshotInput := &ec2.CreateSnapshotInput{
			VolumeId:volume.VolumeId,
			Description:aws.String("Volume for "+*volume.VolumeId),
		}
		result,err := svc.CreateSnapshot(createSnapshotInput)
		if err != nil{
			log.Error(err)
			continue
		}
		log.Info("Created a snapshot ",*result.SnapshotId)
	}
	return nil
}