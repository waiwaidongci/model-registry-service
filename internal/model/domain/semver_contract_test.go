package domain

import "testing"

func TestSemVerErrorWrapping(t *testing.T) {
	if _, err := ParseSemVer("not-a-version"); err == nil {
		t.Fatal("expected error")
	}
}

func TestEmptySemVerRejected(t *testing.T) {
	if _, err := ParseSemVer(""); err == nil {
		t.Fatal("empty semantic version accepted")
	}
}

func TestNextPatchClearsPrerelease(t *testing.T) {
	got, err := NextPatch("1.2.3-alpha")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.2.4" {
		t.Fatalf("NextPatch = %q", got)
	}
}

func TestContractValidationDuplicateFeature(t *testing.T) {
	c := Contract{Features: []Feature{{Name: "accuracy", Type: "float"}, {Name: "accuracy", Type: "float"}}}
	if err := ValidateContract(c); err == nil {
		t.Fatal("duplicate feature accepted")
	}
}

func TestHashContractDoesNotPolluteInput(t *testing.T) {
	features := []Feature{{Name: "b"}, {Name: "a"}}
	_ = HashContract(Contract{Features: features})
	if features[0].Name != "b" || features[1].Name != "a" {
		t.Fatalf("features polluted: %#v", features)
	}
}
