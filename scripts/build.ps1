#Requires -Version 5.1
[CmdletBinding()]
param(
    [string]$Version = "1.0.0",
    [string]$Dist = "dist"
)

$ErrorActionPreference = "Stop"
$Version = $Version.Trim()
$Dist = $Dist.Trim()
if (-not $Dist) { $Dist = "dist" }
Set-Location -LiteralPath (Join-Path $PSScriptRoot "..")

$ldflags = "-s -w -X main.version=$Version"

New-Item -ItemType Directory -Force -Path $Dist | Out-Null
Get-ChildItem -LiteralPath $Dist -File -Filter "abyss-echo_*" |
    Remove-Item -Force

$targets = @(
    [pscustomobject]@{ OS = "linux";   Arch = "amd64"; Arm = ""  },
    [pscustomobject]@{ OS = "linux";   Arch = "arm64"; Arm = ""  },
    [pscustomobject]@{ OS = "linux";   Arch = "arm";   Arm = "7" },
    [pscustomobject]@{ OS = "darwin";  Arch = "amd64"; Arm = ""  },
    [pscustomobject]@{ OS = "darwin";  Arch = "arm64"; Arm = ""  },
    [pscustomobject]@{ OS = "windows"; Arch = "amd64"; Arm = ""  },
    [pscustomobject]@{ OS = "windows"; Arch = "arm64"; Arm = ""  }
)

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
