$ErrorActionPreference = 'Stop'
$smokeRoot = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $smokeRoot | Out-Null
$smokeProcess = $null
try {
    $smokeExe = Join-Path $smokeRoot 'no-asteroids-editor.exe'
    go build -o $smokeExe ./cmd/no-asteroids-editor
    if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
    $smokeSave = Join-Path $smokeRoot 'save.json'
    '{"v":1,"at":1000,"world":0,"save":{"version":1,"rev":7,"credits":10,"name":"Windows smoke"}}' | Set-Content -Encoding utf8NoBOM $smokeSave
    $smokeLog = Join-Path $smokeRoot 'launch.txt'
    $smokeProcess = Start-Process -FilePath $smokeExe -ArgumentList @('--no-browser', '--folder', ('"' + $smokeRoot + '"')) -RedirectStandardOutput $smokeLog -PassThru
    $smokeAddress = $null
    for ($i = 0; $i -lt 50; $i++) {
        if (Test-Path $smokeLog) {
            $smokeText = Get-Content -Raw $smokeLog
            if ($smokeText -match '(http://127\.0\.0\.1:\d+/)#([a-f0-9]+)') {
                $smokeAddress = $Matches[1]
                $smokeHeaders = @{ 'X-Editor-Token' = $Matches[2] }
                break
            }
        }
        Start-Sleep -Milliseconds 100
    }
    if (-not $smokeAddress) { throw 'Native launcher did not report its address' }
    function Invoke-SmokeAPI($action, $body) {
        Invoke-RestMethod -Uri ($smokeAddress + 'api/' + $action) -Method Post -Headers $smokeHeaders -ContentType 'application/json' -Body ($body | ConvertTo-Json -Depth 8 -Compress)
    }
    $smokeSlots = Invoke-SmokeAPI 'scan' @{}
    if ($smokeSlots.slots.Count -ne 1) { throw 'Expected only the synthetic slot' }
    $smokeLoaded = Invoke-SmokeAPI 'load' @{ id = $smokeSlots.slots[0].id }
    $smokeWritten = Invoke-SmokeAPI 'write' @{ id = $smokeLoaded.slot.id; version = $smokeLoaded.version; confirmed = $true; changes = @(@{path='credits';value=25}) }
    if ((Get-Content -Raw $smokeSave | ConvertFrom-Json).save.credits -ne 25) { throw 'Native save replacement failed' }
    $smokeReloaded = Invoke-SmokeAPI 'load' @{ id = $smokeLoaded.slot.id }
    $null = Invoke-SmokeAPI 'restore' @{ id = $smokeLoaded.slot.id; version = $smokeReloaded.version; confirmed = $true; backup = $smokeWritten.backup }
    if ((Get-Content -Raw $smokeSave | ConvertFrom-Json).save.credits -ne 10) { throw 'Native restore failed' }
    $null = Invoke-SmokeAPI 'quit' @{}
    if (-not $smokeProcess.WaitForExit(10000)) { throw 'Native process did not stop' }
    if ($smokeProcess.ExitCode -ne 0) { throw 'Native launcher returned an error' }
    Write-Output 'PASS: Windows launch, HTTP API, native replacement, backup, restoration, shutdown.'
} finally {
    if ($smokeProcess -and -not $smokeProcess.HasExited) { Stop-Process -Id $smokeProcess.Id -Force }
    Remove-Item -Recurse -Force $smokeRoot
}
