; Included by installer.iss.

[Code]
var
  // Native checkboxes shown in place of TasksList, whose owner-drawn boxes are
  // clipped at high display scaling. TasksList still holds the selection, in
  // the order of [Tasks].
  TaskBoxes: array[0..1] of TNewCheckBox;
  // The files are in place, so [Run] does the relaunch.
  Updated: Boolean;

// Serverus updates itself by running this setup silently, passing each of its
// flags as /SERVERUSARG=<flag>. See internal/updater.
function RelaunchParams(Param: String): String;
var
  I: Integer;
  Arg: String;
begin
  Result := '';
  for I := 1 to ParamCount do
  begin
    Arg := ParamStr(I);
    if CompareText(Copy(Arg, 1, 13), '/SERVERUSARG=') = 0 then
      Result := Result + AddQuotes(Copy(Arg, 14, Length(Arg))) + ' ';
  end;
end;

function RelaunchRequested: Boolean;
begin
  Result := RelaunchParams('') <> '';
end;

procedure TaskBoxClick(Sender: TObject);
var
  I: Integer;
begin
  for I := 0 to 1 do
    WizardForm.TasksList.Checked[I] := TaskBoxes[I].Checked;
end;

procedure InitializeWizard;
var
  I: Integer;
begin
  WizardForm.TasksList.Visible := False;
  for I := 0 to 1 do
  begin
    TaskBoxes[I] := TNewCheckBox.Create(WizardForm);
    TaskBoxes[I].Parent := WizardForm.SelectTasksPage;
    TaskBoxes[I].Left := WizardForm.SelectTasksLabel.Left;
    TaskBoxes[I].Top := WizardForm.SelectTasksLabel.Top +
      WizardForm.SelectTasksLabel.Height + ScaleY(16) + I * ScaleY(36);
    TaskBoxes[I].Width := WizardForm.SelectTasksPage.Width - TaskBoxes[I].Left;
    TaskBoxes[I].Height := ScaleY(24);
    TaskBoxes[I].Anchors := [akLeft, akTop, akRight];
  end;
end;

// The list is filled just before its page shows, with the /TASKS= or previous
// install's selection already applied.
procedure CurPageChanged(CurPageID: Integer);
var
  I: Integer;
begin
  if CurPageID <> wpSelectTasks then
    exit;
  for I := 0 to 1 do
  begin
    TaskBoxes[I].OnClick := nil; // setting Checked must not write back half-read state
    TaskBoxes[I].Caption := WizardForm.TasksList.ItemCaption[I];
    TaskBoxes[I].Checked := WizardForm.TasksList.Checked[I];
  end;
  for I := 0 to 1 do
    TaskBoxes[I].OnClick := @TaskBoxClick;
end;

function NextButtonClick(CurPageID: Integer): Boolean;
begin
  // Silent installs click Next too, with checkboxes nobody filled in: writing
  // them back would untick the tasks chosen last time.
  if (CurPageID = wpSelectTasks) and not WizardSilent then
    TaskBoxClick(nil);
  Result := True;
end;

// Stops the installed copy only, never a portable Serverus.exe elsewhere.
procedure StopServerus;
var
  Path: String;
  Window: HWND;
  Code, Tries: Integer;
begin
  Path := ExpandConstant('{app}\Serverus.exe');
  // Asks first, so it shuts down cleanly and removes its tray icon. Its hidden
  // window is named after the exe.
  Window := FindWindowByWindowName(Path);
  if Window <> 0 then
  begin
    PostMessage(Window, $0010, 0, 0); // WM_CLOSE
    Tries := 0;
    while (FindWindowByWindowName(Path) <> 0) and (Tries < 150) do
    begin
      Sleep(100);
      Tries := Tries + 1;
    end;
  end;
  // Forces whatever is left, such as another account's copy.
  StringChangeEx(Path, '''', '''''', True);
  Exec(ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe'),
    '-NoProfile -NonInteractive -Command "$p = Get-Process Serverus -ErrorAction SilentlyContinue | ' +
    'Where-Object Path -eq ''' + Path + '''; if ($p) { $p | Wait-Process -Timeout 2 -ErrorAction SilentlyContinue; ' +
    '$p | Where-Object { -not $_.HasExited } | Stop-Process -Force -PassThru | Wait-Process -Timeout 10 }"',
    '', SW_HIDE, ewWaitUntilTerminated, Code);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  // In case Restart Manager could not close it.
  if CurStep = ssInstall then
    StopServerus;
  if CurStep = ssPostInstall then
    Updated := True;
end;

// An update that fails after closing Serverus must not leave it stopped.
procedure DeinitializeSetup;
var
  Path: String;
  Code: Integer;
begin
  if Updated or not RelaunchRequested then
    exit;
  try
    Path := ExpandConstant('{app}\Serverus.exe');
    if (FindWindowByWindowName(Path) = 0) and FileExists(Path) then
      ExecAsOriginalUser(Path, RelaunchParams(''), ExtractFileDir(Path), SW_SHOWNORMAL, ewNoWait, Code);
  except
    // {app} is unknown if setup ended before choosing it, and nothing closed.
    Log(GetExceptionMessage);
  end;
end;

// Closes what still holds a window's profile locked: a browser left open by
// --app or --kiosk, or a WebView2 process of Serverus's own window that has not
// ended yet. Only processes running on that profile are stopped.
procedure CloseAppWindow(Profile: String);
var
  Code: Integer;
begin
  StringChangeEx(Profile, '''', '''''', True);
  Exec(ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe'),
    '-NoProfile -NonInteractive -Command "$ids = @(Get-CimInstance Win32_Process | Where-Object { ' +
    '$_.Name -in ''msedge.exe'', ''chrome.exe'', ''brave.exe'', ''msedgewebview2.exe'' -and $_.CommandLine -and ' +
    '$_.CommandLine.Contains(''' + Profile + ''') } | ForEach-Object ProcessId); ' +
    'if ($ids) { Stop-Process -Id $ids -Force -ErrorAction SilentlyContinue; ' +
    'Wait-Process -Id $ids -Timeout 10 -ErrorAction SilentlyContinue }"',
    '', SW_HIDE, ewWaitUntilTerminated, Code);
end;

// The login of a window: Serverus's own, or a browser's.
procedure RemoveProfile(Profile: String);
begin
  if DirExists(Profile) then
  begin
    CloseAppWindow(Profile);
    DelTree(Profile, True, True, True);
  end;
end;

// Removes only what Serverus creates, so anything else (songs included) stays.
procedure RemoveUserData;
var
  Dir: String;
begin
  Dir := ExpandConstant('{%LOCALAPPDATA}\Serverus');
  DeleteFile(Dir + '\config.json');
  DeleteFile(Dir + '\serverus.db');
  DeleteFile(Dir + '\serverus.db-wal');
  DeleteFile(Dir + '\serverus.db-shm');
  DelTree(Dir + '\serverus.log*', False, True, False);
  RemoveProfile(Dir + '\webview2');
  RemoveProfile(Dir + '\browser-profile');
  RemoveDir(Dir);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    StopServerus;
  // Keeps the data by default, including on silent uninstalls.
  if (CurUninstallStep = usPostUninstall) and
    DirExists(ExpandConstant('{%LOCALAPPDATA}\Serverus')) then
    if SuppressibleTaskDialogMsgBox(CustomMessage('KeepDataInstruction'),
      CustomMessage('KeepDataText'), mbConfirmation, MB_YESNO, [
      CustomMessage('KeepDataButton'), CustomMessage('DeleteDataButton')],
      0, IDYES) = IDNO then
      RemoveUserData;
end;
