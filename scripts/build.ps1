#Requires -Version 5.1
[CmdletBinding()]
param(
    [string]$Version = "",
    [string]$Dist = "dist"
)

$ErrorActionPreference = "Stop"
$repoRoot = Join-Path $PSScriptRoot ".."
Set-Location -LiteralPath $repoRoot

if (-not $Version) {
    $Version = (Get-Content -LiteralPath (Join-Path $repoRoot "VERSION") -Raw).Trim()
}
$Version = $Version.Trim()
$Dist = $Dist.Trim()
if (-not $Dist) { $Dist = "dist" }

$ldflags = "-s -w -X main.version=$Version"

New-Item -ItemType Directory -Force -Path $Dist | Out-Null
Get-ChildItem -LiteralPath $Dist -File -Filter "abyss-echo_*" |
    Remove-Item -Force

$targets = Get-Content -LiteralPath (Join-Path $PSScriptRoot "targets.txt") |
    ForEach-Object { $_.Trim() } |
    Where-Object { $_ -and -not $_.StartsWith("#") } |
    ForEach-Object {
        $fields = $_ -split "\s+"
        $arm = ""
        if ($fields.Count -gt 2) { $arm = $fields[2] }
        [pscustomobject]@{ OS = $fields[0]; Arch = $fields[1]; Arm = $arm }
    }

Write-Host "Building abyss-echo ${Version}"
foreach ($target in $targets) {
    $ext = if ($target.OS -eq "windows") { ".exe" } else { "" }
    $name = "abyss-echo_${Version}_$($target.OS)_$($target.Arch)$ext"
    Write-Host ("  {0,-42} {1}/{2}" -f $name, $target.OS, $target.Arch)

    $env:CGO_ENABLED = "0"
    $env:GOOS = $target.OS
    $env:GOARCH = $target.Arch
    if ($target.Arm) {
        $env:GOARM = $target.Arm
    } else {
        Remove-Item Env:GOARM -ErrorAction SilentlyContinue
    }

    & go build -trimpath -ldflags $ldflags -o (Join-Path $Dist $name) .
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed for $name"
    }
}

Push-Location -LiteralPath $Dist
try {
    $lines = Get-ChildItem -File -Filter "abyss-echo_*" |
        Sort-Object Name |
        ForEach-Object {
            $hash = (Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
            "$hash  $($_.Name)"
        }
    Set-Content -LiteralPath "SHA256SUMS" -Value $lines -Encoding ascii
} finally {
    Pop-Location
}

Write-Host ""
Write-Host "Artifacts:"
Get-ChildItem -LiteralPath $Dist -File |
    Sort-Object Name |
    Format-Table Name, Length -AutoSize
