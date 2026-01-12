package main

import (
	"strings"
	"sync"
)

// TestCase represents a test case
type TestCase struct {
	Input    string // Input to provide to the code
	Expected string // Expected output
}

// ProblemTestCases stores test cases for each problem
var problemTestCases = map[string][]TestCase{
	"fizzbuzz": {
		{
			Input:    "15",
			Expected: "1\n2\nFizz\n4\nBuzz\nFizz\n7\n8\nFizz\nBuzz\n11\nFizz\n13\n14\nFizzBuzz\n",
		},
		{
			Input:    "5",
			Expected: "1\n2\nFizz\n4\nBuzz\n",
		},
		{
			Input:    "1",
			Expected: "1\n",
		},
	},
	"hello": {
		{
			Input:    "",
			Expected: "Hello, World!\n",
		},
	},
}

var testCasesMutex sync.RWMutex

// ValidateTestCases checks if code output matches expected test cases
func ValidateTestCases(problemID string, output string) (passed int, failed int, details []string) {
	testCasesMutex.RLock()
	testCases, exists := problemTestCases[problemID]
	testCasesMutex.RUnlock()

	if !exists {
		return 0, 0, []string{"Problem not found"}
	}

	for i, tc := range testCases {
		if strings.TrimSpace(output) == strings.TrimSpace(tc.Expected) {
			passed++
		} else {
			failed++
			details = append(details, formatTestCaseFailure(i+1, tc.Expected, output))
		}
	}

	return passed, failed, details
}

// formatTestCaseFailure formats a test case failure message
func formatTestCaseFailure(testNum int, expected, actual string) string {
	return "Test " + string(rune(testNum)) + " failed\nExpected:\n" + expected + "\nActual:\n" + actual
}

// AddTestCase adds a new test case for a problem
func AddTestCase(problemID string, testCase TestCase) {
	testCasesMutex.Lock()
	defer testCasesMutex.Unlock()

	if _, exists := problemTestCases[problemID]; !exists {
		problemTestCases[problemID] = []TestCase{}
	}
	problemTestCases[problemID] = append(problemTestCases[problemID], testCase)
}

// GetTestCases retrieves test cases for a problem
func GetTestCases(problemID string) []TestCase {
	testCasesMutex.RLock()
	defer testCasesMutex.RUnlock()

	if cases, exists := problemTestCases[problemID]; exists {
		return cases
	}
	return []TestCase{}
}
