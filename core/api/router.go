package api

import (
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
	
	err := app.Listen(fmt.Sprintf(":%s",port))
	log.Fatal(err)
}

func HandlePostForAwsLinux(router fiber.Router){
	router.Post("/run_dspm_scan",func(c* fiber.Ctx)error{
		log.Info(string(c.Body()))
		response := StartScan(c.Body())
		return c.Status(response.StatusCode).SendString(response.Message)
	})	

	router.Post("/start_cleanup",func(c* fiber.Ctx)error{
		response := StartCleanupTask(c.Body())
		return c.Status(response.StatusCode).SendString(response.Message)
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