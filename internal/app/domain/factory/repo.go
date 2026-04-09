package factory

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
)

type Repo struct{}

func (of Repo) NewRepo(
	id string,
	name string,
	url string,
	repoType string,
	filter string,
	orgId int64,
	authorization domain.Authorization,
) *domain.Repo {
	return &domain.Repo{
		ID:             id,
		Name:           name,
		URL:            url,
		RepoType:       repoType,
		Filter:         filter,
		OrganizationID: orgId,
		Authorization:  &authorization,
	}
}
