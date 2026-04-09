package repository

import (
	"encoding/json"

	"github.com/berrybytes/01cloud-helm-cd/internal/app/adapter/postgresql/model"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/factory"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/repository"
)

type Chart struct {
	repository.IChart
	BaseRepo
}

func (r Chart) Create(repo domain.Chart) (*domain.Chart, error) {

	data := &model.Chart{
		Name: repo.Name,
	}
	err := r.DB.Model(&model.Chart{}).Create(&data).Error
	if err != nil {
		return nil, err
	}

	return &repo, nil
}

func (r Chart) GetAll(orgId int64) ([]*domain.Chart, error) {
	db := r.DB
	charts := []model.Chart{}

	result := db.Model(&model.Chart{}).Where(&model.Chart{OrganizationID: orgId}).Find(&charts)
	if result.Error != nil {
		return nil, result.Error
	}
	re := []*domain.Chart{}
	for _, chart := range charts {
		obj := factory.Chart{}
		var keywords []string
		js, _ := chart.Keywords.RawMessage.MarshalJSON()
		_ = json.Unmarshal(js, &keywords)
		var sources []string
		jso, _ := chart.Keywords.RawMessage.MarshalJSON()
		_ = json.Unmarshal(jso, &sources)
		re = append(re, obj.NewChart(
			chart.ID,
			chart.Name,
			chart.Icon,
			chart.Description,
			chart.Category,
			sources,
			keywords,
			[]domain.ChartVersion{},
		))
	}
	return re, nil
}

func (r Chart) Update(repo domain.Chart) (*domain.Chart, error) {

	data := &model.Chart{
		ID:   repo.ID,
		Name: repo.Name,
	}
	err := r.DB.Model(&model.Chart{}).Where("id = ?", repo.ID).Updates(&data).Error
	if err != nil {
		return nil, err
	}
	return &repo, nil
}

func (r Chart) Delete(id string) error {
	result := r.DB.Where(&model.Chart{ID: id}).Delete(&model.Chart{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r Chart) Get(id string) (*domain.Chart, error) {
	db := r.DB
	var chart model.Chart
	result := db.Where(&model.Chart{ID: id}).Preload("ChartVersions").Find(&chart)
	if result.Error != nil {
		return nil, result.Error
	}
	re := factory.Chart{}
	var keywords []string
	js, _ := chart.Keywords.RawMessage.MarshalJSON()
	_ = json.Unmarshal(js, &keywords)
	var sources []string
	jso, _ := chart.Keywords.RawMessage.MarshalJSON()
	_ = json.Unmarshal(jso, &sources)
	chartVersions := []domain.ChartVersion{}
	cv := factory.ChartVersion{}
	for _, chartVersion := range chart.ChartVersions {
		var urls []string
		js, _ := chartVersion.URLs.RawMessage.MarshalJSON()
		_ = json.Unmarshal(js, &urls)
		chartVersions = append(chartVersions, *cv.NewChartVersion(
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

	return re.NewChart(
		chart.ID,
		chart.Name,
		chart.Icon,
		chart.Description,
		chart.Category,
		sources,
		keywords,
		chartVersions,
	), nil
}

func (r Chart) GetChartVersion(id string) (*domain.ChartVersion, error) {
	db := r.DB
	var chartVersion model.ChartVersion
	err := db.Where(&model.ChartVersion{ID: id}).Find(&chartVersion).Error
	if err != nil {
		return nil, err
	}
	re := factory.ChartVersion{}
	var urls []string
	js, _ := chartVersion.URLs.RawMessage.MarshalJSON()
	_ = json.Unmarshal(js, &urls)
	return re.NewChartVersion(
		chartVersion.ID,
		chartVersion.Version,
		chartVersion.AppVersion,
		chartVersion.Digest,
		urls,
		chartVersion.Readme,
		chartVersion.Values,
		chartVersion.Schema,
	), nil
}
