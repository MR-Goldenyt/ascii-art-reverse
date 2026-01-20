#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "Starting ASCII Art Test Suite..."
echo "--------------------------------"

# Function to run and log tests
run_test() {
    local description=$1
    local command=$2
    local expected_status=$3

    echo -n "Test: $description... "
    eval $command > /dev/null 2>&1
    local actual_status=$?

    if [ $actual_status -eq $expected_status ]; then
        echo -e "${GREEN}PASS${NC}"
    else
        echo -e "${RED}FAIL (Expected $expected_status, got $actual_status)${NC}"
    fi
}

# --- BASIC FUNCTIONALITY ---
run_test "Standard art generation" "go run . 'Hello'" 0
run_test "Banner selection (shadow)" "go run . 'Hello' shadow" 0

# --- REVERSE AUTO-DETECTION TESTS ---
echo -e "\nTesting Reverse Functionality..."

# Create a temporary thinkertoy file for testing
go run . "Chicken" thinkertoy > test_thinker.txt
run_test "Reverse auto-detect (Thinkertoy)" "go run . --reverse=test_thinker.txt" 0

# Create a temporary shadow file for testing
go run . "Ball" shadow > test_shadow.txt
run_test "Reverse auto-detect (Shadow)" "go run . --reverse=test_shadow.txt" 0

# --- STRICT ARGUMENT RULES ---
echo -e "\nTesting Strict Argument Rules..."

run_test "FAIL: Argument after reverse" "go run . --reverse=test_shadow.txt shadow" 1
run_test "FAIL: Argument before reverse" "go run . shadow --reverse=test_shadow.txt" 1
run_test "FAIL: Multiple reverse flags" "go run . --reverse=test1.txt --reverse=test2.txt" 1

# --- COLOR & OUTPUT ---
echo -e "\nTesting Color and Output..."

run_test "Color whole string" "go run . --color=red 'Hello'" 0
run_test "Color substring" "go run . --color=blue 'ell' 'Hello'" 0
run_test "Output to file" "go run . --output=out.txt 'Hello'" 0

# Cleanup
rm -f test_thinker.txt test_shadow.txt out.txt

echo "--------------------------------"
echo "Testing Complete."