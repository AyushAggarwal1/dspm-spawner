package ec2

import (
	"dspmspawner/pkg/common"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
)

type TerminationMetadata struct{
	AwsRegion string `json:"aws_region"`
	InstanceScanInfoId string `json:"instance_scan_info_id"`
	RequestSecret string `json:"request_secret"`
	InstanceName string `json:"instance_name"`
	DspmScannerInstanceId string `json:"dspm_scanner_instance_id"`
}
type AmiInfo struct {
	InstanceId         string
	AccessKeyId        string
	SecretAccessKey    string
	SessionToken       string
	RequestSecret      string
	InstanceScanInfoId string
	AWSRegion          string
}

// func sendGetRequest(url string, params url.Values, headers map[string]string) error {
// 	url += "?" + params.Encode()
// 	client := &http.Client{}
// 	req, err := http.NewRequest("GET", url, nil)
// 	if err != nil {
// 		return err
// 	}

// 	for key, value := range headers {
// 		req.Header.Set(key, value)
// 	}

// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return err
// 	}
// 	defer resp.Body.Close()

// 	log.Info("Got the status: ",resp.StatusCode)

// 	return nil
// }
func (amiInfo *AmiInfo) CreateAmiAndStartScan() (*string, error) {

	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}

	region := amiInfo.AWSRegion
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
		Credentials: credentials.NewStaticCredentials(
			amiInfo.AccessKeyId,
			amiInfo.SecretAccessKey,
			amiInfo.SessionToken,
		),
	})
	if err != nil {
		return nil, fmt.Errorf("error creating new session: %s", err)
	}
	svc := ec2.New(sess)
	attributeName := "blockDeviceMapping"
	log.Info(amiInfo.InstanceId)
	describeInstanceAttributeInput := &ec2.DescribeInstanceAttributeInput{
		InstanceId: aws.String(amiInfo.InstanceId),
		Attribute:  aws.String(attributeName),
	}

	_, err = svc.DescribeInstanceAttribute(describeInstanceAttributeInput)
	if err != nil {
		return nil, fmt.Errorf("error describing instance attribute: %s", err)
	}

	amiName := "dspm-" + common.GenerateRandString(16)
	createImageInput := &ec2.CreateImageInput{
		InstanceId:  aws.String(amiInfo.InstanceId),
		Name:        aws.String(amiName),
		Description: aws.String("Sample AMI for testing stuff"),
		NoReboot:    aws.Bool(true),
	}

	res, err := svc.CreateImage(createImageInput)
	if err != nil {
		return nil, fmt.Errorf("error in svc.CreateImage: %s", err)
	}
	amiId := res.ImageId
	log.Info("Waiting for AMI to be available...")
	sentry.CaptureMessage("Waiting for AMI to be available...")

	err = svc.WaitUntilImageAvailable(&ec2.DescribeImagesInput{
		ImageIds: []*string{amiId},
	})
	if err != nil {
		return nil, fmt.Errorf("error waiting for AMI: %s", err)
	}

	log.Info("AMI is now available")
	sentry.CaptureMessage(fmt.Sprintf("AMI-%s is now available",*amiId))

	var ec2Metadata EC2Metadata
	ec2Metadata.AccessKeyId = amiInfo.AccessKeyId
	ec2Metadata.SecretAccessKey = amiInfo.SecretAccessKey
	ec2Metadata.SessionToken = amiInfo.SessionToken
	ec2Metadata.AmiID = *amiId
	ec2Metadata.RequestSecret = amiInfo.RequestSecret
	ec2Metadata.InstanceScanInfoId = amiInfo.InstanceScanInfoId
	ec2Metadata.AWSRegion = amiInfo.AWSRegion
	ec2Metadata.OriginalInstanceId = amiInfo.InstanceId

	newInstanceMetadata, err := LaunchEc2Instance(&ec2Metadata)
	log.Info(newInstanceMetadata.InstanceId)
	log.Info(newInstanceMetadata.InstanceName)
	if err != nil {
		sentry.CaptureMessage(fmt.Sprintf("Cleaning up AMI-%s", *amiId))
		err1 := amiInfo.CleanupAmi(*amiId)
		if err1 != nil {
			return nil, fmt.Errorf("error in cleaning up AMI: %s", err1)
		}
		return nil, fmt.Errorf("error launching new EC2 instance: %s", err)
	}

	sentry.CaptureMessage("EC2 launch complete, saving metadata to db")

	var terminationMetadata TerminationMetadata
	
	terminationMetadata.AwsRegion = amiInfo.AWSRegion
	terminationMetadata.DspmScannerInstanceId = newInstanceMetadata.InstanceId
	terminationMetadata.InstanceScanInfoId = ec2Metadata.InstanceScanInfoId
	terminationMetadata.InstanceName = newInstanceMetadata.InstanceName
	terminationMetadata.RequestSecret = ec2Metadata.RequestSecret

	data,err := json.Marshal(terminationMetadata)
	if err != nil{
		log.Error(err)
	}
	filePath := fmt.Sprintf("/tmp/%s.json",terminationMetadata.InstanceName)
	if err = os.WriteFile(filePath,data,0644) ; err != nil{
		log.Error(err)
	}
	sentry.CaptureMessage(fmt.Sprintf("Saved the instance metadata at %s",filePath))
	// postData := make(map[string]string)
	
	// Save this data to the database
	// var postInfo common.PostInfo
	// postInfo.Url = common.AMI_SETTER_API
	// postInfo.Headers = make(map[string]string)
	// postInfo.Headers["request-secret"] = ec2Metadata.RequestSecret
	// postData["instanceScanInfoId"] = ec2Metadata.InstanceScanInfoId
	// postData["amiId"] = *amiId
	// postData["dspmScannerInstanceId"] = newInstanceMetadata.InstanceId
	// postData["dspmScannerInstanceName"] = newInstanceMetadata.InstanceName
	// postInfo.RequestBody,_ = json.Marshal(postData)

	// log.Info("AMI_SETTER_API: ",postInfo.Url)
	
	// logData,_ := json.Marshal(postData)
	// sentry.CaptureMessage(string(logData))
	// log.Info(string(logData))

	// amiSetterUrl := "https://acs-backend-dev.clouddefenseai.com/awsDspmScanInfo/setAmiIdAndInstanceDetails"
	// headers := map[string]string{
	// 	"request-secret": ec2Metadata.RequestSecret,
	// }
	// params := url.Values{}
	// params.Set("instanceScanInfoId", amiInfo.InstanceScanInfoId)
	// params.Set("dspmScannerInstanceId",amiInfo.InstanceId)
	// params.Set("dspmScannerInstanceName",newInstanceMetadata.InstanceName)
	// params.Set("amiId",*amiId)
	// if err = sendGetRequest(amiSetterUrl,params,headers); err != nil{
	// 	sentry.CaptureException(fmt.Errorf("error in sending request: %s",err))
	// }
	// cmd := fmt.Sprintf(`curl -H "request-secret: %s" %s?instanceScanInfoId=%s&amiId=%s&dspmScannerInstanceId=%s&dspmScannerInstanceName=%s`,ec2Metadata.RequestSecret,amiSetterUrl,amiInfo.InstanceScanInfoId,ec2Metadata.AmiID,newInstanceMetadata.InstanceId,newInstanceMetadata.InstanceName)
	// log.Info(cmd)
	
	// if err = common.CreatePostForSavingCleanupData(
	// 	amiSetterUrl,
	// 	*amiId,
	// 	newInstanceMetadata.InstanceId,
	// 	newInstanceMetadata.InstanceName,
	// 	ec2Metadata.InstanceScanInfoId,
	// 	ec2Metadata.RequestSecret,
	// );err != nil {
	// 	message := fmt.Errorf("failed to create post request: %s", err)
	// 	sentry.CaptureException(message)
	// 	log.Error(message)
	// 	if err1 := amiInfo.CleanupAmi(*amiId); err1 != nil {
	// 		message = fmt.Errorf("failed to cleanup AMI: %s", err1)
	// 		log.Error(message)
	// 		sentry.CaptureException(message)
	// 		return nil, message
	// 	}
	// 	if err2 := CleanupInstance(
	// 		region,
	// 		ec2Metadata.AccessKeyId,
	// 		ec2Metadata.SecretAccessKey,
	// 		ec2Metadata.SessionToken,
	// 		newInstanceMetadata.InstanceId,
	// 	); err2 != nil {
	// 		message = fmt.Errorf("failed to cleanup EC2 instance:%s %s", newInstanceMetadata.InstanceId, err2)
	// 		log.Error(message)
	// 		sentry.CaptureException(message)
	// 		return nil, message
	// 	}
	// 	return nil, fmt.Errorf("failed to create post request: %s", err)
	// } 
	return amiId, nil
}

func (amiInfo *AmiInfo) DeleteAmi(imageId string) error {
	log.Info("Starting deletion for ", imageId)
	sess, err := session.NewSession(&aws.Config{
		Region: &amiInfo.AWSRegion,
		Credentials: credentials.NewStaticCredentials(
			amiInfo.AccessKeyId,
			amiInfo.SecretAccessKey,
			amiInfo.SessionToken,
		),
	})
	if err != nil {
		return err
	}
	svc := ec2.New(sess)
	_, err = svc.DeregisterImage(&ec2.DeregisterImageInput{
		ImageId: aws.String(imageId),
	})
	if err != nil {
		return err
	}
	log.Info("Successfully deleted the AMI")
	return nil
}

// dbscanner instanceName -> API call backend -> spawner -> terminateAPI
// dbscanner -> backend -> spawner(instanceName) -> start cleanup
// name1.json , name2.json, name3.json