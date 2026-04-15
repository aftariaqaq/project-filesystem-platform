package skills

type PackageInfo struct {
	Name     string `json:"name"`
	Checksum string `json:"checksum"`
	Size     int64  `json:"size"`
}

type CollectContext struct {
	ProjectID       string `json:"project_id"`
	SourceUser      string `json:"source_user"`
	SourceAgent     string `json:"source_agent"`
	SourceHost      string `json:"source_host"`
	SourceLocalPath string `json:"source_local_path"`
}

type SubmissionManifest struct {
	ManifestVersion    int    `json:"manifest_version"`
	SubmissionID       string `json:"submission_id,omitempty"`
	ProjectID          string `json:"project_id,omitempty"`
	LocalSkillID       string `json:"local_skill_id"`
	SkillName          string `json:"skill_name"`
	OriginType         string `json:"origin_type"`
	BaseSkillID        string `json:"base_skill_id,omitempty"`
	BaseReleaseVersion string `json:"base_release_version,omitempty"`
	LocalRevisionHint  string `json:"local_revision_hint"`
	PackageName        string `json:"package_name"`
	PackageChecksum    string `json:"package_checksum"`
	PackageSize        int64  `json:"package_size"`
	SourceUser         string `json:"source_user"`
	SourceAgent        string `json:"source_agent"`
	SourceHost         string `json:"source_host"`
	SourceLocalPath    string `json:"source_local_path"`
	Classification     string `json:"classification"`
}

func BuildManifest(origin SkillOrigin, ctx CollectContext, revision string, pkg PackageInfo) SubmissionManifest {
	return SubmissionManifest{
		ManifestVersion:    1,
		ProjectID:          ctx.ProjectID,
		LocalSkillID:       origin.LocalSkillID,
		SkillName:          origin.SkillName,
		OriginType:         origin.OriginType,
		BaseSkillID:        origin.BaseSkillID,
		BaseReleaseVersion: origin.BaseReleaseVersion,
		LocalRevisionHint:  revision,
		PackageName:        pkg.Name,
		PackageChecksum:    pkg.Checksum,
		PackageSize:        pkg.Size,
		SourceUser:         ctx.SourceUser,
		SourceAgent:        ctx.SourceAgent,
		SourceHost:         ctx.SourceHost,
		SourceLocalPath:    ctx.SourceLocalPath,
		Classification:     "new_skill_candidate",
	}
}