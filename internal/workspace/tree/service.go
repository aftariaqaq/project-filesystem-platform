package tree

import (
	"path"

	workspacepolicy "github.com/minghao/project-filesystem-platform/internal/workspace/policy"
)

type Service struct{}

func (Service) MaterializeTemplateNodes(defaults workspacepolicy.NodePolicy, nodes []TemplateNode) []PathNode {
	var result []PathNode
	for _, node := range nodes {
		result = append(result, materializeNode(defaults, node, "")...)
	}
	return result
}

func materializeNode(parentPolicy workspacepolicy.NodePolicy, node TemplateNode, parentPath string) []PathNode {
	current := PathNode{
		Path:            node.Path,
		ParentPath:      parentPathOrDir(parentPath, node.Path),
		EntryType:       node.Type,
		ACL:             append([]workspacepolicy.ACLRule(nil), node.ACL...),
		EffectivePolicy: workspacepolicy.Merge(parentPolicy, node.Policies),
	}

	result := []PathNode{current}
	for _, child := range node.Children {
		materialized := workspacepolicy.MaterializeChild(workspacepolicy.ParentValues{
			Path:            current.Path,
			ACL:             current.ACL,
			EffectivePolicy: current.EffectivePolicy,
		}, path.Base(child.Path), child.Type)
		if len(child.ACL) > 0 {
			materialized.ACL = append([]workspacepolicy.ACLRule(nil), child.ACL...)
		}

		childNode := TemplateNode{
			Path:     child.Path,
			Type:     materialized.EntryType,
			ACL:      materialized.ACL,
			Policies: workspacepolicy.Merge(materialized.EffectivePolicy, child.Policies),
			Children: child.Children,
		}

		result = append(result, materializeNode(current.EffectivePolicy, childNode, materialized.ParentPath)...)
	}

	return result
}

func parentPathOrDir(parentPath, currentPath string) string {
	if parentPath != "" {
		return parentPath
	}

	dir := path.Dir(currentPath)
	if dir == "." {
		return "/"
	}
	return dir
}