package main

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestICO(t *testing.T) {
	img, err := encode(render(16, small, rounded))
	if err != nil {
		t.Fatal(err)
	}
	b := ico([]icon{{16, img}, {256, img}})
	if le.Uint16(b[2:]) != 1 || le.Uint16(b[4:]) != 2 {
		t.Fatalf("bad header % x", b[:6])
	}
	if b[6] != 16 || b[22] != 0 {
		t.Errorf("sizes = %d, %d; want 16 and 0 (256)", b[6], b[22])
	}
	offset := le.Uint32(b[6+12:])
	if _, err := png.Decode(bytes.NewReader(b[offset:])); err != nil {
		t.Errorf("first image: %v", err)
	}
}

func TestRenderCorners(t *testing.T) {
	if a := render(32, large, rounded).NRGBAAt(0, 0).A; a != 0 {
		t.Errorf("rounded corner alpha = %d, want 0", a)
	}
	if a := render(32, large, bleed).NRGBAAt(0, 0).A; a != 255 {
		t.Errorf("full-bleed corner alpha = %d, want 255", a)
	}
}

func TestSectionRelocations(t *testing.T) {
	res := []resource{{rtIcon, 1, []byte("one")}, {rtIcon, 2, []byte("two!")}, {rtVersion, 1, []byte("v")}}
	data, relocs := section(res)
	if len(relocs) != len(res) {
		t.Fatalf("got %d relocations, want %d", len(relocs), len(res))
	}
	for i, at := range relocs {
		offset, size := le.Uint32(data[at:]), le.Uint32(data[at+4:])
		if got := data[offset : offset+size]; !bytes.Equal(got, res[i].data) {
			t.Errorf("resource %d = %q, want %q", i, got, res[i].data)
		}
	}
}

// The committed assets must match the generator.
func TestCommittedResourceIsCurrent(t *testing.T) {
	committed, err := os.ReadFile("../../cmd/serverus/serverus.ico")
	if err != nil {
		t.Fatal(err)
	}
	var icons []icon
	for n := range int(le.Uint16(committed[4:])) {
		e := committed[6+16*n:]
		size, length, offset := int(e[0]), le.Uint32(e[8:]), le.Uint32(e[12:])
		if size == 0 {
			size = 256
		}
		icons = append(icons, icon{size, committed[offset : offset+length]})
	}
	syso, err := os.ReadFile("../../cmd/serverus/resource_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(syso, coff(resources(icons))) {
		t.Error("resource_windows_amd64.syso is stale: run go run ./scripts/genassets")
	}
}
