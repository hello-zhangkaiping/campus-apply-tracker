[CmdletBinding()]
param(
    [string]$TestDSN = '',
    [string]$Run = '',
    [switch]$Quiet
)

$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $PSScriptRoot
$configPath = Join-Path (Join-Path $repoRoot 'configs') 'config.yaml'

$dsn = $TestDSN.Trim()
if (-not $dsn) {
    $dsn = $env:TEST_DB_DSN
}
if (-not $dsn) {
    if (-not (Test-Path -LiteralPath $configPath)) {
        throw "Config not found: $configPath"
    }

    $line = Get-Content -LiteralPath $configPath |
        Where-Object { $_ -match '^\s*db_dsn\s*:' } |
        Select-Object -First 1
    if (-not $line) {
        throw "db_dsn not found in $configPath"
    }

    $dsn = ($line -replace '^\s*db_dsn\s*:\s*', '').Trim().Trim('"').Trim("'")
    if (-not $dsn) {
        throw "db_dsn is empty in $configPath"
    }

    # Replace the database name with its _test counterpart.
    if ($dsn -match '^(?<prefix>.+/)(?<db>[^/?]+)(?<suffix>\?.*)?$') {
        $prefix = $Matches['prefix']
        $db = $Matches['db']
        $suffix = $Matches['suffix']
        if ($db -notmatch '_test$') {
            $db = $db + '_test'
        }
        $dsn = "$prefix$db$suffix"
    }
    else {
        throw 'Cannot parse db_dsn from configs/config.yaml'
    }
}

if ($dsn -match '/([^/?]+)(\?|$)') {
    $testDbName = $Matches[1]
}
else {
    throw 'Cannot find a database name in the test DSN'
}
if ($testDbName -notmatch '_test$') {
    throw "Refusing to run tests: the test database name must end with _test (got '$testDbName')."
}

Write-Host "Test database: $testDbName"
Write-Host 'Running: go test ./... -count=1'

$oldTestDSN = $env:TEST_DB_DSN
$exitCode = 1
Push-Location -LiteralPath $repoRoot
try {
    $env:TEST_DB_DSN = $dsn

    $goArgs = @('test', './...', '-count=1')
    if (-not $Quiet) {
        $goArgs += '-v'
    }
    if ($Run) {
        $goArgs += @('-run', $Run)
    }

    & go @goArgs
    $exitCode = $LASTEXITCODE
}
finally {
    Pop-Location
    if ($null -eq $oldTestDSN) {
        Remove-Item Env:TEST_DB_DSN -ErrorAction SilentlyContinue
    }
    else {
        $env:TEST_DB_DSN = $oldTestDSN
    }
}

exit $exitCode
