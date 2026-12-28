// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package era

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReadDirFormatPerNetwork(t *testing.T) {
	dir := t.TempDir()
	add := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(network, want string) {
		t.Helper()
		files, err := ReadDir(dir, network)
		if err != nil || !slices.Equal(files, []string{want}) {
			t.Errorf("ReadDir(%q) = %v, %v, want [%s], nil", network, files, err, want)
		}
	}

	// The first archive in directory order belongs to a different network.
	const mainnet = "mainnet-00000-deadbeef-noproofs.ere"
	const sepolia = "sepolia-00000-643a00f7.era1"
	add(mainnet)
	add(sepolia)
	check("sepolia", sepolia)

	// An unrelated filename sorting ahead of both archives is also ignored.
	add("ignored.era1")
	check("mainnet", mainnet)

	// Two formats within the selected network must still be rejected.
	add("sepolia-00001-12345678.ere")
	if _, err := ReadDir(dir, "sepolia"); err == nil || !strings.Contains(err.Error(), "mixed era file formats") {
		t.Errorf("ReadDir accepted mixed formats or returned the wrong error: %v", err)
	}
}
