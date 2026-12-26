//go:build !windows

package server

// nativeFolderPicker is nil: there is no folder dialog outside Windows.
var nativeFolderPicker folderPicker
