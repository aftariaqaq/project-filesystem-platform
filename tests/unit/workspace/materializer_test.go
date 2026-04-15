package workspace_test

import (
	"testing"

	workspacepolicy "github.com/minghao/project-filesystem-platform/internal/workspace/policy"
)

func TestCreatePathInheritsParentPolicy(t *testing.T) {
	parent := workspacepolicy.ParentValues{
		Path: "/workspace/设计",
		ACL: []workspacepolicy.ACLRule{
			{SubjectType: "role", Subject: "designer", Permissions: []string{"read", "write"}},
		},
		EffectivePolicy: workspacepolicy.NodePolicy{
			ContentType:   "mixed",
			SyncMode:      "manual",
			VersionPolicy: "snapshot",
			LockPolicy:    "advisory",
		},
	}

	child := workspacepolicy.MaterializeChild(parent, "补充材料", "directory")
	if child.EffectivePolicy.SyncMode != "manual" {
		t.Fatalf("expected inherited sync_mode=manual, got %s", child.EffectivePolicy.SyncMode)
	}
	if child.Path != "/workspace/设计/补充材料" {
		t.Fatalf("expected child path to be materialized, got %s", child.Path)
	}
	if len(child.ACL) != 1 {
		t.Fatalf("expected ACL to be inherited, got %d", len(child.ACL))
	}
}