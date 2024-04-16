package dspmiam

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
)

type DefaultCredInfo struct{
	AccessKeyId     string
	SecretAccessKey string
	SessionToken    string
	Region          string
}

func  NewSessionWithCredentials(accessKeyId,secretAccessKey,sessionToken,region string) (*session.Session, error) {
	return session.NewSession(&aws.Config{
		Region:      aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			accessKeyId,
			secretAccessKey,
			sessionToken,
		),
	})
}