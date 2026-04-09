package model

import (
	"github.com/google/uuid"
	"github.com/jinzhu/gorm/dialects/postgres"
	"gorm.io/gorm"
)

type ChartVersion struct {
	ID         string         `gorm:"type:uuid;primaryKey"`
	ChartID    string         `json:"chart_id"`
	Version    string         `gorm:"column:app_version;size:255;null;" json:"version"`
	AppVersion string         `gorm:"column:app_version;size:255;null;" json:"app_version"`
	Digest     string         `json:"digest"`
	URLs       postgres.Jsonb `sql:"json" json:"urls"`
	Readme     string         `gorm:"column:readme;type:text" json:"readme"`
	Values     string         `gorm:"column:values;type:text" json:"values"`
	Schema     string         `gorm:"column:schema;type:text" json:"schema"`
}

func (u *ChartVersion) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID = uuid.New().String()
	return
}
