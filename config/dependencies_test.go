// Tencent is pleased to support the open source community by making tRPC available.
//
// Copyright (C) 2023 Tencent.
// All rights reserved.
//
// If you have downloaded a copy of the tRPC source code from Tencent,
// please note that tRPC source code is licensed under the  Apache 2.0 License,
// A copy of the Apache 2.0 License is included in this file.

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetCandidateWithMultipleGoPaths(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	for _, path := range []string{first, second} {
		require.NoError(t, os.MkdirAll(filepath.Join(path, "bin"), 0755))
	}
	want := filepath.Join(second, "bin")
	separator := string(os.PathListSeparator)
	t.Setenv("GOPATH", strings.Join([]string{first, second}, separator))
	t.Setenv("PATH", want+separator+os.Getenv("PATH"))

	got, err := getCandidate()
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func Test_VersionRE(t *testing.T) {
	type arg struct {
		ver  string
		want []string
	}
	args := []arg{
		{
			ver:  "0.1.1",
			want: []string{"0", "1", "1"},
		},
		{
			ver:  "1.1.1",
			want: []string{"1", "1", "1"},
		},
		{
			ver:  "10.1.1",
			want: []string{"10", "1", "1"},
		},
		{
			ver:  "v10.1.1",
			want: []string{"10", "1", "1"},
		},
		{
			ver:  "protoc v10.1.1",
			want: []string{"10", "1", "1"},
		},
		{
			ver:  "protoc v10.1.1-beta",
			want: []string{"10", "1", "1"},
		},
	}

	for _, a := range args {
		vals := versionRE.FindStringSubmatch(a.ver)
		require.Equal(t, a.want, vals[1:])
	}
}
