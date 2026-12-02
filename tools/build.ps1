[CmdletBinding()]
param(
    [string]$Version = "dev",
    [string[]]$Targets
)

$root = Split-Path -Parent $PSScriptRoot
$buildScript = Join-Path $root "build.ps1"
$arguments = @{ Version = $Version }
if ($PSBoundParameters.ContainsKey("Targets")) {
    $arguments.Targets = $Targets
}

& $buildScript @arguments
