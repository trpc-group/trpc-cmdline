package tpl_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"trpc.group/trpc-go/trpc-cmdline/params"
	"trpc.group/trpc-go/trpc-cmdline/parser"
	"trpc.group/trpc-go/trpc-cmdline/tpl"
)

func TestServerStreamDescriptors(t *testing.T) {
	const protobuf = `syntax = "proto3";
package streams;
option go_package = "example.com/streams";
message Message {}
service Streams {
  rpc Upload(stream Message) returns (Message);
  rpc Download(Message) returns (stream Message);
  rpc Exchange(stream Message) returns (stream Message);
}
`
	const flatbuffers = `namespace streams;
table Message {}
rpc_service Streams {
  Upload(Message):Message (streaming: "client");
  Download(Message):Message (streaming: "server");
  Exchange(Message):Message (streaming: "bidi");
}
`
	for _, idl := range []struct {
		asset, filename, source string
		parse                   func(string, []string, ...parser.Option) (*tpl.FD, error)
	}{
		{"protobuf", "streams.proto", protobuf, parser.ParseProtoFile},
		{"flatbuffers", "streams.fbs", flatbuffers, parser.ParseFlatbuffers},
	} {
		t.Run(idl.asset, func(t *testing.T) {
			checkServerStreamDescriptors(t, idl.asset, idl.filename, idl.source, idl.parse)
		})
	}
}

func checkServerStreamDescriptors(t *testing.T, assetName, filename, source string, parse func(string, []string, ...parser.Option) (*tpl.FD, error)) {
	t.Helper()
	dir := t.TempDir()
	proto := filepath.Join(dir, filename)
	if err := os.WriteFile(proto, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	fd, err := parse(filename, []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	asset, err := filepath.Abs(filepath.Join("../install", assetName, "asset_go"))
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "trpc.go")
	opt := &params.Option{Assetdir: asset, Protocol: "trpc"}
	if err := tpl.GenerateFile(fd, filepath.Join(asset, "rpc", "trpc.go.tpl"), output, opt, new(tpl.GenerateOptions)); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method string
		client string
		server string
	}{
		{"Upload", "true", "false"},
		{"Download", "false", "true"},
		{"Exchange", "true", "true"},
	} {
		pattern := regexp.MustCompile(`(?s)Name:\s*"[^"]*/` + tc.method + `",[^}]*ClientStreams:\s*` + tc.client + `,[^}]*ServerStreams:\s*` + tc.server + `,`)
		if !pattern.Match(generated) {
			t.Errorf("missing server stream descriptor for %s with ClientStreams=%s and ServerStreams=%s", tc.method, tc.client, tc.server)
		}
	}
}
