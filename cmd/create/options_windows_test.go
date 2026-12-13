// Tencent is pleased to support the open source community by making tRPC available.
//
// Copyright (C) 2023 Tencent.
// All rights reserved.
//
// If you have downloaded a copy of the tRPC source code from Tencent,
// please note that tRPC source code is licensed under the Apache 2.0 License,
// A copy of the Apache 2.0 License is included in this file.

package create

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"trpc.group/trpc-go/trpc-cmdline/params"
)

func TestAbsoluteProtoOnWindows(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "hello.proto")
	require.NoError(t, os.WriteFile(file, []byte(`syntax = "proto3";`), 0600))

	c := &Create{options: &params.Option{Protofile: file}}
	require.NoError(t, c.fixProtoDirs())
	require.Equal(t, "hello.proto", c.options.Protofile)
	require.Equal(t, file, c.options.ProtofileAbs)
	require.Equal(t, dir, c.options.Protodirs[0])
}
