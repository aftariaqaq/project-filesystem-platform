package versioning

type ContentObject struct {
	ContentRef  string `json:"content_ref"`
	Checksum    string `json:"checksum"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
}

type CommitRequest struct {
	BaseSnapshotID string            `json:"base_snapshot_id"`
	Message        string            `json:"message"`
	AuthorUser     string            `json:"author_user"`
	AuthorAgent    string            `json:"author_agent"`
	Operations     []CommitOperation `json:"operations"`
}

type CommitOperation struct {
	Op                string `json:"op"`
	Path              string `json:"path"`
	ContentRef        string `json:"content_ref"`
	BaseFileVersionID string `json:"base_file_version_id"`
	LockToken         string `json:"lock_token"`
}

type CommitResult struct {
	ResultSnapshotID string `json:"result_snapshot_id"`
	ChangeSetID      string `json:"change_set_id"`
}

type ConflictError struct {
	ProjectID         string
	BaseSnapshotID    string
	CurrentSnapshotID string
	Message           string
}

func (e ConflictError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "conflict detected; commit rejected"
}

type LockRequiredError struct {
	Path string
}

func (e LockRequiredError) Error() string {
	return "lock required for path " + e.Path
}