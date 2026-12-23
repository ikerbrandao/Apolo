# Installs Apolo for the current user. No administrator rights needed.
#
#   irm https://raw.githubusercontent.com/ikerbrandao/Apolo/main/install.ps1 | iex
#
# It downloads the latest release, checks its SHA-256 sum, puts apolo.exe in
# %LOCALAPPDATA%\Programs\Apolo and adds that folder to your PATH. Then Apolo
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
        default { throw (Say "O Apolo precisa de um Windows de 64 bits (este: $cpu)." "Apolo needs 64-bit Windows (this is $cpu).") }
    }

    $source = $env:APOLO_MIRROR # used by the tests
    if (-not $source) { $source = 'https://github.com/ikerbrandao/Apolo/releases/latest/download' }
    $file = "apolo-windows-$arch.zip"
    $target = Join-Path $env:LOCALAPPDATA 'Programs\Apolo'
    $work = Join-Path ([IO.Path]::GetTempPath()) ('apolo-' + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $work | Out-Null

    try {
        Write-Host ''
        Write-Host ('  ' + (Say 'Baixando o Apolo...' 'Downloading Apolo...')) -ForegroundColor DarkYellow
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
        $exe = Join-Path $target 'apolo.exe'
        Remove-Item "$exe.old" -Force -ErrorAction SilentlyContinue
        # A program that is running can be renamed but not replaced.
        if (Test-Path $exe) { Move-Item $exe "$exe.old" -Force }
        Copy-Item (Join-Path $work 'out\apolo.exe') $exe -Force
        Remove-Item "$exe.old" -Force -ErrorAction SilentlyContinue

        # Read and write PATH without expanding the variables other programs left in it.
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
        $path = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
        if (($path -split ';') -notcontains $target) {
            $key.SetValue('Path', (($path.TrimEnd(';') + ';' + $target).TrimStart(';')), 'ExpandString')
            # Setting any variable this way tells open windows that PATH changed.
            [Environment]::SetEnvironmentVariable('APOLO_INSTALLED', $null, 'User')
        }
        $key.Close()
        if (($env:Path -split ';') -notcontains $target) { $env:Path += ";$target" }

        # Versions up to v1.3.0 do this when they are opened.
        if ((& $exe --help) -match '--setup') { & $exe --setup }

        Write-Host ('  ' + (& $exe --version)) -ForegroundColor Yellow
        Write-Host ''
        Write-Host ('  ' + (Say 'Pronto. Digite: ' 'Done. Type: ')) -NoNewline
        Write-Host 'apolo' -ForegroundColor Yellow
        Write-Host ''
    } finally {
        Remove-Item $work -Recurse -Force -ErrorAction SilentlyContinue
    }
}
