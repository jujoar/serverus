package main

import (
	"os"
	"testing"
)

func TestBMP(t *testing.T) {
	b := bmp(gradient(55, 58)) // an odd width, so rows are padded
	if string(b[:2]) != "BM" || le.Uint32(b[2:]) != uint32(len(b)) || len(b) != 54+168*58 {
		t.Fatalf("bad header or size %d", len(b))
	}
	if le.Uint32(b[18:]) != 55 || le.Uint32(b[22:]) != 58 || le.Uint16(b[28:]) != 24 {
		t.Errorf("bad dimensions % x", b[18:30])
	}
}

func TestSocialPreview(t *testing.T) {
	img, err := socialPreview()
	if err != nil {
		t.Fatal(err)
	}
	if img.Rect.Dx() != 1280 || img.Rect.Dy() != 640 {
		t.Errorf("size = %v", img.Rect)
	}
}

func TestCommittedWizardImagesAreCurrent(t *testing.T) {
	for name, want := range wizardImages() {
		got, err := os.ReadFile("../../" + name)
		if err != nil || string(got) != string(want) {
			t.Errorf("%s is stale: run go run ./scripts/genassets (%v)", name, err)
		}
	}
}
