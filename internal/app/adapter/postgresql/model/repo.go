package model

import (
	"errors"

	"github.com/google/uuid"
	"github.com/jinzhu/gorm/dialects/postgres"
	"gorm.io/gorm"
)

type Repo struct {
	ID             string         `gorm:"type:uuid;primaryKey"`
	Name           string         `gorm:"column:name;type:text"`
	URL            string         `gorm:"column:url;type:text"`
	RepoType       string         `gorm:"column:repo_type;type:text"`
	Filter         string         `gorm:"column:filter;type:text"`
	OrganizationId int64          `gorm:"column:organization_id"`
	Authorization  postgres.Jsonb `sql:"json" json:"authorization"`
}

func (u *Repo) BeforeCreate(tx *gorm.DB) (err error) {
	u.ID = uuid.New().String()
	return
}
func (u *Repo) BeforeDelete(tx *gorm.DB) (err error) {
	var count int64
	err = tx.Model(&Chart{}).Where(&Chart{RepoID: u.ID}).Count(&count).Error
	if err != nil {
		return errors.New("Repository contains catalogues, please delete them first")
	}
	return
}
