package window

import "syscall"

// Interface IDs from WebView2.h and WebView2EnvironmentOptions.h.
var (
	iidUnknown = syscall.GUID{Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}

	iidEnvironmentOptions = guid(0x2fde08a8, 0x1e9a, 0x4766, 0x8c0595a9ceb9d1c5)
	iidController2        = guid(0xc979903e, 0xd4ca, 0x4228, 0x92eb47ee3fa96eab)

	iidEnvironmentDone = guid(0x4e8a3389, 0xc9d8, 0x4bd2, 0xb6b5124fee6cc14d)
	iidControllerDone  = guid(0x6c4819f3, 0xc9b7, 0x4260, 0x8127c9f5bde7f68c)
	iidScriptDone      = guid(0xb99369f3, 0x9b11, 0x47b5, 0xbc6f8e7895fcea17)
	iidMessage         = guid(0x57213f19, 0x00e6, 0x49fa, 0x8e07898ea01ecbd2)
	iidNewWindow       = guid(0xd4c185fe, 0xc81c, 0x4989, 0x97af2d3fa7ab5651)
	iidNavigation      = guid(0x9adbe429, 0xf36d, 0x432b, 0x9ddcf8881fbd76e3)
	iidAccelerator     = guid(0xb29c7e28, 0xfa79, 0x41a8, 0x8e4465811c76dcb2)
	iidProcessFailed   = guid(0x79e0aea4, 0x990b, 0x42d9, 0xaa1d0fcc2e5bc7f1)
)

// guid takes the last two groups as one number.
func guid(a uint32, b, c uint16, rest uint64) syscall.GUID {
	g := syscall.GUID{Data1: a, Data2: b, Data3: c}
	for i := range g.Data4 {
		g.Data4[i] = byte(rest >> (8 * (7 - i)))
	}
	return g
}
