package comm

import (
	"fmt"
	"sync"

	"github.com/gokins/gokins/thirdapi"
	"github.com/gokins/gokins/thirdapi/giteaapi"
	"github.com/gokins/gokins/thirdapi/giteeapi"
	"github.com/gokins/gokins/thirdapi/giteepremiumapi"
	"github.com/gokins/gokins/thirdapi/githubapi"
	"github.com/gokins/gokins/thirdapi/gitlabapi"
	"github.com/sirupsen/logrus"
)

var (
	apiClient *thirdapi.Client
	apiMu     sync.Mutex
)

// GetThirdApi returns a cached third-party API client for the given provider.
// It is safe for concurrent use. On the first call it creates the client and
// caches it; subsequent calls return the cached instance without re-checking
// the provider type.
//
// Known providers: "gitee", "github", "gitlab", "giteepremium", "gitea".
// Unknown provider strings default to a GitHub client and are logged at debug level.
func GetThirdApi(s string, host string) (*thirdapi.Client, error) {
	apiMu.Lock()
	defer apiMu.Unlock()
	if apiClient != nil {
		return apiClient, nil
	}
	var client *thirdapi.Client
	var err error
	switch s {
	case "gitee":
		client = giteeapi.NewDefault()
	case "github":
		client = githubapi.NewDefault()
	case "gitlab":
		client, err = gitlabapi.New(host + "/api/v4")
		if err != nil {
			return nil, fmt.Errorf("create gitlab client (host=%s): %w", host, err)
		}
	case "giteepremium":
		client, err = giteepremiumapi.New(host + "/api/v5")
		if err != nil {
			return nil, fmt.Errorf("create giteepremium client (host=%s): %w", host, err)
		}
	case "gitea":
		client, err = giteaapi.New(host + "/api/v1")
		if err != nil {
			return nil, fmt.Errorf("create gitea client (host=%s): %w", host, err)
		}
	default:
		logrus.Debug("GetThirdApi default : 'github' ")
		client = githubapi.NewDefault()
	}
	apiClient = client
	return apiClient, nil
}
