package repository

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/valueobject"
)

type IRepo interface {
	GetAll(int64) ([]*domain.Repo, error)
	Update(repo domain.Repo) (*domain.Repo, error)
	Delete(id string) error
	Create(repo domain.Repo) (*domain.Repo, error)
	BulkInsert(repo []valueobject.Chart, orgId int64, id string) error
	Get(id string) (*domain.Repo, error)
	GetCharts(orgId int64, repoId string, query string, category string) ([]*domain.Chart, error)
	GetChartVersions(chartID string) ([]*domain.ChartVersion, error)
	GetCategories() ([]string, error)
	IsChartUrlExist(repo domain.Repo) (bool, error)
	IsRepoNameExist(repo domain.Repo) (bool, error)
}
