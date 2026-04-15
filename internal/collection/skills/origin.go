package skills

import "encoding/json"

type SkillOrigin struct {
	LocalSkillID       string `json:"local_skill_id"`
	SkillName          string `json:"skill_name"`
	OriginType         string `json:"origin_type"`
	BaseSkillID        string `json:"base_skill_id,omitempty"`
	BaseReleaseVersion string `json:"base_release_version,omitempty"`
}

func ParseOrigin(raw []byte) (SkillOrigin, error) {
	var origin SkillOrigin
	err := json.Unmarshal(raw, &origin)
	return origin, err
}