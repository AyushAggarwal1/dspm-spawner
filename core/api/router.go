package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	log "github.com/sirupsen/logrus"
)

func StartRouter(){
	port := os.Getenv("DSPMSPAWNER_PORT")
	if port == ""{
		log.Fatal("Environment variable DSPMSPAWNER_PORT not found")
	}
	app := fiber.New()

	awsGroup := app.Group("/aws")
	awsLinuxGroup := awsGroup.Group("/linux")
	
	HandleGetForAwsLinux(awsLinuxGroup)
	HandlePostForAwsLinux(awsLinuxGroup)
	HandlePostForDebugDspmCleanup(app)
	err := app.Listen(fmt.Sprintf(":%s",port))
	log.Fatal(err)
}


func HandlePostForDebugDspmCleanup(app* fiber.App){
	app.Post("/cleanup",func(c* fiber.Ctx)error{
		response := CustomInstanceCleanup(c.Body())
		return c.Status(response.StatusCode).SendString(response.Message)
	})
}

type ReturnData struct{
	Status string `json:"status"`
}
func HandlePostForAwsLinux(router fiber.Router){
	router.Post("/run_dspm_scan",func(c* fiber.Ctx)error{
		log.Info(string(c.Body()))
		response := StartScan(c.Body())
		var data ReturnData
		data.Status = response.Message
		buffer,_ := json.Marshal(data)
		return c.Status(response.StatusCode).SendString(string(buffer))
	})	

	router.Post("/run_test_dspm_scan",func(c* fiber.Ctx)error{
		log.Info(string(c.Body()))
		response := StartTestScan(c.Body())
		var data ReturnData
		data.Status = response.Message
		buffer,_ := json.Marshal(data)
		return c.Status(response.StatusCode).SendString(string(buffer))
	})

	router.Post("/start_cleanup",func(c* fiber.Ctx)error{
		// response := StartCleanupTask(c.Body())
		// response := CustomInstanceCleanup(c.Body())
		response := CleanupInstanceUsingSavedFile(c.Body())
		var data ReturnData
		data.Status = response.Message
		buffer,_ := json.Marshal(data)
		return c.Status(response.StatusCode).SendString(string(buffer))
	})

}

func HandleGetForAwsLinux(router fiber.Router){
	router.Get("/version",func(c* fiber.Ctx)error{
		return c.Status(http.StatusOK).SendString("version 1.0")
	})
	router.Get("/run_dspm_scan",func(c* fiber.Ctx)error{
		return c.Status(http.StatusOK).SendString("Working!")
	})
}