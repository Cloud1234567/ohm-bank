# PostToolUse hook: auto-format the edited Go file with `gofmt -w`.
# Claude Code pipes the hook payload as JSON on stdin; we read it, pull the
# edited file path, and format it in place if it is a .go file.
$ErrorActionPreference = 'SilentlyContinue'

$raw = [Console]::In.ReadToEnd()
if (-not $raw) { exit 0 }

try { $payload = $raw | ConvertFrom-Json } catch { exit 0 }

$file = $payload.tool_input.file_path
if (-not $file) { $file = $payload.tool_response.filePath }
if (-not $file) { exit 0 }
if (-not ($file.ToLower().EndsWith('.go'))) { exit 0 }
if (-not (Test-Path -LiteralPath $file)) { exit 0 }

# Locate gofmt: PATH first, then the usual Windows install locations.
$gofmt = (Get-Command gofmt -ErrorAction SilentlyContinue).Source
if (-not $gofmt) {
    foreach ($candidate in @(
            (Join-Path $env:ProgramFiles 'Go\bin\gofmt.exe'),
            'C:\Go\bin\gofmt.exe',
        (Join-Path $env:LOCALAPPDATA 'Programs\Go\bin\gofmt.exe')
        )) {
        if ($candidate -and (Test-Path -LiteralPath $candidate)) { $gofmt = $candidate; break }
    }
}
if (-not $gofmt) { exit 0 }

& $gofmt -w -- $file
exit 0
