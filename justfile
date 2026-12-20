# List available recipes
default:
    @just --list

# Run the game (release build)
run:
    cargo run --release

# Run the game (debug build, faster iteration)
run-debug:
    cargo run

# Build a standalone release binary in target/release/
build:
    cargo build --release

# Build the debug binary in target/debug/
build-debug:
    cargo build

# Run the test suite
test:
    cargo test

# Lint with clippy, treating warnings as errors
clippy:
    cargo clippy --all-targets -- -D warnings

# Format the source in place
fmt:
    cargo fmt

# Check formatting without modifying files
fmt-check:
    cargo fmt --check

# Run all checks: formatting, clippy, and tests
check: fmt-check clippy test

# Remove build artifacts
clean:
    cargo clean
