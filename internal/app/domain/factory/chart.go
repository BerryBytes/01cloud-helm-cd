package factory

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
)

type Chart struct{}

func (of Chart) NewChart(
	id string,
	name string,
	icon string,
	description string,
	category string,
	sources []string,
	keywords []string,
	chartVersions []domain.ChartVersion,
) *domain.Chart {
	return &domain.Chart{
		ID:            id,
		Name:          name,
		Icon:          icon,
		Description:   description,
		Category:      category,
		Sources:       sources,
		Keywords:      keywords,
		ChartVersions: chartVersions,
	}
}
