package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/casbin/casbin/v2"
	fileadapter "github.com/casbin/casbin/v2/persist/file-adapter"
	"github.com/casbin/casbin/v2/util"
	"github.com/cvhariharan/flowctl/internal/core/models"
	"github.com/cvhariharan/flowctl/internal/repo"
	"github.com/google/uuid"
)

type rbacStore struct {
	repo.Store
	members  []repo.GetAllNamespaceMembersRow
	accesses []repo.GetAllPrefixAccessesRow
}

func (s rbacStore) GetAllNamespaceMembers(context.Context) ([]repo.GetAllNamespaceMembersRow, error) {
	return s.members, nil
}

func (s rbacStore) GetAllPrefixAccesses(context.Context) ([]repo.GetAllPrefixAccessesRow, error) {
	return s.accesses, nil
}

func (s rbacStore) GetUserByUUID(_ context.Context, id uuid.UUID) (repo.User, error) {
	return repo.User{Uuid: id, Role: repo.UserRoleType("user")}, nil
}

func (s rbacStore) GetUserGroups(context.Context, uuid.UUID) ([]repo.Group, error) {
	return nil, nil
}

func TestPrefixScopedFlowAndExecutionAccess(t *testing.T) {
	ns := uuid.New()
	operator, grantedOperator, user, reviewer := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	member := func(id uuid.UUID, role string) repo.GetAllNamespaceMembersRow {
		return repo.GetAllNamespaceMembersRow{SubjectUuid: id, SubjectType: "user", Role: role, NamespaceUuid: ns}
	}
	store := rbacStore{
		members: []repo.GetAllNamespaceMembersRow{
			member(operator, "operator"),
			member(grantedOperator, "operator"),
			member(user, "user"),
			member(reviewer, "reviewer"),
		},
		accesses: []repo.GetAllPrefixAccessesRow{
			{SubjectUuid: grantedOperator, SubjectType: "user", NamespaceUuid: ns, Prefix: "ops"},
		},
	}

	policyPath := filepath.Join(t.TempDir(), "policy.csv")
	if err := os.WriteFile(policyPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	enforcer, err := casbin.NewEnforcer(filepath.Join("..", "..", "configs", "rbac_model.conf"), fileadapter.NewAdapter(policyPath))
	if err != nil {
		t.Fatal(err)
	}
	enforcer.EnableAutoSave(false)
	enforcer.AddNamedDomainMatchingFunc("g", "keyMatch2", util.KeyMatch2)

	c := &Core{store: store, enforcer: enforcer}
	if err := c.InitializeRBACPolicies(); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	nsID := ns.String()

	tests := []struct {
		name        string
		subject     uuid.UUID
		prefix      string
		wantView    bool
		wantAll     bool
		wantGranted []string
	}{
		{"operator sees ungrouped flows", operator, "", true, false, nil},
		{"operator without grant cannot see group", operator, "ops", false, false, nil},
		{"operator with grant sees granted group", grantedOperator, "ops", true, false, []string{"ops"}},
		{"operator with grant cannot see other groups", grantedOperator, "billing", false, false, []string{"ops"}},
		{"user without grant cannot see group", user, "ops", false, false, nil},
		{"reviewer sees every group", reviewer, "billing", true, true, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.CheckPermission(ctx, tt.subject.String(), FlowDomain(nsID, tt.prefix), models.ResourceFlow, models.RBACActionView)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.wantView {
				t.Errorf("flow view = %v, want %v", got, tt.wantView)
			}

			prefixes, all, err := c.getUserPrefixAccess(ctx, tt.subject.String(), nsID)
			if err != nil {
				t.Fatal(err)
			}
			if all != tt.wantAll {
				t.Errorf("all prefixes = %v, want %v", all, tt.wantAll)
			}
			if len(prefixes) != len(tt.wantGranted) || (len(prefixes) > 0 && prefixes[0] != tt.wantGranted[0]) {
				t.Errorf("prefixes = %v, want %v", prefixes, tt.wantGranted)
			}
		})
	}
}
