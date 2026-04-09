package domain

type ChartVersion struct {
	ID         string   `json:"id"`
	Version    string   `json:"version"`
	AppVersion string   `json:"app_version"`
	Digest     string   `json:"digest"`
	URLs       []string `json:"urls"`
	// The following three fields get set with the URL paths to the respective
	// chart files (as opposed to the similar fields on ChartFiles which
	// contain the actual content).
	Readme string `json:"readme" bson:"-"`
	Values string `json:"values" bson:"-"`
	Schema string `json:"schema" bson:"-"`
}
