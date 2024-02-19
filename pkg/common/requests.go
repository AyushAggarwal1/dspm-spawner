package common

import (
	"bytes"
	"net/http"
)

const CD_API_URL = "http://127.0.0.1:9000";
const AMI_DATA_API = CD_API_URL+"/awsDspmScanInfo/setAmiId";

type PostInfo struct{
	Url string;
	Headers map[string]string;
	RequestBody []byte;
}

func CreatePostRequest(postInfo PostInfo)(*http.Response,error){
	client := &http.Client{}
	req,err := http.NewRequest("POST",postInfo.Url,bytes.NewBuffer(postInfo.RequestBody))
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