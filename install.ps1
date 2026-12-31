# Installs David for the current user. No administrator rights needed.
#
#   irm https://raw.githubusercontent.com/ikerbrandao/David/main/install.ps1 | iex
#
# It downloads the latest release, checks its SHA-256 sum, puts david.exe in
# %LOCALAPPDATA%\Programs\David and adds that folder to your PATH. Then David
# downloads the programs it uses, so that everything is there when you open it.

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # the progress bar slows downloads down
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $pt = (Get-UICulture).TwoLetterISOLanguageName -eq 'pt'
    function Say($portuguese, $english) { if ($pt) { $portuguese } else { $english } }

    $cpu = $env:PROCESSOR_ARCHITEW6432
    if (-not $cpu) { $cpu = $env:PROCESSOR_ARCHITECTURE }
    switch ($cpu) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
        default { throw (Say "O David precisa de um Windows de 64 bits (este: $cpu)." "David needs 64-bit Windows (this is $cpu).") }
    }

    $source = $env:DAVID_MIRROR # used by the tests
    if (-not $source) { $source = 'https://github.com/ikerbrandao/David/releases/latest/download' }
    $file = "david-windows-$arch.zip"
    $target = Join-Path $env:LOCALAPPDATA 'Programs\David'
    $work = Join-Path ([IO.Path]::GetTempPath()) ('david-' + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $work | Out-Null

    try {
        Write-Host ''
        Write-Host ('  ' + (Say 'Baixando o David...' 'Downloading David...')) -ForegroundColor DarkYellow
        $zip = Join-Path $work $file
        $sums = Join-Path $work 'checksums.txt'
        try {
            Invoke-WebRequest "$source/$file" -OutFile $zip -UseBasicParsing
            Invoke-WebRequest "$source/checksums.txt" -OutFile $sums -UseBasicParsing
        } catch {
            throw ((Say 'O download falhou: ' 'The download failed: ') + $_.Exception.Message)
        }

        $line = Get-Content $sums | Where-Object { $_ -match ('\s\*?' + [regex]::Escape($file) + '$') } | Select-Object -First 1
        $want = if ($line) { ($line -split '\s+')[0] } else { '' }
        # Not with Get-FileHash and Expand-Archive: they fail in a Windows
        # PowerShell that got the module path of PowerShell 7 from its parent.
        $sha = [Security.Cryptography.SHA256]::Create()
        $got = [BitConverter]::ToString($sha.ComputeHash([IO.File]::ReadAllBytes($zip))) -replace '-', ''
        if ($got -ne $want) {
            throw (Say 'O arquivo baixado veio corrompido. Tente de novo.' 'The downloaded file is damaged. Try again.')
        }

        Add-Type -AssemblyName System.IO.Compression.FileSystem
        [IO.Compression.ZipFile]::ExtractToDirectory($zip, (Join-Path $work 'out'))
        New-Item -ItemType Directory -Path $target -Force | Out-Null
        $exe = Join-Path $target 'david.exe'
        Remove-Item "$exe.old" -Force -ErrorAction SilentlyContinue
        # A program that is running can be renamed but not replaced.
        if (Test-Path $exe) { Move-Item $exe "$exe.old" -Force }
        Copy-Item (Join-Path $work 'out\david.exe') $exe -Force
        Remove-Item "$exe.old" -Force -ErrorAction SilentlyContinue

        # Up to version 1.6 David was called Apolo and had a folder with that
        # name. Whoever is used to typing apolo can go on doing so.
        $before = Join-Path $env:LOCALAPPDATA 'Programs\Apolo'
        $alias = Join-Path $target 'apolo.exe'
        if ((Test-Path (Join-Path $before 'apolo.exe')) -or (Test-Path $alias)) {
            Remove-Item $alias, $before -Recurse -Force -ErrorAction SilentlyContinue
            New-Item -ItemType HardLink -Path $alias -Target $exe -ErrorAction SilentlyContinue | Out-Null
        }

        # Read and write PATH without expanding the variables other programs left in it.
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
        $path = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
        $folders = @($path.Trim(';') -split ';' | Where-Object { $_ -ne $before })
        if ($folders -notcontains $target) { $folders += $target }
        $fresh = ($folders -join ';').Trim(';')
        if ($fresh -ne $path) {
            $key.SetValue('Path', $fresh, 'ExpandString')
            # Setting any variable this way tells open windows that PATH changed.
            [Environment]::SetEnvironmentVariable('DAVID_INSTALLED', $null, 'User')
        }
        $key.Close()
        if (($env:Path -split ';') -notcontains $target) { $env:Path += ";$target" }

        & $exe --setup

        Write-Host ('  ' + (& $exe --version)) -ForegroundColor Yellow
        Write-Host ''
        Write-Host ('  ' + (Say 'Pronto. Digite: ' 'Done. Type: ')) -NoNewline
        Write-Host 'david' -ForegroundColor Yellow
        Write-Host ''
    } finally {
        Remove-Item $work -Recurse -Force -ErrorAction SilentlyContinue
    }
}
