package main

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/adapter"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		logrus.Fatalf("Error getting env, not coming through %v", err)
	} else {
		logrus.Info("We are getting the env values")
	}
	r := adapter.Router()
	err = r.Run(":8080")
	if err != nil {
		logrus.Error(err)
	}
}
