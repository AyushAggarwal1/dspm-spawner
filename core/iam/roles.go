package dspmiam

import (
	"dspmspawner/pkg/common"
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/iam"
)

type RoleMetadata struct{
	CredsInfo *DefaultCredInfo
}
func (r* RoleMetadata)CreateRole() (string,error) {
	sess, err := NewSessionWithCredentials(r.CredsInfo.AccessKeyId, r.CredsInfo.SecretAccessKey, r.CredsInfo.SessionToken, r.CredsInfo.Region)
	if err != nil {
		return "",err
	}
	svc := iam.New(sess)
	roleName := fmt.Sprintf("dspm_instance_attach_role_%s", common.GenerateRandString(10))
	assumeRolePolicyDocument := `{
		"Version": "2012-10-17",
		"Statement": [
			{
				"Effect": "Allow",
				"Principal": {
					"Service": "ec2.amazonaws.com"
				},
				"Action": "sts:AssumeRole"
			}
		]
	}`
	createRoleInput := &iam.CreateRoleInput{
		RoleName:aws.String(roleName),
		AssumeRolePolicyDocument: aws.String(assumeRolePolicyDocument),
	}
	_,err = svc.CreateRole(createRoleInput)
	if err != nil{
		return "",err
	}
	err = svc.WaitUntilRoleExists(&iam.GetRoleInput{
		RoleName: aws.String(roleName),
	})
	if err != nil{
		return "",err
	}

	return roleName,nil
}

func DeleteRole(credsInfo *DefaultCredInfo, roleName string)error{
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(credsInfo.Region),
		Credentials: credentials.NewStaticCredentials(
			credsInfo.AccessKeyId,
			credsInfo.SecretAccessKey,
			credsInfo.SessionToken,
		),
	})
	if err != nil {
		return err
	}
	svc := iam.New(sess)
	deleteRoleInput := &iam.DeleteRoleInput{
		RoleName: aws.String(roleName),
	}
	_,err = svc.DeleteRole(deleteRoleInput)
	if err != nil{
		return err
	}
	return nil
}