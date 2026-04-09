package service

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/berrybytes/01cloud-helm-cd/internal/app/application/service"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain/valueobject"
	"github.com/ghodss/yaml"
	"github.com/itchyny/gojq"
	"github.com/jinzhu/copier"
	"github.com/sirupsen/logrus"
	helmrepo "k8s.io/helm/pkg/repo"
)

const (
	defaultTimeoutSeconds = 10
	additionalCAFile      = "/usr/local/share/ca-certificates/ca.crt"
	numWorkers            = 10
)
const (
	readme = "readme"
	values = "values"
	schema = "schema"
)

type FilterRuleSpec struct {
	JQ        string            `json:"jq"`
	Variables map[string]string `json:"variables,omitempty"`
}

type httpClient interface {
	Do(req *http.Request) (*http.Response, error)
}
type SyncService struct {
	content []byte
	*valueobject.RepoInternal
	netClient httpClient
	filter    *FilterRuleSpec
}

func (h SyncService) NewInstance(d *domain.Repo) (service.ISync, error) {
	netClient, err := initNetClient("", true)
	if err != nil {
		fmt.Println(err)
	}
	ur, err := parseRepoURL(d.URL)
	if err != nil {
		return nil, err
	}
	authorizationHeader := getAuthorizationHeader(d.Authorization)
	repoBytes, err := fetchRepoIndex(ur.String(), authorizationHeader, netClient)
	if err != nil {
		return nil, err
	}

	return &SyncService{
		content: repoBytes,
		RepoInternal: &valueobject.RepoInternal{
			Namespace:           d.Name,
			Name:                d.Name,
			URL:                 ur.String(),
			AuthorizationHeader: authorizationHeader,
		},
		netClient: netClient,
		filter:    &FilterRuleSpec{JQ: d.Filter},
	}, nil
}

func getAuthorizationHeader(authorization *domain.Authorization) string {
	if authorization != nil {
		if authorization.Type == "Bearer" {
			return "Bearer " + authorization.Token
		}
	}
	return ""
}

func (h SyncService) Checksum() (string, error) {
	return getSha256(h.content)
}
func getSha256(src []byte) (string, error) {
	f := bytes.NewReader(src)
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func (h SyncService) Repo() *valueobject.RepoInternal {
	return h.RepoInternal
}

func (h SyncService) FilterIndex() {

}

func (h SyncService) Charts(fetchLatestOnly bool) ([]valueobject.Chart, error) {
	index, err := parseRepoIndex(h.content)
	if err != nil {
		return []valueobject.Chart{}, err
	}

	repo := &valueobject.Repo{
		Namespace: h.Namespace,
		Name:      h.Name,
		URL:       h.URL,
		Type:      h.Type,
	}
	charts := chartsFromIndex(index, repo, fetchLatestOnly)
	if len(charts) == 0 {
		return []valueobject.Chart{}, fmt.Errorf("no charts in repository index")
	}

	return h.filterCharts(charts)
}

func (h SyncService) filterCharts(charts []valueobject.Chart) ([]valueobject.Chart, error) {
	if h.filter == nil || h.filter.JQ == "" {
		result := []valueobject.Chart{}
		for _, chart := range charts {
			chart.ChartVersions = h.getChartVersions(chart)
			result = append(result, chart)
		}
		return result, nil
	}
	jqCode, vars, err := compileJQ(h.filter)
	logrus.Error(err)
	if err != nil {
		return nil, err
	}
	result := []valueobject.Chart{}
	for _, chart := range charts {
		// Convert the chart to a map[interface]{}
		chartBytes, err := json.Marshal(chart)
		if err != nil {
			return nil, fmt.Errorf("Unable to parse chart: %v", err)
		}
		chartInput := map[string]interface{}{}
		err = json.Unmarshal(chartBytes, &chartInput)
		if err != nil {
			return nil, fmt.Errorf("Unable to parse chart: %v", err)
		}
		logrus.Println(chart.Name + "\n\n\n")

		satisfied, err := satisfy(chartInput, jqCode, vars)
		logrus.Println(satisfied)
		if err != nil {
			logrus.Error(err)
			return nil, err
		}
		if satisfied {
			// All rules have been checked and matched

			chart.ChartVersions = h.getChartVersions(chart)
			result = append(result, chart)

		}
	}
	return result, nil
}

func (h SyncService) getChartVersions(chart valueobject.Chart) []valueobject.ChartVersion {
	chartVersions := []valueobject.ChartVersion{}
	for _, version := range chart.ChartVersions {
		response, err := h.FetchFiles(*chart.Repo, chart, version)
		if err == nil {
			version.Readme = response[readme]
			version.Schema = response[schema]
			version.Values = response[values]
			chartVersions = append(chartVersions, version)
		}
	}
	return chartVersions
}

func satisfy(chartInput map[string]interface{}, code *gojq.Code, vars []interface{}) (bool, error) {
	res, _ := code.Run(chartInput, vars...).Next()
	if err, ok := res.(error); ok {
		return false, fmt.Errorf("Unable to run jq: %v", err)
	}

	satisfied, ok := res.(bool)
	if !ok {
		return false, fmt.Errorf("Unable to convert jq result to boolean. Got: %v", res)
	}
	return satisfied, nil
}
func compileJQ(rule *FilterRuleSpec) (*gojq.Code, []interface{}, error) {
	query, err := gojq.Parse(rule.JQ)
	if err != nil {
		return nil, nil, fmt.Errorf("Unable to parse jq query: %v", err)
	}
	varNames := []string{}
	varValues := []interface{}{}
	for name, val := range rule.Variables {
		varNames = append(varNames, name)
		varValues = append(varValues, val)
	}
	code, err := gojq.Compile(
		query,
		gojq.WithVariables(varNames),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("Unable to compile jq: %v", err)
	}
	return code, varValues, nil
}

func chartsFromIndex(index *helmrepo.IndexFile, r *valueobject.Repo, shallow bool) []valueobject.Chart {
	var charts []valueobject.Chart
	for _, entry := range index.Entries {
		if entry[0].GetDeprecated() {
			//log.WithFields(log.Fields{"name": entry[0].GetName()}).Info("skipping deprecated chart")
			continue
		}
		charts = append(charts, newChart(entry, r, shallow))
	}
	sort.Slice(charts, func(i, j int) bool { return charts[i].ID < charts[j].ID })
	return charts
}

func newChart(entry helmrepo.ChartVersions, r *valueobject.Repo, shallow bool) valueobject.Chart {
	var c valueobject.Chart
	err := copier.Copy(&c, entry[0])
	if err != nil {
		logrus.Error(err)
	}
	if shallow {
		err = copier.Copy(&c.ChartVersions, []helmrepo.ChartVersion{*entry[0]})
	} else {
		err = copier.Copy(&c.ChartVersions, entry)
	}
	if err != nil {
		logrus.Error(err)
	}
	c.Repo = r
	c.Name = url.PathEscape(c.Name) // escaped chart name eg. foo/bar becomes foo%2Fbar
	c.ID = fmt.Sprintf("%s/%s", r.Name, c.Name)
	c.Category = entry[0].Annotations["category"]
	return c
}

func chartTarballURL(r *valueobject.Repo, cv valueobject.ChartVersion) string {
	source := cv.URLs[0]
	if _, err := parseRepoURL(source); err != nil {
		u, _ := url.Parse(r.URL)
		u.Path = path.Join(u.Path, source)
		return u.String()
	}
	return source
}

func (h SyncService) FetchFiles(repo valueobject.Repo, chart valueobject.Chart, cv valueobject.ChartVersion) (map[string]string, error) {
	chartTarballURL := chartTarballURL(&repo, cv)
	req, err := http.NewRequest("GET", chartTarballURL, nil)
	if err != nil {
		return nil, err
	}
	//req.Header.Set("User-Agent", userAgent())
	if len(repo.AuthorizationHeader) > 0 {
		req.Header.Set("Authorization", repo.AuthorizationHeader)
	}

	res, err := h.netClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	// We read the whole chart into memory, this should be okay since the chart
	// tarball needs to be small enough to fit into a GRPC call (Tiller
	// requirement)
	gzf, err := gzip.NewReader(res.Body)
	if err != nil {
		return nil, err
	}
	defer gzf.Close()

	tarf := tar.NewReader(gzf)

	decodedName, err := url.PathUnescape(chart.Name)
	if err != nil {
		logrus.Errorf("Cannot decode %s", chart.Name)
		return nil, err
	}

	// get last part of the name
	// ie., "foo/bar" should return "bar"
	fixedName := path.Base(decodedName)
	readmeFileName := fixedName + "/README.md"
	valuesFileName := fixedName + "/values.yaml"
	schemaFileName := fixedName + "/values.schema.json"
	filenames := map[string]string{
		values: valuesFileName,
		readme: readmeFileName,
		schema: schemaFileName,
	}

	files, err := extractFilesFromTarball(filenames, tarf)
	if err != nil {
		return nil, err
	}

	return map[string]string{
		values: files[values],
		readme: files[readme],
		schema: files[schema],
	}, nil
}

func extractFilesFromTarball(filenames map[string]string, tarf *tar.Reader) (map[string]string, error) {
	ret := make(map[string]string)
	for {
		header, err := tarf.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return ret, err
		}

		for id, f := range filenames {
			if strings.EqualFold(header.Name, f) {
				var b bytes.Buffer
				io.Copy(&b, tarf)
				ret[id] = string(b.Bytes())
				break
			}
		}
	}
	return ret, nil
}

func initNetClient(additionalCA string, skipTLS bool) (*http.Client, error) {
	// Get the SystemCertPool, continue with an empty pool on error
	caCertPool, _ := x509.SystemCertPool()
	if caCertPool == nil {
		caCertPool = x509.NewCertPool()
	}

	// If additionalCA exists, load it
	if _, err := os.Stat(additionalCA); !os.IsNotExist(err) {
		certs, err := ioutil.ReadFile(additionalCA)
		if err != nil {
			return nil, fmt.Errorf("Failed to append %s to RootCAs: %v", additionalCA, err)
		}

		// Append our cert to the system pool
		if ok := caCertPool.AppendCertsFromPEM(certs); !ok {
			return nil, fmt.Errorf("Failed to append %s to RootCAs", additionalCA)
		}
	}

	// Return Transport for testing purposes
	return &http.Client{
		Timeout: time.Second * defaultTimeoutSeconds,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: skipTLS,
				RootCAs:            caCertPool,
			},
			Proxy: http.ProxyFromEnvironment,
		},
	}, nil
}

func parseRepoURL(repoURL string) (*url.URL, error) {
	repoURL = strings.TrimSpace(repoURL)
	return url.ParseRequestURI(repoURL)
}

func fetchRepoIndex(url, authHeader string, cli httpClient) ([]byte, error) {
	indexURL, err := parseRepoURL(url)
	if err != nil {
		//log.WithFields(log.Fields{"url": url}).WithError(err).Error("failed to parse URL")
		return nil, err
	}
	indexURL.Path = path.Join(indexURL.Path, "index.yaml")
	return doReq(indexURL.String(), cli, map[string]string{"Authorization": authHeader})
}

func parseRepoIndex(body []byte) (*helmrepo.IndexFile, error) {
	var index helmrepo.IndexFile
	err := yaml.Unmarshal(body, &index)
	if err != nil {
		return nil, err
	}
	index.SortEntries()
	return &index, nil
}

func doReq(url string, cli httpClient, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	//req.Header.Set("User-Agent", userAgent())
	for header, content := range headers {
		req.Header.Set(header, content)
	}

	res, err := cli.Do(req)
	if res != nil {
		defer res.Body.Close()
	}
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		errC, err := ioutil.ReadAll(res.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read error content: %v", err)
		}
		return nil, fmt.Errorf("request failed: %v", string(errC))
	}

	return ioutil.ReadAll(res.Body)
}
