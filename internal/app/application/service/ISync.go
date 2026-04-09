package service

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/valueobject"
)

type ISync interface {
	//Sync(repo *domain.Repo) []valueobject.Chart
	//GetList(repo domain.Repo)
	//Filter(repo domain.Repo)
	Checksum() (string, error)
	Repo() *valueobject.RepoInternal
	FilterIndex()
	Charts(fetchLatestOnly bool) ([]valueobject.Chart, error)
	FetchFiles(repo valueobject.Repo, chart valueobject.Chart, cv valueobject.ChartVersion) (map[string]string, error)
	NewInstance(*domain.Repo) (ISync, error)
}
