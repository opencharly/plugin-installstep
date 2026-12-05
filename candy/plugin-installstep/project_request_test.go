package installstep

import (
	"slices"
	"testing"

	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/spec"
)

// A check instance's render resolves the project with the charly-packaging node of the running
// charly's release beside its add_candy: refs (D-CHK-4), so the Generator built from the envelope
// finds the node; any other render resolves exactly its own refs.
func TestProjectRequestAddsTheRunningReleasesPackagingNode(t *testing.T) {
	origExe, origVer := kit.CurrentCharlyExecutable, kit.CharlyVersionOf
	t.Cleanup(func() { kit.CurrentCharlyExecutable, kit.CharlyVersionOf = origExe, origVer })
	kit.CurrentCharlyExecutable = func() (string, error) { return "/request-test/bin/charly", nil }
	kit.CharlyVersionOf = func(string) (string, error) { return "2026.339.1200", nil }

	own := []spec.ExtraCandyRef{{Ref: "@github.com/opencharly/layer-x:v1", Scope: spec.BoxScope("b")}}

	got, err := projectRequest("/p", true, own)
	if err != nil {
		t.Fatalf("projectRequest: %v", err)
	}
	want := append(slices.Clone(own), spec.ExtraCandyRef{Ref: "@github.com/opencharly/charly/packaging:v2026.339.1200"})
	if got.Dir != "/p" || !slices.Equal(got.ExtraCandyRefs, want) {
		t.Errorf("check-instance request = %+v, want dir /p and refs %v", got, want)
	}

	plain, err := projectRequest("/p", false, own)
	if err != nil || plain.Dir != "/p" || !slices.Equal(plain.ExtraCandyRefs, own) {
		t.Errorf("operator request = %+v (err %v), want dir /p and its own refs %v", plain, err, own)
	}
}

// A check instance whose running release cannot be read has no packaging node to install the
// build under test from, so the render stops instead of resolving without it.
func TestProjectRequestFailsWithoutTheRunningRelease(t *testing.T) {
	origExe := kit.CurrentCharlyExecutable
	t.Cleanup(func() { kit.CurrentCharlyExecutable = origExe })
	kit.CurrentCharlyExecutable = func() (string, error) { return "", nil }

	if _, err := projectRequest("/p", true, nil); err == nil {
		t.Error("projectRequest with no running release = nil error, want one")
	}
}
