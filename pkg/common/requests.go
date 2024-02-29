package common

import (
	"bytes"
	"encoding/json"
	"net/http"
)

const CD_API_URL = "https://acs-backend-dev.clouddefenseai.com";
const AMI_DATA_API = CD_API_URL+"/awsDspmScanInfo/setAmiId?runtimeScanType=DSPM";

type PostInfo struct{
	Url string;
	Headers map[string]string;
	RequestBody map[string]string;
}

func (postInfo* PostInfo)CreatePostRequest()(*http.Response,error){
	client := &http.Client{}
	data,err := json.Marshal(postInfo.RequestBody)
	if err != nil{
		return nil,err
	}
	req,err := http.NewRequest("POST",postInfo.Url,bytes.NewBuffer(data))
	if err != nil{
		return nil,err
	}
	for key,value := range postInfo.Headers{
		req.Header.Set(key,value)
	}
	resp,err := client.Do(req)
	if err != nil{
		return nil,err
	}
	defer resp.Body.Close()
	return resp,nil
}