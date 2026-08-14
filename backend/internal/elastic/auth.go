package elastic

import "net/http"

type AuthType string

const (
	AuthBasic  AuthType = "basic"
	AuthAPIKey AuthType = "api_key"
	AuthBearer AuthType = "bearer"
)

type Auth struct {
	Type AuthType

	Username string
	Password string

	Token string
}

type authTransport struct {
	base http.RoundTripper
	auth Auth
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header = req.Header.Clone()

	switch t.auth.Type {
	case AuthBasic:
		req.SetBasicAuth(t.auth.Username, t.auth.Password)
	case AuthAPIKey:
		req.Header.Set("Authorization", "ApiKey "+t.auth.Token)
	case AuthBearer:
		req.Header.Set("Authorization", "Bearer "+t.auth.Token)
	}

	return t.base.RoundTrip(req)
}
