// Copyright 2026 The go-ethereum Authors
// This file is part of go-ethereum.
//
// go-ethereum is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// go-ethereum is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with go-ethereum. If not, see <http://www.gnu.org/licenses/>.

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestSnapshotDumpStorage(t *testing.T) {
	t.Parallel()

	const genesis = `{
		"alloc": {
			"0x1000000000000000000000000000000000000000": {
				"balance": "0x1",
				"storage": {
					"0x0000000000000000000000000000000000000000000000000000000000000001": "0x000000000000000000000000000000000000000000000000000000000000007f",
					"0x0000000000000000000000000000000000000000000000000000000000000002": "0x0000000000000000000000000000000000000000000000000000000000000080",
					"0x0000000000000000000000000000000000000000000000000000000000000003": "0x0000000000000000000000000000000000000000000000000000000000001234"
				}
			}
		},
		"difficulty": "0x20000",
		"gasLimit": "0x2fefd8",
		"config": {
			"terminalTotalDifficulty": 0
		}
	}`
	datadir := t.TempDir()
	file := filepath.Join(datadir, "genesis.json")
	if err := os.WriteFile(file, []byte(genesis), 0600); err != nil {
		t.Fatal(err)
	}
	runGeth(t, "--datadir", datadir, "init", file).WaitExit()

	geth := runGeth(t, "--networkid", "1337", "--syncmode=full", "--cache", "16",
		"--datadir", datadir, "--maxpeers", "0", "--port", "0", "--authrpc.port", "0",
		"--nodiscover", "--nat", "none", "--ipcdisable",
		"--exec", "eth.blockNumber", "console")
	geth.Output()
	geth.WaitExit()

	geth = runGeth(t, "--datadir", datadir, "snapshot", "dump")
	output := geth.Output()
	geth.WaitExit()
	if status := geth.ExitStatus(); status != 0 {
		t.Fatalf("snapshot dump failed with exit status %d: %s", status, geth.StderrText())
	}
	want := map[common.Hash]string{
		crypto.Keccak256Hash(common.BigToHash(common.Big1).Bytes()): "7f",
		crypto.Keccak256Hash(common.BigToHash(common.Big2).Bytes()): "80",
		crypto.Keccak256Hash(common.BigToHash(common.Big3).Bytes()): "1234",
	}
	have := make(map[common.Hash]string)
	dec := json.NewDecoder(bytes.NewReader(output))
	for {
		var account state.DumpAccount
		if err := dec.Decode(&account); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("invalid dump output: %v\n%s", err, output)
		}
		for key, value := range account.Storage {
			have[key] = value
		}
	}
	if len(have) != len(want) {
		t.Fatalf("wrong number of storage slots: have %d, want %d\n%s", len(have), len(want), output)
	}
	for key, value := range want {
		if have[key] != value {
			t.Errorf("wrong value of slot %x: have %q, want %q", key, have[key], value)
		}
	}
}
