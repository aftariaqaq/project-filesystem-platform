package policy

import "path"

type ParentValues struct {
	Path            string
	ACL             []ACLRule
	EffectivePolicy NodePolicy
}

type MaterializedValues struct {
	Path            string
	ParentPath      string
	EntryType       string
	ACL             []ACLRule
	EffectivePolicy NodePolicy
}

func MaterializeChild(parent ParentValues, childName, entryType string) MaterializedValues {
	return MaterializedValues{
		Path:            path.Join(parent.Path, childName),
		ParentPath:      parent.Path,
		EntryType:       entryType,
		ACL:             append([]ACLRule(nil), parent.ACL...),
		EffectivePolicy: parent.EffectivePolicy,
	}
}