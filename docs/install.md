# Install

## Requirements

- Windows 10 (1809+) or Windows 11.
- The **OpenSSH client** (`ssh.exe`, `ssh-keygen.exe`). It is installed by default on
  current Windows versions. Check with:

    ```powershell
    ssh -V
    ```

    If it is missing: *Settings → System → Optional features → Add a feature → OpenSSH Client*.

## Download

1. Go to the [latest release](https://github.com/surikata3k/sshm/releases/latest).
2. Download `sshm_<version>_windows_amd64.zip` (most PCs) or
   `sshm_<version>_windows_arm64.zip` (ARM devices such as Surface Pro X / Snapdragon laptops).
3. Extract `sshm.exe` to a folder in your `PATH`, for example:

    ```powershell
    New-Item -ItemType Directory -Force "$env:LOCALAPPDATA\Programs\sshm"
    Expand-Archive .\sshm_*_windows_amd64.zip "$env:LOCALAPPDATA\Programs\sshm" -Force
    [Environment]::SetEnvironmentVariable('Path', "$([Environment]::GetEnvironmentVariable('Path','User'));$env:LOCALAPPDATA\Programs\sshm", 'User')
    ```

4. Open a new terminal and run `sshm --version`.

!!! tip "Verify the download"
    Every release includes `checksums.txt` and a signed build provenance attestation.
    With the [GitHub CLI](https://cli.github.com/):

    ```powershell
    gh attestation verify .\sshm_1.0.0_windows_amd64.zip --repo surikata3k/sshm
    ```

## With Go

```powershell
go install github.com/surikata3k/sshm@latest
```

## Shell completion (PowerShell)

```powershell
sshm completion powershell | Out-String | Invoke-Expression
```

Add that line to your `$PROFILE` to enable it permanently. Host aliases are completed for
`connect`, `edit`, `show`, `rm` and `cp`.
