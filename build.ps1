[CmdletBinding()]
param(
    [string]$Version = "dev",
    [string[]]$Targets = @(
        "windows/amd64",
        "windows/386",
        "windows/arm64",
        "linux/amd64",
        "linux/386",
        "linux/arm64",
        "darwin/amd64",
        "darwin/arm64"
    )
)

$ErrorActionPreference = "Stop"

if ($Version -notmatch '^[A-Za-z0-9][A-Za-z0-9._+-]*$') {
    throw "Invalid version '$Version'. Use letters, numbers, dots, underscores, plus signs, or hyphens."
}
if ($Targets.Count -eq 0) {
    throw "Provide at least one GOOS/GOARCH target."
}

$root = $PSScriptRoot
$releaseDir = Join-Path (Join-Path $root "dist") $Version
$staging = Join-Path $releaseDir ".staging"

foreach ($file in @("main.go", "README.md", "LICENSE")) {
    if (-not (Test-Path (Join-Path $root $file) -PathType Leaf)) {
        throw "$file not found in the repository root."
    }
}

if (Test-Path $staging) {
    Remove-Item $staging -Recurse -Force
}
New-Item -ItemType Directory -Path $staging -Force | Out-Null
$commit = "unknown"
try {
    $gitCommit = git -C $root rev-parse --short HEAD 2>$null
    if ($LASTEXITCODE -eq 0 -and $gitCommit) {
        $commit = $gitCommit.Trim()
    }
} catch {
    $commit = "unknown"
}

$originalGOOS = $env:GOOS
$originalGOARCH = $env:GOARCH
$originalCGO = $env:CGO_ENABLED
$archives = [System.Collections.Generic.List[string]]::new()

try {
    foreach ($target in $Targets) {
        $parts = $target.Split("/")
        if ($parts.Count -ne 2) {
            throw "Invalid target '$target'. Use GOOS/GOARCH, for example windows/amd64."
        }

        $goos = $parts[0]
        $goarch = $parts[1]
        $extension = if ($goos -eq "windows") { ".exe" } else { "" }
        $name = "fenrir-$Version-$goos-$goarch"
        $stage = Join-Path $staging $name
        New-Item -ItemType Directory -Path $stage -Force | Out-Null

        $env:GOOS = $goos
        $env:GOARCH = $goarch
        $env:CGO_ENABLED = "0"
        $ldflags = "-s -w -X github.com/LeviathanXCDN/leviathan-x-toolkit/cmd.Version=$Version -X github.com/LeviathanXCDN/leviathan-x-toolkit/cmd.Commit=$commit"
        $binary = Join-Path $stage ("fenrir" + $extension)
        & go build -trimpath -ldflags $ldflags -o $binary (Join-Path $root "main.go")
        if ($LASTEXITCODE -ne 0) {
            throw "Build failed for $target."
        }

        Copy-Item (Join-Path $root "README.md") $stage
        Copy-Item (Join-Path $root "LICENSE") $stage

        $archive = Join-Path $releaseDir ($name + ".zip")
        Compress-Archive -Path (Join-Path $stage "*") -DestinationPath $archive -Force
        $archives.Add($archive)
    }

    $sums = foreach ($archive in $archives) {
        $hash = Get-FileHash -Path $archive -Algorithm SHA256
        "$($hash.Hash)  $(Split-Path $archive -Leaf)"
    }
    Set-Content -Path (Join-Path $releaseDir "SHA256SUMS") -Value $sums
} finally {
    $env:GOOS = $originalGOOS
    $env:GOARCH = $originalGOARCH
    $env:CGO_ENABLED = $originalCGO
    if (Test-Path $staging) {
        Remove-Item $staging -Recurse -Force
    }
}

Write-Host "Release artifacts written to $releaseDir"
