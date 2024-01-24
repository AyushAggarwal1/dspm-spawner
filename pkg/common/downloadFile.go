package common

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

type ProgressWriter struct {
	Total int64
}

func (pw *ProgressWriter) Write(p []byte) (n int, err error) {
	n = len(p)
	pw.Total += int64(n)
	fmt.Printf("\rDownloading... %d bytes complete", pw.Total)
	return
}

func DownloadFile(url, filepath string) error {
	response,err := http.Get(url)
	if err != nil{
		return err
	}
	defer response.Body.Close()

	file,err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()
	
	progressWriter := &ProgressWriter{}
	_, err = io.Copy(file, io.TeeReader(response.Body, progressWriter))
	if err != nil {
		return err
	}

	fmt.Printf("\ndbscanner binary downloaded successfully: %s\n", filepath)
	return nil
}
