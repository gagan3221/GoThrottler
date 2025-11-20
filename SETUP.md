# Setup Guide for ginThrottler

## Initial Setup

### 1. Initialize Git Repository (in the project directory)

```powershell
# Navigate to the project directory
cd "C:\Users\GAGANDEEP SINGH\OneDrive\Desktop\Projects\ginThrottler"

# Initialize Git
git init

# Add all files
git add .

# Create initial commit
git commit -m "Initial commit: Rate limiter package for Gin framework"
```

### 2. Create GitHub Repository

1. Go to [GitHub](https://github.com) and create a new repository
2. Name it: `ginThrottler` (or your preferred name)
3. Don't initialize with README, .gitignore, or license (we already have these)

### 3. Connect to GitHub and Push

```powershell
# Add remote origin (replace YOUR_USERNAME with your GitHub username)
git remote add origin https://github.com/YOUR_USERNAME/ginThrottler.git

# Rename branch to main (if needed)
git branch -M main

# Push to GitHub
git push -u origin main
```

### 4. Install Dependencies

```powershell
# Download Go dependencies
go mod download

# Tidy up dependencies
go mod tidy
```

### 5. Run Tests

```powershell
# Run all tests
go test -v ./...

# Run tests with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### 6. Try the Examples

```powershell
# Basic example
cd examples/basic
go run main.go

# Advanced example (in a new terminal)
cd examples/advanced
go run main.go

# Different routes example (in a new terminal)
cd examples/different-routes
go run main.go
```

## Common Issues

### Issue: Git not initialized in correct directory

If you accidentally initialized Git in the wrong directory:

```powershell
# Remove the .git folder from the wrong location
Remove-Item -Path "C:\Users\GAGANDEEP SINGH\.git" -Recurse -Force

# Navigate to correct directory and initialize
cd "C:\Users\GAGANDEEP SINGH\OneDrive\Desktop\Projects\ginThrottler"
git init
```

### Issue: Cannot push to GitHub

Make sure you have:
1. Created the repository on GitHub
2. Set the correct remote URL
3. Authenticated with GitHub (use Personal Access Token or SSH key)

```powershell
# Check remote URL
git remote -v

# Update remote URL if needed
git remote set-url origin https://github.com/YOUR_USERNAME/ginThrottler.git
```

### Issue: Authentication failed

For HTTPS, use a Personal Access Token instead of password:
1. Go to GitHub Settings > Developer settings > Personal access tokens
2. Generate new token with `repo` scope
3. Use the token as your password when pushing

Or set up SSH:
```powershell
# Generate SSH key
ssh-keygen -t ed25519 -C "your_email@example.com"

# Add to GitHub: Settings > SSH and GPG keys
# Then use SSH URL instead
git remote set-url origin git@github.com:YOUR_USERNAME/ginThrottler.git
```

## Update go.mod Module Path

Before publishing, update the module path in `go.mod`:

```go
module github.com/YOUR_USERNAME/ginThrottler
```

Replace `YOUR_USERNAME` with your actual GitHub username.

## Publishing to Go Package Registry

Once pushed to GitHub, your package will be automatically available via:

```bash
go get github.com/YOUR_USERNAME/ginThrottler
```

Users can then import it in their projects:

```go
import "github.com/YOUR_USERNAME/ginThrottler"
```

## Next Steps

1. Add GitHub Actions for CI/CD (optional)
2. Add badges to README (build status, coverage, go report card)
3. Create releases/tags for versioning
4. Add more examples and documentation
5. Consider adding Redis-backed rate limiting for distributed systems

