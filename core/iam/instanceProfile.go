package dspmiam

import (
	"dspmspawner/pkg/common"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/iam"
)

type InstanceProfileMetadata struct {
	CredsInfo *DefaultCredInfo
}

func (i *InstanceProfileMetadata) CreateInstanceProfile() (string, string,error) {
	sess, err := NewSessionWithCredentials(i.CredsInfo.AccessKeyId, i.CredsInfo.SecretAccessKey, i.CredsInfo.SessionToken, i.CredsInfo.Region)
	if err != nil {
		return "","", err
	}
	svc := iam.New(sess)
	instanceProfileName := fmt.Sprintf("dspm_instance_profile_%s", common.GenerateRandString(10))
	createInstanceProfileInput := &iam.CreateInstanceProfileInput{
		InstanceProfileName: aws.String(instanceProfileName),
	}
	result, err := svc.CreateInstanceProfile(createInstanceProfileInput)
	if err != nil {
		return "","", err
	}
	err = svc.WaitUntilInstanceProfileExists(&iam.GetInstanceProfileInput{
		InstanceProfileName: aws.String(instanceProfileName),
	})
	time.Sleep(20*time.Second)
	if err != nil{
		return "","",err
	}
	return *result.InstanceProfile.InstanceProfileName,*result.InstanceProfile.Arn, nil
}

func DeleteInstanceProfile(credsInfo* DefaultCredInfo,instanceProfileName string) error {
	sess, err := NewSessionWithCredentials(credsInfo.AccessKeyId, credsInfo.SecretAccessKey, credsInfo.SessionToken, credsInfo.Region)
	if err != nil {
		return err
	}
	svc := iam.New(sess)
	deleteInstanceProfileInput := &iam.DeleteInstanceProfileInput{
		InstanceProfileName: aws.String(instanceProfileName),
	}
	_, err = svc.DeleteInstanceProfile(deleteInstanceProfileInput)
	return err
}

func (i *InstanceProfileMetadata) AddRoleToInstanceProfile(roleName, instanceProfileName string) error {
	sess, err := NewSessionWithCredentials(i.CredsInfo.AccessKeyId, i.CredsInfo.SecretAccessKey, i.CredsInfo.SessionToken, i.CredsInfo.Region)
	if err != nil {
		return err
	}
	svc := iam.New(sess)
	addRoleToInstProfileInput := &iam.AddRoleToInstanceProfileInput{
		RoleName:            aws.String(roleName),
		InstanceProfileName: aws.String(instanceProfileName),
	}
	_, err = svc.AddRoleToInstanceProfile(addRoleToInstProfileInput)
	return err
}

func RemoveRoleFromInstanceProfile(credsInfo* DefaultCredInfo ,roleName, instanceProfileName string) error {
	sess, err := NewSessionWithCredentials(credsInfo.AccessKeyId, credsInfo.SecretAccessKey, credsInfo.SessionToken, credsInfo.Region)
	if err != nil {
		return err
	}
	svc := iam.New(sess)
	removeRoleFromInstProfileInput := &iam.RemoveRoleFromInstanceProfileInput{
		RoleName:            aws.String(roleName),
		InstanceProfileName: aws.String(instanceProfileName),
	}
	_, err = svc.RemoveRoleFromInstanceProfile(removeRoleFromInstProfileInput)
	if err != nil {
		return err
	}
	return nil
}
