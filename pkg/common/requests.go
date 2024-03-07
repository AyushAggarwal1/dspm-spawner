package common

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	log "github.com/sirupsen/logrus"
)

const CD_API_URL = "https://acs-backend-dev.clouddefenseai.com"
const AMI_SETTER_API = CD_API_URL + "/awsDspmScanInfo/setAmiIdAndInstanceDetails"
const AMI_GETTER_API = CD_API_URL + "/awsDspmScanInfo/getAmiIdInstanceDetails"

type PostInfo struct {
	Url         string
	Headers     map[string]string
	RequestBody []byte
}

type GetInfo struct {
	Url     string
	Headers map[string]string
}

func CreatePostRequestV2(amiSetterUrl, amiID, dspmScannerInstanceId, dspmScannerInstanceName, instanceScanInfoId, requestSecret string)error {
	url := amiSetterUrl
	method := "POST"

	payloadStr := fmt.Sprintf(`{"amiId":%s,"dspmScannerInstanceId":%s,"dspmScannerInstanceName":%s,"instanceScanInfoId":%s}`,amiID,dspmScannerInstanceId,dspmScannerInstanceName,instanceScanInfoId)
	payload := strings.NewReader(payloadStr)
	log.Info("Found the payload: ",payloadStr)
	log.Info("Found the request-secret: ",requestSecret)
	log.Info("Sending request to the URL: ",amiSetterUrl)
	client := &http.Client{}
	req, err := http.NewRequest(method, url, payload)

	if err != nil {
		fmt.Println(err)
		return err
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("request-secret", requestSecret)

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer res.Body.Close()
	return nil
}

func (postInfo *PostInfo) CreatePostRequest() (*http.Response, error) {
	client := &http.Client{}
	req, err := http.NewRequest("POST", postInfo.Url, bytes.NewBuffer(postInfo.RequestBody))
	if err != nil {
		return nil, err
	}
	for key, value := range postInfo.Headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// func (postInfo* PostInfo)CreatePostRequest()(*http.Response,error){
// 	client := &http.Client{}
// 	data,err := json.Marshal(postInfo.RequestBody)
// 	if err != nil{
// 		return nil,err
// 	}
// 	req,err := http.NewRequest("POST",postInfo.Url,bytes.NewBuffer(data))
// 	if err != nil{
// 		return nil,err
// 	}
// 	for key,value := range postInfo.Headers{
// 		req.Header.Set(key,value)
// 	}
// 	resp,err := client.Do(req)
// 	if err != nil{
// 		return nil,err
// 	}
// 	defer resp.Body.Close()
// 	return resp,nil
// }

func (getInfo *GetInfo) CreateGetRequest() (*http.Response, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", getInfo.Url, nil)
	if err != nil {
		return nil, fmt.Errorf("get request failed: %s", err)
	}
	for key, value := range getInfo.Headers {
		req.Header.Set(key, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send req: %s", err)
	}
	defer resp.Body.Close()
	return resp, nil
}
