package setting

import "testing"

func TestGetTypedGroupRateLimitPrefersTokenAndKeepsLegacyFallback(t *testing.T) {
	old := ModelRequestRateLimitGroup
	defer func() { ModelRequestRateLimitGroup = old }()

	ModelRequestRateLimitGroup = map[string][2]int{
		"user:vip":  {10, 9},
		"token:vip": {20, 19},
		"legacy":    {30, 29},
	}

	total, success, key, found := GetTypedGroupRateLimit("vip", "vip")
	if !found || key != "token:vip" || total != 20 || success != 19 {
		t.Fatalf("token group should win, got total=%d success=%d key=%q found=%v", total, success, key, found)
	}

	total, success, key, found = GetTypedGroupRateLimit("missing", "vip")
	if !found || key != "user:vip" || total != 10 || success != 9 {
		t.Fatalf("user group should be selected, got total=%d success=%d key=%q found=%v", total, success, key, found)
	}

	total, success, key, found = GetTypedGroupRateLimit("legacy", "other")
	if !found || key != "legacy" || total != 30 || success != 29 {
		t.Fatalf("legacy group should remain supported, got total=%d success=%d key=%q found=%v", total, success, key, found)
	}
}
