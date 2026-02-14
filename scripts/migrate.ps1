# Load .env
if (Test-Path ".env") {
    Get-Content .env | ForEach-Object {
        if ($_ -match '^\s*([^#][^=]+)=(.+)$') {
            $name = $matches[1].Trim()
            $value = $matches[2].Trim()
            Set-Item -Path "env:$name" -Value $value
        }
    }
}

if (-not $env:DATABASE_URL) {
    Write-Error "DATABASE_URL not set."
    exit 1
}

$command = $args[0]
$param   = $args[1]

switch ($command) {
    "up" {
        migrate -path migrations -database "$env:DATABASE_URL" up
    }

    "down" {
        $count = if ($param) { $param } else { "1" }
        Write-Host "Rolling back $count migration(s). Continue? [y/N]"
        $confirm = Read-Host
        if ($confirm -eq 'y') {
            migrate -path migrations -database "$env:DATABASE_URL" down $count
        }
    }

    "create" {
        if (-not $param) {
            Write-Error "Migration name required."
            exit 1
        }
        migrate create -ext sql -dir migrations -seq $param
    }

    "force" {
        if (-not $param) {
            Write-Error "Version number required."
            exit 1
        }
        migrate -path migrations -database "$env:DATABASE_URL" force $param
    }

    default {
        Write-Host "Usage:"
        Write-Host "  ./migrate.ps1 up"
        Write-Host "  ./migrate.ps1 down [count]"
        Write-Host "  ./migrate.ps1 create <name>"
        Write-Host "  ./migrate.ps1 force <version>"
    }
}
