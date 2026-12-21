package storage

import (
	"testing"

	iampb "google.golang.org/genproto/googleapis/iam/v1" //nolint:staticcheck // Using standard genproto package
	expr "google.golang.org/genproto/googleapis/type/expr"
)

const (
	cbPermission = "secretmanager.versions.access"
	cbRole       = "roles/secretmanager.secretAccessor"
	cbMember     = "user:dev@example.com"
	cbProdOnly   = `resource.name.startsWith("projects/test/secrets/prod-")`
)

func cbCheck(t *testing.T, bindings []*iampb.Binding, resource, principal string) bool { //nolint:staticcheck // Using standard genproto package
	t.Helper()
	s := NewStorage()
	if _, err := s.SetIamPolicy("projects/test", &iampb.Policy{Version: 3, Bindings: bindings}); err != nil { //nolint:staticcheck // Using standard genproto package
		t.Fatalf("SetIamPolicy failed: %v", err)
	}
	allowed, err := s.TestIamPermissions(resource, principal, []string{cbPermission}, false)
	if err != nil {
		t.Fatalf("TestIamPermissions failed: %v", err)
	}
	return len(allowed) == 1
}

// A binding whose condition fails must not hide a later binding that grants the permission.
func TestConditionalBindingFailureDoesNotShadowLaterGrant(t *testing.T) {
	bindings := []*iampb.Binding{ //nolint:staticcheck // Using standard genproto package
		{Role: cbRole, Members: []string{cbMember}, Condition: &expr.Expr{Expression: cbProdOnly}},
		{Role: cbRole, Members: []string{cbMember}},
	}
	if !cbCheck(t, bindings, "projects/test/secrets/dev-key", cbMember) {
		t.Error("expected ALLOW: the unconditional binding grants access even though the first binding's condition fails")
	}
}

// The order of the bindings must not change the decision.
func TestConditionalBindingOrderDoesNotMatter(t *testing.T) {
	bindings := []*iampb.Binding{ //nolint:staticcheck // Using standard genproto package
		{Role: cbRole, Members: []string{cbMember}},
		{Role: cbRole, Members: []string{cbMember}, Condition: &expr.Expr{Expression: cbProdOnly}},
	}
	if !cbCheck(t, bindings, "projects/test/secrets/dev-key", cbMember) {
		t.Error("expected ALLOW with the unconditional binding listed first")
	}
}

// With no other grant, a failed condition still denies.
func TestConditionalBindingFailureStillDeniesWithoutOtherGrant(t *testing.T) {
	bindings := []*iampb.Binding{ //nolint:staticcheck // Using standard genproto package
		{Role: cbRole, Members: []string{cbMember}, Condition: &expr.Expr{Expression: cbProdOnly}},
	}
	if cbCheck(t, bindings, "projects/test/secrets/dev-key", cbMember) {
		t.Error("expected DENY: the only matching binding's condition fails")
	}
}

// A passing condition still allows.
func TestConditionalBindingPassingConditionAllows(t *testing.T) {
	bindings := []*iampb.Binding{ //nolint:staticcheck // Using standard genproto package
		{Role: cbRole, Members: []string{cbMember}, Condition: &expr.Expr{Expression: cbProdOnly}},
	}
	if !cbCheck(t, bindings, "projects/test/secrets/prod-key", cbMember) {
		t.Error("expected ALLOW: the condition holds for a prod- secret")
	}
}

// A failed condition on one binding falls through to a different, conditional binding that holds.
func TestConditionalBindingFallsThroughToSecondCondition(t *testing.T) {
	bindings := []*iampb.Binding{ //nolint:staticcheck // Using standard genproto package
		{Role: cbRole, Members: []string{cbMember}, Condition: &expr.Expr{Expression: cbProdOnly}},
		{Role: cbRole, Members: []string{cbMember}, Condition: &expr.Expr{Expression: `resource.name.startsWith("projects/test/secrets/dev-")`}},
	}
	if !cbCheck(t, bindings, "projects/test/secrets/dev-key", cbMember) {
		t.Error("expected ALLOW from the second binding's condition")
	}
}
