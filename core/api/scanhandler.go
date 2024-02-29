package api

import (
	"dspmspawner/core/ec2"
	"encoding/json"
	"fmt"
	"github.com/getsentry/sentry-go"
	"github.com/go-playground/validator/v10"
	log "github.com/sirupsen/logrus"
	"net/http"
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
}

type CleanupMetadata struct {
	AwsAccessKeyId     string `json:"awsAccessKey" validate:"required"`
	AwsSecretAccessKey string `json:"awsSecretKey" validate:"required"`
	AwsSessionToken    string `json:"awsSecretSessionToken" validate:"required"`
	InstanceId         string `json:"instanceId" validate:"required"`
	Region             string `json:"region" validate:"required"`
}

func TerminateScan(data []byte) HttpResponse {
	var cleanupMetadata CleanupMetadata
	var httpResponse HttpResponse
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              "https://4ea2957a3e436146fc69d9556be67346@o1164134.ingest.sentry.io/4506817772257280",
		TracesSampleRate: 1.0,
	})
	if err != nil {
		message := fmt.Errorf("error in sentry.Init: %s", err)
		httpResponse.Message = message.Error()
		httpResponse.StatusCode = http.StatusInternalServerError
		return httpResponse
	}
	sentry.CaptureMessage("Starting cleanup routine")
	err = json.Unmarshal(data, &cleanupMetadata)
	if err != nil {
		httpResponse.StatusCode = http.StatusBadRequest
		httpResponse.Message = err.Error()
		return httpResponse
	}
	validate := validator.New()
	if err = validate.Struct(&httpResponse); err != nil {
		httpResponse.Message = err.Error()
		httpResponse.StatusCode = http.StatusInternalServerError
		return httpResponse
	}
	sentry.CaptureMessage("Cleaning up instance")
	if err = ec2.CleanupInstance(
		cleanupMetadata.Region,
		cleanupMetadata.AwsAccessKeyId,
		cleanupMetadata.AwsSecretAccessKey,
		cleanupMetadata.AwsSessionToken,
		cleanupMetadata.InstanceId,
	); err != nil {
		httpResponse.Message = err.Error()
		httpResponse.StatusCode = http.StatusInternalServerError
		return httpResponse
	}
	sentry.CaptureMessage("Cleaning EBS volumes")
	if err = ec2.DeleteEbsVolumes(
		cleanupMetadata.Region,
		cleanupMetadata.AwsAccessKeyId,
		cleanupMetadata.AwsSecretAccessKey,
		cleanupMetadata.AwsSessionToken,
		cleanupMetadata.InstanceId,
	); err != nil {
		httpResponse.StatusCode = http.StatusInternalServerError
		httpResponse.Message = err.Error()
		return httpResponse
	}
	sentry.CaptureMessage("Cleanup routine completed successfully")
	return HttpResponse{
		StatusCode: http.StatusOK,
		Message:    "OK",
	}
}

func StartScan(data []byte) HttpResponse {
	var scanParams ScanParams
	var httpResponse HttpResponse
	err := json.Unmarshal(data, &scanParams)
	log.Info(scanParams.AwsRegion)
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
	amiId, err := amiInfo.CreateAmiAndStartScan()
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
			sentry.CaptureMessage(fmt.Sprintf("Successfutlly deleteed AMI-%s", *amiId))
		}
	}
	return HttpResponse{
		StatusCode: http.StatusOK,
		Message:    "OK",
	}
}
