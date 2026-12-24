// Package project knows which folders and files are a project's own code.
package project

import (
	"path"
	"strings"
)

// SkipDir reports whether a folder is too big or not the project's own code.
func SkipDir(name string) bool {
	switch name {
	case ".git", "node_modules", "bower_components", "vendor", "site-packages", ".venv", "venv", "__pycache__",
		"dist", "build", "target", "coverage", ".next", ".nuxt",
		"Pods", "DerivedData", ".gradle", ".dart_tool", "obj": // apps for phones, and .NET
		return true
	}
	return false
}

// IsGenerated reports whether a tool wrote the file, judging by its path.
func IsGenerated(name string) bool {
	return strings.HasSuffix(name, ".min.js") ||
		strings.HasSuffix(name, ".g.dart") || strings.HasSuffix(name, ".freezed.dart") ||
		strings.Contains("/"+name, "/storage/framework/") // Laravel's compiled views
}

// IsTestDir reports whether a folder holds only tests.
func IsTestDir(name string) bool {
	switch name {
	case "test", "tests", "__tests__", "spec", "testdata", "androidTest", "integration_test":
		return true
	}
	return false
}

// IsTestFile reports whether a file is a test, by the naming rules of the
// common test tools.
func IsTestFile(name string) bool {
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	switch ext {
	case ".go", ".dart":
		return strings.HasSuffix(base, "_test")
	case ".rb":
		return strings.HasSuffix(base, "_test") || strings.HasSuffix(base, "_spec")
	case ".py":
		return strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test")
	case ".php":
		return strings.HasSuffix(base, "Test")
	case ".java", ".kt", ".cs", ".swift":
		return strings.HasSuffix(base, "Test") || strings.HasSuffix(base, "Tests")
	case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs":
		return strings.HasSuffix(base, ".test") || strings.HasSuffix(base, ".spec")
	}
	return false
}
