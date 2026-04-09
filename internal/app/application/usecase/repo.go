package usecase

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/repository"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/valueobject"
)

type RepositoryArgs struct {
	Repo           domain.Repo
	RepoRepository repository.IRepo
}
type ChartArgs struct {
	RepoID         string
	OrganizationID int64
	Query          string
	Category       string
	RepoRepository repository.IRepo
}
type BulkInsertArgs struct {
	Catalogues     []valueobject.Chart
	RepoID         string
	OrganizationID int64
	RepoRepository repository.IRepo
}

func GetRepos(r RepositoryArgs) ([]*domain.Repo, error) {
	return r.RepoRepository.GetAll(r.Repo.OrganizationID)
}
func CreateRepository(r RepositoryArgs) (*domain.Repo, error) {
	data, err := r.RepoRepository.Create(r.Repo)
	return data, err
}

func IsChartUrlExists(r RepositoryArgs) (bool, error) {
	data, err := r.RepoRepository.IsChartUrlExist(r.Repo)
	return data, err
}

func IsRepoNameExist(r RepositoryArgs) (bool, error) {
	data, err := r.RepoRepository.IsRepoNameExist(r.Repo)
	return data, err
}

func UpdateRepository(r RepositoryArgs) (*domain.Repo, error) {
	data, err := r.RepoRepository.Update(r.Repo)
	return data, err
}

func DeleteRepository(r RepositoryArgs) error {
	err := r.RepoRepository.Delete(r.Repo.ID)
	return err
}

func GetRepository(r RepositoryArgs) (*domain.Repo, error) {
	data, err := r.RepoRepository.Get(r.Repo.ID)
	return data, err
}
func GetCharts(r ChartArgs) ([]*domain.Chart, error) {
	data, err := r.RepoRepository.GetCharts(r.OrganizationID, r.RepoID, r.Query, r.Category)
	return data, err
}
func GetCategories(r repository.IRepo) ([]string, error) {
	data, err := r.GetCategories()
	return data, err
}

func BulkInsert(r BulkInsertArgs) error {
	err := r.RepoRepository.BulkInsert(r.Catalogues, r.OrganizationID, r.RepoID)
	return err
}
