package repository

import (
	"encoding/json"
	"strings"

	"github.com/berrybytes/01cloud-helm-cd/internal/app/adapter/postgresql/model"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/factory"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/repository"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/valueobject"
	"github.com/jinzhu/gorm/dialects/postgres"
)

type Repo struct {
	repository.IRepo
	BaseRepo
}

func (r Repo) BulkInsert(charts []valueobject.Chart, orgId int64, repoId string) error {
	chartsModel := []*model.Chart{}
	for _, chart := range charts {
		keyword, err := json.Marshal(chart.Keywords)
		if err != nil {
			keyword = []byte("[]")
		}
		maintainers, err := json.Marshal(chart.Maintainers)
		if err != nil {
			maintainers = []byte("[]")
		}
		sources, err := json.Marshal(chart.Sources)
		if err != nil {
			sources = []byte("[]")
		}
		chartVersions := []*model.ChartVersion{}
		for _, version := range chart.ChartVersions {
			urls, err := json.Marshal(version.URLs)
			if err != nil {
				urls = []byte("[]")
			}

			chartVersions = append(chartVersions, &model.ChartVersion{
				Version:    version.Version,
				AppVersion: version.AppVersion,
				Digest:     version.Digest,
				URLs: postgres.Jsonb{
					RawMessage: json.RawMessage(urls),
				},
				Readme: version.Readme,
				Values: version.Values,
				Schema: version.Schema,
			})
		}
		chartsModel = append(chartsModel, &model.Chart{
			Name:           chart.Name,
			Category:       chart.Category,
			Description:    chart.Description,
			RepoID:         repoId,
			OrganizationID: orgId,
			Icon:           chart.Icon,
			Keywords: postgres.Jsonb{
				RawMessage: json.RawMessage(keyword),
			},
			Maintainers: postgres.Jsonb{
				RawMessage: json.RawMessage(maintainers),
			},
			Sources: postgres.Jsonb{
				RawMessage: json.RawMessage(sources),
			},
			ChartVersions: chartVersions,
		})
	}
	savedChartsModel := []*model.Chart{}
	err := r.DB.Where("organization_id=? and repo_id=?", orgId, repoId).Find(&savedChartsModel).Error
	if err != nil {
		return err
	}
	if len(savedChartsModel) > 0 {
		err = r.DB.Where("organization_id=? and repo_id=?", orgId, repoId).Delete(&model.Chart{}).Error
		if err != nil {
			return err
		}
	}
	err = r.DB.Model(&model.Chart{}).CreateInBatches(&chartsModel, len(chartsModel)).Error
	if err != nil {
		return err
	}
	return nil
}
func (r Repo) IsChartUrlExist(repo domain.Repo) (bool, error) {
	db := r.DB
	count := int64(0)
	err := db.Model(&model.Repo{}).Where("organization_id=? and url=?", repo.OrganizationID, repo.URL).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r Repo) IsRepoNameExist(repo domain.Repo) (bool, error) {
	db := r.DB
	count := int64(0)
	err := db.Model(&model.Repo{}).Where("organization_id=? and lower(name)=?", repo.OrganizationID, strings.ToLower(repo.Name)).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r Repo) Create(repo domain.Repo) (*domain.Repo, error) {
	auth, err := json.Marshal(repo.Authorization)
	if err != nil {
		return nil, err
	}
	data := &model.Repo{
		Name:           repo.Name,
		URL:            repo.URL,
		Filter:         repo.Filter,
		RepoType:       repo.RepoType,
		OrganizationId: repo.OrganizationID,
		Authorization: postgres.Jsonb{
			RawMessage: json.RawMessage(auth),
		},
	}
	err = r.DB.Model(&model.Repo{}).Create(&data).Error
	if err != nil {
		return nil, err
	}

	return &repo, nil
}

func (r Repo) GetAll(orgId int64) ([]*domain.Repo, error) {
	db := r.DB
	repo := []model.Repo{}

	result := db.Model(&model.Repo{}).Where(&model.Repo{OrganizationId: orgId}).Find(&repo)
	if result.Error != nil {
		return nil, result.Error
	}
	re := []*domain.Repo{}
	for _, repo := range repo {
		obj := factory.Repo{}
		var authorization domain.Authorization
		js, _ := repo.Authorization.RawMessage.MarshalJSON()
		_ = json.Unmarshal(js, &authorization)
		re = append(re, obj.NewRepo(
			repo.ID,
			repo.Name,
			repo.URL,
			repo.RepoType,
			repo.Filter,
			repo.OrganizationId,
			authorization,
		))
	}
	return re, nil
}

func (r Repo) Update(repo domain.Repo) (*domain.Repo, error) {
	auth, err := json.Marshal(repo.Authorization)
	if err != nil {
		return nil, err
	}
	data := &model.Repo{
		ID:             repo.ID,
		Name:           repo.Name,
		URL:            repo.URL,
		RepoType:       repo.RepoType,
		Filter:         repo.Filter,
		OrganizationId: repo.OrganizationID,
		Authorization: postgres.Jsonb{
			RawMessage: json.RawMessage(auth),
		},
	}
	err = r.DB.Model(&model.Repo{}).Where("id = ?", repo.ID).Updates(&data).Error
	if err != nil {
		return nil, err
	}
	return &repo, nil
}

func (r Repo) Delete(id string) error {
	result := r.DB.Where(&model.Repo{ID: id}).Delete(&model.Repo{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r Repo) Get(id string) (*domain.Repo, error) {
	db := r.DB
	var repo model.Repo
	result := db.Where(&model.Repo{ID: id}).Find(&repo)
	if result.Error != nil {
		return nil, result.Error
	}
	re := factory.Repo{}
	var authorization domain.Authorization
	js, _ := repo.Authorization.RawMessage.MarshalJSON()
	_ = json.Unmarshal(js, &authorization)
	return re.NewRepo(
		repo.ID,
		repo.Name,
		repo.URL,
		repo.RepoType,
		repo.Filter,
		repo.OrganizationId,
		authorization,
	), nil
}

func (r Repo) GetCharts(orgId int64, repoId string, query string, category string) ([]*domain.Chart, error) {
	db := r.DB
	charts := []model.Chart{}

	result := db.Model(&model.Chart{}).Preload("Repo").Where(&model.Chart{RepoID: repoId, Category: category, OrganizationID: orgId}).Where("name LIKE ?", "%"+query+"%").Find(&charts)
	if result.Error != nil {
		return nil, result.Error
	}
	re := []*domain.Chart{}
	for _, charts := range charts {
		obj := factory.Chart{}
		var keywords []string
		js, _ := charts.Keywords.RawMessage.MarshalJSON()
		_ = json.Unmarshal(js, &keywords)
		var sources []string
		jso, _ := charts.Keywords.RawMessage.MarshalJSON()
		_ = json.Unmarshal(jso, &sources)
		re = append(re, obj.NewChart(
			charts.ID,
			charts.Name,
			charts.Icon,
			charts.Description,
			charts.Category,
			sources,
			keywords,
			[]domain.ChartVersion{},
		))
	}
	return re, nil
}

func (r Repo) GetChartVersions(chartID string) ([]*domain.ChartVersion, error) {
	db := r.DB
	chartVersions := []model.ChartVersion{}

	result := db.Model(&model.ChartVersion{}).Where(&model.ChartVersion{ChartID: chartID}).Find(&chartVersions)
	if result.Error != nil {
		return nil, result.Error
	}
	re := []*domain.ChartVersion{}
	for _, chartVersion := range chartVersions {
		obj := factory.ChartVersion{}
		var urls []string
		js, _ := chartVersion.URLs.RawMessage.MarshalJSON()
		_ = json.Unmarshal(js, &urls)
		re = append(re, obj.NewChartVersion(
			chartVersion.ID,
			chartVersion.Version,
			chartVersion.AppVersion,
			chartVersion.Digest,
			urls,
			chartVersion.Readme,
			chartVersion.Values,
			chartVersion.Schema,
		))
	}
	return re, nil
}

func (r Repo) GetCategories() ([]string, error) {
	db := r.DB
	categories := []string{}
	result := db.Model(&model.Chart{}).Distinct("category").Find(&categories)
	if result.Error != nil {
		return nil, result.Error
	}

	return categories, nil
}
