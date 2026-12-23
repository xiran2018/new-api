package controller

import (
	"net/http"
	"sort"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

func GetGroups(c *gin.Context) {
	groupNames := make([]string, 0)
	for groupName := range ratio_setting.GetGroupRatioCopy() {
		groupNames = append(groupNames, groupName)
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    groupNames,
	})
}

// GetRateLimitGroupOptions returns the distinct groups that can be selected by
// the administrator when creating a model request rate-limit rule. User and
// token groups intentionally remain separate even when they have the same
// display name.
func GetRateLimitGroupOptions(c *gin.Context) {
	userGroups := make([]string, 0)
	tokenGroups := make([]string, 0)
	type groupRow struct {
		Group string `gorm:"column:group"`
	}
	var userRows []groupRow
	var tokenRows []groupRow

	groupColumn := clause.Column{Name: "group"}
	// Database values supplement the configured groups. If a deployment is
	// still starting up, or an older schema cannot be queried, configured
	// groups are still returned so the administrator never gets an empty
	// selector solely because this optional discovery query failed.
	if model.DB != nil {
		_ = model.DB.Model(&model.User{}).
			Select(groupColumn).
			Where(clause.Neq{Column: groupColumn, Value: ""}).
			Distinct(groupColumn).
			Find(&userRows).Error
		_ = model.DB.Model(&model.Token{}).
			Select(groupColumn).
			Where(clause.Neq{Column: groupColumn, Value: ""}).
			Distinct(groupColumn).
			Find(&tokenRows).Error
	}
	for _, row := range userRows {
		userGroups = append(userGroups, row.Group)
	}
	for _, row := range tokenRows {
		tokenGroups = append(tokenGroups, row.Group)
	}

	// Include configured billing groups as choices. This keeps the selector
	// useful on a fresh installation before any user/token has been created in
	// a non-default group.
	for groupName := range ratio_setting.GetGroupRatioCopy() {
		if groupName != "" {
			userGroups = append(userGroups, groupName)
			tokenGroups = append(tokenGroups, groupName)
		}
	}
	for groupName := range setting.GetUserUsableGroupsCopy() {
		if groupName != "" {
			userGroups = append(userGroups, groupName)
			tokenGroups = append(tokenGroups, groupName)
		}
	}

	userGroups = uniqueSortedStrings(userGroups)
	tokenGroups = uniqueSortedStrings(tokenGroups)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"user_groups":  userGroups,
			"token_groups": tokenGroups,
		},
	})
}

func uniqueSortedStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func GetUserGroups(c *gin.Context) {
	usableGroups := make(map[string]map[string]any)
	userGroup := ""
	// /api/user/groups is public, so anonymous requests have no user id and use the public groups
	if userId := c.GetInt("id"); userId > 0 {
		userGroup, _ = model.GetUserGroup(userId, false)
	}
	userUsableGroups := service.GetUserUsableGroups(userGroup)
	for groupName, _ := range ratio_setting.GetGroupRatioCopy() {
		// UserUsableGroups contains the groups that the user can use
		if desc, ok := userUsableGroups[groupName]; ok {
			usableGroups[groupName] = map[string]any{
				"ratio": service.GetUserGroupRatio(userGroup, groupName),
				"desc":  desc,
			}
		}
	}
	if _, ok := userUsableGroups["auto"]; ok {
		usableGroups["auto"] = map[string]any{
			"ratio": "auto",
			"desc":  setting.GetUsableGroupDescription("auto"),
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    usableGroups,
	})
}
