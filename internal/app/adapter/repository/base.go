package repository

import (
	"fmt"
	"os"
	"time"

	"github.com/berrybytes/01cloud-helm-cd/internal/app/adapter/postgresql/model"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type BaseRepo struct {
	DB *gorm.DB
}

func (base *BaseRepo) Initialize() error {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	fmt.Println(viper.AllKeys())
	dsn := fmt.Sprintf("host=%v port=%s user=%v password=%v dbname=%s", host, port, user, pass, dbname)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	err = db.AutoMigrate(model.Repo{}, model.Chart{}, model.ChartVersion{})
	if err != nil {
		logrus.Printf("Migration error %v", err)
	}

	base.DB = db
	return nil
}
