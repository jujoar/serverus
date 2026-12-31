package server

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// folderDialogType wraps the Explorer folder picker (IFileOpenDialog). COM
// calls go by vtable position, so the unused "_" methods must stay in order.
const folderDialogType = `$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;

public static class FolderPicker {
    [ComImport, Guid("DC1C5A9C-E88A-4DDE-A5A1-60F82A20AEF7")]
    class FileOpenDialog {}

    [ComImport, Guid("43826D1E-E718-42EE-BC55-A1E261C37BFE"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    interface IShellItem {
        void _BindToHandler();
        void _GetParent();
        void GetDisplayName(uint form, [MarshalAs(UnmanagedType.LPWStr)] out string name);
    }

    [ComImport, Guid("D57C7288-D4AD-4768-BE02-9D969532D960"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    interface IFileOpenDialog {
        [PreserveSig] int Show(IntPtr owner);
        void _SetFileTypes(); void _SetFileTypeIndex(); void _GetFileTypeIndex();
        void _Advise(); void _Unadvise();
        void SetOptions(uint options);
        void GetOptions(out uint options);
        void _SetDefaultFolder(); void _SetFolder(); void _GetFolder(); void _GetCurrentSelection();
        void _SetFileName(); void _GetFileName();
        void SetTitle([MarshalAs(UnmanagedType.LPWStr)] string title);
        void _SetOkButtonLabel(); void _SetFileNameLabel();
        void GetResult(out IShellItem item);
    }

    // Pick returns null if the user cancels.
    public static string Pick(IntPtr owner, string title) {
        var dialog = (IFileOpenDialog)new FileOpenDialog();
        uint options;
        dialog.GetOptions(out options);
        dialog.SetOptions(options | 0x20 | 0x40); // FOS_PICKFOLDERS | FOS_FORCEFILESYSTEM
        dialog.SetTitle(title);
        int result = dialog.Show(owner);
        if (result == unchecked((int)0x800704C7)) return null; // cancelled
        Marshal.ThrowExceptionForHR(result);
        IShellItem item;
        dialog.GetResult(out item);
        string path;
        item.GetDisplayName(0x80058000, out path); // SIGDN_FILESYSPATH
        return path;
    }
}
'@
`

// The invisible topmost owner keeps the dialog in front of the browser.
const folderDialogShow = `Add-Type -AssemblyName System.Windows.Forms
$owner = New-Object System.Windows.Forms.Form
$owner.TopMost = $true
$owner.ShowInTaskbar = $false
$owner.Opacity = 0
$owner.StartPosition = 'CenterScreen'
$owner.Show()
$owner.Activate()
[Console]::Out.Write([FolderPicker]::Pick($owner.Handle, 'Select the Clone Hero songs folder'))
$owner.Dispose()`

var nativeFolderPicker folderPicker = func(ctx context.Context) (string, error) {
	return runPowerShell(ctx, folderDialogType+folderDialogShow)
}

func runPowerShell(ctx context.Context, script string) (string, error) {
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-STA", "-Command", script)
	noConsole(cmd)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("folder dialog: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}
