package apps

import (
	"net/url"
	"os"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

type Application struct {
	ID           string `json:"id"`
	Availability string `json:"availability"`
}

func IsValidUpstreamURL(target *url.URL) bool {
	return target != nil && target.Host != "" && (target.Scheme == "http" || target.Scheme == "https") && target.User == nil && target.RawQuery == "" && target.Fragment == ""
}

func SitesUpstreamConfigured() bool {
	target, err := url.Parse(os.Getenv("EXT_SITES_UPSTREAM_URL"))
	return err == nil && IsValidUpstreamURL(target)
}

func List(c *gin.Context) {
	sitesAvailability := "planned"
	if SitesUpstreamConfigured() {
		sitesAvailability = "preview"
	}
	common.ApiSuccess(c, []Application{
		{ID: "chat", Availability: "available"},
		{ID: "studio", Availability: "preview"},
		{ID: "sites", Availability: sitesAvailability},
	})
}

func StudioBootstrap(c *gin.Context) {
	common.ApiSuccess(c, gin.H{
		"user_id":  c.GetInt("id"),
		"username": c.GetString("username"),
	})
}

func SitesBootstrap(c *gin.Context) {
	user, err := model.GetUserCache(c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{
		"user_id":  user.Id,
		"username": user.Username,
		"group":    user.Group,
	})
}

func ChatBootstrap(c *gin.Context) {
	user, err := model.GetUserCache(c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	allowed := service.GetGroupsEnabledModels([]string{user.Group})
	if allowed == nil {
		allowed = []string{}
	}
	defaultModel := ""
	if len(allowed) > 0 {
		defaultModel = allowed[0]
	}
	common.ApiSuccess(c, gin.H{
		"user_id":       user.Id,
		"username":      user.Username,
		"default_model": defaultModel,
		"models":        allowed,
		"user": gin.H{
			"id":           user.Id,
			"username":     user.Username,
			"display_name": user.Username,
			"group":        user.Group,
		},
	})
}
