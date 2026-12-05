package installstep

import (
	"context"
	"slices"
	"testing"

	pb "github.com/opencharly/spec/proto"
)

// TestMetaDropsApkInstall pins the Android retirement's consumer side: the plugin must not
// advertise step:apk-install. It FAILS on the pre-retirement tree, where NewMeta listed the
// capability, and passes once it is gone — the regression that keeps the dead provider from
// being re-registered. It also asserts the rest of the registry survived, so the removal
// dropped one word rather than the provider set.
func TestMetaDropsApkInstall(t *testing.T) {
	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	var words []string
	for _, c := range caps.GetProvided() {
		if c.GetClass() != "step" {
			continue
		}
		words = append(words, c.GetWord())
	}
	if slices.Contains(words, "apk-install") {
		t.Fatalf("step:apk-install is advertised after the Android retirement (words: %v)", words)
	}
	for _, want := range []string{"file", "reboot", "system-packages", "builder", "local-pkg-install", "op", "oci-dispatch"} {
		if !slices.Contains(words, want) {
			t.Fatalf("step:%s is missing from the advertised capabilities (words: %v)", want, words)
		}
	}
}
