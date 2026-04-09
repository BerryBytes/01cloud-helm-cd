package adapter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/berrybytes/01cloud-helm-cd/internal/app/adapter/repository"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/adapter/service"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/application/usecase"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	base            = repository.BaseRepo{}
	repoRepository  = repository.Repo{}
	chartRepository = repository.Chart{}
)

// Controller is a controller
type Controller struct {
}

// Router is routing settings
func Router() *gin.Engine {
	r := gin.Default()
	ctrl := Controller{}
	err := base.Initialize()

	if err != nil {
		panic("Unable to establish pg connection")
	}
	repoRepository.DB = base.DB
	chartRepository.DB = base.DB
	r.GET("/", ctrl.index)
	r.GET("/helm/repos", ctrl.getRepos)
	r.POST("/helm/repos", ctrl.createRepository)
	r.PUT("/helm/repos/:id", ctrl.updateRepository)
	r.DELETE("/helm/repos/:id", ctrl.deleteRepository)
	r.GET("/helm/repos/:id/sync", ctrl.sync)
	r.GET("/helm/charts", ctrl.getAllCharts)
	r.GET("/helm/chart/categories", ctrl.getChartCategory)
	r.GET("helm/chart/:id", ctrl.getChart)
	r.GET("helm/chart-version/:id", ctrl.getChartVersion)
	return r
}

func (ctrl Controller) index(c *gin.Context) {
	c.JSON(http.StatusOK, map[string]string{"Hello": "01cloud"})
}

func (ctrl Controller) createRepository(c *gin.Context) {
	body, err := c.GetRawData()
	if err != nil {
		fmt.Println("Error .....1")
		Error(c, http.StatusBadRequest, err)
		return
	}
	organizationId, err := strconv.ParseUint(c.GetHeader("x-org-id"), 10, 64)
	if err != nil {
		fmt.Println("Error .....2")
		Error(c, http.StatusBadRequest, err)
		return
	}
	uid, err := strconv.ParseUint(c.GetHeader("x-user-id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}

	repo := domain.Repo{}
	repo.OrganizationID = int64(organizationId)
	err = json.Unmarshal(body, &repo)
	if err != nil {
		fmt.Println("Error .....3")
		Error(c, http.StatusBadRequest, err)
	}
	args := usecase.RepositoryArgs{
		Repo:           repo,
		RepoRepository: repoRepository,
	}
	// This logic is responsible for checking repo Name
	status, err := usecase.IsRepoNameExist(args)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)
		return
	}
	if status {
		Error(c, http.StatusUnprocessableEntity, errors.New("repo name already exist"))
		return
	}

	// This logic is responsible for checking repo url
	status, err = usecase.IsChartUrlExists(args)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)
		return
	}
	if status {
		Error(c, http.StatusUnprocessableEntity, errors.New("repo url already exist"))
		return
	}
	repoData, err := usecase.CreateRepository(args)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)

		return
	}
	saveActivity(uid, organizationId, "create", args.Repo.Name)
	if !IsV2(c.Request) {
		c.JSON(http.StatusOK, repoData)
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Data:    repoData,
		Success: 1,
		Message: "Success",
	})
}

func (ctrl Controller) updateRepository(c *gin.Context) {
	body, err := c.GetRawData()
	id := c.Param("id")
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}
	organizationId, err := strconv.ParseUint(c.GetHeader("x-org-id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}
	uid, err := strconv.ParseUint(c.GetHeader("x-user-id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, err)

		return
	}
	repo := domain.Repo{}
	err = json.Unmarshal(body, &repo)
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}
	repo.OrganizationID = int64(organizationId)
	repo.ID = id
	args := usecase.RepositoryArgs{
		Repo:           repo,
		RepoRepository: repoRepository,
	}
	repoData, err := usecase.UpdateRepository(args)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)
		return
	}
	saveActivity(uid, organizationId, "update", repoData.Name)
	if !IsV2(c.Request) {
		c.JSON(http.StatusOK, repoData)
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Data:    repoData,
		Success: 1,
		Message: "Success",
	})
}

func (ctrl Controller) deleteRepository(c *gin.Context) {
	id := c.Param("id")
	organizationId, err := strconv.ParseUint(c.GetHeader("x-org-id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}
	uid, err := strconv.ParseUint(c.GetHeader("x-user-id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}

	args := usecase.RepositoryArgs{
		Repo:           domain.Repo{ID: id},
		RepoRepository: repoRepository,
	}
	repo, err := usecase.GetRepository(args)
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}
	err = usecase.DeleteRepository(args)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)
		return
	}
	saveActivity(uid, organizationId, "delete", repo.Name)
	if !IsV2(c.Request) {
		c.JSON(http.StatusNoContent, map[string]string{"message": "Repository deleted"})
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Success: 1,
		Message: "Success",
	})
}

func (ctrl Controller) getRepos(c *gin.Context) {
	organizationId, err := strconv.ParseUint(c.GetHeader("x-org-id"), 10, 64)
	if err != nil {
		fmt.Println("Error .....2")
		Error(c, http.StatusBadRequest, err)
		return
	}
	args := usecase.RepositoryArgs{
		Repo:           domain.Repo{OrganizationID: int64(organizationId)},
		RepoRepository: repoRepository,
	}
	repos, err := usecase.GetRepos(args)
	if err != nil {
		Error(c, 500, err)
		return
	}
	if !IsV2(c.Request) {
		c.JSON(http.StatusOK, repos)
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Data:    repos,
		Success: 1,
		Message: "Success",
	})
}

func (ctrl Controller) getChart(c *gin.Context) {
	organizationId, err := strconv.ParseUint(c.GetHeader("x-org-id"), 10, 64)
	if err != nil {
		fmt.Println("Error .....2")
		Error(c, http.StatusBadRequest, err)
		return
	}
	id := c.Param("id")

	args := usecase.ChartArgument{
		Chart:           domain.Chart{ID: id, OrganizationID: int64(organizationId)},
		ChartRepository: chartRepository,
	}
	repos, err := usecase.GetChart(args)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)
		return
	}
	if !IsV2(c.Request) {
		c.JSON(http.StatusOK, repos)
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Data:    repos,
		Success: 1,
		Message: "Success",
	})
}

func (ctrl Controller) getChartVersion(c *gin.Context) {
	organizationId, err := strconv.ParseUint(c.GetHeader("x-org-id"), 10, 64)
	if err != nil {
		fmt.Println("Error .....2")
		Error(c, http.StatusBadRequest, err)
		return
	}
	args := usecase.ChartVersionArgument{
		ChartVersion:    domain.ChartVersion{ID: c.Param("id")},
		OrganizationID:  int64(organizationId),
		ChartRepository: chartRepository,
	}
	repos, err := usecase.GetChartVersion(args)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)
		return
	}
	if !IsV2(c.Request) {
		c.JSON(http.StatusOK, repos)
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Data:    repos,
		Success: 1,
		Message: "Success",
	})
}

func (ctrl Controller) sync(c *gin.Context) {
	syncService := service.SyncService{}
	args := usecase.SyncArguments{
		SyncRepository: syncService,
	}
	repoArgs := usecase.RepositoryArgs{
		Repo: domain.Repo{
			ID: c.Param("id"),
		},
		RepoRepository: repoRepository,
	}
	organizationId, err := strconv.ParseUint(c.GetHeader("x-org-id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}
	repo, err := usecase.GetRepository(repoArgs)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "repository not found"})
		return
	}
	if repo.OrganizationID != int64(organizationId) {
		Error(c, http.StatusUnauthorized, errors.New("you are not authorized to perform this action"))
		return
	}
	go func() {
		//func() {
		args.Repo = *repo
		catalogues, err := usecase.Sync(args)
		if err != nil {
			logrus.Error(err)
			return
		}

		err = usecase.BulkInsert(usecase.BulkInsertArgs{
			Catalogues:     catalogues,
			RepoRepository: repoRepository,
			OrganizationID: int64(organizationId),
			RepoID:         repoArgs.Repo.ID})
		if err != nil {
			logrus.Error(err)
			return
		}
	}()
	if !IsV2(c.Request) {
		c.JSON(http.StatusOK, getSuccessMessage("Sync initiated"))
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Success: 1,
		Message: "Success",
	})
}

func (ctrl Controller) getAllCharts(c *gin.Context) {
	organizationId, err := strconv.ParseUint(c.GetHeader("x-org-id"), 10, 64)
	if err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}
	args := usecase.ChartArgs{
		RepoID:         c.Query("repo_id"),
		OrganizationID: int64(organizationId),
		Query:          c.Query("query"),
		Category:       c.Query("category"),
		RepoRepository: repoRepository,
	}
	catalogs, err := usecase.GetCharts(args)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)
		return
	}
	if !IsV2(c.Request) {
		c.JSON(http.StatusOK, catalogs)
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Data:    catalogs,
		Success: 1,
		Message: "Success",
	})
}

func (ctrl Controller) getChartCategory(c *gin.Context) {

	catalogs, err := usecase.GetCategories(repoRepository)
	if err != nil {
		Error(c, http.StatusInternalServerError, err)
		return
	}
	if !IsV2(c.Request) {
		c.JSON(http.StatusOK, catalogs)
		return
	}
	c.JSON(http.StatusOK, domain.Response{
		Data:    catalogs,
		Success: 1,
		Message: "Success",
	})
}

func getSuccessMessage(s string) interface{} {
	return map[string]string{"message": s}
}

// This function is responsible creating audit log for Chart ropo with operations like create,update and delete
func saveActivity(uid uint64, oid uint64, action string, name string) error {
	activity := map[string]interface{}{
		"user_id":         uid,
		"project_id":      0,
		"action":          action,
		"module":          "chart-repo",
		"organization_id": oid,
		"active":          true,
		"remarks":         name,
		"extras":          ""}
	json_data, err := json.Marshal(activity)
	if err != nil {
		return err
	}
	apiUrl := os.Getenv("API_URL") + "/activity/audit?token=" + os.Getenv("API_SECRET")
	_, err = http.Post(apiUrl, "application/json", bytes.NewBuffer(json_data))
	if err != nil {
		return err
	}
	return nil
}
func IsV2(r *http.Request) bool {
	apiVersion := r.Header.Get("X-API-VERSION")
	return apiVersion == "v2" || apiVersion == ""
}

func Error(c *gin.Context, statusCode int, err error) {
	c.JSON(statusCode, domain.Response{
		Message: err.Error(),
		Success: 0,
	})
}
