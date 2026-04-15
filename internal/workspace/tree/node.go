package tree

import workspacepolicy "github.com/minghao/project-filesystem-platform/internal/workspace/policy"

type PathNode struct {
	Path            string
	ParentPath      string
	EntryType       string
	ACL             []workspacepolicy.ACLRule
	EffectivePolicy workspacepolicy.NodePolicy
}

type TemplateNode struct {
	Path     string
	Type     string
	ACL      []workspacepolicy.ACLRule
	Policies workspacepolicy.NodePolicy
	Children []TemplateNode
}