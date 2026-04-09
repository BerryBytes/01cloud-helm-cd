package domain

type Repo struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	URL            string         `json:"url"`
	RepoType       string         `json:"repo_type"`
	Filter         string         `json:"filter"`
	OrganizationID int64          `json:"organization_id"`
	Authorization  *Authorization `json:"authorization"`
}

type Authorization struct {
	Type  string            `json:"type"`
	Token string            `json:"token"`
	Data  map[string]string `json:"data"`
}

type Response struct {
	Success int         `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitemty"`
	Count   int         `json:"count,omitempty"`
	Page    int         `json:"page,omitempty"`
	Size    int         `json:"size,omitempty"`
}
