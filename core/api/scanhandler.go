package api

import (
	"dspmspawner/core/ec2"
	"dspmspawner/pkg/common"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/getsentry/sentry-go"
	"github.com/go-playground/validator/v10"
	log "github.com/sirupsen/logrus"
)

type HttpResponse struct {
	StatusCode int
	Message    string
}

type ScanParams struct {
	InstanceId         string `json:"instanceId" validate:"required"`
	InstanceScanInfoId string `json:"instanceScanInfoId" validate:"required"`
	RequestSecret      string `json:"requestSecret" validate:"required"`
	AwsAccessKeyId     string `json:"awsAccessKey" validate:"required"`
	AwsSecretAccessKey string `json:"awsSecretKey" validate:"required"`
	AwsSessionToken    string `json:"awsSecretSessionToken" validate:"required"`
	AwsRegion          string `json:"awsRegion" validate:"required"`
	HostAddress 	   string `json:"hostAddress" validate:"required"`
}

type CleanupParams struct {
	InstanceScanInfoId string `json:"instanceScanInfoId" validate:"required"`
	RequestSecret      string `json:"requestSecret" validate:"required"`
}

//	{
//		"dspmScannerInstanceId" : <val>,
//		 "dspmAmiId" : <val>,
//		 "awsAccessKey":<val>,
//		 "awsSecretKey":<val>,
//		 "awsSecretSessionToken":<val>,
//		 "awsRegion":<val>
//	}
type CleanupData struct {
	DspmScannerInstanceId string `json:"dspmScannerInstanceId" validate:"required"`
	DspmAmiId             string `json:"dspmAmiId" validate:"required"`
	AwsAccessKey          string `json:"awsAccessKey" validate:"required"`
	AwsSecretKey          string `json:"awsSecretKey" validate:"required"`
	AwsSecretSessionToken string `json:"awsSecretSessionToken" validate:"required"`
	AwsRegion             string `json:"awsRegion" validate:"required"`
}

func StartCleanupTask(data []byte) HttpResponse {
	var cleanupParams CleanupParams
	var httpResponse HttpResponse
	var cleanupData CleanupData

	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	})

	if err != nil {
		httpResponse.StatusCode = http.StatusInternalServerError
		httpResponse.Message = err.Error()
		return httpResponse
	}
	if err = json.Unmarshal(data, &cleanupParams); err != nil {
		sentry.CaptureException(fmt.Errorf("error in unmarshaling: %s",err))
		httpResponse.StatusCode = http.StatusBadRequest
		httpResponse.Message = err.Error()
		return httpResponse
	}
	validate := validator.New()
	if err = validate.Struct(cleanupParams); err != nil {
		sentry.CaptureException(fmt.Errorf("error in validation: %s",err))
		httpResponse.StatusCode = http.StatusBadRequest
		httpResponse.Message = err.Error()
		return httpResponse
	}

	var getInfo common.GetInfo
	getInfo.Url = common.AMI_GETTER_API
	getInfo.Headers = make(map[string]string)
	getInfo.Headers["request-secret"] = cleanupParams.RequestSecret
	getInfo.Headers["instanceScanInfoId"] = cleanupParams.InstanceScanInfoId
	resp, err := getInfo.CreateGetRequest()
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error in creating get request: %s",err))
		httpResponse.StatusCode = http.StatusInternalServerError
		httpResponse.Message = err.Error()
		return httpResponse
	}
	var getData []byte
	_, err = resp.Body.Read(getData)
	if err != nil {
		sentry.CaptureException(fmt.Errorf("error in reading req body: %s",err))
		httpResponse.Message = err.Error()
		httpResponse.StatusCode = http.StatusInternalServerError
		return httpResponse
	}
	if err = json.Unmarshal(getData, &cleanupData); err != nil {
		sentry.CaptureException(fmt.Errorf("error in unmarshaling: %s",err))
		httpResponse.Message = err.Error()
		httpResponse.StatusCode = http.StatusInternalServerError
		return httpResponse
	}
	if err = validate.Struct(cleanupData); err != nil {
		sentry.CaptureException(fmt.Errorf("error in validation: %s",err))
		httpResponse.Message = err.Error()
		httpResponse.StatusCode = http.StatusInternalServerError
		return httpResponse
	}
	if err = ec2.CleanupEbsVolumesAndSnapshots(
		cleanupData.AwsRegion,
		cleanupData.AwsAccessKey,
		cleanupData.AwsSecretKey,
		cleanupData.AwsSecretSessionToken,
		cleanupData.DspmScannerInstanceId,
	); err != nil {
		sentry.CaptureException(fmt.Errorf("error in cleaning ebs volumes: %s",err))
		httpResponse.Message = err.Error()
		httpResponse.StatusCode = http.StatusInternalServerError
		return httpResponse
	}
	if err = ec2.CleanupInstance(
		cleanupData.AwsRegion,
		cleanupData.AwsAccessKey,
		cleanupData.AwsSecretKey,
		cleanupData.AwsSecretSessionToken,
		cleanupData.DspmScannerInstanceId,
	); err != nil {
		sentry.CaptureException(fmt.Errorf("error in cleaning instance: %s",err))
		httpResponse.StatusCode = http.StatusInternalServerError
		httpResponse.Message = err.Error()
		return httpResponse
	}
	return HttpResponse{
		StatusCode: http.StatusOK,
		Message:    "OK",
	}
}

func StartTestScan(data []byte)HttpResponse{
	var scanParams ScanParams
	var httpResponse HttpResponse
	err := json.Unmarshal(data, &scanParams)
	if err != nil {
		httpResponse.StatusCode = http.StatusBadRequest
		httpResponse.Message = err.Error()
		return httpResponse
	}
	validate := validator.New()
	if err = validate.Struct(scanParams); err != nil {
		httpResponse.StatusCode = http.StatusBadRequest
		httpResponse.Message = err.Error()
		return httpResponse
	}
	var ec2Metadata ec2.EC2Metadata
	ec2Metadata.AWSRegion = scanParams.AwsRegion
	ec2Metadata.AccessKeyId = scanParams.AwsAccessKeyId
	ec2Metadata.SecretAccessKey = scanParams.AwsSecretAccessKey
	ec2Metadata.SessionToken = scanParams.AwsSessionToken
	ec2Metadata.InstanceScanInfoId = scanParams.InstanceScanInfoId
	ec2Metadata.RequestSecret = scanParams.RequestSecret
	ec2Metadata.OriginalInstanceId = scanParams.InstanceId
	ec2Metadata.AmiID = "ami-02af5e99965bff625"
	_,err = ec2.LaunchEc2Instance(&ec2Metadata,scanParams.HostAddress)
	// ec2.SetupDbscannerInEc2Instance(&ec2Metadata,"i-09db4ce332ef96378")
	if err != nil{
		httpResponse.StatusCode = http.StatusInternalServerError
		httpResponse.Message = err.Error()
		return httpResponse
	}
	httpResponse.StatusCode = http.StatusOK
	httpResponse.Message = "OK"
	return httpResponse
}
func StartScan(data []byte) HttpResponse {
	var scanParams ScanParams
	var httpResponse HttpResponse
	err := json.Unmarshal(data, &scanParams)
	if err != nil {
		httpResponse.StatusCode = http.StatusBadRequest
		httpResponse.Message = err.Error()
		return httpResponse
	}
	validate := validator.New()
	if err = validate.Struct(scanParams); err != nil {
		httpResponse.StatusCode = http.StatusBadRequest
		httpResponse.Message = err.Error()
		return httpResponse
	}
	err = sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	})
	if err != nil {
		httpResponse.StatusCode = http.StatusInternalServerError
		httpResponse.Message = err.Error()
		return httpResponse
	}

	var amiInfo ec2.AmiInfo
	amiInfo.AWSRegion = scanParams.AwsRegion
	amiInfo.AccessKeyId = scanParams.AwsAccessKeyId
	amiInfo.SecretAccessKey = scanParams.AwsSecretAccessKey
	amiInfo.SessionToken = scanParams.AwsSessionToken
	amiInfo.RequestSecret = scanParams.RequestSecret
	amiInfo.InstanceScanInfoId = scanParams.InstanceScanInfoId
	amiInfo.InstanceId = scanParams.InstanceId

	sentry.CaptureMessage("Creating AMI..")
	amiId, err := amiInfo.CreateAmiAndStartScan(scanParams.HostAddress)
	if err != nil {
		message := fmt.Errorf("error in CreateAmi: %s", err)
		sentry.CaptureException(message)
		httpResponse.StatusCode = http.StatusInternalServerError
		httpResponse.Message = err.Error()
		log.Error(message)
		return httpResponse
	} else {
		sentry.CaptureMessage(fmt.Sprintf("Created AMI with the AMI-id: %s", *amiId))
		err = amiInfo.DeleteAmi(*amiId)
		if err != nil {
			httpResponse.StatusCode = http.StatusInternalServerError
			httpResponse.Message = err.Error()
			message := fmt.Errorf("error in amiInfo.DeleteAMI: %s", err)
			log.Error(message)
			sentry.CaptureException(message)
			return httpResponse
		} else {
			sentry.CaptureMessage(fmt.Sprintf("Successfully deleted AMI-%s", *amiId))
		}
	}
	return HttpResponse{
		StatusCode: http.StatusOK,
		Message:    "OK",
	}
}

type AwsAuthParams struct{
	AwsAccessKeyId string `json:"awsAccessKeyId" validate:"required"`
	AwsSecretAccessKey string `json:"awsSecretAccessKey" validate:"required"`
	SessionToken string `json:"awsSessionToken" validate:"required"`
	InstanceId string `json:"instanceId" validate:"required"`
	AwsRegion string `json:"awsRegion" validate:"required"`
	InstanceScanInfoId string `json:"instanceScanInfoId" validate:"required"`
}

type CleanupUsingFileData struct{
	InstanceName string `json:"dspmScannerInstanceName" validate:"required"`
	AwsAccessKeyId string `json:"awsAccessKeyId" validate:"required"`
	AwsSecretAccessKey string `json:"awsSecretAccessKey" validate:"required"`
	AwsSessionToken string `json:"awsSessionToken" validate:"required"`
	AwsRegion string `json:"awsRegion" validate:"required"`
	InstanceScanInfoId string `json:"instanceScanInfoid" validate:"required"`
}

func CleanupInstanceUsingSavedFile(data[] byte)HttpResponse{
	log.Info("Calling cleanup routine")
	var response HttpResponse
	var cleanupData CleanupUsingFileData
	var terminationMetadata ec2.TerminationMetadata
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	}); err != nil {
		response.StatusCode = http.StatusInternalServerError
		response.Message = err.Error()
		return response
	}
	if err := json.Unmarshal(data,&cleanupData);err != nil{
		response.StatusCode = http.StatusBadRequest
		response.Message = err.Error()
		return response
	}
	validate := validator.New()
	if err := validate.Struct(cleanupData); err != nil{
		response.StatusCode = http.StatusBadRequest
		response.Message = err.Error()
		return response
	}
	instanceName := cleanupData.InstanceName
	filePath := fmt.Sprintf("/tmp/%s.json",instanceName)
	fileData,err := os.ReadFile(filePath)
	if err != nil{
		response.StatusCode = http.StatusInternalServerError
		response.Message = err.Error()
		return response
	}
	if err = json.Unmarshal(fileData,&terminationMetadata); err!=nil{
		response.StatusCode = http.StatusInternalServerError
		response.Message = err.Error()
		return response
	}
	if err = ec2.CleanupInstance(
		terminationMetadata.AwsRegion,
		cleanupData.AwsAccessKeyId,
		cleanupData.AwsSecretAccessKey,
		cleanupData.AwsSessionToken,
		terminationMetadata.DspmScannerInstanceId,
	); err != nil{
		response.StatusCode = http.StatusInternalServerError
		response.Message = err.Error()
		return response
	}
	message := fmt.Sprintf("Terminated the EC2 instance: %s",terminationMetadata.DspmScannerInstanceId)
	sentry.CaptureMessage(message)
	response.StatusCode = http.StatusOK
	response.Message = "OK"
	return response
}
func CustomInstanceCleanup(data []byte)HttpResponse{
	var awsAuthParams AwsAuthParams
	var response HttpResponse
	if err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	}); err != nil {
		response.StatusCode = http.StatusInternalServerError
		response.Message = err.Error()
		return response
	}
	if err := json.Unmarshal(data,&awsAuthParams);err != nil{
		response.StatusCode = http.StatusBadRequest
		sentry.CaptureException(fmt.Errorf("error in unmarshaling during termination"))
		response.Message = fmt.Errorf("error in unmarshaling: %s",err).Error()
		return response
	}
	log.Info(string(data))
	validate := validator.New()
	if err := validate.Struct(awsAuthParams) ; err != nil{
		response.StatusCode = http.StatusBadRequest
		response.Message = fmt.Errorf("error in validator: %s",err).Error()
		sentry.CaptureException(fmt.Errorf("error in validator: %s",err))
		return response
	}
	mesg := fmt.Sprintf("Received request for termination of instance-%s, with instanceScanInfoId-%s",awsAuthParams.InstanceId,awsAuthParams.InstanceScanInfoId)
	sentry.CaptureMessage(mesg)
	// if err := ec2.CleanupEbsVolumes(
	// 	awsAuthParams.AwsRegion,
	// 	awsAuthParams.AwsAccessKeyId,
	// 	awsAuthParams.AwsSecretAccessKey,
	// 	awsAuthParams.SessionToken,
	// 	awsAuthParams.InstanceId,
	// );err != nil{
	// 	response.StatusCode = http.StatusInternalServerError
	// 	response.Message = err.Error()
	// 	return response
	// }
	if err := ec2.CleanupInstance(
		awsAuthParams.AwsRegion,
		awsAuthParams.AwsAccessKeyId,
		awsAuthParams.AwsSecretAccessKey,
		awsAuthParams.SessionToken,
		awsAuthParams.InstanceId,
	);err != nil{
		response.StatusCode = http.StatusInternalServerError
		response.Message = err.Error()
		return response
	}
	mesg = fmt.Sprintf("Terminated instance-%s, with instanceScanInfoId-%s",awsAuthParams.InstanceId,awsAuthParams.InstanceScanInfoId)
	sentry.CaptureMessage(mesg)
	response.Message = "OK"
	response.StatusCode = http.StatusOK
	return response
}

// dbscanner(instanceName) -> backend (accessKeyId,secretKey,sessionToken,instanceName) -> spawner cleanup