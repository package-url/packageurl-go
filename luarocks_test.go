/*
Copyright (c) the purl authors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/
package packageurl_test

import (
	"reflect"
	"testing"

	"github.com/package-url/packageurl-go"
)

func TestLuaRocksKnownType(t *testing.T) {
	t.Run("canonical type", func(t *testing.T) {
		if _, ok := packageurl.KnownTypes["luarocks"]; !ok {
			t.Fatal("luarocks must be registered as a known type")
		}
	})
	t.Run("legacy lua remains a candidate", func(t *testing.T) {
		if packageurl.TypeLua != "lua" {
			t.Fatalf("TypeLua = %q, want lua", packageurl.TypeLua)
		}
		if _, ok := packageurl.CandidateTypes[packageurl.TypeLua]; !ok {
			t.Fatal("legacy lua must remain a candidate type")
		}
	})
}

func TestLuaRocksParsing(t *testing.T) {
	tests := []struct {
		name, input, canonical string
	}{
		{
			"mixed case without namespace",
			"pkg:luarocks/LuaSocket@3.1.0-RC1",
			"pkg:luarocks/luasocket@3.1.0-RC1",
		},
		{
			"mixed case type and namespace",
			"pkg:LuaRocks/HiShAm/LuaFileSystem@1.8.0-1",
			"pkg:luarocks/hisham/luafilesystem@1.8.0-1",
		},
		{
			"percent encoded ASCII",
			"pkg:luarocks/%48iShAm/%4CuaSocket@V1",
			"pkg:luarocks/hisham/luasocket@V1",
		},
		{
			"only ASCII case is normalized",
			"pkg:luarocks/%C3%84Vendor/Lua%C3%84Socket@V1?repository_url=https://Example.com/Rocks#Lib/Init.lua",
			"pkg:luarocks/%C3%84vendor/lua%C3%84socket@V1?repository_url=https:%2F%2FExample.com%2FRocks#Lib/Init.lua",
		},
		{
			"canonical input",
			"pkg:luarocks/hisham/luasocket@3.1.0-1",
			"pkg:luarocks/hisham/luasocket@3.1.0-1",
		},
		{
			"no namespace or version",
			"pkg:luarocks/LuaSocket",
			"pkg:luarocks/luasocket",
		},
		{
			"legacy lua preserves case",
			"pkg:lua/HiShAm/LuaSocket@V1",
			"pkg:lua/HiShAm/LuaSocket@V1",
		},
		{
			"unrelated generic type preserves case",
			"pkg:generic/HiShAm/LuaSocket@V1",
			"pkg:generic/HiShAm/LuaSocket@V1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := packageurl.FromString(tt.input)
			if err != nil {
				t.Fatalf("FromString(%q): %v", tt.input, err)
			}
			if got.String() != tt.canonical {
				t.Fatalf("String() = %q, want %q", got.String(), tt.canonical)
			}
			roundTrip, err := packageurl.FromString(got.String())
			if err != nil {
				t.Fatalf("parse canonical string: %v", err)
			}
			if !reflect.DeepEqual(roundTrip, got) {
				t.Fatalf("round trip changed components: got %#v, want %#v", roundTrip, got)
			}
		})
	}
}

func TestLuaRocksNormalize(t *testing.T) {
	tests := []struct {
		name, namespace, packageName, raw, canonical string
	}{
		{
			"mixed case",
			"HiShAm", "LuaSocket",
			"pkg:LuArOcKs/HiShAm/LuaSocket@V1",
			"pkg:luarocks/hisham/luasocket@V1",
		},
		{
			"ASCII only",
			"ÄVendor", "LuaÄSocket",
			"pkg:LuArOcKs/%C3%84Vendor/Lua%C3%84Socket@V1",
			"pkg:luarocks/%C3%84vendor/lua%C3%84socket@V1",
		},
		{
			"optional namespace",
			"", "LuaSocket",
			"pkg:LuArOcKs/LuaSocket@V1",
			"pkg:luarocks/luasocket@V1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := packageurl.NewPackageURL("LuArOcKs", tt.namespace, tt.packageName, "V1", nil, "")
			if got.String() != tt.raw {
				t.Fatalf("constructor or String normalized implicitly: got %q, want %q", got.String(), tt.raw)
			}
			if err := got.Normalize(); err != nil {
				t.Fatalf("Normalize(): %v", err)
			}
			if got.String() != tt.canonical {
				t.Fatalf("normalized String() = %q, want %q", got.String(), tt.canonical)
			}
			if err := got.Normalize(); err != nil {
				t.Fatalf("second Normalize(): %v", err)
			}
			if got.String() != tt.canonical {
				t.Fatalf("Normalize is not idempotent: got %q, want %q", got.String(), tt.canonical)
			}
		})
	}
}
