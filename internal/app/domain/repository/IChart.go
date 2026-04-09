package repository

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
)

type IChart interface {
	GetAll(orgId int64) ([]*domain.Chart, error)
	Update(repo domain.Chart) (*domain.Chart, error)
	Delete(id string) error
	Create(repo domain.Chart) (*domain.Chart, error)
	Get(id string) (*domain.Chart, error)
	GetChartVersion(id string) (*domain.ChartVersion, error)
}
