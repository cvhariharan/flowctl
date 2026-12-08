package models

type APITokenAccess string

const (
	APITokenAccessReadOnly  APITokenAccess = "read_only"
	APITokenAccessReadWrite APITokenAccess = "read_write"
)

func (a APITokenAccess) Valid() bool {
	return a == APITokenAccessReadOnly || a == APITokenAccessReadWrite
}

type APIToken struct {
	UUID       string         `json:"uuid"`
	Label      string         `json:"label"`
	Access     APITokenAccess `json:"access"`
	LastUsedAt string         `json:"last_used_at,omitempty"`
	CreatedAt  string         `json:"created_at"`
}

type APITokenCreated struct {
	APIToken
	Token string `json:"token"`
}

type APITokenAuth struct {
	User   UserInfo
	Access APITokenAccess
}
