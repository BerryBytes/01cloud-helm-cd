package usecase

import (
	"github.com/berrybytes/01cloud-helm-cd/internal/app/application/service"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/valueobject"
)

type SyncArguments struct {
	Repo           domain.Repo
	SyncRepository service.ISync
}

func Sync(e SyncArguments) ([]valueobject.Chart, error) {
	sync, err := e.SyncRepository.NewInstance(&e.Repo)
	if err != nil {
		return nil, err
	}
	data, err := sync.Charts(true)
	if err != nil {
		return nil, err
	}

	return data, nil
}
