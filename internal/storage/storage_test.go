package storage

import (
	"testing"

	iampb "google.golang.org/genproto/googleapis/iam/v1"
)

func TestSetIamPolicy(t *testing.T) {
	s := NewStorage()

	policy := &iampb.Policy{
		Version: 1,
		Bindings: []*iampb.Binding{
			{
				Role:    "roles/owner",
				Members: []string{"user:alice@example.com"},
			},
		},
	}

	result, err := s.SetIamPolicy("projects/test/secrets/secret1", policy)
	if err != nil {
		t.Fatalf("SetIamPolicy failed: %v", err)
	}

	if len(result.Bindings) != 1 {
		t.Errorf("Expected 1 binding, got %d", len(result.Bindings))
	}
}

func TestGetIamPolicy(t *testing.T) {
	s := NewStorage()

	policy := &iampb.Policy{
		Version: 1,
		Bindings: []*iampb.Binding{
			{
				Role:    "roles/viewer",
				Members: []string{"user:bob@example.com"},
			},
		},
	}

	_, err := s.SetIamPolicy("projects/test/secrets/secret1", policy)
	if err != nil {
		t.Fatalf("SetIamPolicy failed: %v", err)
	}

	result, err := s.GetIamPolicy("projects/test/secrets/secret1")
	if err != nil {
		t.Fatalf("GetIamPolicy failed: %v", err)
	}

	if len(result.Bindings) != 1 {
		t.Errorf("Expected 1 binding, got %d", len(result.Bindings))
	}

	if result.Bindings[0].Role != "roles/viewer" {
		t.Errorf("Expected role 'roles/viewer', got '%s'", result.Bindings[0].Role)
	}
}

func TestGetIamPolicyEmpty(t *testing.T) {
	s := NewStorage()

	policy, err := s.GetIamPolicy("projects/test/secrets/nonexistent")
	if err != nil {
		t.Fatalf("GetIamPolicy failed: %v", err)
	}

	if len(policy.Bindings) != 0 {
		t.Errorf("Expected empty bindings for nonexistent resource, got %d", len(policy.Bindings))
	}

	if policy.Version != 1 {
		t.Errorf("Expected version 1, got %d", policy.Version)
	}
}

func TestTestIamPermissions_SecretAccessor(t *testing.T) {
	s := NewStorage()

	policy := &iampb.Policy{
		Version: 1,
		Bindings: []*iampb.Binding{
			{
				Role:    "roles/secretmanager.secretAccessor",
				Members: []string{"serviceAccount:ci@test.iam.gserviceaccount.com"},
			},
		},
	}

	_, err := s.SetIamPolicy("projects/test/secrets/secret1", policy)
	if err != nil {
		t.Fatalf("SetIamPolicy failed: %v", err)
	}

	allowed, err := s.TestIamPermissions("projects/test/secrets/secret1", "serviceAccount:ci@test.iam.gserviceaccount.com", []string{
		"secretmanager.versions.access",
		"secretmanager.secrets.delete",
	}, false)
	if err != nil {
		t.Fatalf("TestIamPermissions failed: %v", err)
	}

	if len(allowed) != 1 {
		t.Errorf("Expected 1 allowed permission, got %d", len(allowed))
	}

	if allowed[0] != "secretmanager.versions.access" {
		t.Errorf("Expected 'secretmanager.versions.access', got '%s'", allowed[0])
	}
}

func TestTestIamPermissions_Owner(t *testing.T) {
	s := NewStorage()

	policy := &iampb.Policy{
		Version: 1,
		Bindings: []*iampb.Binding{
			{
				Role:    "roles/owner",
				Members: []string{"user:admin@example.com"},
			},
		},
	}

	_, err := s.SetIamPolicy("projects/test/secrets/secret1", policy)
	if err != nil {
		t.Fatalf("SetIamPolicy failed: %v", err)
	}

	allowed, err := s.TestIamPermissions("projects/test/secrets/secret1", "user:admin@example.com", []string{
		"secretmanager.versions.access",
		"secretmanager.secrets.delete",
		"cloudkms.cryptoKeyVersions.useToEncrypt",
	}, false)
	if err != nil {
		t.Fatalf("TestIamPermissions failed: %v", err)
	}

	if len(allowed) != 3 {
		t.Errorf("Expected 3 allowed permissions (owner has all), got %d: %v", len(allowed), allowed)
	}
}

func TestTestIamPermissions_NoPolicy(t *testing.T) {
	s := NewStorage()

	allowed, err := s.TestIamPermissions("projects/test/secrets/secret1", "", []string{
		"secretmanager.versions.access",
	}, false)
	if err != nil {
		t.Fatalf("TestIamPermissions failed: %v", err)
	}

	if len(allowed) != 0 {
		t.Errorf("Expected 0 allowed permissions (no policy set), got %d", len(allowed))
	}
}

func TestTestIamPermissions_KMS(t *testing.T) {
	s := NewStorage()

	policy := &iampb.Policy{
		Version: 1,
		Bindings: []*iampb.Binding{
			{
				Role:    "roles/cloudkms.cryptoKeyEncrypterDecrypter",
				Members: []string{"serviceAccount:app@test.iam.gserviceaccount.com"},
			},
		},
	}

	_, err := s.SetIamPolicy("projects/test/locations/global/keyRings/ring1/cryptoKeys/key1", policy)
	if err != nil {
		t.Fatalf("SetIamPolicy failed: %v", err)
	}

	allowed, err := s.TestIamPermissions("projects/test/locations/global/keyRings/ring1/cryptoKeys/key1", "serviceAccount:app@test.iam.gserviceaccount.com", []string{
		"cloudkms.cryptoKeyVersions.useToEncrypt",
		"cloudkms.cryptoKeyVersions.useToDecrypt",
		"cloudkms.cryptoKeyVersions.create",
	}, false)
	if err != nil {
		t.Fatalf("TestIamPermissions failed: %v", err)
	}

	if len(allowed) != 2 {
		t.Errorf("Expected 2 allowed permissions (encrypt, decrypt), got %d: %v", len(allowed), allowed)
	}
}

// TestBuiltInRoles_CloudKMS checks the built-in Cloud KMS roles against
// Google's definitions for the permissions the KMS emulator checks.
func TestBuiltInRoles_CloudKMS(t *testing.T) {
	all := []string{
		"cloudkms.keyRings.create", "cloudkms.keyRings.get", "cloudkms.keyRings.list",
		"cloudkms.cryptoKeys.create", "cloudkms.cryptoKeys.get", "cloudkms.cryptoKeys.list", "cloudkms.cryptoKeys.update",
		"cloudkms.cryptoKeyVersions.create", "cloudkms.cryptoKeyVersions.get", "cloudkms.cryptoKeyVersions.list",
		"cloudkms.cryptoKeyVersions.update", "cloudkms.cryptoKeyVersions.destroy", "cloudkms.cryptoKeyVersions.restore",
		"cloudkms.cryptoKeyVersions.useToEncrypt", "cloudkms.cryptoKeyVersions.useToDecrypt",
		"cloudkms.cryptoKeyVersions.useToSign", "cloudkms.cryptoKeyVersions.useToVerify",
		"cloudkms.cryptoKeyVersions.viewPublicKey", "cloudkms.cryptoKeyVersions.useToDecapsulate",
		"cloudkms.importJobs.create", "cloudkms.importJobs.get", "cloudkms.importJobs.list", "cloudkms.importJobs.useToImport",
		"cloudkms.locations.generateRandomBytes",
	}
	tests := []struct {
		role string
		want []string
	}{
		{"roles/cloudkms.admin", []string{
			"cloudkms.keyRings.create", "cloudkms.keyRings.get", "cloudkms.keyRings.list",
			"cloudkms.cryptoKeys.create", "cloudkms.cryptoKeys.get", "cloudkms.cryptoKeys.list", "cloudkms.cryptoKeys.update",
			"cloudkms.cryptoKeyVersions.create", "cloudkms.cryptoKeyVersions.get", "cloudkms.cryptoKeyVersions.list",
			"cloudkms.cryptoKeyVersions.update", "cloudkms.cryptoKeyVersions.destroy", "cloudkms.cryptoKeyVersions.restore",
			"cloudkms.importJobs.create", "cloudkms.importJobs.get", "cloudkms.importJobs.list", "cloudkms.importJobs.useToImport",
			"cloudkms.locations.generateRandomBytes",
		}},
		{"roles/cloudkms.cryptoKeyEncrypterDecrypter", []string{"cloudkms.cryptoKeyVersions.useToEncrypt", "cloudkms.cryptoKeyVersions.useToDecrypt"}},
		{"roles/cloudkms.cryptoKeyEncrypter", []string{"cloudkms.cryptoKeyVersions.useToEncrypt"}},
		{"roles/cloudkms.cryptoKeyDecrypter", []string{"cloudkms.cryptoKeyVersions.useToDecrypt"}},
		{"roles/cloudkms.signer", []string{"cloudkms.cryptoKeyVersions.useToSign"}},
		{"roles/cloudkms.signerVerifier", []string{"cloudkms.cryptoKeyVersions.useToSign", "cloudkms.cryptoKeyVersions.useToVerify", "cloudkms.cryptoKeyVersions.viewPublicKey"}},
		{"roles/cloudkms.verifier", []string{"cloudkms.cryptoKeyVersions.useToVerify", "cloudkms.cryptoKeyVersions.viewPublicKey"}},
		{"roles/cloudkms.publicKeyViewer", []string{"cloudkms.cryptoKeyVersions.viewPublicKey"}},
		{"roles/cloudkms.decapsulator", []string{"cloudkms.cryptoKeyVersions.useToDecapsulate", "cloudkms.cryptoKeyVersions.viewPublicKey"}},
		{"roles/cloudkms.importer", []string{"cloudkms.importJobs.create", "cloudkms.importJobs.get", "cloudkms.importJobs.list", "cloudkms.importJobs.useToImport"}},
		{"roles/cloudkms.cryptoOperator", []string{
			"cloudkms.cryptoKeyVersions.useToEncrypt", "cloudkms.cryptoKeyVersions.useToDecrypt",
			"cloudkms.cryptoKeyVersions.useToSign", "cloudkms.cryptoKeyVersions.useToVerify",
			"cloudkms.cryptoKeyVersions.viewPublicKey", "cloudkms.cryptoKeyVersions.useToDecapsulate",
			"cloudkms.locations.generateRandomBytes",
		}},
		{"roles/cloudkms.viewer", []string{
			"cloudkms.keyRings.get", "cloudkms.keyRings.list", "cloudkms.cryptoKeys.get", "cloudkms.cryptoKeys.list",
			"cloudkms.cryptoKeyVersions.get", "cloudkms.cryptoKeyVersions.list", "cloudkms.importJobs.get", "cloudkms.importJobs.list",
			"cloudkms.locations.generateRandomBytes",
		}},
	}
	const resource = "projects/test/locations/global/keyRings/ring/cryptoKeys/key"
	for _, tt := range tests {
		t.Run(tt.role, func(t *testing.T) {
			s := NewStorage()
			if _, err := s.SetIamPolicy("projects/test", &iampb.Policy{Bindings: []*iampb.Binding{{Role: tt.role, Members: []string{"user:u@example.com"}}}}); err != nil {
				t.Fatalf("SetIamPolicy: %v", err)
			}
			got, err := s.TestIamPermissions(resource, "user:u@example.com", all, false)
			if err != nil {
				t.Fatalf("TestIamPermissions: %v", err)
			}
			gotSet := map[string]bool{}
			for _, p := range got {
				gotSet[p] = true
			}
			wantSet := map[string]bool{}
			for _, p := range tt.want {
				wantSet[p] = true
			}
			for _, p := range all {
				if gotSet[p] != wantSet[p] {
					t.Errorf("%s: %s granted = %v, want %v", tt.role, p, gotSet[p], wantSet[p])
				}
			}
		})
	}
}
