package skills

import "fmt"

func DuplicateKey(projectID string, manifest SubmissionManifest) string {
	if manifest.LocalSkillID != "" && manifest.LocalRevisionHint != "" {
		return fmt.Sprintf("%s:%s:%s", projectID, manifest.LocalSkillID, manifest.LocalRevisionHint)
	}

	return fmt.Sprintf("%s:%s:%s:%s", projectID, manifest.SourceUser, manifest.SourceLocalPath, manifest.LocalRevisionHint)
}