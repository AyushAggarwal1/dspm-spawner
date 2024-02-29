package ec2

import (
	"dspmspawner/pkg/common"
	"fmt"
	"os"
	"strings"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
)

func GenerateKeyPair(region,access_key_id,secret_access_key,session_token string)(string,error){
	sess,err := session.NewSession(&aws.Config{
		Region:aws.String(region),
		Credentials:credentials.NewStaticCredentials(
			access_key_id,
			secret_access_key,
			session_token,
		),
	})
	if err != nil{
		return "",fmt.Errorf("error in creating session: %s",err)
	}
	keyPairName := fmt.Sprintf("dspm-%s.pem",common.GenerateRandString(10))
	keyPairType := "rsa"
	keyPairInput := &ec2.CreateKeyPairInput{
		KeyName:aws.String(keyPairName),
		KeyType:aws.String(keyPairType),
	}
	svc := ec2.New(sess)
	keyPairOutput,err := svc.CreateKeyPair(keyPairInput)
	if err != nil{
		return "",fmt.Errorf("error in creating key pair: %s",err)
	}
	filePath := fmt.Sprintf("/tmp/%s",keyPairName)
	if err = os.WriteFile(filePath,[]byte(*keyPairOutput.KeyMaterial),0600);err != nil{
		return "",err
	}
	return strings.Replace(keyPairName,".pem","",1),nil
}