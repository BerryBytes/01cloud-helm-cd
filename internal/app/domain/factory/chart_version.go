package factory

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
)

type ChartVersion struct{}

func (of ChartVersion) NewChartVersion(
	id string,
	version string,
	appVersion string,
	digest string,
	URLs []string,
	readme string,
	values string,
	schema string,
) *domain.ChartVersion {
	return &domain.ChartVersion{
		id,
		version,
		appVersion,
		digest,
		URLs,
		readme,
		values,
		schema,
	}
}
