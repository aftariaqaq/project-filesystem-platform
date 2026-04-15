package policy

type ACLRule struct {
	SubjectType string   `json:"subject_type"`
	Subject     string   `json:"subject"`
	Permissions []string `json:"permissions"`
}

type NodePolicy struct {
	ContentType   string `json:"content_type"`
	SyncMode      string `json:"sync_mode"`
	VersionPolicy string `json:"version_policy"`
	LockPolicy    string `json:"lock_policy"`
}

func Merge(defaults, override NodePolicy) NodePolicy {
	result := defaults
	if override.ContentType != "" {
		result.ContentType = override.ContentType
	}
	if override.SyncMode != "" {
		result.SyncMode = override.SyncMode
	}
	if override.VersionPolicy != "" {
		result.VersionPolicy = override.VersionPolicy
	}
	if override.LockPolicy != "" {
		result.LockPolicy = override.LockPolicy
	}
	return result
}