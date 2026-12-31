// Command genassets writes the Serverus icons, the Windows resource object, the
// installer's wizard images and the GitHub social preview.
// Run it from the repository root: go run ./scripts/genassets
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"maps"
	"os"
	"path/filepath"
)

var version = [4]uint16{1, 2, 0, 0}

var versionStrings = [][2]string{
	{"CompanyName", "JuJoAr Labs"},
	{"FileDescription", "Serverus"},
	{"FileVersion", "1.2.0"},
	{"InternalName", "Serverus"},
	{"LegalCopyright", "Copyright (c) 2026 JuJoAr Labs"},
	{"OriginalFilename", "Serverus.exe"},
	{"ProductName", "Serverus"},
	{"ProductVersion", "1.2.0"},
}

type icon struct {
	size int
	png  []byte
}

func encode(img image.Image) ([]byte, error) {
	var b bytes.Buffer
	err := png.Encode(&b, img)
	return b.Bytes(), err
}

// iconEntry is the part that ICONDIRENTRY and GRPICONDIRENTRY share.
func iconEntry(b []byte, i icon) []byte {
	side := byte(i.size) // 256 is stored as 0
	b = append(b, side, side, 0, 0)
	b = le.AppendUint16(b, 1)  // planes
	b = le.AppendUint16(b, 32) // bits per pixel
	return le.AppendUint32(b, uint32(len(i.png)))
}

func iconDir(n int) []byte {
	return le.AppendUint16([]byte{0, 0, 1, 0}, uint16(n))
}

// ico builds a .ico file with PNG-compressed images.
func ico(icons []icon) []byte {
	b := iconDir(len(icons))
	offset := 6 + 16*len(icons)
	for _, i := range icons {
		b = le.AppendUint32(iconEntry(b, i), uint32(offset))
		offset += len(i.png)
	}
	for _, i := range icons {
		b = append(b, i.png...)
	}
	return b
}

// resources lists the icons, their group and the version block for the exe.
func resources(icons []icon) []resource {
	var res []resource
	group := iconDir(len(icons))
	for n, i := range icons {
		id := uint32(n + 1)
		res = append(res, resource{rtIcon, id, i.png})
		group = le.AppendUint16(iconEntry(group, i), uint16(id))
	}
	return append(res, resource{rtGroupIcon, 1, group},
		resource{rtVersion, 1, versionInfo(version, versionStrings)})
}

func generate() error {
	var icons []icon
	for _, size := range []int{16, 32, 48, 256} {
		l := large
		if size < 64 {
			l = small
		}
		data, err := encode(render(size, l, rounded))
		if err != nil {
			return err
		}
		icons = append(icons, icon{size, data})
	}
	files := map[string][]byte{
		"web/public/icon.svg":                      svg(),
		"cmd/serverus/serverus.ico":                ico(icons),
		"cmd/serverus/resource_windows_amd64.syso": coff(resources(icons)),
	}
	for name, p := range map[string]struct {
		size  int
		style style
	}{
		"apple-touch-icon.png": {180, bleed},
		"icon-192.png":         {192, rounded},
		"icon-512.png":         {512, bleed}, // the maskable icon in the manifest
	} {
		data, err := encode(render(p.size, large, p.style))
		if err != nil {
			return err
		}
		files["web/public/"+name] = data
	}
	maps.Copy(files, wizardImages())
	preview, err := socialPreview()
	if err != nil {
		return err
	}
	if files["docs/social-preview.png"], err = encode(preview); err != nil {
		return err
	}
	for name, data := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.FromSlash(name)), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.FromSlash(name), data, 0o644); err != nil {
			return err
		}
		fmt.Printf("wrote %s (%d bytes)\n", name, len(data))
	}
	return nil
}

func main() {
	if err := generate(); err != nil {
		fmt.Fprintf(os.Stderr, "genassets: %v\n", err)
		os.Exit(1)
	}
}
