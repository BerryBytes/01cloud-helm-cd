package usecase

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/repository"
)

type ChartArgument struct {
	Chart           domain.Chart
	OrganizationID  int64
	ChartRepository repository.IChart
}
type ChartVersionArgument struct {
	ChartVersion    domain.ChartVersion
	OrganizationID  int64
	ChartRepository repository.IChart
}

func CreateChart(r ChartArgument) (*domain.Chart, error) {
	data, err := r.ChartRepository.Create(r.Chart)
	return data, err
}

func UpdateChart(r ChartArgument) (*domain.Chart, error) {
	data, err := r.ChartRepository.Update(r.Chart)
	return data, err
}

func DeleteChart(r ChartArgument) error {
	err := r.ChartRepository.Delete(r.Chart.ID)
	return err
}

func GetChart(r ChartArgument) (*domain.Chart, error) {
	data, err := r.ChartRepository.Get(r.Chart.ID)
	return data, err
}

func GetChartVersion(r ChartVersionArgument) (*domain.ChartVersion, error) {
	data, err := r.ChartRepository.GetChartVersion(r.ChartVersion.ID)
	return data, err
}
