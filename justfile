[private]
default:
    @just --list

# Build ./ledtui binary
build:
    go build -o ledtui ./cmd/ledtui

# Install ledtui binary to ~/.local/bin/ledtui
install:
    mkdir -p ~/.local/bin
    go build -o ~/.local/bin/ledtui ./cmd/ledtui

# Run all Go unit tests
test:
    go test -v ./...

# Run go vet across all packages
vet:
    go vet ./...

# Format Go sources
fmt:
    gofmt -w .

# Run go vet and unit tests
check:
    go vet ./...
    go test ./...

# Build and run the TUI in simulated demo mode
demo:
    go build -o ledtui ./cmd/ledtui
    ./ledtui --demo

# Show detected motherboard RGB device and saved state
status:
    go run ./cmd/ledtui status

# Remove local build artifacts
clean:
    rm -f ledtui
