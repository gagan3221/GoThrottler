# PowerShell Setup Script for ginThrottler
# Run this script from the project root directory

Write-Host "=== ginThrottler Setup Script ===" -ForegroundColor Cyan
Write-Host ""

# Check if we're in the correct directory
$currentDir = Get-Location
$projectName = Split-Path -Leaf $currentDir

if ($projectName -ne "ginThrottler") {
    Write-Host "Warning: Current directory is not 'ginThrottler'" -ForegroundColor Yellow
    Write-Host "Current directory: $currentDir" -ForegroundColor Yellow
    $continue = Read-Host "Continue anyway? (y/n)"
    if ($continue -ne "y") {
        exit
    }
}

Write-Host "Step 1: Checking Git initialization..." -ForegroundColor Green

if (Test-Path ".git") {
    Write-Host "✓ Git already initialized" -ForegroundColor Green
} else {
    Write-Host "Initializing Git repository..." -ForegroundColor Yellow
    git init
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✓ Git initialized successfully" -ForegroundColor Green
    } else {
        Write-Host "✗ Failed to initialize Git" -ForegroundColor Red
        exit 1
    }
}

Write-Host ""
Write-Host "Step 2: Checking Go module..." -ForegroundColor Green

if (Test-Path "go.mod") {
    Write-Host "✓ go.mod exists" -ForegroundColor Green
    
    Write-Host "Downloading dependencies..." -ForegroundColor Yellow
    go mod download
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✓ Dependencies downloaded" -ForegroundColor Green
    } else {
        Write-Host "✗ Failed to download dependencies" -ForegroundColor Red
    }
    
    Write-Host "Tidying dependencies..." -ForegroundColor Yellow
    go mod tidy
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✓ Dependencies tidied" -ForegroundColor Green
    } else {
        Write-Host "✗ Failed to tidy dependencies" -ForegroundColor Red
    }
} else {
    Write-Host "✗ go.mod not found" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "Step 3: Running tests..." -ForegroundColor Green

go test -v ./...

if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ All tests passed" -ForegroundColor Green
} else {
    Write-Host "✗ Some tests failed" -ForegroundColor Red
}

Write-Host ""
Write-Host "Step 4: Git setup..." -ForegroundColor Green

# Check if there are any commits
$hasCommits = git rev-parse HEAD 2>$null

if (-not $hasCommits) {
    Write-Host "Creating initial commit..." -ForegroundColor Yellow
    
    git add .
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✓ Files staged" -ForegroundColor Green
    } else {
        Write-Host "✗ Failed to stage files" -ForegroundColor Red
    }
    
    git commit -m "Initial commit: Rate limiter package for Gin framework"
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✓ Initial commit created" -ForegroundColor Green
    } else {
        Write-Host "✗ Failed to create commit" -ForegroundColor Red
    }
} else {
    Write-Host "✓ Repository already has commits" -ForegroundColor Green
}

Write-Host ""
Write-Host "Step 5: GitHub remote setup..." -ForegroundColor Green

$hasRemote = git remote get-url origin 2>$null

if ($hasRemote) {
    Write-Host "✓ Remote 'origin' already configured: $hasRemote" -ForegroundColor Green
} else {
    Write-Host "Remote 'origin' not configured" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "To add your GitHub repository:" -ForegroundColor Cyan
    Write-Host "  git remote add origin https://github.com/YOUR_USERNAME/ginThrottler.git" -ForegroundColor White
    Write-Host "  git branch -M main" -ForegroundColor White
    Write-Host "  git push -u origin main" -ForegroundColor White
}

Write-Host ""
Write-Host "=== Setup Complete ===" -ForegroundColor Cyan
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "1. Create a repository on GitHub" -ForegroundColor White
Write-Host "2. Add remote: git remote add origin https://github.com/YOUR_USERNAME/ginThrottler.git" -ForegroundColor White
Write-Host "3. Push code: git push -u origin main" -ForegroundColor White
Write-Host ""
Write-Host "To run examples:" -ForegroundColor Yellow
Write-Host "  cd examples/basic && go run main.go" -ForegroundColor White
Write-Host "  cd examples/advanced && go run main.go" -ForegroundColor White
Write-Host "  cd examples/different-routes && go run main.go" -ForegroundColor White
Write-Host ""
Write-Host "For more details, see SETUP.md" -ForegroundColor Cyan

