package dspmiam

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/iam"
)

type PolicyMetadata struct {
	CredsInfo* DefaultCredInfo
	RoleName        string
	PolicyArn       string
}


func (p *PolicyMetadata) AttachPolicyToRole() error {
	sess, err := NewSessionWithCredentials(p.CredsInfo.AccessKeyId, p.CredsInfo.SecretAccessKey, p.CredsInfo.SessionToken, p.CredsInfo.Region)
	if err != nil {
		return err
	}
	svc := iam.New(sess)
	attachRolePolicyInput := &iam.AttachRolePolicyInput{
		RoleName:  aws.String(p.RoleName),
		PolicyArn: aws.String(p.PolicyArn),
	}
	_, err = svc.AttachRolePolicy(attachRolePolicyInput)
	if err != nil {
		return err
	}
	return nil
}

func DetachPolicyFromRole(credsInfo* DefaultCredInfo,roleName, policyArn string)error {
	sess, err := NewSessionWithCredentials(credsInfo.AccessKeyId, credsInfo.SecretAccessKey,credsInfo.SessionToken, credsInfo.Region)
	if err != nil {
		return err
	}
	svc := iam.New(sess)
	detachPolicyFromRoleInput := &iam.DetachRolePolicyInput{
		RoleName: aws.String(roleName),
		PolicyArn: aws.String(policyArn),
	}
	_,err = svc.DetachRolePolicy(detachPolicyFromRoleInput)
	if err != nil{
		return err
	}
	return nil
}