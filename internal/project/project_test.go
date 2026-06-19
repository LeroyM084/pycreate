package project

import (
	"errors"
	"reflect"
	"testing"
)

func TestAllDeps(t *testing.T) {
	packs := map[string][]string{
		"data": {"pandas", "numpy"},
		"ia":   {"torch", "numpy"},
	}

	tests := []struct {
		name     string
		project  Project
		fwDeps   []string
		expected []string
	}{
		{
			name:     "framework only",
			project:  Project{},
			fwDeps:   []string{"flask"},
			expected: []string{"flask"},
		},
		{
			name:     "framework plus pack with dedup",
			project:  Project{Packs: []string{"data"}},
			fwDeps:   []string{"flask", "pandas"},
			expected: []string{"flask", "pandas", "numpy"},
		},
		{
			name:     "multiple packs share numpy",
			project:  Project{Packs: []string{"data", "ia"}},
			fwDeps:   nil,
			expected: []string{"pandas", "numpy", "torch"},
		},
		{
			name:     "extra deps appended",
			project:  Project{ExtraDeps: []string{"requests"}},
			fwDeps:   []string{"flask"},
			expected: []string{"flask", "requests"},
		},
		{
			name:     "quality adds tooling",
			project:  Project{Quality: true},
			fwDeps:   []string{"flask"},
			expected: []string{"flask", "ruff", "black", "pre-commit"},
		},
		{
			name:     "quality dedup against pack",
			project:  Project{Packs: []string{"data"}, ExtraDeps: []string{"ruff"}, Quality: true},
			fwDeps:   nil,
			expected: []string{"pandas", "numpy", "ruff", "black", "pre-commit"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.project.AllDeps(tt.fwDeps, packs)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Fatalf("AllDeps() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestValidateName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"simple lowercase", "myapp", false},
		{"camelCase", "MyApp", false},
		{"with digits", "app123", false},
		{"with underscore", "my_app", false},
		{"with hyphen", "my-app", false},
		{"single letter", "a", false},
		{"starts with digit", "1app", true},
		{"starts with underscore", "_app", true},
		{"empty", "", true},
		{"path traversal", "../etc", true},
		{"absolute path", "/etc/passwd", true},
		{"space", "my app", true},
		{"dot", "my.app", true},
		{"slash", "my/app", true},
		{"too long", string(make([]byte, 65)), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.input)
			if tt.wantErr && err == nil {
				t.Fatalf("ValidateName(%q) = nil, want error", tt.input)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ValidateName(%q) = %v, want nil", tt.input, err)
			}
			if tt.wantErr && !errors.Is(err, ErrInvalidName) {
				t.Fatalf("ValidateName(%q) error = %v, want ErrInvalidName", tt.input, err)
			}
		})
	}
}
