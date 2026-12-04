package erofs

import "testing"

func TestIsErofsMediaType(t *testing.T) {
	cases := map[string]bool{
		GenerateErofsMediaType(LZ4HCCompression): true,
		GenerateErofsMediaType(ZstdCompression):  true,
		ContainerdMediaTypeLayerErofs:            true,
		"application/vnd.squashfs.layer":         false,
		"application/vnd.erofs.layer.v2":         false,
	}
	for mt, want := range cases {
		if got := IsErofsMediaType(mt); got != want {
			t.Errorf("IsErofsMediaType(%q) = %v, want %v", mt, got, want)
		}
	}
}
