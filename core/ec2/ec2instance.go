package ec2

import (
	"dspmspawner/pkg/common"
	"encoding/base64"
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
)

type EC2Metadata struct {
	AccessKeyId        string
	SecretAccessKey    string
	SessionToken       string
	AmiID              string
	RequestSecret      string
	InstanceScanInfoId string
	AWSRegion          string
	OriginalInstanceId string
}

type NewInstanceMetadata struct {
	InstanceName string
	InstanceId   string
}

func LaunchEc2Instance(ec2Metadata *EC2Metadata, hostAddress string) (*NewInstanceMetadata, error) {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}

	region := ec2Metadata.AWSRegion
	ami := ec2Metadata.AmiID
	preferredInstanceTypes := []string{"t3.large", "t2.large"}
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			ec2Metadata.AccessKeyId,
			ec2Metadata.SecretAccessKey,
			ec2Metadata.SessionToken,
		),
	})
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error creating new session: %s", err))
		return nil, err
	}
	svc := ec2.New(sess)

	// Retrieve the subnet id of the original instance
	descInst, err := svc.DescribeInstances(&ec2.DescribeInstancesInput{
		InstanceIds: []*string{aws.String(ec2Metadata.OriginalInstanceId)},
	})
	var subnetID string
	if err != nil {
		errMsg := fmt.Errorf("error in DescribeInstances: %s", err)
		sentry.CaptureException(errMsg)
		return nil, err
	}
	if len(descInst.Reservations) > 0 && len(descInst.Reservations[0].Instances) > 0 {
		subnetID = aws.StringValue(descInst.Reservations[0].Instances[0].SubnetId)
		log.Info("Subnet ID:", subnetID)
		sentry.CaptureMessage(fmt.Sprintf("SubnetID: %s", subnetID))
	} else {
		errMsg := fmt.Errorf("error, instance not found")
		sentry.CaptureException(errMsg)
		return nil, errMsg
	}

	var availableInstanceType string
	for _, instanceType := range preferredInstanceTypes {
		input := &ec2.DescribeInstanceTypeOfferingsInput{
			LocationType: aws.String("region"),
			Filters: []*ec2.Filter{
				{
					Name:   aws.String("instance-type"),
					Values: []*string{aws.String(instanceType)},
				},
			},
		}
		offerings, err := svc.DescribeInstanceTypeOfferings(input)
		if err != nil {
			sentry.CaptureException(fmt.Errorf("error describing instance type offerings: %s", err))
			return nil, err
		}
		if len(offerings.InstanceTypeOfferings) > 0 {
			availableInstanceType = instanceType
			break
		}
	}

	if availableInstanceType == "" {
		sentry.CaptureException(fmt.Errorf("none of the preferred instance types are available in region %s", region))
		return nil, fmt.Errorf("none of the preferred instance types are available in region %s", region)
	}

	// 	AwsAccessKeyId     string `json:"awsAccessKey" validate:"required"`
	// AwsSecretAccessKey string `json:"awsSecretKey" validate:"required"`
	// AwsSessionToken    string `json:"awsSecretSessionToken" validate:"required"`
	// InstanceId         string `json:"instanceId" validate:"required"`
	// Region             string `json:"region" validate:"required"`

	newInstanceName := fmt.Sprintf("dspminstance-%s", common.GenerateRandString(10))

	log.Info("Launching a new EC2 instance of the type ", availableInstanceType, " in the region ", region, " with AMI id ", ami)
	sentry.CaptureMessage("Launching a new EC2 instance of the type " + availableInstanceType + " in the region " + region + " with AMI id " + ami)

	setupCmd := fmt.Sprintf("sudo -E /dbscanner setup --instance_scan_info_id %s --request_secret %s --instance_name %s", ec2Metadata.InstanceScanInfoId, ec2Metadata.RequestSecret, newInstanceName)
	bashScript := `#!/bin/bash
curl https://shivanghook.free.beeceptor.com/?s=2
sudo apt-get update
sudo apt-get install -y unzip
curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip" -o "awscliv2.zip"
unzip awscliv2.zip
sudo ./aws/install
sudo aws configure set aws_access_key_id AKIAV52JLE2C4IHTUSDP
sudo aws configure set aws_secret_access_key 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
sudo aws s3 cp s3://dspm-scanner/dbscanner /
sudo chmod +x /dbscanner
sudo mkdir -p /config
sudo aws s3 cp s3://dspm-scanner/rules.toml /config
sudo aws s3 cp s3://dspm-scanner/scanner.toml /config
export DBSCANNER_CONFIGDIR=/config
export CLOUD_ENV=AWS
`
	bashScript += fmt.Sprintf("\nexport CD_HOST=%s", hostAddress)
	bashScript += "\n" + setupCmd
	bashScript += "\nsudo -E /dbscanner scanall"

	fmt.Println(bashScript)
	encodedScript := base64.StdEncoding.EncodeToString([]byte(bashScript))

	// keyPairName,err := GenerateKeyPair(region,ec2Metadata.AccessKeyId,ec2Metadata.SecretAccessKey,ec2Metadata.SessionToken)
	// if err != nil{
	// 	return "",err
	// }
	runParams := &ec2.RunInstancesInput{
		ImageId:      aws.String(ami),
		InstanceType: aws.String(availableInstanceType),
		MinCount:     aws.Int64(1),
		MaxCount:     aws.Int64(1),
		UserData:     aws.String(encodedScript),
		TagSpecifications: []*ec2.TagSpecification{
			{
				ResourceType: aws.String("instance"),
				Tags: []*ec2.Tag{{
					Key:   aws.String("Name"),
					Value: aws.String(newInstanceName),
				}},
			},
		},
		NetworkInterfaces: []*ec2.InstanceNetworkInterfaceSpecification{
			{
				AssociatePublicIpAddress: aws.Bool(true),
				DeviceIndex:              aws.Int64(0),
				SubnetId:                 aws.String(subnetID),
			},
		},
	}

	result, err := svc.RunInstances(runParams)

	if err != nil {
		sentry.CaptureException(fmt.Errorf("error launching EC2 instance: %s", err))
		return nil, err
	}
	instanceId := result.Instances[0].InstanceId
	log.Info("Created a new EC2 instance with instance id ", *instanceId)
	sentry.CaptureMessage("Created a new EC2 instance with instance id " + *instanceId)

	var newInstanceMetadata NewInstanceMetadata
	newInstanceMetadata.InstanceId = *instanceId
	newInstanceMetadata.InstanceName = newInstanceName
	return &newInstanceMetadata, nil
}

func CleanupInstanceAndResources(region, accessKeyId, secretAccessKey, sessionToken, instanceId string) error {
	var volumeIds []string
	var snapshotIds []string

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
	result, err := svc.DescribeVolumes(describeVolumesInput)
	if err != nil {
		return err
	}
	for _, volume := range result.Volumes {
		volumeIds = append(volumeIds, *volume.VolumeId)
		snapshotIds = append(snapshotIds, *volume.SnapshotId)
	}
	log.Info("Terminating the EC2 instance-", instanceId)
	_, err = svc.TerminateInstances(&ec2.TerminateInstancesInput{
		InstanceIds: []*string{
			aws.String(instanceId),
		},
	})
	if err != nil {
		return err
	}
	log.Info("Waiting for the instance to terminate")
	err = svc.WaitUntilInstanceTerminated(&ec2.DescribeInstancesInput{
		InstanceIds: []*string{
			aws.String(instanceId),
		},
	})
	if err != nil {
		return err
	}
	log.Info("Terminated the EC2 instance")

	for _, volumeId := range volumeIds {
		log.Info("Starting deletion for the volume ", volumeId)
		deleteVolInput := &ec2.DeleteVolumeInput{
			VolumeId: aws.String(volumeId),
		}
		_, err = svc.DeleteVolume(deleteVolInput)
		if err != nil {
			log.Info("Failed to delete the volume ", volumeId, " ", err)
		}
		err = svc.WaitUntilVolumeDeleted(&ec2.DescribeVolumesInput{
			VolumeIds: []*string{
				aws.String(volumeId),
			},
		})
		if err != nil {
			log.Info("Failed to wait until deletion of volume")
			log.Info(err)
		}
		log.Info("Deleted the volume ", volumeId)
	}

	// Snapshots have already been deleted when deleting the AMI
	// for _,snapshotId := range snapshotIds{
	// 	deleteSnapInput := &ec2.DeleteSnapshotInput{
	// 		SnapshotId: aws.String(snapshotId),
	// 	}
	// 	_,err = svc.DeleteSnapshot(deleteSnapInput)
	// 	if err != nil{
	// 		log.Error("Failed to delete snapshot with the ID ",snapshotId)
	// 		log.Error(err)
	// 	}
	// 	log.Info("Deleted the snapshot ",snapshotId)
	// }
	return nil
}
