package setting

import (
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/QuantumNous/new-api/common"
)

// maxRateLimitDurationSeconds is the largest window the count cap is computed
// against (24h). Token-bucket capacity is count*duration; this keeps that
// product inside int64 when the window is at most a day.
const maxRateLimitDurationSeconds = 24 * 60 * 60

// maxModelRequestRateLimitCount is math.MaxInt64 / maxRateLimitDurationSeconds.
// It is the largest count that cannot overflow int64(count)*duration for a
// window of at most 24 hours.
const maxModelRequestRateLimitCount int64 = math.MaxInt64 / maxRateLimitDurationSeconds

var ModelRequestRateLimitEnabled = false
var ModelRequestRateLimitDurationMinutes = 1
var ModelRequestRateLimitCount = 0
var ModelRequestRateLimitSuccessCount = 1000
var ModelRequestRateLimitGroup = map[string][2]int{}
var ModelRequestRateLimitMutex sync.RWMutex

const (
	RateLimitGroupTypeUser  = "user"
	RateLimitGroupTypeToken = "token"
)

// NamespacedRateLimitGroup returns the persisted key used by the rate-limit
// configuration for a user or token group.  The namespace is important because
// both kinds of groups may legitimately have the same name.
func NamespacedRateLimitGroup(groupType, group string) string {
	group = strings.TrimSpace(group)
	if group == "" {
		return ""
	}
	if groupType != RateLimitGroupTypeUser && groupType != RateLimitGroupTypeToken {
		return group
	}
	return groupType + ":" + group
}

func SplitNamespacedRateLimitGroup(key string) (groupType, group string, namespaced bool) {
	key = strings.TrimSpace(key)
	for _, candidate := range []string{RateLimitGroupTypeUser, RateLimitGroupTypeToken} {
		prefix := candidate + ":"
		if strings.HasPrefix(key, prefix) && len(key) > len(prefix) {
			return candidate, strings.TrimPrefix(key, prefix), true
		}
	}
	return "", key, false
}

func ModelRequestRateLimitGroup2JSONString() string {
	ModelRequestRateLimitMutex.RLock()
	defer ModelRequestRateLimitMutex.RUnlock()

	jsonBytes, err := common.Marshal(ModelRequestRateLimitGroup)
	if err != nil {
		common.SysLog(common.LogText("error marshalling model ratio: %s", err.Error()))
	}
	return string(jsonBytes)
}

func UpdateModelRequestRateLimitGroupByJSONString(jsonStr string) error {
	ModelRequestRateLimitMutex.Lock()
	defer ModelRequestRateLimitMutex.Unlock()

	ModelRequestRateLimitGroup = make(map[string][2]int)
	return common.Unmarshal([]byte(jsonStr), &ModelRequestRateLimitGroup)
}

func GetGroupRateLimit(group string) (totalCount, successCount int, found bool) {
	ModelRequestRateLimitMutex.RLock()
	defer ModelRequestRateLimitMutex.RUnlock()

	if ModelRequestRateLimitGroup == nil {
		return 0, 0, false
	}

	limits, found := ModelRequestRateLimitGroup[group]
	if !found {
		return 0, 0, false
	}
	return limits[0], limits[1], true
}

// GetTypedGroupRateLimit resolves a token group before a user group.  A bare
// key is retained as a final fallback for configurations created before typed
// group selection was introduced.
func GetTypedGroupRateLimit(tokenGroup, userGroup string) (totalCount, successCount int, matchedKey string, found bool) {
	ModelRequestRateLimitMutex.RLock()
	defer ModelRequestRateLimitMutex.RUnlock()

	if ModelRequestRateLimitGroup == nil {
		return 0, 0, "", false
	}
	candidates := []string{
		NamespacedRateLimitGroup(RateLimitGroupTypeToken, tokenGroup),
		NamespacedRateLimitGroup(RateLimitGroupTypeUser, userGroup),
	}
	// Keep old configurations working. Token-group precedence remains the same
	// as the historical implementation when both names are equal.
	if strings.TrimSpace(tokenGroup) != "" {
		candidates = append(candidates, strings.TrimSpace(tokenGroup))
	}
	if strings.TrimSpace(userGroup) != "" && strings.TrimSpace(userGroup) != strings.TrimSpace(tokenGroup) {
		candidates = append(candidates, strings.TrimSpace(userGroup))
	}
	for _, key := range candidates {
		if key == "" {
			continue
		}
		if limits, ok := ModelRequestRateLimitGroup[key]; ok {
			return limits[0], limits[1], key, true
		}
	}
	return 0, 0, "", false
}

func CheckModelRequestRateLimitGroup(jsonStr string) error {
	checkModelRequestRateLimitGroup := make(map[string][2]int)
	err := common.Unmarshal([]byte(jsonStr), &checkModelRequestRateLimitGroup)
	if err != nil {
		return err
	}
	for group, limits := range checkModelRequestRateLimitGroup {
		if limits[0] < 0 || limits[1] < 1 {
			return fmt.Errorf("group %s has negative rate limit values: [%d, %d]", group, limits[0], limits[1])
		}
		if int64(limits[0]) > maxModelRequestRateLimitCount || int64(limits[1]) > maxModelRequestRateLimitCount {
			return fmt.Errorf("group %s [%d, %d] exceeds max rate limit %d", group, limits[0], limits[1], maxModelRequestRateLimitCount)
		}
	}

	return nil
}
